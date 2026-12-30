// Package docker is the "docker" build approach (see builder.Builder): the
// Docker SDK drives the daemon on the Mac (OrbStack), which builds with BuildKit.
package main

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"

	cerrdefs "github.com/containerd/errdefs"
	"github.com/moby/go-archive"
	"github.com/moby/moby/api/types/build"
	"github.com/moby/moby/client"
	"google.golang.org/protobuf/encoding/protowire"

	"la-boiste/experimentations/buildimage/internal/builder"
	experiment "la-boiste/experimentations/sdk"
)

// New returns the docker builder.
func newBuilder() builder.Builder { return &docker{} }

type docker struct {
	mu         sync.Mutex
	cli        *client.Client
	startedOrb bool            // we ran `orbctl start`, so we stop it
	tags       map[string]bool // images created by Build
	builder    build.BuilderVersion
}

func (d *docker) Name() string { return "docker" }

func (d *docker) Caps() builder.Caps {
	return builder.Caps{Run: true, MultiStage: true, NetworkPolicy: false, NeedsDaemon: true}
}

// Start connects to the daemon and pings it. When it does not answer, it runs
// `orbctl start` (OrbStack) and owns it: Stop then runs `orbctl stop`.
func (d *docker) Start(e *experiment.E) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.cli != nil {
		return nil
	}
	cli, err := client.New(client.FromEnv)
	if err != nil {
		return fmt.Errorf("docker client: %w", err)
	}
	ping := func() (client.PingResult, error) {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		return cli.Ping(ctx, client.PingOptions{})
	}
	p, err := ping()
	if err != nil {
		e.Log("docker daemon does not answer (%v): orbctl start", err)
		if out, oerr := exec.Command("orbctl", "start").CombinedOutput(); oerr != nil {
			cli.Close()
			return fmt.Errorf("docker daemon does not answer (%w) and orbctl start failed: %v: %s", err, oerr, out)
		}
		d.startedOrb = true
		for i := 0; i < 30; i++ {
			if p, err = ping(); err == nil {
				break
			}
			time.Sleep(time.Second)
		}
		if err != nil {
			cli.Close()
			return fmt.Errorf("docker daemon still does not answer after orbctl start: %w", err)
		}
	}
	d.cli = cli
	d.tags = map[string]bool{}
	d.builder = p.BuilderVersion
	e.Log("daemon ok api=%s os=%s default-builder=%s (BuildKit requested explicitly)", p.APIVersion, p.OSType, p.BuilderVersion)
	if v, err := cli.ServerVersion(context.Background(), client.ServerVersionOptions{}); err == nil {
		var comps []string
		for _, c := range v.Components {
			comps = append(comps, c.Name+"="+c.Version)
		}
		e.Log("docker version=%s platform=%q components=[%s]", v.Version, v.Platform.Name, strings.Join(comps, " "))
	}
	return nil
}

func (d *docker) Build(e *experiment.E, r builder.Request) (builder.Result, error) {
	if d.cli == nil {
		return builder.Result{}, errors.New("docker: Start not called")
	}
	ctx := context.Background()
	df := r.Dockerfile
	if df == "" {
		df = "Dockerfile"
	}
	tarCtx, err := archive.TarWithOptions(r.ContextDir, &archive.TarOptions{})
	if err != nil {
		return builder.Result{}, fmt.Errorf("context tar: %w", err)
	}
	defer tarCtx.Close()

	start := time.Now()
	d.tags[r.Tag] = true // removed by Stop even if the build fails half-way
	if r.NoCache {
		// Cold = empty state: NoCache ignores the build cache, and the base
		// images are untagged from the daemon so the build pulls them again.
		// The daemon-wide build cache is not pruned: it belongs to the user.
		// Limit: the daemon's BuildKit keeps the pulled base layers in its own
		// cache, so the "FROM" vertex of a cold build is still reported cached
		// (CachedSteps=1 for a one-stage Dockerfile) although every other step
		// runs. Only the other vertexes are really cold.
		for _, img := range baseImages(r.DockerfilePath()) {
			if _, err := d.cli.ImageRemove(ctx, img, client.ImageRemoveOptions{Force: true}); err != nil && !cerrdefs.IsNotFound(err) {
				e.Warn("remove base image %s: %v", img, err)
			}
		}
	}
	zero := "0"
	res, err := d.cli.ImageBuild(ctx, tarCtx, client.ImageBuildOptions{
		Tags: []string{r.Tag}, Dockerfile: df, Remove: true, ForceRemove: true,
		NoCache: r.NoCache, Version: build.BuilderBuildKit,
		BuildArgs: map[string]*string{"SOURCE_DATE_EPOCH": &zero},
	})
	if err != nil {
		return builder.Result{}, err
	}
	defer res.Body.Close()
	out, err := readBuild(res.Body)
	if err != nil {
		return builder.Result{Log: out.log}, fmt.Errorf("%w\n%s", err, out.log)
	}

	inspect, err := d.cli.ImageInspect(ctx, r.Tag)
	if err != nil {
		return builder.Result{}, fmt.Errorf("inspect %s: %w", r.Tag, err)
	}
	id := inspect.ID
	if out.imageID != "" {
		id = out.imageID
	}

	dir, err := os.MkdirTemp("", "lb-b-docker-")
	if err != nil {
		return builder.Result{}, err
	}
	tarPath := filepath.Join(dir, "image.tar")
	if err := d.save(ctx, r.Tag, tarPath); err != nil {
		os.RemoveAll(dir)
		return builder.Result{}, err
	}
	cached := -1
	if out.sawTrace {
		cached = out.cached
	}
	e.Log("tag=%s builder=buildkit(requested) trace=%t image=%s cached-vertexes=%q", r.Tag, out.sawTrace, id, out.names)
	return builder.Result{Tar: tarPath, Digest: id, Duration: time.Since(start), CachedSteps: cached, Log: out.log}, nil
}

// ReproducibleNote says how this approach tries to give one digest for two
// clean builds.
func (*docker) ReproducibleNote() string {
	return "build-arg SOURCE_DATE_EPOCH=0 (BuildKit sets the image creation time); the Docker build API has no exporter option, so no rewrite-timestamp: layer file mtimes of RUN output are not clamped"
}

// baseImages returns the images named by the FROM lines of a Dockerfile
// (stage names, scratch and ARG-substituted names are left out).
func baseImages(dockerfile string) []string {
	raw, err := os.ReadFile(dockerfile)
	if err != nil {
		return nil
	}
	stages := map[string]bool{}
	var out []string
	for _, l := range strings.Split(string(raw), "\n") {
		f := strings.Fields(l)
		if len(f) < 2 || !strings.EqualFold(f[0], "FROM") {
			continue
		}
		f = slices.DeleteFunc(f[1:], func(s string) bool { return strings.HasPrefix(s, "--") })
		if len(f) == 0 {
			continue
		}
		if f[0] != "scratch" && !strings.Contains(f[0], "$") && !stages[strings.ToLower(f[0])] && !slices.Contains(out, f[0]) {
			out = append(out, f[0])
		}
		if len(f) >= 3 && strings.EqualFold(f[1], "AS") {
			stages[strings.ToLower(f[2])] = true
		}
	}
	return out
}

func (d *docker) save(ctx context.Context, tag, dst string) error {
	rc, err := d.cli.ImageSave(ctx, []string{tag})
	if err != nil {
		return fmt.Errorf("image save %s: %w", tag, err)
	}
	defer rc.Close()
	f, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer f.Close()
	if _, err := io.Copy(f, rc); err != nil {
		return fmt.Errorf("image save %s: %w", tag, err)
	}
	return f.Close()
}

// Stop removes the images Build created, and stops OrbStack only if Start
// started it.
func (d *docker) Stop(e *experiment.E) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.cli == nil {
		return
	}
	for tag := range d.tags {
		if _, err := d.cli.ImageRemove(context.Background(), tag, client.ImageRemoveOptions{Force: true, PruneChildren: true}); err != nil {
			e.Log("remove image %s: %v", tag, err)
		}
	}
	d.tags = nil
	d.cli.Close()
	d.cli = nil
	if d.startedOrb {
		d.startedOrb = false
		if out, err := exec.Command("orbctl", "stop").CombinedOutput(); err != nil {
			e.Log("orbctl stop: %v: %s", err, out)
		}
	}
}

type buildOut struct {
	log      string
	imageID  string
	cached   int
	names    []string // names of the vertexes reported cached
	sawTrace bool
}

// readBuild decodes the JSON stream of /build. With BuildKit, progress comes
// as base64 protobuf StatusResponse messages (id moby.buildkit.trace).
func readBuild(r io.Reader) (buildOut, error) {
	var o buildOut
	var log strings.Builder
	seen := map[string]bool{} // vertex digest already counted as cached
	dec := json.NewDecoder(r)
	var buildErr error
	for {
		var m struct {
			ID, Stream string
			Aux        json.RawMessage
			Error      string
		}
		if err := dec.Decode(&m); err == io.EOF {
			break
		} else if err != nil {
			return o, err
		}
		log.WriteString(m.Stream)
		if m.Error != "" {
			buildErr = errors.New(m.Error)
		}
		switch m.ID {
		case "moby.image.id":
			var a struct{ ID string }
			if json.Unmarshal(m.Aux, &a) == nil {
				o.imageID = a.ID
			}
		case "moby.buildkit.trace":
			var b64 string
			if json.Unmarshal(m.Aux, &b64) != nil {
				continue
			}
			raw, err := base64.StdEncoding.DecodeString(b64)
			if err != nil {
				continue
			}
			o.sawTrace = true
			for _, v := range decodeVertexes(raw) {
				if v.cached && !seen[v.digest] {
					seen[v.digest] = true
					o.names = append(o.names, v.name)
					fmt.Fprintf(&log, "CACHED %s\n", v.name)
				} else if v.name != "" && v.err != "" {
					fmt.Fprintf(&log, "ERROR %s: %s\n", v.name, v.err)
				}
			}
		}
	}
	o.cached = len(seen)
	o.log = tail(log.String(), 4000)
	return o, buildErr
}

func tail(s string, n int) string {
	if len(s) > n {
		return s[len(s)-n:]
	}
	return s
}

type vertex struct {
	digest, name, err string
	cached            bool
}

// decodeVertexes reads the vertexes (field 1) of a buildkit StatusResponse:
// Vertex{digest=1, name=3, cached=4, error=7}. Only real build steps count
// as cached steps (internal "[internal]" vertexes are kept out).
func decodeVertexes(b []byte) []vertex {
	var out []vertex
	for len(b) > 0 {
		num, typ, n := protowire.ConsumeTag(b)
		if n < 0 {
			return out
		}
		b = b[n:]
		if num == 1 && typ == protowire.BytesType {
			msg, n := protowire.ConsumeBytes(b)
			if n < 0 {
				return out
			}
			b = b[n:]
			if v := decodeVertex(msg); !strings.HasPrefix(v.name, "[internal]") {
				out = append(out, v)
			}
			continue
		}
		if n = protowire.ConsumeFieldValue(num, typ, b); n < 0 {
			return out
		}
		b = b[n:]
	}
	return out
}

func decodeVertex(b []byte) vertex {
	var v vertex
	for len(b) > 0 {
		num, typ, n := protowire.ConsumeTag(b)
		if n < 0 {
			return v
		}
		b = b[n:]
		switch {
		case typ == protowire.BytesType && (num == 1 || num == 3 || num == 7):
			s, n := protowire.ConsumeString(b)
			if n < 0 {
				return v
			}
			b = b[n:]
			switch num {
			case 1:
				v.digest = s
			case 3:
				v.name = s
			case 7:
				v.err = s
			}
		case typ == protowire.VarintType && num == 4:
			x, n := protowire.ConsumeVarint(b)
			if n < 0 {
				return v
			}
			b = b[n:]
			v.cached = x != 0
		default:
			if n = protowire.ConsumeFieldValue(num, typ, b); n < 0 {
				return v
			}
			b = b[n:]
		}
	}
	return v
}

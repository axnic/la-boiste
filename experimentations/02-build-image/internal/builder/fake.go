package builder

import (
	"archive/tar"
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"

	experiment "la-boiste/experimentations/sdk"
)

// Fake is an in-memory Builder for unit tests: no daemon, no VM. It reads the
// Dockerfile (FROM, COPY [--from], RUN, CMD) and writes a real docker archive
// with one layer per COPY or RUN step. RUN is simulated: "apk add ... curl"
// adds usr/bin/curl, "echo X > /f" writes f, and a URL in the command is
// checked against Request.AllowHosts when NetworkPolicy is on.
type Fake struct {
	FakeName string
	Capacity Caps
	StartErr error
	// Nondeterministic adds a build timestamp to the image config: layers stay
	// identical but the digest changes at each build.
	Nondeterministic bool
	// NondeterministicLayers adds a changing file to the first layer: the
	// layers differ at each build.
	NondeterministicLayers bool
	// BlockMessage replaces the error text of a RUN blocked by the network
	// policy (default: a connection refused).
	BlockMessage string
	// NoLayerCache disables the cache: no step is ever cached.
	NoLayerCache bool
	// NoCacheInfo makes Build report CachedSteps = -1.
	NoCacheInfo bool

	Started, Stopped int
	Builds           []Request
	cache            map[string]bool
	n                int
}

// NewFake returns a Fake that can do everything.
func NewFake() *Fake {
	return &Fake{FakeName: "fake", Capacity: Caps{Run: true, MultiStage: true, NetworkPolicy: true}}
}

func (f *Fake) Name() string { return f.FakeName }
func (f *Fake) Caps() Caps   { return f.Capacity }

// ReproducibleNote implements Reproducible.
func (f *Fake) ReproducibleNote() string { return "fake: no timestamp unless Nondeterministic" }

func (f *Fake) Start(*experiment.E) error {
	f.Started++
	return f.StartErr
}

func (f *Fake) Stop(*experiment.E) { f.Stopped++ }

type fakeStep struct {
	key   string
	files map[string][]byte // layer content
}

var urlRe = regexp.MustCompile(`https?://[^\s'"]+`)

func (f *Fake) Build(_ *experiment.E, r Request) (Result, error) {
	f.Builds = append(f.Builds, r)
	if f.cache == nil {
		f.cache = map[string]bool{}
	}
	df, err := os.ReadFile(r.DockerfilePath())
	if err != nil {
		return Result{}, err
	}
	stages := map[string]map[string][]byte{} // stage name -> final files
	var files map[string][]byte
	var layers []fakeStep
	var cmd []string
	nStage := 0
	key, cached, uncached := "", 0, 0
	for _, raw := range strings.Split(string(df), "\n") {
		line := strings.TrimSpace(raw)
		fields := strings.Fields(line)
		if len(fields) == 0 || strings.HasPrefix(line, "#") {
			continue
		}
		var layer map[string][]byte
		switch strings.ToUpper(fields[0]) {
		case "FROM":
			files, layers, cmd = map[string][]byte{}, nil, nil
			stages[fmt.Sprint(nStage)] = files
			nStage++
			if len(fields) >= 4 && strings.EqualFold(fields[2], "AS") {
				stages[fields[3]] = files
			}
			key = fields[1]
			f.stepCache(&key, line, &cached, &uncached, r.NoCache)
			continue
		case "COPY":
			if !f.Capacity.MultiStage && strings.Contains(line, "--from") {
				return Result{}, errors.New("fake: COPY --from unsupported")
			}
			args := fields[1:]
			src := files
			if strings.HasPrefix(args[0], "--from=") {
				src = stages[strings.TrimPrefix(args[0], "--from=")]
				args = args[1:]
			}
			var data []byte
			if src != nil && strings.HasPrefix(fields[1], "--from=") {
				data = src[strings.TrimPrefix(args[0], "/")]
			} else if data, err = os.ReadFile(filepath.Join(r.ContextDir, args[0])); err != nil {
				return Result{}, fmt.Errorf("fake: COPY %s: %w", args[0], err)
			}
			dst := strings.TrimPrefix(args[1], "/")
			layer = map[string][]byte{dst: data}
			line += " " + hashHex(data)
		case "RUN":
			if !f.Capacity.Run {
				return Result{}, errors.New("fake: RUN unsupported")
			}
			if layer, err = f.runStep(strings.TrimSpace(strings.TrimPrefix(line, fields[0])), r); err != nil {
				return Result{}, err
			}
		case "CMD":
			cmd = fields[1:]
			continue
		default:
			continue
		}
		maps2(files, layer)
		layers = append(layers, fakeStep{files: layer})
		f.stepCache(&key, line, &cached, &uncached, r.NoCache)
	}
	if f.NondeterministicLayers && len(layers) > 0 {
		f.n++
		layers[0].files["build-time"] = []byte(fmt.Sprint(f.n))
	}
	cfg := map[string]any{"architecture": "arm64", "os": "linux", "config": map[string]any{"Cmd": cmd}}
	if f.Nondeterministic {
		f.n++
		ts := time.Now().Add(time.Duration(f.n) * time.Second).Format(time.RFC3339Nano)
		cfg["created"] = ts
		cfg["history"] = []map[string]any{{"created": ts, "created_by": "fake"}}
	}
	dir, err := os.MkdirTemp("", "lb-b-fake-")
	if err != nil {
		return Result{}, err
	}
	tarPath := filepath.Join(dir, "image.tar")
	digest, err := writeDockerArchive(tarPath, r.Tag, cfg, layers)
	if err != nil {
		return Result{}, err
	}
	res := Result{Tar: tarPath, Digest: digest, CachedSteps: cached, Duration: time.Duration(uncached*20+1) * time.Millisecond}
	if f.NoCacheInfo {
		res.CachedSteps = -1
	}
	return res, nil
}

// stepCache chains the cache key of a step and counts it as cached or not.
func (f *Fake) stepCache(key *string, line string, cached, uncached *int, noCache bool) {
	*key = hashHex([]byte(*key + "|" + line))
	if !noCache && !f.NoLayerCache && f.cache[*key] {
		*cached++
		return
	}
	*uncached++
	f.cache[*key] = true
}

func (f *Fake) runStep(cmd string, r Request) (map[string][]byte, error) {
	if f.Capacity.NetworkPolicy && r.AllowHosts != nil {
		hosts := urlHosts(cmd)
		if strings.Contains(cmd, "apk ") {
			hosts = append(hosts, "dl-cdn.alpinelinux.org")
		}
		for _, h := range hosts {
			if !slices.Contains(r.AllowHosts, h) {
				msg := f.BlockMessage
				if msg == "" {
					msg = "connection refused"
				}
				return nil, fmt.Errorf("fake: network policy blocks %s: %s", h, msg)
			}
		}
	}
	switch {
	case strings.Contains(cmd, "apk add") && strings.Contains(cmd, "curl"):
		return map[string][]byte{"usr/bin/curl": []byte("curl-binary")}, nil
	case strings.Contains(cmd, "echo ") && strings.Contains(cmd, ">"):
		parts := strings.SplitN(cmd, ">", 2)
		txt := strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(parts[0]), "echo"))
		return map[string][]byte{strings.TrimPrefix(strings.TrimSpace(parts[1]), "/"): []byte(txt + "\n")}, nil
	}
	return map[string][]byte{"run-marker": []byte(cmd)}, nil
}

func urlHosts(cmd string) []string {
	var out []string
	for _, m := range urlRe.FindAllString(cmd, -1) {
		if u, err := url.Parse(m); err == nil {
			out = append(out, u.Hostname())
		}
	}
	return out
}

func maps2(dst, src map[string][]byte) {
	for k, v := range src {
		dst[k] = v
	}
}

func hashHex(b []byte) string { s := sha256.Sum256(b); return hex.EncodeToString(s[:]) }

// writeDockerArchive writes a deterministic docker-save style archive and
// returns the image ID (sha256 of the config).
func writeDockerArchive(dst, tag string, cfg map[string]any, layers []fakeStep) (string, error) {
	var out bytes.Buffer
	tw := tar.NewWriter(&out)
	put := func(name string, b []byte) error {
		if err := tw.WriteHeader(&tar.Header{Name: name, Size: int64(len(b)), Mode: 0o644, Typeflag: tar.TypeReg}); err != nil {
			return err
		}
		_, err := tw.Write(b)
		return err
	}
	var names, diffIDs []string
	for i, l := range layers {
		var lb bytes.Buffer
		lw := tar.NewWriter(&lb)
		keys := make([]string, 0, len(l.files))
		for k := range l.files {
			keys = append(keys, k)
		}
		slices.Sort(keys)
		for _, k := range keys {
			if err := lw.WriteHeader(&tar.Header{Name: path.Clean(k), Size: int64(len(l.files[k])), Mode: 0o644, Typeflag: tar.TypeReg}); err != nil {
				return "", err
			}
			lw.Write(l.files[k])
		}
		lw.Close()
		name := fmt.Sprintf("layer%d/layer.tar", i)
		names = append(names, name)
		diffIDs = append(diffIDs, "sha256:"+hashHex(lb.Bytes()))
		if err := put(name, lb.Bytes()); err != nil {
			return "", err
		}
	}
	cfg["rootfs"] = map[string]any{"type": "layers", "diff_ids": diffIDs}
	cb, _ := json.Marshal(cfg)
	id := hashHex(cb)
	if err := put(id+".json", cb); err != nil {
		return "", err
	}
	mb, _ := json.Marshal([]map[string]any{{"Config": id + ".json", "RepoTags": []string{tag}, "Layers": names}})
	if err := put("manifest.json", mb); err != nil {
		return "", err
	}
	if err := tw.Close(); err != nil {
		return "", err
	}
	return "sha256:" + id, os.WriteFile(dst, out.Bytes(), 0o644)
}

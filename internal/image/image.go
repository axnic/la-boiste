// Package image builds the images of an environment and hands them to msb.
//
// An image is an existing reference (nothing to build), a Dockerfile, or a
// managed image generated from the "mise" block. A built image is loaded in
// msb under the tag lb-<environment>-<name>:<hash>, and its reference is
// recorded in the state directory. The hash covers every input: the
// generated Dockerfile, the Dockerfile and its build context, the lock file.
package image

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/moby/patternmatcher/ignorefile"
	"github.com/tonistiigi/fsutil"
	"github.com/tonistiigi/fsutil/types"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/metric"
	"go.opentelemetry.io/otel/trace"

	"la-boiste/internal/config"
	"la-boiste/internal/config/lockfile"
	"la-boiste/internal/runtime/msb"
	"la-boiste/internal/runtime/state"
	"la-boiste/internal/telemetry"
)

// Sandbox is the name of the sandbox image. Its reference is in the file
// state.ImageRef. An MCP server image has its own name.
const Sandbox = "sandbox"

// Options of the functions of this package.
type Options struct {
	ConfigFile string        // Boistefile.cue: the lock file is next to it
	Log        io.Writer     // progress and warnings. Default: stderr
	Run        config.Runner // runs the approved commands of the values
}

func (o Options) logf(f string, a ...any) {
	w := o.Log
	if w == nil {
		w = os.Stderr
	}

	_, _ = fmt.Fprintf(w, f+"\n", a...) // a failed log write has no remedy
}

// hashf writes to a hash. A hash never fails to write, so the error is dropped.
func hashf(h io.Writer, format string, a ...any) { _, _ = fmt.Fprintf(h, format, a...) }

// buildMu: one build at a time in the process (one builder VM).
var buildMu sync.Mutex

// Ensure returns the msb reference of the image. An existing reference is
// returned as it is. A missing built image is built. A stale built image is
// not rebuilt: Ensure warns and returns it. Use Rebuild to force.
func Ensure(ctx context.Context, dir state.Dir, name string, img config.Image, o Options) (string, error) {
	if img.Ref != "" {
		return img.Ref, nil
	}

	j, err := prepare(img, o)
	if err != nil {
		return "", err
	}

	if ref, built := recorded(dir, name); built {
		if h, _ := dir.Read(hashFile(name)); h != j.hash {
			o.logf("warning: image %s is stale: run la-boiste rebuild", name)
		}

		return ref, nil
	}
	// The record is gone (la-boiste remove) but msb still has this exact image.
	if ref := j.ref(dir, name); images.exists(ctx, ref) {
		return ref, j.record(dir, name, ref)
	}

	return j.build(ctx, dir, name, o)
}

// Rebuild builds the image again, whatever its state, and records it. The
// layer cache of the builder makes it fast when little changed.
func Rebuild(ctx context.Context, dir state.Dir, name string, img config.Image, o Options) (string, error) {
	if img.Ref != "" {
		return img.Ref, nil
	}

	j, err := prepare(img, o)
	if err != nil {
		return "", err
	}

	return j.build(ctx, dir, name, o)
}

// Stale reports whether a built image no longer matches its inputs. An image
// that is not built, or that is an existing reference, is not stale.
func Stale(dir state.Dir, name string, img config.Image, o Options) (bool, error) {
	if img.Ref != "" {
		return false, nil
	}

	if _, built := recorded(dir, name); !built {
		return false, nil
	}

	j, err := prepare(img, o)
	if err != nil {
		return false, err
	}

	h, _ := dir.Read(hashFile(name))

	return h != j.hash, nil
}

// State tells what Build must do for an image: "reference" (an existing
// reference: nothing to build), "missing", "stale" or "current".
func State(dir state.Dir, name string, img config.Image, o Options) (string, error) {
	if img.Ref != "" {
		return "reference", nil
	}

	if _, built := recorded(dir, name); !built {
		return "missing", nil
	}

	stale, err := Stale(dir, name, img, o)
	if stale {
		return "stale", err
	}

	return "current", err
}

// Hash is the hash of the inputs of a built image (empty for an existing reference).
func Hash(img config.Image, o Options) (string, error) {
	if img.Ref != "" {
		return "", nil
	}

	j, err := prepare(img, o)
	if err != nil {
		return "", err
	}

	return j.hash, nil
}

// Built is the hash of the inputs of the image as it was built ("" when it is
// not built).
func Built(dir state.Dir, name string) string {
	if _, ok := recorded(dir, name); !ok {
		return ""
	}

	h, _ := dir.Read(hashFile(name))

	return h
}

func refFile(name string) string {
	if name == Sandbox {
		return state.ImageRef
	}

	return "image-" + name
}

func hashFile(name string) string { return refFile(name) + ".hash" }

// recorded returns the reference of the built image, when msb still has it.
func recorded(dir state.Dir, name string) (string, bool) {
	ref, err := dir.Read(refFile(name))
	if err != nil || ref == "" || !images.exists(context.Background(), ref) {
		return "", false
	}

	return ref, true
}

// job is an image to build.
type job struct {
	hash       string
	img        config.Image
	managed    files  // managed image: the generated context
	dockerfile []byte // Dockerfile image: its text
}

// prepare reads every input, and computes the hash. It builds nothing.
func prepare(img config.Image, o Options) (*job, error) {
	j := &job{img: img}
	h := sha256.New()

	var err error

	switch {
	case img.Mise != nil:
		err = j.prepareManaged(h, o)
	case img.Dockerfile != nil:
		err = j.prepareDockerfile(h)
	default:
		err = errors.New("image: nothing to build")
	}

	if err != nil {
		return nil, err
	}

	j.hash = hex.EncodeToString(h.Sum(nil))

	return j, nil
}

// prepareManaged generates the build context of a managed image and hashes it.
func (j *job) prepareManaged(h io.Writer, o Options) error {
	m := j.img.Mise

	hosts, err := knownHosts(m.KnownHosts, lockfile.Path(o.ConfigFile))
	if err != nil {
		return err
	}

	var signKey string
	if g := m.Git; g != nil && g.Sign != nil {
		if signKey, err = g.Sign.Read(o.Run); err != nil {
			return fmt.Errorf("git.sign: %w", err)
		}
	}

	if j.managed, err = generate(m, hosts, signKey, secretIDs(j.img.Build)); err != nil {
		return err
	}

	for _, n := range slices.Sorted(maps.Keys(j.managed)) {
		hashf(h, "file %s %d\n%s\n", n, len(j.managed[n]), j.managed[n])
	}

	return nil
}

// prepareDockerfile reads the Dockerfile of a user image and hashes its inputs.
func (j *job) prepareDockerfile(h io.Writer) error {
	d := j.img.Dockerfile

	if d.Path != "" {
		b, err := os.ReadFile(d.Path)
		if err != nil {
			return err
		}

		j.dockerfile = b
	} else {
		j.dockerfile = []byte(d.Inline)
	}

	args, _ := json.Marshal(d.Args) // sorted keys
	hashf(h, "dockerfile %d\n%s\ntarget %s\nargs %s\n", len(j.dockerfile), j.dockerfile, d.Target, args)

	if d.Context != "" {
		return hashContext(h, d.Context)
	}

	return nil
}

func secretIDs(b *config.Build) []string {
	if b == nil {
		return nil
	}

	return slices.Sorted(maps.Keys(b.Secrets))
}

// contextFS is the build context: the directory less what its .dockerignore
// excludes. The build sends it and the hash reads it, so they cannot differ.
func contextFS(dir string) (fsutil.FS, error) {
	f, err := fsutil.NewFS(dir)
	if err != nil {
		return nil, err
	}

	ig, err := os.Open(filepath.Join(dir, ".dockerignore"))
	if errors.Is(err, fs.ErrNotExist) {
		return f, nil
	} else if err != nil {
		return nil, err
	}

	defer func() { _ = ig.Close() }() // read only

	patterns, err := ignorefile.ReadAll(ig)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", ig.Name(), err)
	}

	return fsutil.NewFilterFS(f, &fsutil.FilterOpt{ExcludePatterns: patterns})
}

// hashContext hashes the paths, the modes, the link targets and the content
// of the build context.
func hashContext(h io.Writer, dir string) error {
	root, err := os.Lstat(dir)
	if err != nil {
		return err
	}

	hashf(h, "tree . %o\n", root.Mode()) // the walk skips the root

	f, err := contextFS(dir)
	if err != nil {
		return err
	}

	return f.Walk(context.Background(), "/", func(p string, e fs.DirEntry, err error) error {
		if err != nil {
			return err
		}

		info, err := e.Info()
		if err != nil {
			return err
		}

		mode := info.Mode()
		if mode&fs.ModeSymlink != 0 {
			mode = fs.ModeSymlink // the permissions of a link depend on the OS: Linux 777, macOS the umask
		}

		hashf(h, "tree %s %o\n", p, mode)

		switch {
		case info.Mode()&fs.ModeSymlink != 0:
			hashf(h, "link %s\n", info.Sys().(*types.Stat).Linkname)
		case info.Mode().IsRegular():
			r, err := f.Open(p)
			if err != nil {
				return err
			}
			defer func() { _ = r.Close() }() // read only

			_, err = io.Copy(h, r)

			return err
		}

		return nil
	})
}

// knownHosts resolves "auto" with the lock file (internal/lock): one key per
// domain, "type key". A value that is not "auto" is the key itself.
func knownHosts(in map[string]string, path string) (map[string]string, error) {
	out := map[string]string{}

	var locked *lockfile.Lock
	for d, v := range in {
		if v != "auto" {
			out[d] = v

			continue
		}

		if locked == nil {
			var err error
			if locked, err = lockfile.Load(path); err != nil {
				return nil, err
			}
		}

		k, ok := locked.Key(d)
		if !ok {
			return nil, fmt.Errorf("known host %s is \"auto\" and not in the lock file: run `la-boiste lock`", d)
		}

		out[d] = k
	}

	return out, nil
}

// ref is the msb tag of the image: one tag for each content.
func (j *job) ref(dir state.Dir, name string) string {
	return fmt.Sprintf("lb-%s-%s:%s", filepath.Base(string(dir)), name, j.hash[:12])
}

// record writes the reference and the hash of the built image.
func (j *job) record(dir state.Dir, name, ref string) error {
	if err := dir.Create(); err != nil {
		return err
	}

	old, _ := dir.Read(refFile(name))
	if err := dir.WriteFile(refFile(name), []byte(ref+"\n")); err != nil {
		return err
	}
	// The image this one replaces is no use any more: do not leave it in msb.
	if old != ref && strings.HasPrefix(old, "lb-") {
		images.remove(context.Background(), old) //nolint:errcheck // best effort: it may still be in use
	}

	return dir.WriteFile(hashFile(name), []byte(j.hash+"\n"))
}

// build runs the build, loads the image in msb and records it.
func (j *job) build(ctx context.Context, dir state.Dir, name string, o Options) (ref string, err error) {
	buildMu.Lock()
	defer buildMu.Unlock()

	ctx, span := telemetry.Tracer().Start(ctx, "la_boiste.build", trace.WithAttributes(
		attribute.String("image.name", name),
		attribute.String("image.kind", j.kind()),
	))
	started := time.Now()

	var waited time.Duration // for the lock and for the memory of the Host

	defer func() {
		span.SetAttributes(attribute.Float64("builder.wait_seconds", waited.Seconds()))

		if err != nil {
			span.SetStatus(codes.Error, "build failed") // the text of the error stays in the log
		}

		span.End()
		telemetry.BuildDuration().Record(ctx, time.Since(started).Seconds(), metric.WithAttributes(attribute.Bool("failed", err != nil)))
	}()

	unlock, w, err := lockBuilder(ctx, o.logf)
	waited += w

	if err != nil {
		return "", err
	}

	defer unlock()

	ref = j.ref(dir, name)
	if err := dir.Create(); err != nil {
		return "", err
	}

	tmp, err := os.MkdirTemp("", "lb-build-")
	if err != nil {
		return "", err
	}

	defer func() { _ = os.RemoveAll(tmp) }() // best effort: a temporary folder

	r, err := j.request(tmp, ref, o.Run)
	if err != nil {
		return "", err
	}

	o.logf("image %s: build %s", name, ref)

	defer stopBuilder(o.logf) // after b.close, before unlock: a deferred call runs last in, first out

	b, err := ensureBuilder(ctx, netOf(j.img.Build), o.logf, &waited)
	if err != nil {
		return "", err
	}
	defer b.close()

	tar := filepath.Join(tmp, "image.tar")
	if err := b.build(ctx, r, tar, o.logf); err != nil {
		return "", fmt.Errorf("image %s: %w", name, j.withBuildHint(err))
	}

	if err := images.load(ctx, tar, ref); err != nil {
		return "", fmt.Errorf("msb load: %w", err)
	}

	return ref, j.record(dir, name, ref) // record removes the image it replaces
}

// kind is "managed" for an image that the CLI generates, "dockerfile" otherwise.
func (j *job) kind() string {
	if j.managed != nil {
		return "managed"
	}

	return "dockerfile"
}

// withBuildHint tells why a build may fail when its network is closed.
func (j *job) withBuildHint(err error) error {
	if j.img.Build == nil || j.img.Build.AllowOutbound == nil {
		return err
	}

	err = fmt.Errorf("%w\n(the build network is closed: its list is build.allowOutbound)", err)
	if strings.Contains(err.Error(), "docker/dockerfile") {
		err = fmt.Errorf("%w\n(a \"# syntax=\" line in the Dockerfile fetches its frontend from Docker Hub: remove the line, or allow registry-1.docker.io and auth.docker.io)", err)
	}

	return err
}

// request materializes the build inputs under tmp.
func (j *job) request(tmp, ref string, run config.Runner) (request, error) {
	r := request{Tag: ref, Secrets: map[string][]byte{}, Dockerfile: "Dockerfile"}

	switch {
	case j.managed != nil:
		r.ContextDir = filepath.Join(tmp, "ctx")

		r.DockerfileDir = r.ContextDir
		if err := j.managed.write(r.ContextDir); err != nil {
			return r, err
		}
	default:
		d := j.img.Dockerfile
		r.Target, r.Args = d.Target, d.Args

		r.DockerfileDir = filepath.Join(tmp, "df")
		if err := os.MkdirAll(r.DockerfileDir, 0o755); err != nil {
			return r, err
		}

		if err := os.WriteFile(filepath.Join(r.DockerfileDir, "Dockerfile"), j.dockerfile, 0o644); err != nil {
			return r, err
		}

		if r.ContextDir = d.Context; r.ContextDir == "" {
			r.ContextDir = filepath.Join(tmp, "empty")
			if err := os.MkdirAll(r.ContextDir, 0o755); err != nil {
				return r, err
			}
		}
	}

	if b := j.img.Build; b != nil {
		for id, s := range b.Secrets {
			v, err := s.From.Read(run)
			if err != nil {
				if s.From.Env != "" { // optional in a Dockerfile: "required=false"
					continue
				}

				return r, fmt.Errorf("build secret %s: %w", id, err)
			}

			r.Secrets[id] = []byte(v)
		}
	}

	return r, nil
}

// Remove deletes the images built for the environment from msb (the ones
// recorded in its state folder) and gives their references. An existing reference is never recorded, so it
// is never touched.
func Remove(dir state.Dir) ([]string, error) {
	ctx := context.Background()

	var gone []string

	files, _ := filepath.Glob(filepath.Join(string(dir), "image*"))

	var errs []error

	for _, f := range files {
		if strings.HasSuffix(f, ".hash") {
			continue
		}

		ref, _ := dir.Read(filepath.Base(f))
		if !strings.HasPrefix(ref, "lb-") {
			continue
		}

		if err := images.remove(ctx, ref); err != nil && images.exists(ctx, ref) {
			errs = append(errs, fmt.Errorf("remove image %s: %w", ref, err))
		} else {
			gone = append(gone, ref)
		}
	}

	return gone, errors.Join(errs...)
}

// Prune deletes from msb the images that la-boiste built for this environment
// and that no record names any more: the ones a rebuild replaced. An image that
// a sandbox still uses stays (msb refuses), and the next call tries again.
func Prune(dir state.Dir) (gone []string) {
	ctx := context.Background()

	all, err := images.list(ctx)
	if err != nil {
		return nil
	}

	mine := regexp.MustCompile("^lb-" + regexp.QuoteMeta(filepath.Base(string(dir))) + "-(sandbox|mcp-.+):[0-9a-f]+$")
	keep := map[string]bool{}

	files, _ := filepath.Glob(filepath.Join(string(dir), "image*"))
	for _, f := range files {
		if !strings.HasSuffix(f, ".hash") {
			ref, _ := dir.Read(filepath.Base(f))
			keep[ref] = true
		}
	}

	for _, i := range all {
		if mine.MatchString(i.Ref) && !keep[i.Ref] {
			if images.remove(ctx, i.Ref) == nil {
				gone = append(gone, i.Ref)
			}
		}
	}

	return gone
}

// Ref is the reference of the image built for name, or "" when there is none.
func Ref(dir state.Dir, name string) string {
	ref, _ := recorded(dir, name)

	return ref
}

// Info is an image of msb.
type Info struct {
	Ref   string
	Bytes int64
}

// List gives the images of msb.
func List() ([]Info, error) {
	l, err := images.list(context.Background())
	if err != nil {
		return nil, fmt.Errorf("msb image ls: %w", err)
	}

	return l, nil
}

// RemoveRef removes one image of msb.
func RemoveRef(ref string) error {
	return images.remove(context.Background(), ref)
}

// images is the image store of msb. A test replaces it: the real store needs
// the runtime of msb.
var images = struct {
	exists func(ctx context.Context, ref string) bool
	list   func(ctx context.Context) ([]Info, error)
	remove func(ctx context.Context, ref string) error
	load   func(ctx context.Context, tar, ref string) error
}{
	exists: msb.ImageExists,
	list: func(ctx context.Context) ([]Info, error) {
		l, err := msb.Images(ctx)

		var out []Info
		for _, img := range l {
			out = append(out, Info(img))
		}

		return out, err
	},
	remove: msb.RemoveImage,
	load:   msb.LoadImage,
}

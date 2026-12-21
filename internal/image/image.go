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
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"sync"

	"la-boiste/internal/config"
	"la-boiste/internal/lock"
	"la-boiste/internal/state"
)

// Sandbox is the name of the sandbox image. Its reference is in the file
// state.ImageRef. An MCP server image has its own name.
const Sandbox = "sandbox"

// Options of the functions of this package.
type Options struct {
	ConfigFile string    // Boistefile.cue: the lock file is next to it
	Log        io.Writer // progress and warnings. Default: stderr
}

func (o Options) logf(f string, a ...any) {
	w := o.Log
	if w == nil {
		w = os.Stderr
	}
	fmt.Fprintf(w, f+"\n", a...)
}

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
		if h, _ := os.ReadFile(dir.F(hashFile(name))); strings.TrimSpace(string(h)) != j.hash {
			o.logf("warning: image %s is stale: run la-boiste rebuild", name)
		}
		return ref, nil
	}
	// The record is gone (la-boiste remove) but msb still has this exact image.
	if ref := j.ref(dir, name); exec.Command("msb", "image", "inspect", ref).Run() == nil {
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
	h, _ := os.ReadFile(dir.F(hashFile(name)))
	return strings.TrimSpace(string(h)) != j.hash, nil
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
	h, _ := os.ReadFile(dir.F(hashFile(name)))
	return strings.TrimSpace(string(h))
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
	b, err := os.ReadFile(dir.F(refFile(name)))
	ref := strings.TrimSpace(string(b))
	if err != nil || ref == "" || exec.Command("msb", "image", "inspect", ref).Run() != nil {
		return "", false
	}
	return ref, true
}

// job is an image to build.
type job struct {
	hash       string
	img        config.Image
	managed    files             // managed image: the generated context
	dockerfile []byte            // Dockerfile image: its text
	secrets    map[string][]byte // build secrets read on the Host
}

// prepare reads every input, and computes the hash. It builds nothing.
func prepare(img config.Image, o Options) (*job, error) {
	j := &job{img: img}
	h := sha256.New()
	switch {
	case img.Mise != nil:
		hosts, err := knownHosts(img.Mise.KnownHosts, filepath.Join(filepath.Dir(o.ConfigFile), "Boistefile.lock"))
		if err != nil {
			return nil, err
		}
		var signKey string
		if g := img.Mise.Git; g != nil && g.Sign != nil {
			if signKey, err = g.Sign.Read(); err != nil {
				return nil, fmt.Errorf("git.sign: %w", err)
			}
		}
		if j.managed, err = generate(img.Mise, hosts, signKey, secretIDs(img.Build)); err != nil {
			return nil, err
		}
		for _, n := range keys(j.managed) {
			fmt.Fprintf(h, "file %s %d\n%s\n", n, len(j.managed[n]), j.managed[n])
		}
	case img.Dockerfile != nil:
		d := img.Dockerfile
		var err error
		if d.Path != "" {
			j.dockerfile, err = os.ReadFile(d.Path)
		} else {
			j.dockerfile = []byte(d.Inline)
		}
		if err != nil {
			return nil, err
		}
		args, _ := json.Marshal(d.Args) // sorted keys
		fmt.Fprintf(h, "dockerfile %d\n%s\ntarget %s\nargs %s\n", len(j.dockerfile), j.dockerfile, d.Target, args)
		if d.Context != "" {
			if err := hashTree(h, d.Context); err != nil {
				return nil, err
			}
		}
	default:
		return nil, errors.New("image: nothing to build")
	}
	j.hash = hex.EncodeToString(h.Sum(nil))
	return j, nil
}

func secretIDs(b *config.Build) []string {
	if b == nil {
		return nil
	}
	return keys(b.Secrets)
}

// hashTree hashes the paths, the modes and the content of a directory tree.
// ponytail: .dockerignore is not read: an ignored file changes the hash.
func hashTree(h io.Writer, root string) error {
	return filepath.WalkDir(root, func(p string, e fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(root, p)
		info, err := e.Info()
		if err != nil {
			return err
		}
		fmt.Fprintf(h, "tree %s %o\n", rel, info.Mode())
		switch {
		case info.Mode()&fs.ModeSymlink != 0:
			t, err := os.Readlink(p)
			fmt.Fprintf(h, "link %s\n", t)
			return err
		case info.Mode().IsRegular():
			f, err := os.Open(p)
			if err != nil {
				return err
			}
			defer f.Close()
			_, err = io.Copy(h, f)
			return err
		}
		return nil
	})
}

// knownHosts resolves "auto" with the lock file (internal/lock): one key per
// domain, "type key". A value that is not "auto" is the key itself.
func knownHosts(in map[string]string, path string) (map[string]string, error) {
	out := map[string]string{}
	var locked *lock.Lock
	for d, v := range in {
		if v != "auto" {
			out[d] = v
			continue
		}
		if locked == nil {
			var err error
			if locked, err = lock.Load(path); err != nil {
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
	old, _ := os.ReadFile(dir.F(refFile(name)))
	if err := dir.WriteFile(refFile(name), []byte(ref+"\n")); err != nil {
		return err
	}
	// The image this one replaces is no use any more: do not leave it in msb.
	if o := strings.TrimSpace(string(old)); o != ref && strings.HasPrefix(o, "lb-") {
		exec.Command("msb", "image", "remove", "--quiet", o).Run() //nolint:errcheck // best effort: it may still be in use
	}
	return dir.WriteFile(hashFile(name), []byte(j.hash+"\n"))
}

// build runs the build, loads the image in msb and records it.
func (j *job) build(ctx context.Context, dir state.Dir, name string, o Options) (string, error) {
	buildMu.Lock()
	defer buildMu.Unlock()
	unlock, err := lockBuilder()
	if err != nil {
		return "", err
	}
	defer unlock()
	ref := j.ref(dir, name)
	if err := dir.Create(); err != nil {
		return "", err
	}
	tmp, err := os.MkdirTemp("", "lb-build-")
	if err != nil {
		return "", err
	}
	defer os.RemoveAll(tmp)
	r, err := j.request(tmp, ref)
	if err != nil {
		return "", err
	}
	o.logf("image %s: build %s", name, ref)
	b, err := ensureBuilder(ctx, netOf(j.img.Build), o.logf)
	if err != nil {
		return "", err
	}
	defer b.close()
	tar := filepath.Join(tmp, "image.tar")
	if err := b.build(ctx, r, tar, o.logf); err != nil {
		if j.img.Build != nil && j.img.Build.AllowOutbound != nil {
			err = fmt.Errorf("%w\n(the build network is closed: its list is build.allowOutbound)", err)
			if strings.Contains(err.Error(), "docker/dockerfile") {
				err = fmt.Errorf("%w\n(a \"# syntax=\" line in the Dockerfile fetches its frontend from Docker Hub: remove the line, or allow registry-1.docker.io and auth.docker.io)", err)
			}
		}
		return "", fmt.Errorf("image %s: %w", name, err)
	}
	if out, err := exec.CommandContext(ctx, "msb", "load", "-i", tar, "-t", ref).CombinedOutput(); err != nil {
		return "", fmt.Errorf("msb load: %v: %s", err, out)
	}
	old, _ := os.ReadFile(dir.F(refFile(name)))
	if err := j.record(dir, name, ref); err != nil {
		return "", err
	}
	if prev := strings.TrimSpace(string(old)); prev != "" && prev != ref {
		exec.Command("msb", "image", "rm", prev).Run() //nolint:errcheck // best effort: the old image may be in use
	}
	return ref, nil
}

// request materializes the build inputs under tmp.
func (j *job) request(tmp, ref string) (request, error) {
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
			v, err := s.From.Read()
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
	var gone []string
	files, _ := filepath.Glob(filepath.Join(string(dir), "image*"))
	var errs []error
	for _, f := range files {
		if strings.HasSuffix(f, ".hash") {
			continue
		}
		b, _ := os.ReadFile(f)
		ref := strings.TrimSpace(string(b))
		if !strings.HasPrefix(ref, "lb-") {
			continue
		}
		if out, err := exec.Command("msb", "image", "remove", "--quiet", ref).CombinedOutput(); err != nil && exec.Command("msb", "image", "inspect", ref).Run() == nil {
			errs = append(errs, fmt.Errorf("remove image %s: %s", ref, strings.TrimSpace(string(out))))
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
	out, err := exec.Command("msb", "image", "ls", "--quiet").Output()
	if err != nil {
		return nil
	}
	mine := regexp.MustCompile("^lb-" + regexp.QuoteMeta(filepath.Base(string(dir))) + "-(sandbox|mcp-.+):[0-9a-f]+$")
	keep := map[string]bool{}
	files, _ := filepath.Glob(filepath.Join(string(dir), "image*"))
	for _, f := range files {
		if !strings.HasSuffix(f, ".hash") {
			b, _ := os.ReadFile(f)
			keep[strings.TrimSpace(string(b))] = true
		}
	}
	for _, ref := range strings.Fields(string(out)) {
		if mine.MatchString(ref) && !keep[ref] {
			if exec.Command("msb", "image", "remove", "--quiet", ref).Run() == nil {
				gone = append(gone, ref)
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

// Size is the size of an image of msb, as "307.8 MiB" ("" when unknown).
func Size(ref string) string {
	b, err := exec.Command("msb", "image", "ls", "--format", "json").Output()
	if err != nil {
		return ""
	}
	var l []struct {
		Reference string `json:"reference"`
		Bytes     int64  `json:"size_bytes"`
	}
	if json.Unmarshal(b, &l) != nil {
		return ""
	}
	for _, i := range l {
		if i.Reference == ref {
			return fmt.Sprintf("%.1f MiB", float64(i.Bytes)/(1<<20))
		}
	}
	return ""
}

// Info is an image of msb.
type Info struct {
	Ref     string
	Bytes   int64
	Created string
}

// List gives the images of msb.
func List() ([]Info, error) {
	b, err := exec.Command("msb", "image", "ls", "--format", "json").Output()
	if err != nil {
		return nil, fmt.Errorf("msb image ls: %w", err)
	}
	var l []struct {
		Reference string `json:"reference"`
		Bytes     int64  `json:"size_bytes"`
		Created   string `json:"created_at"`
	}
	if err := json.Unmarshal(b, &l); err != nil {
		return nil, err
	}
	var out []Info
	for _, i := range l {
		out = append(out, Info{i.Reference, i.Bytes, i.Created})
	}
	return out, nil
}

// Remove removes one image of msb.
func RemoveRef(ref string) error {
	if out, err := exec.Command("msb", "image", "remove", "--quiet", ref).CombinedOutput(); err != nil {
		return fmt.Errorf("%s", strings.TrimSpace(string(out)))
	}
	return nil
}

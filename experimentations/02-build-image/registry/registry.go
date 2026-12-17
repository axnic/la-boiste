// Package registry is the "registry" build approach: go-containerregistry in
// process. It has no RUN and no Dockerfile engine; it reads a Dockerfile
// subset (FROM, COPY, ENV, WORKDIR, ENTRYPOINT, CMD, LABEL) and appends layers
// and config edits to the base image pulled for linux/arm64.
package main

import (
	"archive/tar"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"runtime/debug"
	"slices"
	"strings"
	"time"

	"github.com/google/go-containerregistry/pkg/name"
	v1 "github.com/google/go-containerregistry/pkg/v1"
	"github.com/google/go-containerregistry/pkg/v1/cache"
	"github.com/google/go-containerregistry/pkg/v1/mutate"
	"github.com/google/go-containerregistry/pkg/v1/remote"
	"github.com/google/go-containerregistry/pkg/v1/tarball"

	"la-boiste/experimentations/buildimage/internal/builder"
	experiment "la-boiste/experimentations/sdk"
)

// platform is the architecture of the micro-VMs (aarch64 Alpine).
var platform = v1.Platform{OS: "linux", Architecture: "arm64"}

// New returns the registry builder.
func newBuilder() builder.Builder { return &Builder{} }

// Builder keeps an on-disk blob cache between builds (removed by Stop).
type Builder struct {
	cacheDir string
	cache    cache.Cache
}

func (*Builder) Name() string { return "registry" }

// ReproducibleNote: nothing to set, the output is deterministic by construction.
func (*Builder) ReproducibleNote() string {
	return "deterministic by construction: COPY layers have sorted entries, zero mtime and root owner; no creation time is written"
}
func (*Builder) Caps() builder.Caps { return builder.Caps{} }

// Start creates the blob cache directory. Idempotent.
func (b *Builder) Start(e *experiment.E) error {
	if b.cache != nil {
		return nil
	}
	dir, err := os.MkdirTemp("", "lb-b-regcache-")
	if err != nil {
		return err
	}
	b.cacheDir, b.cache = dir, cache.NewFilesystemCache(dir)
	if bi, ok := debug.ReadBuildInfo(); ok {
		for _, d := range bi.Deps {
			if d.Path == "github.com/google/go-containerregistry" {
				e.Log("go-containerregistry version=%s", d.Version)
			}
		}
	}
	return nil
}

// Stop removes the blob cache.
func (b *Builder) Stop(*experiment.E) {
	if b.cacheDir != "" {
		os.RemoveAll(b.cacheDir)
	}
	b.cacheDir, b.cache = "", nil
}

// Build interprets the Dockerfile and writes a docker archive.
func (b *Builder) Build(e *experiment.E, r builder.Request) (builder.Result, error) {
	start := time.Now()
	if b.cache == nil {
		return builder.Result{}, fmt.Errorf("registry: Start not called")
	}
	if r.NoCache { // NoCache drops the blob cache, then the build refills it
		if err := os.RemoveAll(b.cacheDir); err != nil {
			return builder.Result{}, err
		}
		if err := os.MkdirAll(b.cacheDir, 0o755); err != nil {
			return builder.Result{}, err
		}
		b.cache = cache.NewFilesystemCache(b.cacheDir)
	}
	raw, err := os.ReadFile(r.DockerfilePath())
	if err != nil {
		return builder.Result{}, err
	}
	ins, err := parse(string(raw))
	if err != nil {
		return builder.Result{}, err
	}
	if len(ins) == 0 || ins[0].cmd != "FROM" {
		return builder.Result{}, fmt.Errorf("registry: Dockerfile must start with FROM")
	}
	// Reject unsupported instructions before any network access.
	for _, in := range ins {
		if err := in.check(); err != nil {
			return builder.Result{}, err
		}
	}
	var (
		img    v1.Image
		cached int
		wd     = "/"
		logBuf strings.Builder
	)
	for i, in := range ins {
		switch in.cmd {
		case "FROM":
			if i != 0 {
				return builder.Result{}, &builder.UnsupportedError{Instruction: "FROM", Reason: "multi-stage builds (second FROM)"}
			}
			ref, err := name.ParseReference(in.args[0])
			if err != nil {
				return builder.Result{}, err
			}
			base, err := remote.Image(ref, remote.WithPlatform(platform))
			if err != nil {
				return builder.Result{}, fmt.Errorf("pull %s: %w (Docker Hub anonymous pulls are rate limited)", ref, err)
			}
			if b.hasAllBlobs(base) {
				cached++
			}
			img = cache.Image(base, b.cache)
			if cf, err := img.ConfigFile(); err == nil && cf.Config.WorkingDir != "" {
				wd = cf.Config.WorkingDir
			}
			fmt.Fprintf(&logBuf, "FROM %s\n", ref)
		case "COPY":
			layer, err := copyLayer(r.ContextDir, wd, in.args)
			if err != nil {
				return builder.Result{}, fmt.Errorf("COPY %s: %w", strings.Join(in.args, " "), err)
			}
			if _, err := b.cache.Get(mustDigest(layer)); err == nil {
				cached++ // same COPY content seen before: layer reused as is
			} else if layer, err = b.cache.Put(layer); err != nil {
				return builder.Result{}, err
			}
			img, err = mutate.Append(img, mutate.Addendum{Layer: layer, History: v1.History{CreatedBy: "COPY " + strings.Join(in.args, " ")}})
			if err != nil {
				return builder.Result{}, err
			}
			fmt.Fprintf(&logBuf, "COPY %s\n", strings.Join(in.args, " "))
		default:
			if in.cmd == "WORKDIR" {
				wd = path.Join(wd, in.args[0])
			}
			img, err = mutate.ConfigFile(img, applyConfig(img, in, wd))
			if err != nil {
				return builder.Result{}, err
			}
			fmt.Fprintf(&logBuf, "%s %s\n", in.cmd, strings.Join(in.args, " "))
		}
	}
	dir, err := os.MkdirTemp("", "lb-b-registry-")
	if err != nil {
		return builder.Result{}, err
	}
	tag, err := name.NewTag(r.Tag)
	if err != nil {
		return builder.Result{}, err
	}
	tarPath := filepath.Join(dir, "image.tar")
	if err := tarball.WriteToFile(tarPath, tag, img); err != nil {
		os.RemoveAll(dir)
		return builder.Result{}, err
	}
	d, err := img.Digest()
	if err != nil {
		return builder.Result{}, err
	}
	if e != nil {
		e.Log("registry build: %d cached steps", cached)
	}
	return builder.Result{Tar: tarPath, Digest: d.String(), Duration: time.Since(start), CachedSteps: cached, Log: logBuf.String()}, nil
}

func (b *Builder) hasAllBlobs(img v1.Image) bool {
	ls, err := img.Layers()
	if err != nil {
		return false
	}
	for _, l := range ls {
		d, err := l.Digest()
		if err != nil {
			return false
		}
		if _, err := b.cache.Get(d); err != nil {
			return false
		}
	}
	return true
}

func mustDigest(l v1.Layer) v1.Hash { h, _ := l.Digest(); return h }

// applyConfig returns the image config edited by one metadata instruction.
func applyConfig(img v1.Image, in instruction, wd string) *v1.ConfigFile {
	cf, _ := img.ConfigFile()
	cf = cf.DeepCopy()
	switch in.cmd {
	case "ENV":
		for _, kv := range in.kv {
			k := kv[0] + "="
			cf.Config.Env = slices.DeleteFunc(cf.Config.Env, func(s string) bool { return strings.HasPrefix(s, k) })
			cf.Config.Env = append(cf.Config.Env, k+kv[1])
		}
	case "WORKDIR":
		cf.Config.WorkingDir = wd
	case "ENTRYPOINT":
		cf.Config.Entrypoint, cf.Config.Cmd = in.exec(), nil
	case "CMD":
		cf.Config.Cmd = in.exec()
	case "LABEL":
		if cf.Config.Labels == nil {
			cf.Config.Labels = map[string]string{}
		}
		for _, kv := range in.kv {
			cf.Config.Labels[kv[0]] = kv[1]
		}
	}
	return cf
}

// instruction is one parsed Dockerfile line.
type instruction struct {
	cmd  string
	args []string    // fields (FROM, COPY) or the raw argument (others)
	kv   [][2]string // ENV, LABEL
	raw  string      // text after the keyword
}

// exec returns the exec form of CMD/ENTRYPOINT (JSON array or sh -c).
func (in instruction) exec() []string {
	var out []string
	if strings.HasPrefix(in.raw, "[") && json.Unmarshal([]byte(in.raw), &out) == nil {
		return out
	}
	return []string{"/bin/sh", "-c", in.raw}
}

// check returns builder.UnsupportedError for what this approach cannot do.
func (in instruction) check() error {
	switch in.cmd {
	case "FROM", "ENV", "WORKDIR", "ENTRYPOINT", "CMD", "LABEL":
	case "COPY":
		for _, a := range in.args {
			if strings.HasPrefix(a, "--") {
				return &builder.UnsupportedError{Instruction: "COPY " + strings.SplitN(a, "=", 2)[0], Reason: "no multi-stage and no COPY flags"}
			}
		}
	case "RUN":
		return &builder.UnsupportedError{Instruction: "RUN", Reason: "no command execution in a pure Go library"}
	default:
		return &builder.UnsupportedError{Instruction: in.cmd, Reason: "not in the supported subset"}
	}
	return nil
}

// parse is a tiny Dockerfile parser: comments, line continuations and the
// keyword split. ponytail: no heredocs, no ARG substitution; the buildkit
// parser adds ~35 packages (protobuf) for the same subset.
func parse(src string) ([]instruction, error) {
	var out []instruction
	var cur strings.Builder
	flush := func() error {
		line := strings.TrimSpace(cur.String())
		cur.Reset()
		if line == "" {
			return nil
		}
		kw, rest, _ := strings.Cut(line, " ")
		in := instruction{cmd: strings.ToUpper(kw), raw: strings.TrimSpace(rest)}
		switch in.cmd {
		case "FROM":
			f := strings.Fields(in.raw)
			f = slices.DeleteFunc(f, func(s string) bool { return strings.HasPrefix(s, "--platform=") })
			if len(f) == 0 {
				return fmt.Errorf("FROM without image")
			}
			in.args = f[:1]
		case "COPY":
			in.args = strings.Fields(in.raw)
			if n := len(slices.DeleteFunc(slices.Clone(in.args), func(s string) bool { return strings.HasPrefix(s, "--") })); n < 2 {
				return fmt.Errorf("COPY needs a source and a destination")
			}
		case "WORKDIR":
			in.args = []string{in.raw}
		case "ENV", "LABEL":
			in.kv = parseKV(in.raw)
		default:
			in.args = []string{in.raw}
		}
		out = append(out, in)
		return nil
	}
	for _, l := range strings.Split(src, "\n") {
		t := strings.TrimSpace(l)
		if strings.HasPrefix(t, "#") {
			continue
		}
		if cont := strings.HasSuffix(t, "\\"); cont {
			cur.WriteString(strings.TrimSuffix(t, "\\") + " ")
			continue
		}
		cur.WriteString(t)
		if err := flush(); err != nil {
			return nil, err
		}
	}
	return out, flush()
}

// parseKV reads `K=V K2="a b"` or the legacy `K V` form.
func parseKV(s string) [][2]string {
	var out [][2]string
	if !strings.Contains(strings.Fields(s + " ")[0], "=") {
		k, v, _ := strings.Cut(s, " ")
		return [][2]string{{k, strings.Trim(strings.TrimSpace(v), `"`)}}
	}
	var tok strings.Builder
	var toks []string
	quote := false
	for _, c := range s {
		switch {
		case c == '"':
			quote = !quote
		case c == ' ' && !quote:
			if tok.Len() > 0 {
				toks = append(toks, tok.String())
				tok.Reset()
			}
		default:
			tok.WriteRune(c)
		}
	}
	if tok.Len() > 0 {
		toks = append(toks, tok.String())
	}
	for _, t := range toks {
		k, v, _ := strings.Cut(t, "=")
		out = append(out, [2]string{k, v})
	}
	return out
}

// copyLayer builds one layer from COPY sources (files, directories, globs).
// Entries are sorted with zero mtime and root owner: the layer is reproducible.
func copyLayer(ctxDir, wd string, args []string) (v1.Layer, error) {
	srcs, dst := args[:len(args)-1], args[len(args)-1]
	if !path.IsAbs(dst) {
		dst = path.Join(wd, dst) + map[bool]string{true: "/"}[strings.HasSuffix(dst, "/")]
	}
	asDir := strings.HasSuffix(dst, "/") || len(srcs) > 1
	files := map[string]string{} // layer path -> host path
	for _, s := range srcs {
		matches, err := filepath.Glob(filepath.Join(ctxDir, s))
		if err != nil || len(matches) == 0 {
			return nil, fmt.Errorf("source %q not found in the build context", s)
		}
		for _, m := range matches {
			target := path.Clean(dst)
			if asDir {
				target = path.Join(target, filepath.Base(m))
			}
			st, err := os.Stat(m)
			if err != nil {
				return nil, err
			}
			if !st.IsDir() {
				files[target] = m
				continue
			}
			err = filepath.WalkDir(m, func(p string, d fs.DirEntry, err error) error {
				if err != nil {
					return err
				}
				rel, _ := filepath.Rel(m, p)
				files[path.Join(target, filepath.ToSlash(rel))] = p
				return nil
			})
			if err != nil {
				return nil, err
			}
		}
	}
	var buf bytes.Buffer
	tw := tar.NewWriter(&buf)
	dirs := map[string]bool{}
	names := make([]string, 0, len(files))
	for n := range files {
		names = append(names, n)
	}
	slices.Sort(names)
	for _, n := range names {
		for d := path.Dir(n); d != "/" && d != "."; d = path.Dir(d) {
			if !dirs[d] {
				dirs[d] = true
				if err := tw.WriteHeader(&tar.Header{Name: strings.TrimPrefix(d, "/") + "/", Typeflag: tar.TypeDir, Mode: 0o755}); err != nil {
					return nil, err
				}
			}
		}
		st, err := os.Stat(files[n])
		if err != nil {
			return nil, err
		}
		h := &tar.Header{Name: strings.TrimPrefix(n, "/"), Mode: int64(st.Mode().Perm())}
		if st.IsDir() {
			h.Typeflag, h.Name = tar.TypeDir, h.Name+"/"
			if err := tw.WriteHeader(h); err != nil {
				return nil, err
			}
			continue
		}
		data, err := os.ReadFile(files[n])
		if err != nil {
			return nil, err
		}
		h.Typeflag, h.Size = tar.TypeReg, int64(len(data))
		if err := tw.WriteHeader(h); err != nil {
			return nil, err
		}
		if _, err := io.Copy(tw, bytes.NewReader(data)); err != nil {
			return nil, err
		}
	}
	if err := tw.Close(); err != nil {
		return nil, err
	}
	b := buf.Bytes()
	return tarball.LayerFromOpener(func() (io.ReadCloser, error) { return io.NopCloser(bytes.NewReader(b)), nil })
}

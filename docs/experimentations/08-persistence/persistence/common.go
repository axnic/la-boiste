package main

import (
	"context"
	"crypto/rand"
	"embed"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"syscall"

	"la-boiste/experimentations/persistence/internal/builder"
	"la-boiste/experimentations/persistence/internal/gen"
	"la-boiste/experimentations/persistence/internal/spec"
	experiment "la-boiste/experimentations/sdk"
)

var bg = context.Background()

// buildDomains is the build network of the feature images: the base list of
// experiment 06 (Wolfi registry and packages, mise release and its hosts).
var buildDomains = []string{
	"cgr.dev", ".r2.cloudflarestorage.com", "apk.cgr.dev",
	"github.com", "objects.githubusercontent.com", "release-assets.githubusercontent.com",
	"api.github.com", "raw.githubusercontent.com",
	"nodejs.org", "mise-versions.jdx.dev", "mise.jdx.dev",
}

// imageRef is the reference of an engine image: version a, or b (a plus one
// package: the change of a rebuild). Built and loaded on first use.
func imageRef(engine, ver string) string { return "lb-ps-" + engine + "-" + ver + ":latest" }

// --- Values of this run: every secret is recorded, for T11.

var values struct {
	mu  sync.Mutex
	all []string
}

func addValue(v string) {
	values.mu.Lock()
	values.all = append(values.all, v)
	values.mu.Unlock()
}

func newValue(kind string) string {
	v := "lbsec-" + kind + "-" + randHex(10)
	addValue(v)
	return v
}

func allValues() []string {
	values.mu.Lock()
	defer values.mu.Unlock()
	return slices.Clone(values.all)
}

// --- Shared fixtures: the builder VM and the loaded images. T11 (last)
// removes them. Each test removes its own sandboxes and volumes.

var shared struct {
	mu     sync.Mutex
	bk     builder.Builder
	loaded map[string]bool
}

func stopShared(e *experiment.E) {
	shared.bk.Stop(e)
	shared.mu.Lock()
	defer shared.mu.Unlock()
	for ref := range shared.loaded {
		exec.Command("msb", "image", "rm", "-f", ref).Run() //nolint:errcheck // cleanup
	}
	shared.loaded = nil
	vs, _ := volumesOf() // the tests remove their volumes: this is a sweep
	for _, v := range vs {
		exec.Command("msb", "volume", "rm", v).Run() //nolint:errcheck // cleanup
	}
}

// image returns the reference of an engine image, built and loaded on first
// use: spec image_<engine>.cue, plus image_b.cue for version b.
func (b *base) image(e *experiment.E, engine, ver string) (string, error) {
	ref := imageRef(engine, ver)
	shared.mu.Lock()
	done := shared.loaded[ref]
	shared.mu.Unlock()
	// ponytail: LB_PS_REUSE=1 reuses an image left loaded by a former run
	// (development only); the series builds every image.
	if !done && os.Getenv("LB_PS_REUSE") != "" && exec.Command("msb", "image", "inspect", ref).Run() == nil {
		e.Log("LB_PS_REUSE: image %s reused, not built", ref)
		done = true
		shared.mu.Lock()
		if shared.loaded == nil {
			shared.loaded = map[string]bool{}
		}
		shared.loaded[ref] = true
		shared.mu.Unlock()
	}
	if done {
		return ref, nil
	}
	srcs := []string{}
	for _, f := range []string{"image_" + strings.ReplaceAll(engine, "-", "_") + ".cue", "image_b.cue"} {
		if f == "image_b.cue" && ver != "b" {
			continue
		}
		src, err := readCUE(f)
		if err != nil {
			return "", err
		}
		srcs = append(srcs, src)
	}
	_, dir, _, err := b.generate(engine+"-"+ver, srcs...)
	if err != nil {
		return "", err
	}
	res, err := b.build(e, dir, ref)
	if err != nil {
		return "", err
	}
	e.Measure("build-seconds-"+engine+"-"+ver, res.Duration.Seconds(), "s")
	return ref, load(e, res.Tar, ref)
}

// --- base: embedded by every experimentation.

type base struct {
	experiment.Info
	cleanups []func()
}

var _ experiment.Teardowner = (*base)(nil)

func (b *base) Teardown(e *experiment.E) {
	for _, f := range slices.Backward(b.cleanups) {
		f()
	}
	b.cleanups = nil
	shared.bk.Stop(e)
	e.Measure("host-free-disk-after", float64(hostFree()), "bytes")
}

func (b *base) onCleanup(f func()) { b.cleanups = append(b.cleanups, f) }

// hostFree is the free disk of the host (the series fills it fast: DESIGN 7).
func hostFree() uint64 {
	var s syscall.Statfs_t
	if err := syscall.Statfs("/", &s); err != nil {
		return 0
	}
	return s.Bavail * uint64(s.Bsize)
}

// specs holds the CUE files of the series (images, fixtures, volumes of T2).
//
//go:embed *.cue
var specs embed.FS

func readCUE(name string) (string, error) {
	b, err := specs.ReadFile(name)
	return string(b), err
}

// generate parses the CUE sources and writes the build context in a tmp dir.
func (b *base) generate(tag string, srcs ...string) (*spec.Managed, string, gen.Context, error) {
	img, err := spec.Parse(srcs...)
	if err != nil {
		return nil, "", nil, err
	}
	if img.Managed == nil {
		return nil, "", nil, errors.New("not a managed image")
	}
	c, err := gen.Generate(img.Managed, ".")
	if err != nil {
		return nil, "", nil, err
	}
	d, err := os.MkdirTemp("", "lb-ps-"+tag+"-")
	if err != nil {
		return nil, "", nil, err
	}
	b.onCleanup(func() { os.RemoveAll(d) })
	return img.Managed, d, c, c.Write(d)
}

// build runs one build with the shared builder and logs the context files.
func (b *base) build(e *experiment.E, dir, tag string) (builder.Result, error) {
	for _, f := range []string{"Dockerfile", "lb.toml"} {
		if c, err := os.ReadFile(filepath.Join(dir, f)); err == nil {
			e.Log("%s of %s:\n%s", f, tag, c)
		}
	}
	if err := shared.bk.Ensure(e, builder.Network{Domains: buildDomains}); err != nil {
		return builder.Result{}, err
	}
	res, err := shared.bk.Build(e, builder.Request{ContextDir: dir, Tag: tag})
	if err != nil {
		return res, err
	}
	b.onCleanup(func() { os.RemoveAll(filepath.Dir(res.Tar)) })
	c, r := res.Cached()
	e.Log("built tag=%s digest=%s seconds=%.1f steps cached=%d run=%d", tag, res.Digest, res.Duration.Seconds(), c, r)
	return res, nil
}

// load removes the builder (its sparse disk only grows on the host), loads
// the archive in microsandbox and removes the archive.
func load(e *experiment.E, tar, ref string) error {
	shared.bk.Stop(e)
	if out, err := exec.Command("msb", "load", "-i", tar, "-t", ref).CombinedOutput(); err != nil {
		return fmt.Errorf("msb load: %v: %s", err, out)
	}
	os.Remove(tar)
	shared.mu.Lock()
	if shared.loaded == nil {
		shared.loaded = map[string]bool{}
	}
	shared.loaded[ref] = true
	shared.mu.Unlock()
	return nil
}

// --- Small helpers.

func randHex(n int) string {
	b := make([]byte, n)
	rand.Read(b) //nolint:errcheck // never fails
	return hex.EncodeToString(b)
}

func shQuote(s string) string { return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'" }

func trunc(s string, n int) string {
	if len(s) > n {
		return s[:n] + "..."
	}
	return s
}

func basic(user, pass string) string {
	return base64.StdEncoding.EncodeToString([]byte(user + ":" + pass))
}

// mask hides the secrets of this run, the home and the temporary directory
// of the host in a text that goes to a log.
func mask(s string) string {
	for _, v := range allValues() {
		s = strings.ReplaceAll(s, v, "<secret>")
	}
	if t := strings.TrimSuffix(os.TempDir(), "/"); t != "" {
		s = strings.ReplaceAll(s, t, "$TMPDIR")
	}
	if h, err := os.UserHomeDir(); err == nil && h != "" {
		s = strings.ReplaceAll(s, h, "~")
	}
	return s
}

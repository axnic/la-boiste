package main

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/rand"
	"embed"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"syscall"

	"la-boiste/experimentations/imagefeatures/internal/builder"
	"la-boiste/experimentations/imagefeatures/internal/gen"
	"la-boiste/experimentations/imagefeatures/internal/spec"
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

// engines: the image reference of each feature (built and loaded by T2).
var engines = map[string]string{"docker": "lb-if-docker:latest", "podman": "lb-if-podman:latest", "podman-root": "lb-if-podman-root:latest"}

// --- Values of this run: every secret is recorded, for T12.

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

// --- Shared fixtures: the builder VM (T2 only), the loaded images, and one
// engine sandbox per feature (T3 to T11). T12 (last) stops them.

var shared struct {
	mu     sync.Mutex
	bk     builder.Builder
	loaded map[string]bool
	envs   map[string]*engineEnv
}

func stopShared(e *experiment.E) {
	shared.bk.Stop(e)
	shared.mu.Lock()
	defer shared.mu.Unlock()
	for _, env := range shared.envs {
		env.close()
	}
	shared.envs = nil
	for _, ref := range engines {
		if shared.loaded[ref] {
			exec.Command("msb", "image", "rm", "-f", ref).Run() //nolint:errcheck // cleanup
		}
	}
	shared.loaded = nil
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

// specs holds the CUE spec of each test, tNN_name.cue next to its Go file.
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
	d, err := os.MkdirTemp("", "lb-if-"+tag+"-")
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

// scanArchive looks for needles in the entries of the docker archive that are
// not layers (config, manifest, index): binaries in the layers hold strings
// like "https_proxy=" in their help text. It returns the file names of the
// layers (gzip or not), for the file checks.
func scanArchive(path string, needles []string) (hits map[string][]string, files []string, err error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, nil, err
	}
	defer f.Close()
	hits = map[string][]string{}
	tr := tar.NewReader(f)
	for {
		h, err := tr.Next()
		if err == io.EOF {
			return hits, files, nil
		}
		if err != nil {
			return nil, nil, err
		}
		b, err := io.ReadAll(tr)
		if err != nil {
			return nil, nil, err
		}
		if len(b) > 2 && b[0] == 0x1f && b[1] == 0x8b {
			if zr, err := gzip.NewReader(bytes.NewReader(b)); err == nil {
				if u, err := io.ReadAll(zr); err == nil {
					b = u
				}
			}
		}
		layer := false
		lt := tar.NewReader(bytes.NewReader(b))
		for {
			lh, err := lt.Next()
			if err != nil {
				break
			}
			layer = true
			files = append(files, lh.Name)
		}
		if layer {
			continue
		}
		for _, n := range needles {
			if bytes.Contains(b, []byte(n)) {
				hits[n] = append(hits[n], h.Name)
			}
		}
	}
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

// mask hides the secrets of this run in a text that goes to a log.
func mask(s string) string {
	for _, v := range allValues() {
		s = strings.ReplaceAll(s, v, "<secret>")
	}
	return s
}

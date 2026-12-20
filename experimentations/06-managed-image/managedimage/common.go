package main

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/rand"
	"embed"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"maps"
	"os"
	"os/exec"
	"os/user"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"

	ms "github.com/superradcompany/microsandbox/sdk/go"

	"la-boiste/experimentations/managedimage/internal/builder"
	"la-boiste/experimentations/managedimage/internal/gen"
	"la-boiste/experimentations/managedimage/internal/repo"
	"la-boiste/experimentations/managedimage/internal/spec"
	"la-boiste/experimentations/managedimage/internal/vm"
	experiment "la-boiste/experimentations/sdk"
)

var bg = context.Background()

// baseDomains is the fixed build network of a managed image (found by the
// runs: see RESULT). The registry of the Wolfi base and its blob store, the
// Wolfi packages, the mise release and the GitHub hosts of aqua, node.
var baseDomains = []string{
	"cgr.dev", ".r2.cloudflarestorage.com", "apk.cgr.dev",
	"github.com", "objects.githubusercontent.com", "release-assets.githubusercontent.com",
	"api.github.com", "raw.githubusercontent.com",
	"nodejs.org", "mise-versions.jdx.dev", "mise.jdx.dev",
}

// --- Values of this run: every test secret is recorded, for T12.

var values struct {
	mu  sync.Mutex
	all []string
}

func newValue(kind string) string { return track("lbsec-" + kind + "-" + randHex(10)) }

// track records v: mask hides it in the logs and T12 looks for it.
func track(v string) string {
	values.mu.Lock()
	values.all = append(values.all, v)
	values.mu.Unlock()
	return v
}

func allValues() []string {
	values.mu.Lock()
	defer values.mu.Unlock()
	return slices.Clone(values.all)
}

// --- Shared fixtures: one fake repository and one builder VM for the run.
// T12 (last) stops them in its Teardown; `mise run cleanup` after a crash.

var shared struct {
	mu   sync.Mutex
	repo *repo.Repo
	dir  string
	bk   builder.Builder
}

// repoFiles is the content of the fake dotfiles repository (DESIGN 4.3).
func repoFiles() map[string]string {
	return map[string]string{
		"mise.toml": `[settings]
experimental = true

[tools]
jq = "1.7.1"
ripgrep = "14.1.1"

[env]
FROM_REPO = "repo-value"
EDITOR = "vi"

[shell_alias]
ll = "ls -la"

[bootstrap.packages]
"apk:file" = "latest"

[dotfiles]
"~/.gitconfig" = { source = "git/config", mode = "copy" }

[tasks.hello]
run = "echo hello-from-repo"
`,
		"git/config": "[user]\n\tname = lb-test\n",
	}
}

func fakeRepo() (*repo.Repo, error) {
	shared.mu.Lock()
	defer shared.mu.Unlock()
	if shared.repo != nil {
		return shared.repo, nil
	}
	d, err := os.MkdirTemp("", "lb-mi-repo-")
	if err != nil {
		return nil, err
	}
	r, err := repo.New(d, repoFiles())
	if err != nil {
		os.RemoveAll(d)
		return nil, err
	}
	shared.repo, shared.dir = r, d
	return r, nil
}

// network is the build network of one spec: the base list, the
// build.network.allow of the spec, the domains of the harnesses of the spec,
// and the port of the fake repository when the spec has a repository.
// m is nil for a Dockerfile that is not generated: base list only.
func network(m *spec.Managed) (builder.Network, error) {
	n := builder.Network{Domains: slices.Clone(baseDomains)}
	if m == nil {
		return n, nil
	}
	if a := m.Build.Network; a != nil {
		for _, d := range slices.Sorted(maps.Keys(a.Allow)) {
			if a.Allow[d] {
				n.Domains = append(n.Domains, d)
			}
		}
	}
	n.Domains = append(n.Domains, gen.HarnessDomains(m.Spec.Harness)...)
	if m.Repo != nil {
		r, err := fakeRepo()
		if err != nil {
			return n, err
		}
		n.HostPorts = []int{r.Port}
	}
	return n, nil
}

func stopShared(e *experiment.E) {
	shared.bk.Stop(e)
	shared.mu.Lock()
	defer shared.mu.Unlock()
	if shared.repo != nil {
		shared.repo.Close()
		os.RemoveAll(shared.dir)
		shared.repo = nil
	}
}

// --- base: embedded by every experimentation.

type base struct {
	experiment.Info
	cleanups []func()
}

var _ experiment.Teardowner = (*base)(nil)

// Teardown runs the cleanups, then removes the builder VM: its disk is a
// sparse file that only grows on the host (the host disk was full in the
// first runs). The next test starts a new builder; T7 keeps its cache
// because its builds are in one test.
func (b *base) Teardown(e *experiment.E) {
	for _, f := range slices.Backward(b.cleanups) {
		f()
	}
	b.cleanups = nil
	shared.bk.Stop(e)
}

func (b *base) onCleanup(f func()) { b.cleanups = append(b.cleanups, f) }

func (b *base) tmpDir(tag string) (string, error) {
	d, err := os.MkdirTemp("", "lb-mi-"+tag+"-")
	if err != nil {
		return "", err
	}
	b.onCleanup(func() { os.RemoveAll(d) })
	return filepath.EvalSymlinks(d)
}

// specs holds the CUE spec of each test, tNN_name.cue next to its Go file.
//
//go:embed *.cue
var specs embed.FS

// readCUE reads the CUE spec file of a test.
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
	c, err := gen.Generate(img.Managed, "testdata")
	if err != nil {
		return nil, "", nil, err
	}
	dir, err := b.tmpDir(tag)
	if err != nil {
		return nil, "", nil, err
	}
	return img.Managed, dir, c, c.Write(dir)
}

// build runs one build with the shared builder, on the build network of m.
// The secrets of m come from host env vars.
func (b *base) build(e *experiment.E, dir, tag string, m *spec.Managed, args map[string]string) (builder.Result, error) {
	// The build context in the log, masked: the test values (the planted
	// control and the secret hash of T9) do not go to the results (T12).
	for _, f := range []string{"Dockerfile", "lb.toml"} {
		if c, err := os.ReadFile(filepath.Join(dir, f)); err == nil {
			e.Log("%s of %s:\n%s", f, tag, mask(string(c)))
		}
	}
	n, err := network(m)
	if err != nil {
		return builder.Result{}, err
	}
	if err := shared.bk.Ensure(e, n); err != nil {
		return builder.Result{}, err
	}
	req := builder.Request{ContextDir: dir, Tag: tag, Args: args}
	if m != nil && len(m.Build.Secrets) > 0 {
		req.Secrets = map[string][]byte{}
		for id, s := range m.Build.Secrets {
			if s.From.Env == "" {
				return builder.Result{}, fmt.Errorf("build secret %s: only an env source is supported here", id)
			}
			v := os.Getenv(s.From.Env)
			if v == "" {
				return builder.Result{}, fmt.Errorf("build secret %s: host variable %s is not set", id, s.From.Env)
			}
			req.Secrets[id] = []byte(v)
		}
	}
	res, err := shared.bk.Build(e, req)
	if err != nil {
		return res, errors.New(mask(err.Error()))
	}
	b.onCleanup(func() { os.RemoveAll(filepath.Dir(res.Tar)) })
	c, r := res.Cached()
	e.Log("built tag=%s digest=%s seconds=%.1f steps cached=%d run=%d", tag, res.Digest, res.Duration.Seconds(), c, r)
	return res, nil
}

// loadStart loads the archive in microsandbox, removes the archive, and starts
// a sandbox VM from the image.
func (b *base) loadStart(e *experiment.E, tar, tag string, net *ms.NetworkConfig) (*vm.VM, error) {
	// Every test loads after its last build. The disk of the builder is a
	// sparse file that only grows on the host (up to 12 GB for T11): remove
	// the builder before msb load writes the layers.
	shared.bk.Stop(e)
	if out, err := exec.Command("msb", "load", "-i", tar, "-t", tag).CombinedOutput(); err != nil {
		return nil, fmt.Errorf("msb load: %v: %s", err, mask(string(out)))
	}
	b.onCleanup(func() { exec.Command("msb", "image", "rm", "-f", tag).Run() }) //nolint:errcheck // cleanup
	// The host disk is the limit (T10 of the first runs): free the archive once loaded.
	os.Remove(tar)
	name := strings.NewReplacer(":", "-", "/", "-").Replace(tag) // the tags start with vm.Prefix
	o := vm.Options{Name: name, Image: tag, MemoryMiB: 1024, Network: net}
	v, err := vm.Create(bg, e, o)
	if err != nil {
		return nil, err
	}
	b.onCleanup(func() { v.Kill(bg); v.Delete(bg) }) //nolint:errcheck // cleanup
	return v, nil
}

// agent runs cmd as agent in an interactive zsh (mise activated).
func agent(v *vm.VM, cmd string) (vm.Result, error) {
	return v.Exec(bg, "su agent -c "+shQuote("cd ~ && zsh -i -c "+shQuote(cmd))+" 2>&1", 2*time.Minute)
}

// check runs cmd as agent and wants exit 0 and want in the output.
func check(e *experiment.E, v *vm.VM, name, cmd, want string) {
	e.Step("check-"+name, func() error {
		r, err := agent(v, cmd)
		if err != nil {
			return err
		}
		out := strings.TrimSpace(r.Stdout)
		e.Log("%s: %q exit %d: %s", name, cmd, r.Code, trunc(mask(lastLines(out, 3)), 200))
		if r.Code != 0 || !strings.Contains(out, want) {
			return fmt.Errorf("%s: want %q, got exit %d %q", name, want, r.Code, trunc(mask(out), 300))
		}
		return nil
	})
}

func lastLines(s string, n int) string {
	l := strings.Split(strings.TrimSpace(s), "\n")
	if len(l) > n {
		l = l[len(l)-n:]
	}
	return strings.Join(l, " | ")
}

// imageSize is the size of the archive.
func imageSize(tar string) int64 {
	st, err := os.Stat(tar)
	if err != nil {
		return 0
	}
	return st.Size()
}

// scanArchive looks for needles in every entry of the docker archive, in the
// layer tars (gzip or not) and in the config and manifest JSON.
func scanArchive(path string, needles []string) (map[string][]string, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	hits := map[string][]string{}
	tr := tar.NewReader(f)
	for {
		h, err := tr.Next()
		if err == io.EOF {
			return hits, nil
		}
		if err != nil {
			return nil, err
		}
		b, err := io.ReadAll(tr)
		if err != nil {
			return nil, err
		}
		if len(b) > 2 && b[0] == 0x1f && b[1] == 0x8b {
			if zr, err := gzip.NewReader(bytes.NewReader(b)); err == nil {
				if u, err := io.ReadAll(zr); err == nil {
					b = u
				}
			}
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

// mask hides the test values, the home and the temp dir in a text that goes
// to a log.
func mask(s string) string {
	for _, v := range allValues() {
		name := "masked"
		if i := strings.LastIndex(v, "-"); i > 0 {
			name = v[:i]
		}
		s = strings.ReplaceAll(s, v, "<"+name+">")
	}
	for _, p := range privatePaths() {
		s = strings.ReplaceAll(s, p.path, p.as)
	}
	return s
}

type privatePath struct{ path, as string }

// privatePaths are the host paths that hold the user name: the temp dir (in
// its two forms) first, then the home.
func privatePaths() []privatePath {
	var out []privatePath
	tmp := strings.TrimSuffix(os.TempDir(), "/")
	if tmp != "/tmp" && tmp != "" {
		// The resolved form first: it holds the other one (/private/var/...).
		if r, err := filepath.EvalSymlinks(tmp); err == nil && r != tmp {
			out = append(out, privatePath{r, "$TMPDIR"})
		}
		out = append(out, privatePath{tmp, "$TMPDIR"})
	}
	// $HOME can be a profile dir inside the real home (sandboxed session):
	// the longer path first, then the home of the user account.
	if h, err := os.UserHomeDir(); err == nil && len(h) > 1 {
		out = append(out, privatePath{h, "~"})
	}
	if u, err := user.Current(); err == nil && len(u.HomeDir) > 1 && !slices.ContainsFunc(out, func(p privatePath) bool { return p.path == u.HomeDir }) {
		out = append(out, privatePath{u.HomeDir, "~"})
	}
	return out
}

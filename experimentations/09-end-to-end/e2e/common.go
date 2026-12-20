package main

import (
	"context"
	"crypto/rand"
	"embed"
	"encoding/hex"
	"errors"
	"fmt"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"la-boiste/experimentations/endtoend/internal/builder"
	"la-boiste/experimentations/endtoend/internal/gen"
	"la-boiste/experimentations/endtoend/internal/spec"
	"la-boiste/experimentations/endtoend/internal/vm"
	experiment "la-boiste/experimentations/sdk"
)

var bg = context.Background()

// Vsock ports of the services (experiment 04, DESIGN section 3).
const (
	portRegistry = 5000
	portAgent    = 6000
	portMCP      = 7001 // first MCP; the next ones follow
	portGit      = 7100 // test fixture: the Git forge of the host
	guestBin     = "/opt/lb/lbguest"
	readyTimeout = 6 * time.Minute
	agentVM      = vm.Prefix + "agent"
	loginComment = "lb-e2e-login" // comment of the SSH login key in microsandbox
)

// buildDomains is the build network of the managed image (experiment 06).
var buildDomains = []string{
	"cgr.dev", ".r2.cloudflarestorage.com", "apk.cgr.dev",
	"github.com", "objects.githubusercontent.com", "release-assets.githubusercontent.com",
	"api.github.com", "raw.githubusercontent.com",
	"nodejs.org", "mise-versions.jdx.dev", "mise.jdx.dev",
}

// --- Secret values of this run: every one is recorded, for T9.

var values struct {
	mu  sync.Mutex
	all []string
}

func addValue(v string) {
	if v == "" {
		return
	}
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

// mask hides the secret values of this run in a text that goes to a log,
// and the personal paths: the temporary dir as $TMPDIR, the home as ~.
func mask(s string) string {
	for _, v := range allValues() {
		s = strings.ReplaceAll(s, v, "<secret>")
	}
	for _, p := range personalPaths() {
		s = strings.ReplaceAll(s, p[0], p[1])
	}
	return s
}

// personalPaths are the host paths that name the user, longest first, with
// their replacement.
func personalPaths() [][2]string {
	var out [][2]string
	tmp := strings.TrimSuffix(os.TempDir(), "/")
	if real, err := filepath.EvalSymlinks(tmp); err == nil && real != tmp {
		out = append(out, [2]string{real, "$TMPDIR"})
	}
	out = append(out, [2]string{tmp, "$TMPDIR"})
	if home, err := os.UserHomeDir(); err == nil && home != "" {
		out = append(out, [2]string{home, "~"})
	}
	return out
}

// --- Binaries: built once per run.

var bins struct {
	once                sync.Once
	host, guest, mcptst string
	err                 error
}

func binaries() (host, guest, mcptest string, err error) {
	bins.once.Do(func() {
		dir, err := os.MkdirTemp("", "lb-e2e-bin-")
		if err != nil {
			bins.err = err
			return
		}
		bins.host = filepath.Join(dir, "lbhost")
		bins.guest = filepath.Join(dir, "lbguest")
		bins.mcptst = filepath.Join(dir, "mcptest")
		if out, err := exec.Command("go", "build", "-o", bins.host, "./cmd/lbhost").CombinedOutput(); err != nil {
			bins.err = fmt.Errorf("build lbhost: %v: %s", err, out)
			return
		}
		for _, b := range [][2]string{{bins.guest, "./cmd/lbguest"}, {bins.mcptst, "./cmd/mcptest"}} {
			c := exec.Command("go", "build", "-o", b[0], b[1])
			c.Env = append(os.Environ(), "GOOS=linux", "GOARCH=arm64", "CGO_ENABLED=0")
			if out, err := c.CombinedOutput(); err != nil {
				bins.err = fmt.Errorf("build %s: %v: %s", b[1], err, out)
				return
			}
		}
	})
	return bins.host, bins.guest, bins.mcptst, bins.err
}

// --- base: embedded by every experimentation.

type base struct {
	experiment.Info
}

// --- CUE files: the template, and the change of the rebuild.
//
//go:embed *.cue
var cueFiles embed.FS

func readCUE(name string) (string, error) {
	b, err := cueFiles.ReadFile(name)
	return string(b), err
}

// --- Image build (experiment 06 generator, experiment 02 BuildKit builder).

var builderMu sync.Mutex
var bk builder.Builder

// buildImage generates the build context of the template, builds it and
// loads it in microsandbox as ref.
func buildImage(e *experiment.E, s *spec.Sandbox, ref string) error {
	if s.Image.Managed == nil {
		return errors.New("the template must use a managed image")
	}
	c, err := gen.Generate(s.Image.Managed, ".")
	if err != nil {
		return err
	}
	dir, err := os.MkdirTemp("", "lb-e2e-ctx-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	if err := c.Write(dir); err != nil {
		return err
	}
	for _, f := range []string{"Dockerfile", "lb.toml"} {
		if b, err := os.ReadFile(filepath.Join(dir, f)); err == nil {
			e.Log("%s of %s:\n%s", f, ref, b)
		}
	}
	// ponytail: LB_E2E_REUSE=1 reuses an image left by a former run
	// (development only); the series builds every image.
	if os.Getenv("LB_E2E_REUSE") != "" && exec.Command("msb", "image", "inspect", ref).Run() == nil {
		e.Log("LB_E2E_REUSE: image %s reused, not built", ref)
		return nil
	}
	builderMu.Lock()
	defer builderMu.Unlock()
	if err := bk.Ensure(e, builder.Network{Domains: buildDomains}); err != nil {
		return err
	}
	res, err := bk.Build(e, builder.Request{ContextDir: dir, Tag: ref})
	if err != nil {
		return err
	}
	defer os.RemoveAll(filepath.Dir(res.Tar))
	e.Log("built tag=%s digest=%s seconds=%.1f", ref, res.Digest, res.Duration.Seconds())
	e.Measure("build-seconds-"+strings.TrimSuffix(strings.TrimPrefix(ref, vm.Prefix), ":latest"), res.Duration.Seconds(), "s")
	bk.Stop(e) // its sparse disk only grows on the host
	if out, err := exec.Command("msb", "load", "-i", res.Tar, "-t", ref).CombinedOutput(); err != nil {
		return fmt.Errorf("msb load: %v: %s", err, out)
	}
	return nil
}

// --- Guest helpers. Exec of the SDK runs as root.

func sh(e *experiment.E, v *vm.VM, cmd string, timeout time.Duration) (vm.Result, error) {
	r, err := v.Exec(bg, cmd, timeout)
	e.Log("vm %s exec cmd=%q exit=%d out=%q", v.Name, mask(trunc(cmd, 600)), r.Code, mask(trunc(r.Out(), 1200)))
	return r, err
}

func ok(r vm.Result, err error) (string, error) {
	if err == nil && r.Code != 0 {
		err = fmt.Errorf("exit %d: %s", r.Code, mask(trunc(r.Out(), 600)))
	}
	return r.Out(), err
}

func rootOK(e *experiment.E, v *vm.VM, cmd string) (string, error) {
	return ok(sh(e, v, cmd, 5*time.Minute))
}

// agentCmd runs cmd as agent with a login shell (profile.d: SSH_AUTH_SOCK).
func agentCmd(cmd string) string {
	return "su - agent -s /bin/bash -c " + shQuote(cmd) + " 2>&1"
}

func agentOK(e *experiment.E, v *vm.VM, cmd string) (string, error) {
	return ok(sh(e, v, agentCmd(cmd), 5*time.Minute))
}

// --- Host helpers.

func freePort() (int, error) {
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return 0, err
	}
	defer l.Close()
	return l.Addr().(*net.TCPAddr).Port, nil
}

// vmPID is the PID of the VM process on the host (0 when there is none).
func vmPID(name string) int {
	out, _ := exec.Command("pgrep", "-f", "msb machine --name "+name+" ").Output()
	f := strings.Fields(string(out))
	if len(f) == 0 {
		return 0
	}
	p, _ := strconv.Atoi(f[0])
	return p
}

// rssKiB is the resident memory of a host process, in KiB.
func rssKiB(pid int) int {
	out, err := exec.Command("ps", "-o", "rss=", "-p", strconv.Itoa(pid)).Output()
	if err != nil {
		return 0
	}
	n, _ := strconv.Atoi(strings.TrimSpace(string(out)))
	return n
}

// --- Small helpers.

func randHex(n int) string {
	b := make([]byte, n)
	rand.Read(b) //nolint:errcheck // never fails
	return hex.EncodeToString(b)
}

func shQuote(s string) string { return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'" }

func trunc(s string, n int) string {
	s = strings.TrimSpace(s)
	if len(s) > n {
		return s[:n] + "..."
	}
	return s
}

// reached: a dial result of lbguest shows a real peer. microsandbox answers
// "HTTP/1.1 403 Forbidden" itself on port 80 for a denied address
// (experiment 04, T1): that answer is the policy refusal, not a route.
func reached(res string) bool {
	return strings.HasPrefix(res, "open data") && !strings.Contains(res, "403 Forbidden")
}

// scanVM greps the guest for needles, as root. The planted control must be
// found first, so a broken scan cannot pass.
func scanVM(e *experiment.E, v *vm.VM, what string, needles ...string) error {
	ctl := "lbctl-" + randHex(8)
	if err := v.WriteFile(bg, "/root/.lb-control", []byte(ctl)); err != nil {
		return err
	}
	defer v.Exec(bg, "rm -f /root/.lb-control", time.Minute) //nolint:errcheck // cleanup
	// Regular files under 1 MiB in the listed roots, and the environment of
	// every process. Skipped: the Orca server tree and the docker storage
	// (large, written by the test itself), and /proc but the environ files.
	// find, xargs and grep options that busybox (alpine MCP VM) knows too.
	const scanTimeout = 2 * time.Minute
	roots := "/root /home /etc /tmp /run /opt /var/log"
	prune := "\\( -path " + orcaRemote + " -o -path /var/lib/docker \\) -prune"
	scan := func(n string) (bool, error) {
		cmd := fmt.Sprintf("{ find %[2]s %[3]s -o -type f -size -1024k -print0 | xargs -0 -r grep -lsF -e %[1]s; grep -lsF -e %[1]s /proc/[0-9]*/environ; } 2>/dev/null | head -n 3",
			shQuote(n), roots, prune)
		r, err := v.Exec(bg, cmd, scanTimeout)
		if err != nil {
			return false, fmt.Errorf("scan of %s stopped (limit %s): %w", v.Name, scanTimeout, err)
		}
		return strings.TrimSpace(r.Stdout) != "", nil
	}
	if found, err := scan(ctl); err != nil || !found {
		return fmt.Errorf("control not found by the scan (err %v): the scan is broken", err)
	}
	for i, n := range needles {
		found, err := scan(n)
		if err != nil {
			return err
		}
		e.Log("scan %s needle %d: found=%v (want false)", what, i+1, found)
		if found {
			return fmt.Errorf("%s: needle %d found in the VM", what, i+1)
		}
	}
	return nil
}

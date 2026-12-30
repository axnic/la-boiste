package main

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/google/go-containerregistry/pkg/authn"
	"github.com/google/go-containerregistry/pkg/name"
	"github.com/google/go-containerregistry/pkg/v1/remote"

	"la-boiste/experimentations/hostchannel/internal/vm"
	experiment "la-boiste/experimentations/sdk"
)

var bg = context.Background()

// Vsock ports of the services. They match DESIGN section 3.
const (
	portRegistry  = 5000
	portAgent     = 6000
	portMCPHTTP   = 7001
	portMCPStdio  = 7002
	portGit       = 7003
	guestBin      = "/opt/lb/lbguest"
	hubRef        = "alpine:3.21"
	backoffMax    = 10 * time.Second // keeper, cmd/lbhost/keeper.go
	readyTimeout  = 4 * time.Minute
	privateHost   = "reg.lb.test"
	privateUser   = "ci"
	privatePWEnv  = "LB_HC_REGISTRY_PASSWORD"
	mcpPackage    = "@modelcontextprotocol/server-everything@2.5.0"
	mcpGuestHTTP  = 3001
	mcpGuestStdio = 3002
)

// --- Binaries: built once per run, in a temporary directory.

var bins struct {
	once        sync.Once
	host, guest string
	err         error
}

func binaries() (host, guest string, err error) {
	bins.once.Do(func() {
		dir, err := os.MkdirTemp("", "lb-hc-bin-")
		if err != nil {
			bins.err = err
			return
		}
		bins.host, bins.guest = filepath.Join(dir, "lbhost"), filepath.Join(dir, "lbguest")
		if out, err := exec.Command("go", "build", "-o", bins.host, "./cmd/lbhost").CombinedOutput(); err != nil {
			bins.err = fmt.Errorf("build lbhost: %v: %s", err, out)
			return
		}
		c := exec.Command("go", "build", "-o", bins.guest, "./cmd/lbguest")
		c.Env = append(os.Environ(), "GOOS=linux", "GOARCH=arm64", "CGO_ENABLED=0")
		if out, err := c.CombinedOutput(); err != nil {
			bins.err = fmt.Errorf("build lbguest: %v: %s", err, out)
		}
	})
	return bins.host, bins.guest, bins.err
}

// --- base: embedded by every experimentation. Teardown runs the cleanups in
// reverse order, also after a failure.

type base struct {
	experiment.Info
	cleanups []func()
}

var _ experiment.Teardowner = (*base)(nil)

func (b *base) Teardown(*experiment.E) {
	for _, f := range slices.Backward(b.cleanups) {
		f()
	}
	b.cleanups = nil
}

func (b *base) onCleanup(f func()) { b.cleanups = append(b.cleanups, f) }

// --- host: one state dir, one config.json, the lbhost commands.

// Config is config.json of lbhost (cmd/lbhost/main.go).
type Config struct {
	VM        string     `json:"vm"`
	Image     string     `json:"image"`
	MemoryMiB uint32     `json:"memory_mib,omitempty"`
	Public    bool       `json:"public"`
	Guest     string     `json:"guest_binary"`
	Registry  *RegConf   `json:"registry,omitempty"`
	TCP       []TCPConf  `json:"tcp,omitempty"`
	Agent     *AgentConf `json:"agent,omitempty"`
}

type RegConf struct {
	Port       uint32     `json:"port"`
	NoToken    bool       `json:"no_token,omitempty"`
	Registries []RegEntry `json:"registries"`
}

type RegEntry struct {
	Host        string   `json:"host"`
	URL         string   `json:"url"`
	Username    string   `json:"username"`
	PasswordEnv string   `json:"password_env"`
	Push        []string `json:"push"`
}

type TCPConf struct {
	Name        string `json:"name"`
	Port        uint32 `json:"port"`
	Target      string `json:"target"`
	GuestListen string `json:"guest_listen,omitempty"`
}

type AgentConf struct {
	Port   uint32   `json:"port"`
	Source string   `json:"source"`
	Allow  []string `json:"allow"`
}

type host struct {
	dir, bin string
	cfg      Config
	env      []string
}

// newHost makes a state dir (0700) under TMPDIR and writes config.json. At
// Teardown: lbhost down, VM removed, state dir removed.
func (b *base) newHost(e *experiment.E, tag string, cfg Config) (*host, error) {
	hb, gb, err := binaries()
	if err != nil {
		return nil, err
	}
	if err := vm.Ready(bg); err != nil {
		return nil, err
	}
	dir, err := os.MkdirTemp("", "lb-hc-"+tag+"-")
	if err != nil {
		return nil, err
	}
	if err := os.Chmod(dir, 0o700); err != nil {
		return nil, err
	}
	cfg.Guest = gb
	if cfg.Image == "" {
		cfg.Image = vm.DockerImage
	}
	if cfg.VM == "" {
		cfg.VM = vm.Prefix + tag
	}
	h := &host{dir: dir, bin: hb, cfg: cfg}
	if err := h.writeConfig(); err != nil {
		return nil, err
	}
	vm.Remove(bg, cfg.VM) //nolint:errcheck // a VM left by a crashed run
	b.onCleanup(func() {
		if out, err := h.run("down"); err != nil {
			e.Warn("cleanup: down: %v: %s", err, out)
		}
		if err := vm.Remove(bg, cfg.VM); err != nil {
			e.Warn("cleanup: %v", err)
		}
		os.RemoveAll(dir)
	})
	e.Log("state dir %s vm %s", dir, cfg.VM)
	return h, nil
}

func (h *host) writeConfig() error {
	b, err := json.MarshalIndent(h.cfg, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(h.f("config.json"), b, 0o600)
}

func (h *host) f(n string) string { return filepath.Join(h.dir, n) }

// run runs `lbhost CMD --state DIR`, with the extra environment of the host.
func (h *host) run(cmd string, args ...string) (string, error) {
	c := exec.Command(h.bin, append([]string{cmd, "--state", h.dir}, args...)...)
	c.Env = append(os.Environ(), h.env...)
	out, err := c.CombinedOutput()
	return strings.TrimSpace(string(out)), err
}

// up runs `lbhost up` and returns the VM.
func (h *host) up(e *experiment.E) (*vm.VM, error) {
	start := time.Now()
	if out, err := h.run("up", "--wait", readyTimeout.String()); err != nil {
		return nil, fmt.Errorf("up: %v: %s; log: %s", err, out, h.logTail(15))
	}
	e.Log("up in %d ms", time.Since(start).Milliseconds())
	return h.vm()
}

func (h *host) vm() (*vm.VM, error) {
	v, err := vm.Get(bg, h.cfg.VM)
	if err == nil && v == nil {
		err = fmt.Errorf("vm %s not found", h.cfg.VM)
	}
	return v, err
}

func (h *host) logTail(n int) string {
	b, _ := os.ReadFile(h.f("keeper.log"))
	l := strings.Split(strings.TrimSpace(string(b)), "\n")
	return strings.Join(l[max(0, len(l)-n):], "\n")
}

func (h *host) log() string { b, _ := os.ReadFile(h.f("keeper.log")); return string(b) }

// held reports whether a process holds a lock of the state dir, and its PID.
// Same logic as cmd/lbhost.
func (h *host) held(lock string) (bool, int) {
	f, err := os.OpenFile(h.f(lock), os.O_RDWR, 0)
	if err != nil {
		return false, 0
	}
	defer f.Close()
	if err := syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err == nil {
		syscall.Flock(int(f.Fd()), syscall.LOCK_UN) //nolint:errcheck // probe only
		return false, 0
	}
	b, _ := os.ReadFile(h.f(lock))
	pid, _ := strconv.Atoi(strings.TrimSpace(string(b)))
	return true, pid
}

// waitReady waits until the daemon wrote ready (a new one after since).
func (h *host) waitReady(since time.Time, timeout time.Duration) error {
	for start := time.Now(); time.Since(start) < timeout; time.Sleep(200 * time.Millisecond) {
		if st, err := os.Stat(h.f("ready")); err == nil && st.ModTime().After(since) {
			if ok, _ := h.held("daemon.lock"); ok {
				return nil
			}
		}
	}
	return fmt.Errorf("not ready after %s; log: %s", timeout, h.logTail(10))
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

// --- Guest helpers

func (b *base) sh(e *experiment.E, v *vm.VM, cmd string, timeout time.Duration) (vm.Result, error) {
	r, err := v.Exec(bg, cmd, timeout)
	e.Log("vm %s exec cmd=%q exit=%d out=%q", v.Name, cmd, r.Code, trunc(r.Out(), 800))
	return r, err
}

func (b *base) vmOK(e *experiment.E, v *vm.VM, cmd string) (string, error) {
	r, err := b.sh(e, v, cmd, 5*time.Minute)
	if err == nil && r.Code != 0 {
		err = fmt.Errorf("exit %d: %s", r.Code, trunc(r.Out(), 500))
	}
	return r.Out(), err
}

func (b *base) vmFails(e *experiment.E, v *vm.VM, cmd string) (string, error) {
	r, err := b.sh(e, v, cmd, 5*time.Minute)
	if err != nil {
		return "", err
	}
	if r.Code == 0 {
		return r.Out(), fmt.Errorf("%q worked, want a failure", cmd)
	}
	return r.Out(), nil
}

// probe runs `lbguest vsock-probe PORT` and returns its output.
func (b *base) probe(e *experiment.E, v *vm.VM, port int) string {
	r, err := v.Exec(bg, fmt.Sprintf("%s vsock-probe %d", guestBin, port), 30*time.Second)
	if err != nil {
		return "exec error: " + err.Error()
	}
	return r.Out()
}

// serviceUp: a vsock connection to the port opens (the host socket listens).
func (b *base) serviceUp(e *experiment.E, v *vm.VM, port int) error {
	out := b.probe(e, v, port)
	e.Log("probe port %d: %s", port, strings.ReplaceAll(out, "\n", " | "))
	if !strings.Contains(out, "connect=ok") {
		return fmt.Errorf("port %d: %s", port, out)
	}
	return nil
}

// registryAnswers: the proxy answers on the registry route (any HTTP status).
func (b *base) registryAnswers(e *experiment.E, v *vm.VM) error {
	out := b.probe(e, v, portRegistry)
	if !strings.Contains(out, `read=data first="HTTP/`) {
		return fmt.Errorf("registry route: %s", out)
	}
	return nil
}

// waitUntil polls f every interval until it returns nil.
func waitUntil(timeout, interval time.Duration, f func() error) (time.Duration, error) {
	start := time.Now()
	var err error
	for time.Since(start) < timeout {
		if err = f(); err == nil {
			return time.Since(start), nil
		}
		time.Sleep(interval)
	}
	return time.Since(start), fmt.Errorf("after %s: %w", timeout, err)
}

// localImage makes a small image in the VM without any registry.
func (b *base) localImage(e *experiment.E, v *vm.VM, refs ...string) error {
	cmd := "mkdir -p /tmp/root && head -c 4096 /dev/urandom > /tmp/root/data && tar -C /tmp/root -c . | docker import - lb/local:1"
	for _, r := range refs {
		cmd += " && docker tag lb/local:1 " + r
	}
	_, err := b.vmOK(e, v, cmd)
	return err
}

// repoDigest is the digest that dockerd recorded for ref.
func (b *base) repoDigest(e *experiment.E, v *vm.VM, ref string) (string, error) {
	r, err := b.sh(e, v, "docker image inspect --format '{{json .RepoDigests}}' "+ref, time.Minute)
	if err != nil {
		return "", err
	}
	repo := ref
	if i := strings.LastIndex(ref, ":"); i > strings.LastIndex(ref, "/") {
		repo = ref[:i]
	}
	for _, f := range strings.FieldsFunc(r.Stdout, func(c rune) bool { return c == '"' || c == '[' || c == ']' || c == ',' }) {
		if n, d, ok := strings.Cut(f, "@"); ok && (n == repo || n == "docker.io/library/"+repo || n == "docker.io/"+repo) {
			return d, nil
		}
	}
	return "", fmt.Errorf("no repo digest for %s in %q", ref, trunc(r.Out(), 300))
}

// remoteDigest reads a tag straight from a registry (fake upstream or Hub).
func remoteDigest(ref, user, pass string) (string, error) {
	r, err := name.ParseReference(ref, name.Insecure)
	if err != nil {
		return "", err
	}
	opts := []remote.Option{}
	if user != "" {
		opts = append(opts, remote.WithAuth(&authn.Basic{Username: user, Password: pass}))
	}
	d, err := remote.Head(r, opts...)
	if err != nil {
		return "", err
	}
	return d.Digest.String(), nil
}

// scanVM greps the guest for needles. The planted control must be found
// first, so a broken scan cannot pass.
func (b *base) scanVM(e *experiment.E, v *vm.VM, what string, needles ...string) error {
	ctl := "lbctl-" + randHex(8)
	if err := v.WriteFile(bg, "/root/.lb-control", []byte(ctl)); err != nil {
		return err
	}
	defer v.Exec(bg, "rm -f /root/.lb-control", time.Minute) //nolint:errcheck // cleanup
	dirs := "/root /home /etc /tmp /run /var/lib/docker /opt /var/log"
	scan := func(n string) (bool, error) {
		r, err := v.Exec(bg, fmt.Sprintf("grep -rIlsF -e %s %s 2>/dev/null | head -n 3", shQuote(n), dirs), 5*time.Minute)
		if err != nil {
			return false, err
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

func trunc(s string, n int) string {
	if len(s) > n {
		return s[:n] + "..."
	}
	return s
}

func randHex(n int) string {
	b := make([]byte, n)
	rand.Read(b) //nolint:errcheck // never fails
	return hex.EncodeToString(b)
}

func shQuote(s string) string { return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'" }

// setEnv sets a variable until Teardown.
func (b *base) setEnv(k, v string) {
	os.Setenv(k, v)
	b.onCleanup(func() { os.Unsetenv(k) })
}

func basicB64(user, pass string) string {
	return base64.StdEncoding.EncodeToString([]byte(user + ":" + pass))
}

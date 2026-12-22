package main

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"

	"la-boiste/experimentations/sbxsecrets/internal/upstream"
	"la-boiste/experimentations/sbxsecrets/internal/vm"
	experiment "la-boiste/experimentations/sdk"

	ms "github.com/superradcompany/microsandbox/sdk/go"
)

var bg = context.Background()

const (
	secretVar = "API_TOKEN" // name of the secret in the VM
	guestBin  = "/opt/lb/probe"
)

// --- Values of this run: every secret is recorded, for the last test.

var values struct {
	mu  sync.Mutex
	all []string
}

// newValue returns a random test value with the prefix lbsec- and records it.
func newValue(kind string) string {
	v := "lbsec-" + kind + "-" + randHex(10)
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

// --- probe: built once per run, kept in memory.

var bin struct {
	once sync.Once
	data []byte
	err  error
}

func probeBin() ([]byte, error) {
	bin.once.Do(func() {
		dir, err := os.MkdirTemp("", "lb-ms-bin-")
		if err != nil {
			bin.err = err
			return
		}
		defer os.RemoveAll(dir)
		p := filepath.Join(dir, "probe")
		c := exec.Command("go", "build", "-o", p, "./cmd/probe")
		c.Env = append(os.Environ(), "GOOS=linux", "GOARCH=arm64", "CGO_ENABLED=0")
		if out, err := c.CombinedOutput(); err != nil {
			bin.err = fmt.Errorf("build probe: %v: %s", err, out)
			return
		}
		bin.data, bin.err = os.ReadFile(p)
	})
	return bin.data, bin.err
}

// --- base: embedded by every experimentation.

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

// --- rig: one fake upstream on the host and one sandbox with one secret.

type rig struct {
	b      *base
	e      *experiment.E
	U      *upstream.Upstream
	Secret string // real value, on the host
	Hold   string // value of the secret variable in the VM (placeholder)
	VM     *vm.VM
	GW     string // gateway of the VM: the "other" host
	Name   string
}

// start makes the upstream, then the sandbox. placeholder "" gives the msb
// default. allow are the hosts that may get the real value.
func (b *base) start(e *experiment.E, tag, placeholder string, allow ...string) (*rig, error) {
	dir, err := os.MkdirTemp("", "lb-ms-"+tag+"-")
	if err != nil {
		return nil, err
	}
	b.onCleanup(func() { os.RemoveAll(dir) })
	u, err := upstream.Start(dir)
	if err != nil {
		return nil, err
	}
	b.onCleanup(u.Close)
	r := &rig{b: b, e: e, U: u, Secret: newValue("secret"), Name: vm.Prefix + tag}
	if allow == nil {
		allow = []string{upstream.Allowed}
	}
	cfg := &ms.NetworkConfig{DefaultEgress: ms.PolicyActionDeny,
		Rules: []ms.PolicyRule{
			{Action: ms.PolicyActionAllow, Direction: ms.PolicyDirectionEgress, Destination: upstream.Allowed},
			{Action: ms.PolicyActionAllow, Direction: ms.PolicyDirectionEgress, Destination: "host", Protocols: []ms.PolicyProtocol{"tcp"},
				Ports: []string{fmt.Sprintf("%d-%d", u.TLSPort, u.BadPort)}},
		},
		TLS: &ms.TLSConfig{UpstreamCACerts: []string{u.CAFile}, InterceptedPorts: []uint16{uint16(u.TLSPort), uint16(u.BadPort)}},
	}
	sec := ms.Secret.Env(secretVar, r.Secret, ms.SecretEnvOptions{Allow: allow, Placeholder: placeholder})
	vm.Remove(bg, r.Name) //nolint:errcheck // left by a crashed run
	v, err := vm.Create(bg, e, vm.Options{Name: r.Name, Image: "alpine:3.21", Network: cfg, Extra: []ms.SandboxOption{ms.WithSecrets(sec)}})
	if err != nil {
		return nil, err
	}
	r.VM = v
	b.onCleanup(func() { vm.Remove(bg, r.Name) }) //nolint:errcheck // cleanup
	if r.GW, err = v.Gateway(bg); err != nil {
		return nil, err
	}
	u.SetOther(r.GW)
	data, err := probeBin()
	if err != nil {
		return nil, err
	}
	if res, err := v.Exec(bg, "mkdir -p /opt/lb", time.Minute); err != nil || res.Code != 0 {
		return nil, fmt.Errorf("mkdir: %v %s", err, res.Out())
	}
	if err := v.WriteFile(bg, guestBin, data); err != nil {
		return nil, err
	}
	if _, err := v.Exec(bg, "chmod 755 "+guestBin, time.Minute); err != nil {
		return nil, err
	}
	if r.Hold, err = r.sh("printf %s \"$" + secretVar + "\""); err != nil {
		return nil, err
	}
	e.Log("sandbox up: name=%s gateway=%s placeholder=%s", r.Name, r.GW, mask(r.Hold))
	return r, nil
}

// sh runs a shell command in the VM and returns its trimmed output.
func (r *rig) sh(cmd string) (string, error) {
	res, err := r.VM.Exec(bg, cmd, 2*time.Minute)
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(res.Stdout), nil
}

// Reply is the JSON line of probe.
type Reply struct {
	Status int    `json:"status"`
	Body   string `json:"body"`
	Error  string `json:"error"`
}

// probe runs probe in the VM. args go to the shell: the VM expands $API_TOKEN.
func (r *rig) probe(args string) (Reply, error) {
	res, err := r.VM.Exec(bg, guestBin+" "+args, 2*time.Minute)
	if err != nil {
		return Reply{}, err
	}
	var out Reply
	if err := json.Unmarshal([]byte(res.Stdout), &out); err != nil {
		return out, fmt.Errorf("probe output %q: %w", trunc(res.Out(), 200), err)
	}
	return out, nil
}

// URLs of the upstream, as the VM writes them.
func (r *rig) Allowed(path string) string {
	return fmt.Sprintf("https://%s:%d%s", upstream.Allowed, r.U.TLSPort, path)
}
func (r *rig) Other(path string) string {
	return fmt.Sprintf("https://%s:%d%s", r.GW, r.U.TLSPort, path)
}

// gotReal reports whether the upstream got the real value at path.
func (r *rig) gotReal(host, path string) (bool, bool) {
	reqs := r.U.To(host, path)
	if len(reqs) == 0 {
		return false, false
	}
	return reqs[0].Has(r.Secret), true
}

// scanVM dumps the env and command line of every process and the VM files to
// the host, and searches the dump there. The needles never go into the VM. A
// planted control (in a file and in the env of a process) must be found first.
func scanVM(e *experiment.E, v *vm.VM, needles ...string) (map[string]bool, error) {
	ctl := "lbsec-control-" + randHex(8)
	if err := v.WriteFile(bg, "/root/.lb-control", []byte(ctl)); err != nil {
		return nil, err
	}
	if err := v.Spawn(bg, fmt.Sprintf("exec env LBCTL=%s-env sleep 120", ctl)); err != nil {
		return nil, err
	}
	defer v.Exec(bg, "rm -f /root/.lb-control; pkill -f 'sleep 120'", time.Minute) //nolint:errcheck // cleanup
	time.Sleep(500 * time.Millisecond)
	res, err := v.Exec(bg, "cat /proc/cmdline /proc/[0-9]*/environ /proc/[0-9]*/cmdline 2>/dev/null; "+
		"find /root /home /etc /tmp /run /opt /var /usr /mnt /srv /dev/shm -xdev -type f -size -1024k -exec cat {} + 2>/dev/null", 5*time.Minute)
	if err != nil {
		return nil, err
	}
	dump := res.Stdout
	e.Log("scan: %d bytes dumped from the VM", len(dump))
	for _, c := range []string{ctl, ctl + "-env"} {
		if !strings.Contains(dump, c) {
			return nil, fmt.Errorf("planted control %q not found: the scan is broken", c[:14])
		}
	}
	e.Log("scan: planted controls found in a file and in /proc/*/environ")
	found := map[string]bool{}
	for _, n := range needles {
		found[n] = strings.Contains(dump, n)
	}
	return found, nil
}

func randHex(n int) string {
	b := make([]byte, n)
	rand.Read(b) //nolint:errcheck // never fails
	return hex.EncodeToString(b)
}

func trunc(s string, n int) string {
	if len(s) > n {
		return s[:n] + "..."
	}
	return s
}

// mask hides the test values and the personal paths in a text for a log.
func mask(s string) string {
	for _, v := range allValues() {
		s = strings.ReplaceAll(s, v, "<"+v[:strings.LastIndex(v, "-")]+">")
	}
	t := strings.TrimSuffix(os.TempDir(), "/")
	s = strings.ReplaceAll(s, t, "$TMPDIR")
	if h, err := os.UserHomeDir(); err == nil && h != "" {
		s = strings.ReplaceAll(s, h, "~")
	}
	return s
}

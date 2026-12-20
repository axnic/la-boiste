package main

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"la-boiste/experimentations/mcpsecrets/internal/loader"
	"la-boiste/experimentations/mcpsecrets/internal/upstream"
	"la-boiste/experimentations/mcpsecrets/internal/vm"
	experiment "la-boiste/experimentations/sdk"

	msb "github.com/superradcompany/microsandbox/sdk/go"
)

var bg = context.Background()

const (
	secretVar   = "MCP_API_TOKEN"   // in the VM
	hostVar     = "LB_MS_API_TOKEN" // on the host
	guestBin    = "/opt/lb/mcptest"
	guestPort   = 8000
	tokenFile   = "/run/kube/token" // single-file mount
	tokenDir    = "/run/kubedir"    // directory mount
	templateRel = "testdata/template.cue"
)

// --- Values of this run: every secret and token is recorded, for T16.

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

// --- mcptest: built once per run, kept in memory. The build dir is removed
// at once, so nothing stays in $TMPDIR after the run.

var bin struct {
	once sync.Once
	data []byte
	err  error
}

func mcptestBin() ([]byte, error) {
	bin.once.Do(func() {
		dir, err := os.MkdirTemp("", "lb-ms-bin-")
		if err != nil {
			bin.err = err
			return
		}
		defer os.RemoveAll(dir)
		p := filepath.Join(dir, "mcptest")
		c := exec.Command("go", "build", "-o", p, "./cmd/mcptest")
		c.Env = append(os.Environ(), "GOOS=linux", "GOARCH=arm64", "CGO_ENABLED=0")
		if out, err := c.CombinedOutput(); err != nil {
			bin.err = fmt.Errorf("build mcptest: %v: %s", err, out)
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

// tmpDir makes a tmp dir, with the symlinks resolved: msb refuses a bind
// mount path that goes through a symlink (/var -> /private/var on macOS).
func (b *base) tmpDir(tag string) (string, error) {
	d, err := os.MkdirTemp("", "lb-ms-"+tag+"-")
	if err != nil {
		return "", err
	}
	b.onCleanup(func() { os.RemoveAll(d) })
	return filepath.EvalSymlinks(d)
}

// --- rig: one fake upstream, token files and one MCP VM.

type rig struct {
	b      *base
	e      *experiment.E
	dir    string
	U      *upstream.Upstream
	Secret string // real value of MCP_API_TOKEN
	Token  string // content of the token files (V1)
	VM     *vm.VM
	Port   int    // published port of mcptest on 127.0.0.1
	GW     string // gateway of the VM: the "other" host
	name   string
	mcp    loader.MCP
	// nameservers, when set before start, are the upstream resolvers of the
	// DNS proxy of msb (T17: a logging server on the host).
	nameservers []string
}

// newRig starts the upstream and writes the token files. The VM starts with
// rig.start.
func (b *base) newRig(e *experiment.E, tag string) (*rig, error) {
	dir, err := b.tmpDir(tag)
	if err != nil {
		return nil, err
	}
	u, err := upstream.Start(dir)
	if err != nil {
		return nil, err
	}
	b.onCleanup(u.Close)
	r := &rig{b: b, e: e, dir: dir, U: u, Secret: newValue("secret"), Token: newValue("token")}
	if err := os.MkdirAll(r.KubeDir(), 0o700); err != nil {
		return nil, err
	}
	for _, p := range []string{r.TokenPath(), filepath.Join(r.KubeDir(), "token")} {
		if err := os.WriteFile(p, []byte(r.Token), 0o600); err != nil {
			return nil, err
		}
	}
	return r, nil
}

func (r *rig) TokenPath() string { return filepath.Join(r.dir, "token") }
func (r *rig) KubeDir() string   { return filepath.Join(r.dir, "kubedir") }

// overlay gives the values known at run time: upstream ports and CA, host
// paths of the mounts.
func (r *rig) overlay() string {
	u := r.U
	return fmt.Sprintf(`
mcp: test: network: rules: [{ports: [%q]}]
mcp: test: network: tls: {upstreamCaCerts: [%q], interceptedPorts: [443, %d, %d]}
mcp: test: volumes: %q: bind: %q
mcp: test: volumes: %q: bind: %q
`, fmt.Sprintf("%d-%d", u.TLSPort, u.BadPort), u.CAFile, u.TLSPort, u.BadPort,
		tokenFile, r.TokenPath(), tokenDir, r.KubeDir())
}

// start loads the template with the overlay and extra CUE, then starts the
// MCP VM and mcptest in it.
func (r *rig) start(name string, extra ...string) error {
	tpl, err := os.ReadFile(templateRel)
	if err != nil {
		return err
	}
	srcs := [][]byte{tpl, []byte(r.overlay())}
	for _, x := range extra {
		srcs = append(srcs, []byte(x))
	}
	ms, err := loader.Parse(templateRel, srcs...)
	if err != nil {
		return err
	}
	m := ms["test"]
	r.mcp = m
	r.e.Log("plan:\n%s", mask(m.Plan("test")))
	img, err := m.ImageRef()
	if err != nil {
		return err
	}
	// The real value goes to the SDK only: not into the env of this process,
	// so child processes (go build, msb logs) never get it.
	extraOpts, err := m.SandboxOptions(func(k string) string {
		if k == hostVar {
			return r.Secret
		}
		return ""
	})
	if err != nil {
		return err
	}
	port, err := freePort()
	if err != nil {
		return err
	}
	r.name, r.Port = vm.Prefix+name, port
	vm.Remove(bg, r.name) //nolint:errcheck // left by a crashed run
	netCfg := m.NetworkConfig()
	if len(r.nameservers) > 0 {
		netCfg.DNS = &msb.DNSConfig{Nameservers: r.nameservers}
	}
	v, err := vm.Create(bg, r.e, vm.Options{Name: r.name, Image: img, Network: netCfg,
		Publish: map[int]int{m.Port: port}, Extra: extraOpts})
	if err != nil {
		return err
	}
	r.VM = v
	r.b.onCleanup(func() { vm.Remove(bg, r.name) }) //nolint:errcheck // cleanup
	if r.GW, err = v.Gateway(bg); err != nil {
		return err
	}
	r.U.SetOther(r.GW)
	data, err := mcptestBin()
	if err != nil {
		return err
	}
	if res, err := v.Exec(bg, "mkdir -p /opt/lb", time.Minute); err != nil || res.Code != 0 {
		return fmt.Errorf("mkdir: %v %s", err, res.Out())
	}
	if err := v.WriteFile(bg, guestBin, data); err != nil {
		return err
	}
	if err := v.Spawn(bg, fmt.Sprintf("chmod 755 %s && exec %s :%d %s > /var/log/mcptest.log 2>&1", guestBin, guestBin, m.Port, secretVar)); err != nil {
		return err
	}
	deadline := time.Now().Add(30 * time.Second)
	for {
		if _, err = r.rpc("initialize", map[string]any{"protocolVersion": "2025-06-18", "capabilities": map[string]any{}, "clientInfo": map[string]any{"name": "mcpsecrets", "version": "0"}}); err == nil {
			r.e.Log("mcptest up: vm=%s published=127.0.0.1:%d gateway=%s", r.name, port, r.GW)
			return nil
		}
		if time.Now().After(deadline) {
			out, _ := v.Exec(bg, "tail -5 /var/log/mcptest.log", time.Minute)
			return fmt.Errorf("mcptest does not answer: %v; log: %s", err, out.Out())
		}
		time.Sleep(300 * time.Millisecond)
	}
}

// URLs of the upstream, as the VM writes them.
func (r *rig) Allowed(path string) string {
	return fmt.Sprintf("https://%s:%d%s", upstream.Allowed, r.U.TLSPort, path)
}
func (r *rig) Other(path string) string {
	return fmt.Sprintf("https://%s:%d%s", r.GW, r.U.TLSPort, path)
}
func (r *rig) Plain(path string) string {
	return fmt.Sprintf("http://%s:%d%s", upstream.Allowed, r.U.PlainPort, path)
}
func (r *rig) Untrusted(path string) string {
	return fmt.Sprintf("https://%s:%d%s", upstream.Allowed, r.U.BadPort, path)
}

// --- MCP client.

var rpcID int

func (r *rig) rpc(method string, params any) (json.RawMessage, error) {
	rpcID++
	body, _ := json.Marshal(map[string]any{"jsonrpc": "2.0", "id": rpcID, "method": method, "params": params})
	c := &http.Client{Timeout: 40 * time.Second}
	resp, err := c.Post(fmt.Sprintf("http://127.0.0.1:%d/mcp", r.Port), "application/json", bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(resp.Body)
	var out struct {
		Result json.RawMessage `json:"result"`
		Error  *struct {
			Message string `json:"message"`
		} `json:"error"`
	}
	if err := json.Unmarshal(b, &out); err != nil {
		return nil, fmt.Errorf("status %d: %s", resp.StatusCode, trunc(string(b), 200))
	}
	if out.Error != nil {
		return nil, fmt.Errorf("rpc %s: %s", method, out.Error.Message)
	}
	return out.Result, nil
}

// Tool is the decoded output of one tool call.
type Tool map[string]any

func (t Tool) S(k string) string {
	if v, ok := t[k]; ok && v != nil {
		return fmt.Sprint(v)
	}
	return ""
}

func (t Tool) Status() int {
	if f, ok := t["status"].(float64); ok {
		return int(f)
	}
	return 0
}

// tool calls an mcptest tool.
func (r *rig) tool(name string, args map[string]string) (Tool, error) {
	res, err := r.rpc("tools/call", map[string]any{"name": name, "arguments": args})
	if err != nil {
		return nil, err
	}
	var out struct {
		Content []struct {
			Text string `json:"text"`
		} `json:"content"`
	}
	if err := json.Unmarshal(res, &out); err != nil || len(out.Content) == 0 {
		return nil, fmt.Errorf("tool %s: bad result %s", name, trunc(string(res), 200))
	}
	var t Tool
	if err := json.Unmarshal([]byte(out.Content[0].Text), &t); err != nil {
		return nil, err
	}
	return t, nil
}

// call sends the secret: where is header, query or body.
func (r *rig) call(url, where string, follow bool) (Tool, error) {
	f := "no"
	if follow {
		f = "yes"
	}
	return r.tool("call", map[string]string{"url": url, "where": where, "follow": f})
}

func (r *rig) fetch(url string) (Tool, error) { return r.tool("fetch", map[string]string{"url": url}) }

func (r *rig) readfile(path, mode string) (Tool, error) {
	return r.tool("readfile", map[string]string{"path": path, "mode": mode})
}

// placeholder is the value of the secret env var in the VM.
func (r *rig) placeholder() (string, error) {
	t, err := r.tool("env", nil)
	if err != nil {
		return "", err
	}
	return t.S("value"), nil
}

// --- Scans.

// scanVM dumps the env and command line of every process, the kernel command
// line and the VM files (binary files too, up to 1 MiB each) to the host, and
// searches the dump on the host. The needles never go into the VM. A planted
// control (in a file and in the env of a process) must be found first.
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

// --- Small helpers.

func freePort() (int, error) {
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return 0, err
	}
	defer l.Close()
	return l.Addr().(*net.TCPAddr).Port, nil
}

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

// mask hides the test values, the tmp dir and the home dir in a text that
// goes to a log.
func mask(s string) string {
	for _, v := range allValues() {
		s = strings.ReplaceAll(s, v, "<"+v[:strings.LastIndex(v, "-")]+">")
	}
	t := strings.TrimSuffix(os.TempDir(), "/")
	if rt, err := filepath.EvalSymlinks(t); err == nil && rt != t {
		s = strings.ReplaceAll(s, rt, "$TMPDIR")
	}
	s = strings.ReplaceAll(s, t, "$TMPDIR")
	if h, err := os.UserHomeDir(); err == nil && h != "" {
		s = strings.ReplaceAll(s, h, "~")
	}
	return s
}

// policyDenied reports whether a call result is the msb answer of the secret
// policy (HTTP 403, code secret_policy_denied).
func policyDenied(t Tool) bool {
	return t.Status() == http.StatusForbidden && strings.Contains(t.S("body"), "secret_policy_denied")
}

// refused reports whether a fetch result is a refusal: an error, or the 403
// that microsandbox answers for a denied HTTP(S) destination. A body from the
// upstream ("ok ...") or the planted listener is a route.
func refused(t Tool) (bool, string) {
	if t.S("error") != "" {
		return true, "error " + t.S("error")
	}
	if t.Status() == http.StatusForbidden && !strings.HasPrefix(t.S("body"), "ok ") && !strings.Contains(t.S("body"), "planted") {
		return true, "403 from msb"
	}
	return false, "status " + strconv.Itoa(t.Status()) + " body " + trunc(t.S("body"), 60)
}

//go:build vm

// Real MicroVMs: `mise run test:mcp-vm` (go test -tags vm -run '^TestVM' ./internal/toolset/mcp).
// Two servers (HTTP and stdio) of the fake server, a fake secret, and an
// upstream on the Host that records what it receives.

package mcp

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"la-boiste/internal/config"
	"la-boiste/internal/runtime/msb"
	"la-boiste/internal/runtime/sandbox"
	"la-boiste/internal/runtime/state"
	"la-boiste/internal/testutil/testup"
)

const fakeBin = "/usr/local/bin/fakeserver"

func TestVM(t *testing.T) {
	ctx := context.Background()
	tmp := t.TempDir()
	build := exec.Command("go", "build", "-trimpath", "-o", filepath.Join(tmp, "fakeserver"), "../../testutil/fakeserver")

	build.Env = append(os.Environ(), "CGO_ENABLED=0", "GOOS=linux", "GOARCH="+runtime.GOARCH)
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build: %v\n%s", err, out)
	}

	bin, _ := os.ReadFile(filepath.Join(tmp, "fakeserver"))

	up, err := testup.Start(tmp)
	if err != nil {
		t.Fatal(err)
	}
	defer up.Close()

	secret := fmt.Sprintf("fake-secret-%d", time.Now().UnixNano())
	t.Setenv("LB_VMTEST_SECRET", secret)

	env := "mcp-vmt"
	ports := fmt.Sprintf("%d-%d", up.TLSPort, up.BadPort)
	tlsCfg := &msb.TLS{UpstreamCACerts: []string{up.CAFile}, InterceptedPorts: []uint16{uint16(up.TLSPort), uint16(up.BadPort)}}
	sec := func(sendTo string) map[string]config.Secret {
		return map[string]config.Secret{"FAKE_TOKEN": {From: config.Source{Env: "LB_VMTEST_SECRET"}, SendTo: []string{sendTo}}}
	}
	mk := func(port int, cmd, sendTo string) config.MCPServer {
		return config.MCPServer{
			Image: config.Image{Ref: "alpine:3.21"}, Port: port, Path: "/mcp", Command: cmd,
			Workload: config.Workload{Secrets: sec(sendTo), Resources: config.Resources{CPUs: 1, Memory: "512M"}},
		}
	}

	dir, err := os.MkdirTemp("/tmp", "lbv") // a socket path is short
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() { _ = os.RemoveAll(dir) })

	spec := &config.Spec{Name: env}
	// The IP rule opens the gateway: only the secret policy can refuse it.
	spec.AllowOutbound = []string{testup.Allowed, "host:" + ports}

	s := NewService(state.Dir(dir), spec, nil, nil)
	s.tls = tlsCfg

	routes, err := s.Start(ctx)
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(s.Close)

	// The servers are added after Start: the binary must be in the MicroVM
	// before a process starts.
	spec.Toolset.MCP.Servers = map[string]config.MCPServer{
		"fh": mk(3001, fakeBin+" http 0.0.0.0:3001", testup.Allowed),
		"fs": mk(0, fakeBin+" stdio", testup.Allowed),
		// The upstream is open in the network, but not in "sendTo" of this secret.
		"fx": mk(0, fakeBin+" stdio", "example.org"),
	}

	vms := map[string]*vmServer{}

	for name := range spec.Toolset.MCP.Servers {
		srv, err := s.newServer(ctx, name, spec.AllowOutbound)
		if err != nil {
			t.Fatal(err)
		}

		s.servers[name], vms[name] = srv, srv.vm

		sb, err := srv.vm.sandbox(ctx)
		if err != nil {
			t.Fatal(err)
		}

		if err := sb.WriteFile(ctx, fakeBin, bin); err != nil {
			t.Fatal(err)
		}

		if _, err := sb.Exec(ctx, "chmod", []string{"755", fakeBin}, 0); err != nil {
			t.Fatal(err)
		}
	}

	fh, fs, fx := vms["fh"], vms["fs"], vms["fx"]

	gw := gateway(t, fs)
	up.SetOther(gw)

	s.wg.Go(func() { s.runHTTP(s.servers["fh"]) })

	// open connects as lbguest does.
	open := func(name string) (net.Conn, error) {
		c, err := net.Dial("unix", routes[0].HostSocket)
		if err == nil {
			_, err = io.WriteString(c, name+"\n")
		}

		return c, err
	}
	sessions := map[string]*mcp.ClientSession{}

	for name := range spec.Toolset.MCP.Servers {
		var tr mcp.Transport

		if name == "fh" {
			tr = &mcp.StreamableClientTransport{Endpoint: "http://fh/mcp", HTTPClient: &http.Client{Transport: &http.Transport{
				DialContext: func(context.Context, string, string) (net.Conn, error) { return open("fh") },
			}}}
		} else {
			c, err := open(name)
			if err != nil {
				t.Fatal(err)
			}

			tr = &mcp.IOTransport{Reader: c, Writer: c}
		}

		var cs *mcp.ClientSession

		for range 300 { // the HTTP server needs a moment to listen
			if cs, err = mcp.NewClient(&mcp.Implementation{Name: "t", Version: "0"}, nil).Connect(ctx, tr, nil); err == nil || name != "fh" {
				break
			}

			time.Sleep(200 * time.Millisecond)
		}

		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}

		t.Cleanup(func() { _ = cs.Close() })

		sessions[name] = cs
	}

	call := func(server, tool string, args map[string]any) string {
		res, err := sessions[server].CallTool(ctx, &mcp.CallToolParams{Name: tool, Arguments: args})
		if err != nil {
			t.Fatal(err)
		}

		return res.Content[0].(*mcp.TextContent).Text
	}
	for _, srv := range []string{"fh", "fs"} {
		// The process holds the placeholder.
		if tok := call(srv, "token", nil); !strings.Contains(tok, "LB_PH_FAKE_TOKEN") || strings.Contains(tok, secret) {
			t.Errorf("%s: env of the server: %q", srv, tok)
		}
		// The allowed host gets the real value in the header.
		u := fmt.Sprintf("https://%s:%d/ok", testup.Allowed, up.TLSPort)
		if out := call(srv, "fetch", map[string]any{"url": u}); !strings.Contains(out, "status=200") {
			t.Errorf("%s: fetch allowed: %s", srv, out)
		}
		// Another name of the same upstream: msb refuses, nothing arrives.
		u = fmt.Sprintf("https://%s:%d/ok", gw, up.TLSPort)
		out := call(srv, "fetch", map[string]any{"url": u})
		t.Logf("%s: fetch the gateway IP: %s", srv, out)

		if strings.Contains(out, "status=200") {
			t.Errorf("%s: fetch other host worked: %s", srv, out)
		}
	}
	// msb refuses the placeholder to a host that is not in "sendTo": 403.
	if out := call("fx", "fetch", map[string]any{"url": fmt.Sprintf("https://%s:%d/ok", testup.Allowed, up.TLSPort)}); !strings.Contains(out, "secret_policy_denied") {
		t.Errorf("fx: host outside sendTo: %s", out)
	}

	if got := len(up.Seen(testup.Allowed, "Bearer "+secret)); got != 2 {
		t.Errorf("the allowed host got the real value %d times, want 2", got)
	}

	if got := len(up.To(gw, "/")) + len(up.Seen(gw, "LB_PH_FAKE_TOKEN")); got != 0 {
		t.Errorf("the other host got %d requests", got)
	}

	if got := len(up.Seen(testup.Allowed, "LB_PH_FAKE_TOKEN")); got != 0 {
		t.Errorf("the placeholder reached the upstream %d times", got)
	}

	// The real value is nowhere in the MicroVMs. The pattern does not match its
	// own command line: "[f]ake-secret-1" does not match "[f]ake-secret-1".
	pat := "'[" + secret[:1] + "]" + secret[1:] + "'"

	for _, v := range []*vmServer{fh, fs, fx} {
		sb, _ := v.sandbox(ctx)

		o, err := sb.Exec(ctx, "sh", []string{"-c", "cat /proc/*/environ /proc/*/cmdline 2>/dev/null | grep -c " + pat + "; grep -rIl --exclude-dir=proc --exclude-dir=sys " + pat + " / 2>/dev/null | wc -l"}, 0)
		if err != nil {
			t.Fatal(err)
		}

		if out := strings.Fields(o.Stdout); len(out) != 2 || out[0] != "0" || out[1] != "0" {
			t.Errorf("%s: the value is in the MicroVM: %q", v.name, o.Stdout)
		}
	}
	// ... and not in the state of msb on the Host.
	home, _ := os.UserHomeDir()
	sandboxes := msbSandboxes(filepath.Join(home, ".microsandbox"))

	out, _ := exec.Command("grep", "-rl", "--exclude-dir=cache", "--exclude-dir=layers", secret, filepath.Join(home, ".microsandbox", "db"), filepath.Join(sandboxes, env+"-mcp-fh"), filepath.Join(sandboxes, env+"-mcp-fs")).CombinedOutput()
	if strings.TrimSpace(string(out)) != "" {
		t.Errorf("the value is in the state of msb: %s", out)
	}

	// The sandbox: same code path (sandbox.Secrets), a probe instead of a server.
	sbx := sandboxVM(t, ctx, env+"-sbx", bin, up, tlsCfg, ports)
	if o, _ := sbx.Exec(ctx, "sh", []string{"-c", "echo $FAKE_TOKEN"}, 0); strings.TrimSpace(o.Stdout) != "LB_PH_FAKE_TOKEN" {
		t.Errorf("sandbox env: %q", o.Stdout)
	}

	o, err := sbx.Exec(ctx, fakeBin, []string{"probe", fmt.Sprintf("https://%s:%d/ok", testup.Allowed, up.TLSPort)}, 0)
	if err != nil || !strings.Contains(o.Stdout, "status=200") {
		t.Errorf("sandbox probe: %v %q", err, o.Stdout)
	}

	o, _ = sbx.Exec(ctx, fakeBin, []string{"probe", fmt.Sprintf("https://%s:%d/ok", gw, up.TLSPort)}, 0)
	t.Logf("sandbox probe, gateway IP: %q", o.Stdout)

	if strings.Contains(o.Stdout, "status=200") {
		t.Errorf("sandbox probe, other host: %q", o.Stdout)
	}

	if got := len(up.Seen(testup.Allowed, "Bearer "+secret)); got != 3 {
		t.Errorf("after the sandbox, the allowed host got the real value %d times, want 3", got)
	}

	o, _ = sbx.Exec(ctx, "sh", []string{"-c", "cat /proc/*/environ /proc/*/cmdline 2>/dev/null | grep -c " + pat}, 0)
	if strings.TrimSpace(o.Stdout) != "0" {
		t.Errorf("the value is in the sandbox: %q", o.Stdout)
	}
}

// oneShot is a server that answers one call, then ends. With "orphan", it
// leaves a child that keeps its output open; with "detached", the child is in
// its own session, out of reach of the kill of the process.
const oneShot = `#!/bin/sh
read -r line
echo "answer: $line"
if [ "$1" = orphan ]; then sleep 300 & fi
if [ "$1" = detached ]; then setsid sleep 300 & fi
`

// A server that ends after its first call: with an output kept open, msb can
// send no end of the process, and only the time limit of the Daemon ends it.
func TestVMOneShot(t *testing.T) {
	ctx := context.Background()

	dir, err := os.MkdirTemp("/tmp", "lbv") // a socket path is short
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() { _ = os.RemoveAll(dir) })

	spec := &config.Spec{Name: "mcp-vmt1"}
	s := NewService(state.Dir(dir), spec, nil, nil)

	routes, err := s.Start(ctx)
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(s.Close)

	spec.Toolset.MCP.Servers = map[string]config.MCPServer{}
	for _, name := range []string{"clean", "orphan", "detached"} {
		spec.Toolset.MCP.Servers[name] = config.MCPServer{
			Image: config.Image{Ref: "alpine:3.21"}, Command: "/usr/local/bin/oneshot " + name,
			Workload: config.Workload{Resources: config.Resources{CPUs: 1, Memory: "512M"}},
		}

		srv, err := s.newServer(ctx, name, nil)
		if err != nil {
			t.Fatal(err)
		}

		s.servers[name] = srv

		sb, err := srv.vm.sandbox(ctx)
		if err != nil {
			t.Fatal(err)
		}

		if err := sb.WriteFile(ctx, "/usr/local/bin/oneshot", []byte(oneShot)); err != nil {
			t.Fatal(err)
		}

		if _, err := sb.Exec(ctx, "chmod", []string{"755", "/usr/local/bin/oneshot"}, 0); err != nil {
			t.Fatal(err)
		}
	}

	call := func(name string) (*net.UnixConn, *bufio.Reader) {
		c, err := net.Dial("unix", routes[0].HostSocket)
		if err != nil {
			t.Fatal(err)
		}

		t.Cleanup(func() { _ = c.Close() })

		_ = c.SetDeadline(time.Now().Add(time.Minute))

		if _, err := io.WriteString(c, name+"\nfirst\n"); err != nil {
			t.Fatal(err)
		}

		r := bufio.NewReader(c)
		if line, err := r.ReadString('\n'); line != "answer: first\n" {
			t.Fatalf("%s: %q, %v", name, line, err)
		}

		return c.(*net.UnixConn), r
	}
	// ended waits for the end of the stream and of the process of name.
	ended := func(name string, r *bufio.Reader, limit time.Duration) {
		began := time.Now()

		if _, err := r.ReadByte(); err != io.EOF {
			t.Fatalf("%s: the stream did not end: %v", name, err)
		}

		if d := time.Since(began); d > limit {
			t.Errorf("%s: the stream ended after %s", name, d)
		}

		for range 100 {
			for _, h := range s.Report().Servers {
				if h.Name == name && h.Processes == 0 {
					t.Logf("%s: ended after %s", name, time.Since(began))

					return
				}
			}

			time.Sleep(100 * time.Millisecond)
		}

		t.Fatalf("%s: the process stays: %+v", name, s.Report().Servers)
	}

	// The server ends by itself: the client sees it, and does nothing.
	_, r := call("clean")
	ended("clean", r, 5*time.Second)
	// A second connection starts a new process.
	_, r = call("clean")
	ended("clean", r, 5*time.Second)

	// The output stays open: the client sees no end while it keeps its input,
	// as with a local server. The end of its input ends the process.
	for _, name := range []string{"orphan", "detached"} {
		c, r := call(name)

		_ = c.SetReadDeadline(time.Now().Add(2 * grace))

		if _, err := r.ReadByte(); !errors.Is(err, os.ErrDeadlineExceeded) {
			t.Logf("%s: the stream ended with the input still open: %v", name, err)
		}

		_ = c.SetReadDeadline(time.Now().Add(time.Minute))

		if err := c.CloseWrite(); err != nil {
			t.Fatal(err)
		}

		ended(name, bufio.NewReader(c), 3*grace)

		sb, err := s.servers[name].vm.sandbox(ctx)
		if err != nil {
			t.Fatal(err)
		}

		o, err := sb.Exec(ctx, "sh", []string{"-c", "ps | grep -c '[s]leep 300'"}, 0)
		if err != nil {
			t.Fatal(err)
		}

		t.Logf("%s: children left in the MicroVM: %s", name, strings.TrimSpace(o.Stdout))
	}

	// Close does not block on a connection that is still open.
	call("detached")

	began := time.Now()

	s.Close()

	if d := time.Since(began); d > 4*grace {
		t.Errorf("Close took %s", d)
	}

	t.Logf("Close with an open connection: %s", time.Since(began))
}

// msbSandboxes is the folder of the sandboxes of msb: its config.json can move
// it out of dir.
func msbSandboxes(dir string) string {
	var c struct {
		Paths struct{ Sandboxes string }
	}

	if b, err := os.ReadFile(filepath.Join(dir, "config.json")); err == nil && json.Unmarshal(b, &c) == nil && c.Paths.Sandboxes != "" {
		return c.Paths.Sandboxes
	}

	return filepath.Join(dir, "sandboxes")
}

func gateway(t *testing.T, v *vmServer) string {
	t.Helper()

	sb, _ := v.sandbox(context.Background())

	o, err := sb.Exec(context.Background(), "sh", []string{"-c", "awk '$2==\"00000000\"{print $3}' /proc/net/route"}, 0)
	if err != nil {
		t.Fatal(err)
	}

	var n uint32
	fmt.Sscanf(strings.TrimSpace(o.Stdout), "%X", &n)

	return fmt.Sprintf("%d.%d.%d.%d", byte(n), byte(n>>8), byte(n>>16), byte(n>>24))
}

func sandboxVM(t *testing.T, ctx context.Context, name string, bin []byte, up *testup.Upstream, tlsCfg *msb.TLS, ports string) *msb.Sandbox {
	t.Helper()

	sec, err := sandbox.Secrets(map[string]config.Secret{"FAKE_TOKEN": {From: config.Source{Env: "LB_VMTEST_SECRET"}, SendTo: []string{testup.Allowed}}}, nil)
	if err != nil {
		t.Fatal(err)
	}

	remove(ctx, name)

	sb, err := msb.Create(ctx, name, msb.Config{
		Image:       "alpine:3.21",
		MemoryMiB:   512,
		MaxDuration: time.Hour,
		Network:     &msb.Network{Allow: []string{testup.Allowed, "host:" + ports}, TLS: tlsCfg, HasDenyResponse: true},
		Secrets:     sec,
	})
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() { remove(context.Background(), name) })

	if err := sb.WriteFile(ctx, fakeBin, bin); err != nil {
		t.Fatal(err)
	}

	sb.Exec(ctx, "chmod", []string{"755", fakeBin}, 0) //nolint:errcheck // checked by the next exec

	return sb
}

//go:build vm

// Real MicroVMs: `mise run test:mcp-vm` (go test -tags vm -run VM ./internal/mcp).
// Two servers (HTTP and stdio) of the fake server, a fake secret, and an
// upstream on the Host that records what it receives.

package mcp

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	ms "github.com/superradcompany/microsandbox/sdk/go"

	"la-boiste/internal/config"
	"la-boiste/internal/daemon"
	"la-boiste/internal/netrule"
	"la-boiste/internal/runtime/state"
	"la-boiste/internal/secrets"
	"la-boiste/internal/testutil/testup"
)

const fakeBin = "/usr/local/bin/fakeserver"

func TestVM(t *testing.T) {
	ctx := context.Background()
	tmp := t.TempDir()
	build := exec.Command("go", "build", "-trimpath", "-o", filepath.Join(tmp, "fakeserver"), "../testutil/fakeserver")
	build.Env = append(os.Environ(), "CGO_ENABLED=0", "GOOS=linux", "GOARCH=arm64")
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
	tlsCfg := &ms.TLSConfig{UpstreamCACerts: []string{up.CAFile}, InterceptedPorts: []uint16{uint16(up.TLSPort), uint16(up.BadPort)}}
	mk := func(name string, port int, cmd string) *vmServer {
		return &vmServer{dir: state.Dir(tmp), env: env, name: name, log: slog.Default(), tls: tlsCfg,
			root: []string{testup.Allowed, "host:" + ports}, // the IP rule opens the gateway: only the secret policy can refuse it
			cfg: config.MCPServer{
				Image: config.Image{Ref: "alpine:3.21"}, Port: port, Path: "/mcp", Command: cmd,
				Workload: config.Workload{
					Secrets:   map[string]config.Secret{"FAKE_TOKEN": {From: config.Source{Env: "LB_VMTEST_SECRET"}, SendTo: []string{testup.Allowed}}},
					Resources: config.Resources{CPUs: 1, Memory: "512M"},
				}}}
	}
	fh := mk("fh", 3001, fakeBin+" http 0.0.0.0:3001")
	fh.hostPort, _ = daemon.FreePort()
	fs := mk("fs", 0, fakeBin+" stdio")
	// The upstream is open in the network, but not in "sendTo" of this secret.
	fx := mk("fx", 0, fakeBin+" stdio")
	fx.cfg.Secrets = map[string]config.Secret{"FAKE_TOKEN": {From: config.Source{Env: "LB_VMTEST_SECRET"}, SendTo: []string{"example.org"}}}
	for _, v := range []*vmServer{fh, fs, fx} {
		remove(ctx, v.vmName())
		t.Cleanup(func() { v.close(context.Background()) })
		sb, err := v.sandbox(ctx)
		if err != nil {
			t.Fatal(err)
		}
		if err := sb.FS().Write(ctx, fakeBin, bin); err != nil {
			t.Fatal(err)
		}
		if _, err := sb.Exec(ctx, "chmod", []string{"755", fakeBin}); err != nil {
			t.Fatal(err)
		}
	}
	gw := gateway(t, fs)
	up.SetOther(gw)

	a, err := NewAggregator(Options{Log: slog.New(slog.NewTextHandler(os.Stderr, nil))},
		&Server{Name: "fh", Mode: Shared, Runner: fh, Endpoint: fh.endpoint()},
		&Server{Name: "fs", Mode: PerClient, Runner: fs}, &Server{Name: "fx", Mode: PerClient, Runner: fx})
	if err != nil {
		t.Fatal(err)
	}
	ln, _ := net.Listen("tcp", "127.0.0.1:0")
	a.Serve(ln)
	defer a.Close()
	if err := a.WaitUp(0, 60*time.Second); err != nil {
		t.Fatal(err)
	}
	cs, err := mcp.NewClient(&mcp.Implementation{Name: "t", Version: "0"}, nil).Connect(ctx,
		&mcp.StreamableClientTransport{Endpoint: "http://" + ln.Addr().String() + "/mcp"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer cs.Close()
	r := &rig{agg: a}
	waitFor(t, "tools of both servers", func() bool { n := toolNames(t, cs); return n["fh_fetch"] && n["fs_fetch"] && n["fx_fetch"] })

	call := func(tool string, args map[string]any) string {
		res, err := cs.CallTool(ctx, &mcp.CallToolParams{Name: tool, Arguments: args})
		if err != nil {
			t.Fatal(err)
		}
		return res.Content[0].(*mcp.TextContent).Text
	}
	_ = r
	for _, srv := range []string{"fh", "fs"} {
		// The process holds the placeholder.
		if tok := call(srv+"_token", nil); !strings.Contains(tok, "LB_PH_FAKE_TOKEN") || strings.Contains(tok, secret) {
			t.Errorf("%s: env of the server: %q", srv, tok)
		}
		// The allowed host gets the real value in the header.
		u := fmt.Sprintf("https://%s:%d/ok", testup.Allowed, up.TLSPort)
		if out := call(srv+"_fetch", map[string]any{"url": u}); !strings.Contains(out, "status=200") {
			t.Errorf("%s: fetch allowed: %s", srv, out)
		}
		// Another name of the same upstream: msb refuses, nothing arrives.
		u = fmt.Sprintf("https://%s:%d/ok", gw, up.TLSPort)
		out := call(srv+"_fetch", map[string]any{"url": u})
		t.Logf("%s: fetch the gateway IP: %s", srv, out)
		if strings.Contains(out, "status=200") {
			t.Errorf("%s: fetch other host worked: %s", srv, out)
		}
	}
	// msb refuses the placeholder to a host that is not in "sendTo": 403.
	if out := call("fx_fetch", map[string]any{"url": fmt.Sprintf("https://%s:%d/ok", testup.Allowed, up.TLSPort)}); !strings.Contains(out, "secret_policy_denied") {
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
		o, err := sb.Exec(ctx, "sh", []string{"-c", "cat /proc/*/environ /proc/*/cmdline 2>/dev/null | grep -c " + pat + "; grep -rIl --exclude-dir=proc --exclude-dir=sys " + pat + " / 2>/dev/null | wc -l"})
		if err != nil {
			t.Fatal(err)
		}
		if out := strings.Fields(o.Stdout()); len(out) != 2 || out[0] != "0" || out[1] != "0" {
			t.Errorf("%s: the value is in the MicroVM: %q", v.name, o.Stdout())
		}
	}
	// ... and not in the state of msb on the Host.
	home, _ := os.UserHomeDir()
	out, _ := exec.Command("grep", "-rl", "--exclude-dir=cache", "--exclude-dir=layers", secret, filepath.Join(home, ".microsandbox", "db"), filepath.Join(home, ".microsandbox", "sandboxes", env+"-mcp-fh"), filepath.Join(home, ".microsandbox", "sandboxes", env+"-mcp-fs")).CombinedOutput()
	if strings.TrimSpace(string(out)) != "" {
		t.Errorf("the value is in the state of msb: %s", out)
	}

	// The sandbox: same code path (secrets.Entries), a probe instead of a server.
	sbx := sandboxVM(t, ctx, env+"-sbx", bin, up, tlsCfg, ports)
	if o, _ := sbx.Exec(ctx, "sh", []string{"-c", "echo $FAKE_TOKEN"}); strings.TrimSpace(o.Stdout()) != "LB_PH_FAKE_TOKEN" {
		t.Errorf("sandbox env: %q", o.Stdout())
	}
	o, err := sbx.Exec(ctx, fakeBin, []string{"probe", fmt.Sprintf("https://%s:%d/ok", testup.Allowed, up.TLSPort)})
	if err != nil || !strings.Contains(o.Stdout(), "status=200") {
		t.Errorf("sandbox probe: %v %q", err, o.Stdout())
	}
	o, _ = sbx.Exec(ctx, fakeBin, []string{"probe", fmt.Sprintf("https://%s:%d/ok", gw, up.TLSPort)})
	t.Logf("sandbox probe, gateway IP: %q", o.Stdout())
	if strings.Contains(o.Stdout(), "status=200") {
		t.Errorf("sandbox probe, other host: %q", o.Stdout())
	}
	if got := len(up.Seen(testup.Allowed, "Bearer "+secret)); got != 3 {
		t.Errorf("after the sandbox, the allowed host got the real value %d times, want 3", got)
	}
	o, _ = sbx.Exec(ctx, "sh", []string{"-c", "cat /proc/*/environ /proc/*/cmdline 2>/dev/null | grep -c " + pat})
	if strings.TrimSpace(o.Stdout()) != "0" {
		t.Errorf("the value is in the sandbox: %q", o.Stdout())
	}
}

func gateway(t *testing.T, v *vmServer) string {
	sb, _ := v.sandbox(context.Background())
	o, err := sb.Exec(context.Background(), "sh", []string{"-c", "awk '$2==\"00000000\"{print $3}' /proc/net/route"})
	if err != nil {
		t.Fatal(err)
	}
	var n uint32
	fmt.Sscanf(strings.TrimSpace(o.Stdout()), "%X", &n)
	return fmt.Sprintf("%d.%d.%d.%d", byte(n), byte(n>>8), byte(n>>16), byte(n>>24))
}

func sandboxVM(t *testing.T, ctx context.Context, name string, bin []byte, up *testup.Upstream, tlsCfg *ms.TLSConfig, ports string) *ms.Sandbox {
	entries, err := secrets.Entries(map[string]config.Secret{"FAKE_TOKEN": {From: config.Source{Env: "LB_VMTEST_SECRET"}, SendTo: []string{testup.Allowed}}}, nil)
	if err != nil {
		t.Fatal(err)
	}
	remove(ctx, name)
	sb, err := ms.CreateSandbox(ctx, name, ms.WithImage("alpine:3.21"), ms.WithRegistryAnonymous(), ms.WithMemory(512), ms.WithMaxDuration(time.Hour),
		ms.WithNetwork(&ms.NetworkConfig{DefaultEgress: ms.PolicyActionDeny, TLS: tlsCfg, Rules: netrule.Rules([]string{testup.Allowed, "host:" + ports})}),
		ms.WithSecrets(entries...))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { remove(context.Background(), name) })
	if err := sb.FS().Write(ctx, fakeBin, bin); err != nil {
		t.Fatal(err)
	}
	sb.Exec(ctx, "chmod", []string{"755", fakeBin}) //nolint:errcheck // checked by the next exec
	return sb
}

var _ io.Writer

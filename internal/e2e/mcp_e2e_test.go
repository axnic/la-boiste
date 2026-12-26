//go:build e2e

package e2e

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
)

const mcpEnv = "e2e-mcp"

// mcpBoistefile has three MCP servers: the fake server of the VM tests in its
// MicroVM, and two Host servers. "echo" gives back its input (stdio), and "web"
// stands for an HTTP server.
const mcpBoistefile = `package lb

name: "` + mcpEnv + `"
sandbox: {
	image: from: "alpine:3.21"
	resources: {cpus: 1, memory: "512M"}
}
toolset: mcp: servers: {
	fake: {
		image: from: dockerfile: {path: "./fake/Dockerfile", context: "./fake"}
		command: "/usr/local/bin/fakeserver stdio"
	}
	echo: command: "cat"
	web: {
		transport: "streamable-http"
		command:   "python3 -m http.server 18931 --bind 127.0.0.1"
		port:      18931
	}
}
`

// TestMCPStatus: the sandbox reaches each MCP server with lbguest, status shows
// them, and they stop with the environment.
func TestMCPStatus(t *testing.T) {
	if _, err := exec.LookPath("msb"); err != nil {
		t.Skip("msb is not installed")
	}

	root, err := filepath.Abs("../..")
	if err != nil {
		t.Fatal(err)
	}

	tmp, dir := t.TempDir(), t.TempDir()
	bin := filepath.Join(tmp, "la-boiste")

	if err := os.Mkdir(filepath.Join(dir, "fake"), 0o700); err != nil {
		t.Fatal(err)
	}

	for _, b := range []struct {
		out, pkg string
		env      []string
	}{
		{bin, "./cmd/la-boiste", nil},
		{filepath.Join(dir, "fake", "fakeserver"), "./internal/testutil/fakeserver", []string{"CGO_ENABLED=0", "GOOS=linux", "GOARCH=arm64"}},
	} {
		build := exec.Command("go", "build", "-trimpath", "-o", b.out, b.pkg)
		build.Dir, build.Env = root, append(os.Environ(), b.env...)

		if out, err := build.CombinedOutput(); err != nil {
			t.Fatalf("build %s: %v\n%s", b.pkg, err, out)
		}
	}

	files := map[string]string{
		"Boistefile.cue":  mcpBoistefile,
		"fake/Dockerfile": "FROM alpine:3.21\nCOPY fakeserver /usr/local/bin/fakeserver\n",
	}
	for name, text := range files {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
	}

	c := cli{t: t, bin: bin, dir: dir}

	t.Cleanup(func() {
		c.run("stop")
		c.run("remove")
	})

	// Two validations: the commands first, then the builds (an image can read
	// the output of a command).
	out, code := c.run("start")
	if code != 3 {
		t.Fatalf("start with no ID: exit %d\n%s", code, out)
	}

	c.approve(append([]string{"start"}, allowFlag.FindAllString(out, -1)...)...)

	waitRunning(t, c)

	inSandbox := func(script string) string { return c.mustRun("ssh", "--", "sh", "-c", script) }

	want(t, inSandbox("lbguest mcp list"), "lbguest mcp connect echo")
	want(t, inSandbox("cat /etc/la-boiste/mcp.json"), "http://127.0.0.1:18931/mcp")
	// The end of the input reaches the process on the Host, which then ends.
	want(t, inSandbox("echo ping-host | timeout 20 lbguest mcp connect echo"), "ping-host")
	want(t, inSandbox("wget -qO- http://127.0.0.1:18931/"), "Boistefile.cue")

	initialize := `{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-06-18","capabilities":{},"clientInfo":{"name":"t","version":"0"}}}`
	want(t, inSandbox("(echo '"+initialize+"'; sleep 5) | timeout 60 lbguest mcp connect fake"), `"fakeserver"`)

	wantLine(t, c.mustRun("status"),
		`running, up .*, up to date`,
		`✓ Service\s+mcp\s+running\s+3 server\(s\)`,
		`✓ Sandbox\s+running\s+ready`,
		`✓ Image\s+mcp-fake\s+up to date`,
		`✓ Image\s+sandbox\s+pulled\s+alpine:3.21`,
		`– MCP\s+echo\s+idle\s+Host`,
		`– MCP\s+fake\s+idle\s+MicroVM running`,
		`✓ MCP\s+web\s+running\s+Host`)

	c.mustRun("stop")

	if out, err := exec.Command("pgrep", "-f", "http.server 18931").Output(); err == nil {
		t.Errorf("the Host server still runs: %s", out)
	}

	wantLine(t, c.mustRun("status"), `– Service\s+mcp\s+not running`, `– MCP\s+fake\s+not running`)
}

// waitRunning waits until the HTTP server runs and the MicroVM of "fake" is
// up: both start after the Daemon is ready.
func waitRunning(t *testing.T, c cli) {
	t.Helper()

	var s struct {
		MCPServers []struct{ Name, MicroVM, State string } `json:"mcpServers"`
	}

	for end := time.Now().Add(2 * time.Minute); time.Now().Before(end); time.Sleep(time.Second) {
		if err := json.Unmarshal([]byte(c.mustRun("status", "--format", "json")), &s); err != nil {
			t.Fatal(err)
		}

		// by name: echo, fake, web
		if len(s.MCPServers) == 3 && s.MCPServers[1].MicroVM == "running" && s.MCPServers[2].State == "up" {
			return
		}
	}

	t.Fatalf("the servers do not run: %+v", s.MCPServers)
}

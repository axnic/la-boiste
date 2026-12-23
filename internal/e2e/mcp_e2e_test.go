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

// mcpBoistefile has one stdio MCP server, the fake server of the VM tests,
// shared, so that the aggregator connects to it at start.
const mcpBoistefile = `package lb

name: "` + mcpEnv + `"
sandbox: {
	image: from: "alpine:3.21"
	resources: {cpus: 1, memory: "512M"}
}
toolset: mcp: servers: fake: {
	transport: "stdio"
	image: from: dockerfile: {path: "./fake/Dockerfile", context: "./fake"}
	sessions: "shared"
	command:  "/usr/local/bin/fakeserver stdio"
}
`

// TestMCPStatus: status shows the services of the Daemon and the MCP server,
// connected while the environment runs, not running once it stops.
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

	c.approve("start")

	waitConnected(t, c)
	wantLine(t, c.mustRun("status"),
		`running, up .*, up to date`,
		`✓ Service\s+mcp\s+running\s+http://127.0.0.1:4483/mcp`,
		`✓ Sandbox\s+running\s+ready`,
		`✓ Image\s+mcp-fake\s+up to date`,
		`✓ Image\s+sandbox\s+pulled\s+alpine:3.21`,
		`✓ MCP\s+fake\s+connected\s+MicroVM running`)

	c.mustRun("stop")
	wantLine(t, c.mustRun("status"), `– Service\s+mcp\s+not running`, `– MCP\s+fake\s+not running`)
}

// waitConnected waits until the aggregator is connected to the server "fake":
// its MicroVM starts after the Daemon is ready.
func waitConnected(t *testing.T, c cli) {
	t.Helper()

	var s struct {
		MCPServers []struct{ Name, MicroVM, Aggregator string } `json:"mcpServers"`
	}

	for end := time.Now().Add(2 * time.Minute); time.Now().Before(end); time.Sleep(time.Second) {
		if err := json.Unmarshal([]byte(c.mustRun("status", "--format", "json")), &s); err != nil {
			t.Fatal(err)
		}

		if len(s.MCPServers) == 1 && s.MCPServers[0].Aggregator == "up" && s.MCPServers[0].MicroVM == "running" {
			return
		}
	}

	t.Fatalf("the aggregator is not connected to the server: %+v", s.MCPServers)
}

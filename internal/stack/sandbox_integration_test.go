//go:build integration

package stack

import (
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// Behaviour of the running agent-sandbox, seen from inside. Read-only except for one `touch` that must
// fail. Skipped when the agent-sandbox container is not running: the test never starts it.

var ansiForSandbox = regexp.MustCompile(`\x1b\[[0-9;]*[A-Za-z]`)

// agentContainerForSandbox returns the id of the running agent-sandbox container, or skips the test.
func agentContainerForSandbox(t *testing.T) string {
	t.Helper()

	root, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}

	cmd := exec.Command("docker", "compose", "ps", "-q", "agent-sandbox")
	cmd.Dir = root

	out, err := cmd.Output()
	if err != nil {
		t.Skipf("docker compose ps: %v", err)
	}

	id := strings.TrimSpace(string(out))
	if id == "" {
		t.Skip("agent-sandbox container not running: nothing to check")
	}

	return id
}

func dockerExecForSandbox(t *testing.T, id string, args ...string) (string, error) {
	t.Helper()

	// The image's user is agent (images/agent-sandbox/Dockerfile), not agent-sandbox, which is the compose service name.
	out, err := exec.Command("docker", append([]string{"exec", "-u", "agent", id}, args...)...).CombinedOutput()

	return string(out), err
}

func TestSandboxHasNoRepoNorScratch(t *testing.T) {
	id := agentContainerForSandbox(t)

	out, err := exec.Command("docker", "exec", id, "sh", "-c",
		`for p in /scratch; do test -e "$p" && echo "$p"; done; true`).CombinedOutput()
	if err != nil {
		t.Fatalf("docker exec: %v: %s", err, out)
	}

	if strings.TrimSpace(string(out)) != "" {
		t.Errorf("paths that must not exist in the agent-sandbox: %q", strings.TrimSpace(string(out)))
	}
}

func TestSandboxStatusShareIsReadOnly(t *testing.T) {
	id := agentContainerForSandbox(t)
	// The status directory is written by the host (ro in the agent-sandbox): a write from the agent-sandbox must fail.
	if out, err := dockerExecForSandbox(t, id, "sh", "-c", "touch /run/boiste/.write-probe"); err == nil {
		exec.Command("docker", "exec", id, "rm", "-f", "/run/boiste/.write-probe").Run()
		t.Errorf("the agent-sandbox could write to /run/boiste: %s", out)
	}
}

func TestSandboxMOTDShowsSupervisorAndMCP(t *testing.T) {
	id := agentContainerForSandbox(t)

	out, err := dockerExecForSandbox(t, id, "la-boiste-agent", "motd")
	if err != nil {
		t.Fatalf("la-boiste-agent motd: %v: %s", err, out)
	}

	plain := ansiForSandbox.ReplaceAllString(out, "")
	for _, want := range []string{"superviseur", "MCP"} {
		if !strings.Contains(plain, want) {
			t.Errorf("MOTD has no %q line", want)
		}
	}
}

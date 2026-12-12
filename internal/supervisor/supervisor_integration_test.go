//go:build integration

package supervisor_test

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"github.com/axnic/boiste/internal/i18n"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/axnic/boiste/internal/rpc"
	"github.com/axnic/boiste/internal/supervisor"
	"github.com/axnic/boiste/internal/supervisor/client"
)

// imageEnv names the throwaway sshd image. Unset, the test skips: no local image has sshd.
const imageEnv = "BOISTE_HUBCHECK_IMAGE"

// portsOff lists the ports the test must never use: the live agent-sandbox's ssh, its vMCP and its boiste-agent.
var portsOff = map[int]bool{2222: true, 4483: true, 4484: true}

// cmdTimeout bounds each docker call; buildTimeout the go build; pollEvery the wait between two looks.
const (
	cmdTimeout   = 2 * time.Minute
	buildTimeout = 5 * time.Minute
	pollEvery    = 2 * time.Second
)

// run runs name with args under timeout and returns its trimmed stdout and stderr, and the error of the run: a non-zero
// exit is an error.
func run(timeout time.Duration, name string, args ...string) (string, string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	cmd := exec.CommandContext(ctx, name, args...)

	var stdout, stderr bytes.Buffer

	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	err := cmd.Run()

	return strings.TrimSpace(stdout.String()), strings.TrimSpace(stderr.String()), err
}

// roundWait covers one supervisor round (supervisor.RoundEvery: the supervisor cannot be asked to tick sooner) plus a margin.
const roundWait = supervisor.RoundEvery + 30*time.Second

// TestSupervisorDetached runs on a throwaway compose project: `wake` starts a detached supervisor, which serves its API on a socket
// and writes share/status, a second `supervisor ensure` starts nothing, and the supervisor exits when the agent-sandbox stops. The
// project name, the state, the HOME and the sshd port are all the test's own; the live agent-sandbox is never named.
func TestSupervisorDetached(t *testing.T) {
	image := os.Getenv(imageEnv)
	if image == "" {
		t.Skipf("set %s to a local image with sshd. None is available: nothing was run", imageEnv)
	}

	if strings.HasPrefix(image, "boiste") {
		t.Fatalf("%s=%s : image of the live agent-sandbox, refused", imageEnv, image)
	}

	requireDocker(t, image)

	realHome, err := os.UserHomeDir()
	if err != nil {
		t.Fatal(err)
	}

	repo := repoRoot(t)
	// Created by hand, not with t.TempDir: the teardown checks that the directory is gone, and it runs after the
	// test's own cleanups. The project name is unique to this run.
	root, err := os.MkdirTemp("", "boiste-sup-") //nolint:usetesting // t.TempDir is removed after the teardown below, which checks that the directory is gone
	if err != nil {
		t.Fatal(err)
	}

	project := "boiste-sup-" + randHex(t)
	t.Cleanup(func() { teardown(t, root, project) })

	bin := filepath.Join(root, "bin", "boiste")
	if err := os.MkdirAll(filepath.Dir(bin), 0o755); err != nil {
		t.Fatal(err)
	}

	buildBinary(t, repo, bin)

	state := filepath.Join(root, "state")
	mustMkdir(t, state, 0o700)
	sshPort := freePort(t)
	writeFile(t, filepath.Join(root, "compose.yaml"), composeFile(project, image, sshPort), 0o644)

	// A backend that answers the probe with 200, so the status has one healthy backend. A failing backend would make the
	// supervisor reach for the vMCP's own state: none is left to fail.
	backend := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"jsonrpc":"2.0","id":1,"result":{}}`))
	}))
	t.Cleanup(backend.Close)
	mcpJSON := fmt.Sprintf(`{"mcpServers":{"t5-backend":{"url":%q,"type":"http"}}}`, backend.URL+"/mcp")
	mcpPath := filepath.Join(root, "mcp.json")
	writeFile(t, mcpPath, mcpJSON, 0o600)

	// thv is searched under ~/.toolhive/bin. HOME is the test's own, with a stub thv, so the real ToolHive directory
	// is never looked at. The Docker CLI config stays the real one.
	home := filepath.Join(root, "home")
	mustMkdir(t, filepath.Join(home, ".toolhive", "bin"), 0o755)
	writeFile(t, filepath.Join(home, ".toolhive", "bin", "thv"), "#!/bin/sh\nexit 0\n", 0o755)

	t.Setenv("HOME", home)
	t.Setenv("DOCKER_CONFIG", filepath.Join(realHome, ".docker"))
	t.Setenv("BOISTE_ROOT", root)
	t.Setenv("BOISTE_STATE", state)
	t.Setenv("BOISTE_MCP_CONFIG", mcpPath)
	t.Setenv("COMPOSE_PROJECT_NAME", project)
	t.Setenv("BOISTE_INSIDE", "")
	// The detached supervisor keeps its cwd: keep it out of the repository.
	t.Chdir(root)

	mustCompose(t, root, project, "up", "-d", "agent-sandbox")

	if !agentRunning(t, root, project) {
		t.Fatalf("agent-sandbox is not running after compose up; logs:\n%s", composeLogs(root, project))
	}

	logPath := filepath.Join(state, "supervisor.log")
	started := time.Now()

	// 1. `wake` starts the supervisor detached: its socket answers, and the status lists the agent-sandbox running.
	runBin(t, bin, "wake")

	if !waitFor(15*time.Second, func() bool { _, err := client.Status(state); return err == nil }) {
		t.Fatalf("no supervisor on its socket after wake; supervisor.log:\n%s", readText(logPath))
	}

	checks, err := client.Status(state)
	if err != nil {
		t.Fatal(err)
	}

	if !hasCheck(checks, "agent-sandbox", rpc.Verdict_VERDICT_OK) {
		t.Errorf("status has no running agent-sandbox: %v", checks)
	}

	if !hasCheck(checks, "mcp t5-backend", rpc.Verdict_VERDICT_OK) {
		t.Errorf("status has no healthy backend t5-backend: %v", checks)
	}

	// 2. A second wake starts nothing: the socket answers as before, and the log has one start line.
	runBin(t, bin, "wake")

	if n := strings.Count(readText(logPath), "superviseur prêt"); n != 1 {
		t.Errorf("supervisor started %d times, want 1; supervisor.log:\n%s", n, readText(logPath))
	}

	// 3. The agent-sandbox stops by hand: the supervisor exits at its next round, and says so in supervisor.log.
	stopped := time.Now()

	mustCompose(t, root, project, "stop", "agent-sandbox")

	if !waitFor(roundWait, func() bool { _, err := client.Status(state); return err != nil }) {
		t.Fatalf("supervisor still answers %v after the agent-sandbox stopped; supervisor.log:\n%s", roundWait, readText(logPath))
	}

	t.Logf("supervisor exited %v after the agent-sandbox stopped (round %v, started %v ago)",
		time.Since(stopped).Round(time.Second), supervisor.RoundEvery, time.Since(started).Round(time.Second))

	if !strings.Contains(readText(logPath), "agent-sandbox : conteneur arrêté, le superviseur sort") {
		t.Errorf("supervisor.log has no exit line for the stopped agent-sandbox:\n%s", readText(logPath))
	}
}

// hasCheck reports whether checks holds name with verdict v.
func hasCheck(checks []*rpc.Check, name string, v rpc.Verdict) bool {
	for _, c := range checks {
		if c.GetName() == name && c.GetVerdict() == v {
			return true
		}
	}

	return false
}

// requireDocker skips the test when docker or the image is missing.
func requireDocker(t *testing.T, image string) {
	t.Helper()

	if _, _, err := run(cmdTimeout, "docker", "version", "--format", "{{.Server.Version}}"); err != nil {
		t.Skipf("docker not available: %v", err)
	}

	if _, _, err := run(cmdTimeout, "docker", "image", "inspect", image); err != nil {
		t.Skipf("image %s not available locally: %v", image, err)
	}
}

// teardown is the cleanup: stop the supervisor if it still answers, take the throwaway project down with its
// volumes, remove the files, then check that nothing is left.
func teardown(t *testing.T, root, project string) {
	t.Helper()

	// A supervisor still answering is stopped through its API: it stops the containers and ends.
	if _, err := client.Status(filepath.Join(root, "state")); err == nil {
		if err := client.Stop(i18n.Default(), filepath.Join(root, "state"), false); err != nil {
			t.Errorf("stop of the supervisor : %v", err)
		}
	}
	// No compose file yet means nothing was started: a failed build, say.
	if composePath := filepath.Join(root, "compose.yaml"); fileExists(composePath) {
		if _, errOut, err := run(cmdTimeout, "docker", "compose", "-p", project, "-f", composePath,
			"down", "-v", "--remove-orphans"); err != nil {
			t.Errorf("compose down of %s : %v: %s", project, err, errOut)
		}
	}

	if err := os.RemoveAll(root); err != nil {
		t.Errorf("remove %s : %v", root, err)
	}

	checkNothingLeft(t, project, root)
}

// checkNothingLeft looks for what the throwaway project could have left: containers, networks and volumes labelled
// with it, the root directory, and a live supervisor.
func checkNothingLeft(t *testing.T, project, root string) {
	t.Helper()

	label := "label=com.docker.compose.project=" + project
	for _, kind := range [][]string{{"ps", "-a", "-q"}, {"network", "ls", "-q"}, {"volume", "ls", "-q"}} {
		args := append(append([]string{}, kind...), "--filter", label)

		out, _, err := run(cmdTimeout, "docker", args...)
		if err != nil {
			t.Errorf("docker %s : %v", strings.Join(kind, " "), err)
		} else if out != "" {
			t.Errorf("docker %s left %s", strings.Join(kind, " "), out)
		}
	}

	if _, err := os.Stat(root); !os.IsNotExist(err) {
		t.Errorf("%s still exists (err %v)", root, err)
	}
}

// buildBinary builds cmd/boiste of repo into out. It runs before HOME is changed, so the module cache is found.
func buildBinary(t *testing.T, repo, out string) {
	t.Helper()

	if _, errOut, err := run(buildTimeout, "go", "-C", repo, "build", "-o", out, "./cmd/boiste"); err != nil {
		t.Fatalf("go build : %v: %s", err, errOut)
	}
}

// repoRoot returns the module root: the directory that holds go.mod.
func repoRoot(t *testing.T) string {
	t.Helper()

	out, errOut, err := run(cmdTimeout, "go", "list", "-m", "-f", "{{.Dir}}")
	if err != nil {
		t.Fatalf("go list -m : %v: %s", err, errOut)
	}

	return out
}

// runBin runs the built boiste with args and fails the test on a non-zero exit.
func runBin(t *testing.T, bin string, args ...string) {
	t.Helper()

	if _, errOut, err := run(cmdTimeout, bin, args...); err != nil {
		t.Fatalf("boiste %s : %v: %s", strings.Join(args, " "), err, errOut)
	}
}

// mustCompose runs docker compose on the throwaway project only: -p and -f are always given.
func mustCompose(t *testing.T, root, project string, args ...string) {
	t.Helper()

	full := append([]string{"compose", "-p", project, "-f", filepath.Join(root, "compose.yaml")}, args...)
	if _, errOut, err := run(cmdTimeout, "docker", full...); err != nil {
		t.Fatalf("docker compose %s : %v: %s", strings.Join(args, " "), err, errOut)
	}
}

// agentRunning reports whether the agent-sandbox service of the project has a running container.
func agentRunning(t *testing.T, root, project string) bool {
	t.Helper()

	id, _, err := run(cmdTimeout, "docker", "compose", "-p", project, "-f", filepath.Join(root, "compose.yaml"),
		"ps", "-q", "agent-sandbox")
	if err != nil || id == "" {
		return false
	}

	state, _, err := run(cmdTimeout, "docker", "inspect", "-f", "{{.State.Running}}", id)

	return err == nil && state == "true"
}

// composeLogs returns the logs of the project, for a failure message only.
func composeLogs(root, project string) string {
	out, errOut, _ := run(cmdTimeout, "docker", "compose", "-p", project, "-f", filepath.Join(root, "compose.yaml"),
		"logs", "--no-color")

	return out + errOut
}

// composeFile is the throwaway project: one agent-sandbox service from the sshd image, its ssh port on a free localhost port
// chosen by the test. pull_policy never: the image is local, and nothing is pulled or built.
func composeFile(project, image string, sshPort int) string {
	return fmt.Sprintf("name: %s\nservices:\n  agent-sandbox:\n    image: %s\n    pull_policy: never\n"+
		"    ports:\n      - \"127.0.0.1:%d:22\"\n", project, image, sshPort)
}

// freePort returns a free localhost port, never one of the live agent-sandbox's.
func freePort(t *testing.T) int {
	t.Helper()

	for {
		l, err := net.Listen("tcp", "127.0.0.1:0")
		if err != nil {
			t.Fatal(err)
		}

		addr, ok := l.Addr().(*net.TCPAddr)
		if !ok {
			t.Fatalf("listener address %v is not TCP", l.Addr())
		}

		port := addr.Port
		_ = l.Close()

		if !portsOff[port] {
			return port
		}
	}
}

// waitFor polls cond every pollEvery until it holds, for at most d. It reports whether cond held. With d 0 it looks
// once.
func waitFor(d time.Duration, cond func() bool) bool {
	deadline := time.Now().Add(d)

	for {
		if cond() {
			return true
		}

		if !time.Now().Before(deadline) {
			return false
		}

		time.Sleep(pollEvery)
	}
}

func fileExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

func readText(path string) string {
	b, err := os.ReadFile(path)
	if err != nil {
		return "(" + err.Error() + ")"
	}

	return string(b)
}

func writeFile(t *testing.T, path, text string, perm os.FileMode) {
	t.Helper()

	if err := os.WriteFile(path, []byte(text), perm); err != nil {
		t.Fatal(err)
	}
}

func mustMkdir(t *testing.T, path string, perm os.FileMode) {
	t.Helper()

	if err := os.MkdirAll(path, perm); err != nil {
		t.Fatal(err)
	}
}

func randHex(t *testing.T) string {
	t.Helper()

	b := make([]byte, 4)
	if _, err := rand.Read(b); err != nil {
		t.Fatal(err)
	}

	return hex.EncodeToString(b)
}

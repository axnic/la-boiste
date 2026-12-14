//go:build integration

package stack

import (
	"bytes"
	"context"
	"fmt"
	"github.com/axnic/la-boiste/internal/mcp"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"
)

// vmcpImage is the throwaway image. Never the tag of the running agent-sandbox (boiste-agents-*).
const vmcpImage = "boiste-spike-vmcp-p230"

// vmcpPort is the port of the CMD in images/vmcp/Dockerfile.
const vmcpPort = "4483"

// dockerTimeout bounds each docker call and each probe.
const dockerTimeout = 60 * time.Second

// requireVMCPImage skips the test when docker or the throwaway image is missing.
func requireVMCPImage(t *testing.T) {
	t.Helper()

	if _, err := dockerRun("version", "--format", "{{.Server.Version}}"); err != nil {
		t.Skipf("docker not available: %v", err)
	}

	if _, err := dockerRun("image", "inspect", vmcpImage); err != nil {
		t.Skipf("image %s not available: %v", vmcpImage, err)
	}
}

// newNetwork creates a user-defined internal network (no route out of it, no published port) and removes it in
// t.Cleanup. The containers on it are removed first, since cleanups run last-in first-out.
func newNetwork(t *testing.T) string {
	t.Helper()
	name := containerName(t, "net")
	docker(t, "network", "create", "--internal", name)
	t.Cleanup(func() { _, _ = dockerRun("network", "rm", name) })

	return name
}

// containerName returns a unique name for a test resource. The prefix is never la-boiste.
func containerName(t *testing.T, role string) string {
	t.Helper()
	return "boiste-vmcpcheck-" + role + "-" + strconv.FormatInt(time.Now().UnixNano(), 36)
}

// mustGenerate returns the vmcp.yaml text that mcp.GenerateVMCP produces for entries.
func mustGenerate(t *testing.T, entries []mcp.Entry) string {
	t.Helper()

	cfg, _, err := mcp.GenerateVMCP(entries)
	if err != nil {
		t.Fatalf("GenerateVMCP: %v", err)
	}

	return cfg
}

// startVMCP runs the vMCP image on net, with cfg mounted read-only on /etc/boiste/vmcp.yaml. Nothing
// is published. The container is removed in t.Cleanup.
func startVMCP(t *testing.T, net, name, cfg string) {
	t.Helper()

	path := filepath.Join(t.TempDir(), "vmcp.yaml")
	if err := os.WriteFile(path, []byte(cfg), 0o644); err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() { _, _ = dockerRun("rm", "-f", name) })
	docker(t, "run", "-d", "--name", name, "--network", net, "-v", path+":/etc/boiste/vmcp.yaml:ro", vmcpImage)
}

// request builds a raw HTTP/1.1 request, closing the connection after the answer.
func request(method, path, body string) string {
	if body == "" {
		return method + " " + path + " HTTP/1.1\r\nHost: vmcp\r\nConnection: close\r\n\r\n"
	}

	return fmt.Sprintf("%s %s HTTP/1.1\r\nHost: vmcp\r\nContent-Type: application/json\r\n"+
		"Accept: application/json, text/event-stream\r\nContent-Length: %d\r\nConnection: close\r\n\r\n%s",
		method, path, len(body), body)
}

// probe sends raw from a throwaway container of the vMCP image on net, to host:4483, and returns the raw answer.
// The image has no curl: bash's /dev/tcp is the client. The probe container is removed on exit (--rm).
func probe(net, host, raw string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), dockerTimeout)
	defer cancel()

	script := `exec 3<>/dev/tcp/"$1"/` + vmcpPort + ` && printf '%s' "$2" >&3 && timeout 15 cat <&3`
	cmd := exec.CommandContext(ctx, "docker", "run", "--rm", "--network", net, "--entrypoint", "bash",
		vmcpImage, "-c", script, "probe", host, raw)

	var stdout, stderr bytes.Buffer

	cmd.Stdout = &stdout

	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		return stdout.String(), fmt.Errorf("%w: %s", err, strings.TrimSpace(stderr.String()))
	}

	return stdout.String(), nil
}

// waitAnswer probes until the vMCP gives an HTTP answer. It fails the test if the container exits first, or after
// 60s.
func waitAnswer(t *testing.T, net, name, raw string) string {
	t.Helper()

	deadline := time.Now().Add(dockerTimeout)

	for {
		out, err := probe(net, name, raw)
		if strings.HasPrefix(out, "HTTP/") {
			return out
		}

		if _, running := state(t, name); !running {
			t.Fatalf("vMCP exited before answering (probe: %v); logs:\n%s", err, snippet(logs(name)))
		}

		if time.Now().After(deadline) {
			t.Fatalf("no HTTP answer after %v (probe: %v); logs:\n%s", dockerTimeout, err, snippet(logs(name)))
		}

		time.Sleep(time.Second)
	}
}

// state returns the exit code and whether the container runs.
func state(t *testing.T, name string) (int, bool) {
	t.Helper()
	f := strings.Fields(docker(t, "inspect", "-f", "{{.State.ExitCode}} {{.State.Running}}", name))
	code, _ := strconv.Atoi(f[0])

	return code, f[1] == "true"
}

// waitExit polls until the container stops, for up to d. It returns the exit code, and false if it still runs.
func waitExit(t *testing.T, name string, d time.Duration) (int, bool) {
	t.Helper()

	deadline := time.Now().Add(d)

	for {
		code, running := state(t, name)
		if !running {
			return code, true
		}

		if time.Now().After(deadline) {
			return code, false
		}

		time.Sleep(time.Second)
	}
}

// logs returns the container's stdout and stderr, as docker logs shows them.
func logs(name string) string {
	out, err := exec.Command("docker", "logs", name).CombinedOutput()
	if err != nil {
		return "docker logs: " + err.Error() + "\n" + string(out)
	}

	return string(out)
}

// snippet keeps the first lines of a log or an answer, enough to read in the test output.
func snippet(s string) string {
	lines := strings.Split(s, "\n")
	if len(lines) > 20 {
		lines = append(lines[:20], "...")
	}

	out := strings.Join(lines, "\n")
	if len(out) > 2000 {
		out = out[:2000] + "..."
	}

	return out
}

// publishedPorts returns the port map of the container: "{}" when nothing is published.
func publishedPorts(t *testing.T, name string) string {
	t.Helper()
	return docker(t, "inspect", "-f", "{{json .NetworkSettings.Ports}}", name)
}

// docker runs the docker CLI and fails the test on error.
func docker(t *testing.T, args ...string) string {
	t.Helper()

	out, err := dockerRun(args...)
	if err != nil {
		t.Fatalf("docker %s: %v", strings.Join(args, " "), err)
	}

	return out
}

// dockerRun runs the docker CLI with dockerTimeout and returns its trimmed stdout.
func dockerRun(args ...string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), dockerTimeout)
	defer cancel()

	cmd := exec.CommandContext(ctx, "docker", args...)

	var stdout, stderr bytes.Buffer

	cmd.Stdout = &stdout

	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		return strings.TrimSpace(stdout.String()), fmt.Errorf("%w: %s", err, strings.TrimSpace(stderr.String()))
	}

	return strings.TrimSpace(stdout.String()), nil
}

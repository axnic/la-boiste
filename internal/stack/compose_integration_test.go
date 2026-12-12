//go:build integration

package stack

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// Behaviour of compose.yaml as docker compose resolves it. Read-only: docker compose
// config does not start or change anything.

// composeResolved returns the services and networks of the repo's compose.yaml, as
// `docker compose config --format json` resolves them. -p pins the project name, so the run never depends
// on the live project's `name:`.
func composeResolved(t *testing.T) (root string, services, networks map[string]map[string]any) {
	t.Helper()

	root, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}

	if _, err := os.Stat(filepath.Join(root, "compose.yaml")); err != nil {
		t.Fatalf("compose.yaml not found at %s: %v", root, err)
	}

	cmd := exec.Command("docker", "compose", "-p", "boiste-config-test", "-f", "compose.yaml", "config", "--format", "json")
	cmd.Dir = root

	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("docker compose config: %v", err)
	}

	var cfg struct {
		Services map[string]map[string]any `json:"services"`
		Networks map[string]map[string]any `json:"networks"`
	}
	if err := json.Unmarshal(out, &cfg); err != nil {
		t.Fatalf("decode compose config: %v", err)
	}

	return root, cfg.Services, cfg.Networks
}

// composeResolvedForSandbox returns the agent-sandbox service of composeResolved.
func composeResolvedForSandbox(t *testing.T) (root string, svc map[string]any) {
	t.Helper()
	root, services, _ := composeResolved(t)

	sandbox, ok := services["agent-sandbox"]
	if !ok {
		t.Fatal("no service agent-sandbox in compose config")
	}

	return root, sandbox
}

// strList decodes a JSON list of strings (nil when absent).
func strList(v any) []string {
	items, _ := v.([]any)

	out := make([]string, 0, len(items))
	for _, it := range items {
		s, _ := it.(string)
		out = append(out, s)
	}

	return out
}

func hasItem(list []string, want string) bool {
	return slices.Contains(list, want)
}

func TestComposeAgentMountsNoRepo(t *testing.T) {
	root, sandbox := composeResolvedForSandbox(t)

	volumes, _ := sandbox["volumes"].([]any)
	if len(volumes) == 0 {
		t.Fatal("agent-sandbox has no volumes at all: the share mount is expected")
	}

	shareSeen := false

	for _, v := range volumes {
		m, _ := v.(map[string]any)
		target, _ := m["target"].(string)

		source, _ := m["source"].(string)
		if target == "/scratch" {
			t.Errorf("agent-sandbox mounts %s (the agent-sandbox mounts no part of the repo): source %s", target, source)
		}

		if source == root {
			t.Errorf("agent-sandbox binds the whole repo root (source %s, target %s)", source, target)
		}

		if target == "/run/boiste" {
			shareSeen = true

			if ro, _ := m["read_only"].(bool); !ro {
				t.Error("/run/boiste (status shared by the host) must be read-only")
			}

			if !strings.HasSuffix(source, "/share") {
				t.Errorf("/run/boiste must be the status folder (share), not %s", source)
			}
		}
	}

	if !shareSeen {
		t.Error("/run/boiste (status shared by the host) is not mounted")
	}
}

func TestComposeAgentHardening(t *testing.T) {
	_, sandbox := composeResolvedForSandbox(t)
	if sandbox["restart"] != "unless-stopped" {
		t.Errorf("restart = %v, want unless-stopped", sandbox["restart"])
	}

	caps, _ := sandbox["cap_drop"].([]any)
	dropAll := false

	for _, c := range caps {
		if c == "ALL" {
			dropAll = true
		}
	}

	if !dropAll {
		t.Errorf("cap_drop = %v, want ALL", caps)
	}
}

// The vMCP service.
func TestComposeConfigVMCP(t *testing.T) {
	_, services, networks := composeResolved(t)

	vmcp, ok := services["vmcp"]
	if !ok {
		t.Fatal("no service vmcp in compose config")
	}

	if ports, _ := vmcp["ports"].([]any); len(ports) != 0 {
		t.Errorf("vmcp publishes %v: it must be reachable on the network only", ports)
	}

	if vmcp["restart"] != "unless-stopped" {
		t.Errorf("restart = %v, want unless-stopped", vmcp["restart"])
	}

	raw, _ := json.Marshal(vmcp)
	if strings.Contains(string(raw), "docker.sock") {
		t.Error("vmcp refers to docker.sock: no runtime socket")
	}

	cmd := strList(vmcp["command"])
	for _, want := range []string{"vmcp", "serve", "--host", "0.0.0.0", "--port", "4483"} {
		if !hasItem(cmd, want) {
			t.Errorf("vmcp command %v lacks %q (--host 0.0.0.0 is required, see images/vmcp)", cmd, want)
		}
	}

	if hasItem(cmd, "--enable-audit") {
		t.Errorf("vmcp command %v has --enable-audit", cmd)
	}

	mounted := false

	volumes, _ := vmcp["volumes"].([]any)
	for _, v := range volumes {
		m, _ := v.(map[string]any)
		if m["target"] != "/etc/boiste" {
			continue
		}

		mounted = true

		if ro, _ := m["read_only"].(bool); !ro {
			t.Error("/etc/boiste (vmcp.yaml) must be read-only")
		}

		if src, _ := m["source"].(string); !strings.HasSuffix(src, "/vmcp") {
			t.Errorf("/etc/boiste is mounted from %s, want the vmcp/ directory", src)
		}
	}

	if !mounted {
		t.Error("/etc/boiste (vmcp.yaml) is not mounted")
	}

	nets, _ := vmcp["networks"].(map[string]any)
	if _, ok := nets["default"]; !ok {
		t.Errorf("vmcp networks = %v, want the shared default network", nets)
	}

	if name := networks["default"]["name"]; name != "boiste" {
		t.Errorf("default network name = %v, want the fixed name boiste", name)
	}
}

// The guard owns the sandbox's network.
func TestComposeConfigGuard(t *testing.T) {
	_, services, _ := composeResolved(t)

	sandbox, guard := services["agent-sandbox"], services["guard"]
	if guard == nil {
		t.Fatal("no service guard in compose config")
	}

	if sandbox["network_mode"] != "service:guard" {
		t.Errorf("agent-sandbox network_mode = %v, want service:guard", sandbox["network_mode"])
	}

	if ports, _ := sandbox["ports"].([]any); len(ports) != 0 {
		t.Errorf("agent-sandbox publishes %v: the publish belongs to the guard", ports)
	}

	ports, _ := guard["ports"].([]any)
	if len(ports) != 2 {
		t.Fatalf("guard publishes %d ports, want exactly the SSH and the gRPC ones", len(ports))
	}

	p, _ := ports[0].(map[string]any)
	if p["host_ip"] != "127.0.0.1" || p["published"] != "2222" || p["target"] != float64(22) {
		t.Errorf("guard publishes %v:%v -> %v, want 127.0.0.1:2222 -> 22", p["host_ip"], p["published"], p["target"])
	}

	g, _ := ports[1].(map[string]any)
	if g["host_ip"] != "127.0.0.1" || g["published"] != "4484" || g["target"] != float64(4484) {
		t.Errorf("guard publishes %v:%v -> %v, want 127.0.0.1:4484 -> 4484", g["host_ip"], g["published"], g["target"])
	}

	if !hasItem(strList(guard["cap_add"]), "NET_ADMIN") {
		t.Errorf("guard cap_add = %v, want NET_ADMIN", guard["cap_add"])
	}

	uid, _, _ := strings.Cut(fmt.Sprint(guard["user"]), ":")
	if uid != "0" && uid != "root" {
		t.Errorf("guard user = %v, want uid 0", guard["user"])
	}

	if guard["hostname"] != "boiste" {
		t.Errorf("guard hostname = %v, want boiste", guard["hostname"])
	}

	if hasItem(strList(sandbox["cap_add"]), "NET_ADMIN") {
		t.Error("agent-sandbox has NET_ADMIN: it could remove the guard's rule")
	}

	if !hasItem(strList(sandbox["cap_drop"]), "ALL") {
		t.Errorf("agent-sandbox cap_drop = %v, want ALL", sandbox["cap_drop"])
	}

	deps, _ := sandbox["depends_on"].(map[string]any)
	if dep, _ := deps["guard"].(map[string]any); dep["condition"] != "service_healthy" {
		t.Errorf("agent-sandbox depends_on guard = %v, want service_healthy (no window before the rule)", dep)
	}

	for name, svc := range map[string]map[string]any{"agent-sandbox": sandbox, "guard": guard} {
		if svc["restart"] != "unless-stopped" {
			t.Errorf("%s restart = %v, want unless-stopped", name, svc["restart"])
		}
	}
}

// The agent-sandbox image is built from the repo root and the agent-sandbox knows it is the agent-sandbox.
func TestComposeConfigInside(t *testing.T) {
	root, sandbox := composeResolvedForSandbox(t)

	build, _ := sandbox["build"].(map[string]any)
	if build["context"] != root {
		t.Errorf("agent-sandbox build context = %v, want the repo root %s", build["context"], root)
	}

	if build["dockerfile"] != "images/agent-sandbox/Dockerfile" {
		t.Errorf("agent-sandbox dockerfile = %v, want images/agent-sandbox/Dockerfile", build["dockerfile"])
	}

	env, _ := sandbox["environment"].(map[string]any)
	if env["BOISTE_INSIDE"] != "1" {
		t.Errorf("agent-sandbox BOISTE_INSIDE = %v, want \"1\"", env["BOISTE_INSIDE"])
	}
	// The agent-sandbox mounts nothing of the repo: the CA of the gRPC link lives in the state dir, not in the repo.
	volumes, _ := sandbox["volumes"].([]any)
	for _, v := range volumes {
		m, _ := v.(map[string]any)
		source, _ := m["source"].(string)

		rel, err := filepath.Rel(root, source)
		if err != nil || strings.HasPrefix(rel, "..") {
			continue // not under the repo root
		}

		t.Errorf("agent-sandbox mounts %s from the repo: nothing of the repo is mounted", rel)
	}
}

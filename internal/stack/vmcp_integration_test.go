//go:build integration

package stack

import (
	"encoding/json"
	"errors"
	"github.com/axnic/boiste/internal/mcp"
	"strings"
	"testing"
	"time"
)

// What `thv vmcp serve` does with a backend that is absent, and with an empty backend list. The vMCP
// runs from the throwaway image on a network the test creates and removes; nothing is published. Expected:
// a backend that is down is reported, not fatal; an empty list is not served.

// initializeBody is the first request of an MCP client (streamable HTTP, protocol 2025-03-26).
const initializeBody = `{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-03-26",` +
	`"capabilities":{},"clientInfo":{"name":"boiste-vmcpcheck","version":"0"}}}`

// TestVMCPServeBackendAbsent: one url backend where nothing listens. The vMCP starts, answers /health, and answers
// the MCP initialize with a clean answer, without crashing.
func TestVMCPServeBackendAbsent(t *testing.T) {
	requireVMCPImage(t)
	net := newNetwork(t)
	name := containerName(t, "absent")
	// The backend is the vMCP's own name on port 9. The name resolves on the network and nothing listens on port 9,
	// so the connection is refused, as it is for a backend that is down.
	cfg := mustGenerate(t, []mcp.Entry{{Name: "absent", URL: "http://" + name + ":9/mcp", Type: "http"}})
	startVMCP(t, net, name, cfg)

	health := waitAnswer(t, net, name, request("GET", "/health", ""))
	t.Logf("GET /health:\n%s", snippet(health))

	if !strings.HasPrefix(health, "HTTP/1.1 200") {
		t.Errorf("GET /health: want HTTP 200, got:\n%s", snippet(health))
	}

	// The clean error of the absent backend: its health check fails, and the vMCP says so, without dying.
	entry, backends := waitBackendError(t, net, name, "absent")
	t.Logf("GET /api/backends/health:\n%s", snippet(backends))

	if entry.Status == "healthy" || entry.LastErrorCategory != "backend_unavailable" {
		t.Errorf("backend absent: status %q, last error %q; want a failed check (backend_unavailable)",
			entry.Status, entry.LastErrorCategory)
	}

	// Observed: initialize answers 200 with a JSON-RPC result, the backend's absence does not fail it.
	initAnswer, err := probe(net, name, request("POST", "/mcp", initializeBody))
	t.Logf("POST /mcp initialize (err %v):\n%s", err, snippet(initAnswer))

	if !strings.HasPrefix(initAnswer, "HTTP/1.1 200") || !strings.Contains(initAnswer, `"result"`) {
		t.Errorf("POST /mcp initialize: want HTTP 200 with a JSON-RPC result, got:\n%s", snippet(initAnswer))
	}

	if _, running := state(t, name); !running {
		t.Errorf("vMCP stopped after the probes; logs:\n%s", snippet(logs(name)))
	}

	if out := logs(name); strings.Contains(out, "panic") {
		t.Errorf("vMCP panicked; logs:\n%s", snippet(out))
	}

	if ports := publishedPorts(t, name); ports != "{}" {
		t.Errorf("published ports: %s, want none", ports)
	}
}

// backendEntry is the part of one backend in GET /api/backends/health that the test reads.
type backendEntry struct {
	Status            string
	LastErrorCategory string
}

// waitBackendError polls GET /api/backends/health until the backend has a failed check (a non-empty
// LastErrorCategory). It returns the entry and the body of the answer, and fails the test after 60s.
func waitBackendError(t *testing.T, net, name, backend string) (backendEntry, string) {
	t.Helper()

	deadline := time.Now().Add(dockerTimeout)

	for {
		out, err := probe(net, name, request("GET", "/api/backends/health", ""))

		var got struct {
			Backends map[string]backendEntry `json:"backends"`
		}
		if _, body, ok := strings.Cut(out, "\r\n\r\n"); ok && json.Unmarshal([]byte(body), &got) == nil {
			if e, ok := got.Backends[backend]; ok && e.LastErrorCategory != "" {
				return e, out
			}
		}

		if time.Now().After(deadline) {
			t.Fatalf("no failed check for %q after %v (probe: %v):\n%s", backend, dockerTimeout, err, snippet(out))
		}

		time.Sleep(time.Second)
	}
}

// TestVMCPServeEmptyList: a list with no backend must not be served. The Go side never generates it (ErrNoBackend).
// The test writes the header of vmcp.yaml alone, and records what `thv vmcp serve` does: exit code and first
// log lines. Expected: the process exits with a failure.
//
// Observed with thv v0.68.0 in the image (no container runtime in it): exit code 1, after the INFO lines "dynamic
// mode: initializing group manager for backend discovery", with the error "failed to create backend discoverer:
// failed to create workload manager: no available runtime found". So the vMCP falls back to discovery and fails there, not on the empty list itself.
func TestVMCPServeEmptyList(t *testing.T) {
	requireVMCPImage(t)

	if _, _, err := mcp.GenerateVMCP(nil); !errors.Is(err, mcp.ErrNoBackend) {
		t.Fatalf("GenerateVMCP(nil): %v, want ErrNoBackend", err)
	}
	// The header alone: the text of a real config, cut at its first backend entry.
	full := mustGenerate(t, []mcp.Entry{{Name: "x", URL: "http://x:9/mcp", Type: "http"}})

	cfg, _, found := strings.Cut(full, "  - name:")
	if !found {
		t.Fatalf("no backend entry in the generated config:\n%s", full)
	}

	net := newNetwork(t)
	name := containerName(t, "empty")
	startVMCP(t, net, name, cfg)

	code, stopped := waitExit(t, name, 90*time.Second)
	t.Logf("exit code %d, stopped %v; first log lines:\n%s", code, stopped, snippet(logs(name)))

	if !stopped {
		t.Fatalf("vMCP serves an empty list: still running after 90s")
	}

	if code == 0 {
		t.Errorf("exit code 0 with no backend, want a failure")
	}
}

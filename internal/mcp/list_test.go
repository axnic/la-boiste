package mcp

import (
	"os"
	"path/filepath"
	"testing"
)

// listMCP is an mcp.json with one entry of each kind: a healthy, an unhealthy, a linked url entry, and skipped ones.
const listMCP = `{"mcpServers": {
  "web": {"type": "http", "url": "http://127.0.0.1:8201/mcp"},
  "grafana": {"type": "http", "url": "http://127.0.0.1:8202/mcp"},
  "fs": {"command": "npx", "args": ["-y", "server-filesystem"]},
  "off": {"url": "http://127.0.0.1:8203/mcp", "disabled": true},
  "hdr": {"url": "http://127.0.0.1:8204/mcp", "headers": {"X-Token": "s3cr3t"}},
  "k8s": {"url": "https://k8s.example/mcp", "type": "sse"}
}}`

// listBackends is the state the supervisor reports for the backends of listMCP.
var listBackends = map[string]BackendState{
	"web":     {OK: true},
	"grafana": {Reason: "timeout"},
	"fs":      {OK: true},
}

func TestListStatusOrValidity(t *testing.T) {
	mcpPath := filepath.Join(t.TempDir(), "mcp.json")
	if err := os.WriteFile(mcpPath, []byte(listMCP), 0o600); err != nil {
		t.Fatal(err)
	}

	rows, err := List(nil, mcpPath, listBackends)
	if err != nil {
		t.Fatal(err)
	}

	want := map[string]Row{
		"fs":      {Name: "fs", Kind: Skipped, Reason: "ignoré : serveur stdio, seules les URL sont reliées", Stdio: true},
		"grafana": {Name: "grafana", Kind: Unhealthy, URL: "http://127.0.0.1:8202/mcp", Reason: "timeout"},
		"hdr":     {Name: "hdr", Kind: Skipped, Reason: "hdr : en-têtes refusés sur une entrée URL"},
		"k8s":     {Name: "k8s", Kind: Linked, URL: "https://k8s.example/mcp"},
		"off":     {Name: "off", Kind: Skipped, Reason: "ignoré, désactivé"},
		"web":     {Name: "web", Kind: Healthy, URL: "http://127.0.0.1:8201/mcp"},
	}
	if len(rows) != len(want) {
		t.Fatalf("rows = %+v, want %d rows", rows, len(want))
	}

	for i, r := range rows {
		if i > 0 && rows[i-1].Name >= r.Name {
			t.Errorf("rows not sorted by name: %q after %q", r.Name, rows[i-1].Name)
		}

		if w := want[r.Name]; r != w {
			t.Errorf("row %q = %+v, want %+v", r.Name, r, w)
		}
	}
}

func TestListWithoutSupervisorIsValidityOnly(t *testing.T) {
	dir := t.TempDir()
	mcpPath := filepath.Join(dir, "mcp.json")
	if err := os.WriteFile(mcpPath, []byte(listMCP), 0o600); err != nil {
		t.Fatal(err)
	}
	// No answer from the supervisor: nothing is reported, the entries are only checked for validity.
	rows, err := List(nil, mcpPath, nil)
	if err != nil {
		t.Fatal(err)
	}

	for _, r := range rows {
		if r.Name == "grafana" && r.Kind != Linked {
			t.Errorf("grafana without a supervisor = %+v, want Linked", r)
		}
	}
	// No mcp.json at all: an empty list, not an error.
	if rows, err := List(nil, filepath.Join(dir, "absent.json"), nil); err != nil || len(rows) != 0 {
		t.Errorf("absent mcp.json: rows %v, err %v", rows, err)
	}
}

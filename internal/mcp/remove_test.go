package mcp

import (
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"testing"
)

// `mcp remove <nom>`: vmcp.yaml is regenerated, then the vMCP restarts. With no backend left, vmcp.yaml lists an empty
// backends list and the vMCP restarts with no backend, without being stopped. The previous vmcp.yaml is kept as .bak.

const rmTwo = `{"mcpServers": {
  "alpha": {"type": "http", "url": "http://127.0.0.1:8200/mcp"},
  "beta": {"type": "sse", "url": "https://docs.example.org/sse"}
}}`

const rmLast = `{"mcpServers": {
  "alpha": {"type": "http", "url": "http://127.0.0.1:8200/mcp"},
  "fs": {"command": "npx", "args": ["-y", "server-filesystem"], "env": {"LOG_LEVEL": "debug"}}
}}`

const rmOldYAML = "old vmcp.yaml\n"

// rmFixture writes mcp.json (0600) and, when yaml is not "", vmcp.yaml (0644) in a temp dir.
func rmFixture(t *testing.T, mcpJSON, yaml string) (mcpPath, vmcpPath string) {
	t.Helper()
	dir := t.TempDir()
	mcpPath = filepath.Join(dir, "mcp.json")
	vmcpPath = filepath.Join(dir, "vmcp.yaml")

	if err := os.WriteFile(mcpPath, []byte(mcpJSON), 0o600); err != nil {
		t.Fatal(err)
	}

	if yaml != "" {
		if err := os.WriteFile(vmcpPath, []byte(yaml), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	return mcpPath, vmcpPath
}

// rmRead returns the content of path, or "" when it does not exist.
func rmRead(t *testing.T, path string) string {
	t.Helper()

	b, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return ""
	}

	if err != nil {
		t.Fatal(err)
	}

	return string(b)
}

// rmMode returns the permission bits of path.
func rmMode(t *testing.T, path string) fs.FileMode {
	t.Helper()

	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}

	return info.Mode().Perm()
}

// rmServers decodes the mcpServers of an mcp.json content.
func rmServers(t *testing.T, content string) map[string]map[string]any {
	t.Helper()

	var doc struct {
		MCPServers map[string]map[string]any `json:"mcpServers"`
	}
	if err := json.Unmarshal([]byte(content), &doc); err != nil {
		t.Fatal(err)
	}

	return doc.MCPServers
}

// rmNames returns the sorted names of the mcpServers of an mcp.json content.
func rmNames(t *testing.T, content string) []string {
	t.Helper()

	names := []string{}
	for n := range rmServers(t, content) {
		names = append(names, n)
	}

	sort.Strings(names)

	return names
}

// rmCalls records the calls to the validation and the restart, in order, the vmcp.yaml text given to the validation,
// the two files as they were at the restart, and its last argument.
type rmCalls struct {
	log          []string
	validated    string
	seenMCP      string
	seenYAML     string
	last         bool
	failValidate error // returned by the validation
	fail         error // returned by the restart
}

func (c *rmCalls) options(t *testing.T, mcpPath, vmcpPath string) Options {
	t.Helper()

	validate := func(yaml string) error {
		c.log = append(c.log, "validate")
		c.validated = yaml

		return c.failValidate
	}
	restart := func(last bool) error {
		c.log = append(c.log, "restart")
		c.seenMCP = rmRead(t, mcpPath)
		c.seenYAML = "" // no vmcp.yaml once the last backend is gone
		if b, err := os.ReadFile(vmcpPath); err == nil {
			c.seenYAML = string(b)
		}
		c.last = last

		return c.fail
	}

	return Options{MCP: mcpPath, VMCPYaml: vmcpPath, Validate: validate, Restart: restart}
}

func rmYAMLOf(t *testing.T, entries ...Entry) string {
	t.Helper()

	y, _, err := GenerateVMCP(entries)
	if err != nil {
		t.Fatal(err)
	}

	return y
}

var rmBeta = Entry{Name: "beta", URL: "https://docs.example.org/sse", Type: "sse"}

func TestMcpRemoveRegeneratesVMCP(t *testing.T) {
	mcpPath, vmcpPath := rmFixture(t, rmTwo, rmOldYAML)

	var c rmCalls
	if err := Remove("alpha", c.options(t, mcpPath, vmcpPath)); err != nil {
		t.Fatal(err)
	}

	if want := rmYAMLOf(t, rmBeta); rmRead(t, vmcpPath) != want {
		t.Errorf("vmcp.yaml:\n got %q\nwant %q", rmRead(t, vmcpPath), want)
	}

	want := map[string]map[string]any{"beta": {"type": "sse", "url": "https://docs.example.org/sse"}}
	if got := rmServers(t, rmRead(t, mcpPath)); !reflect.DeepEqual(got, want) {
		t.Errorf("mcp.json servers = %v, want %v", got, want)
	}

	if rmMode(t, mcpPath) != 0o600 || rmMode(t, vmcpPath) != 0o600 {
		t.Errorf("modes: mcp.json %o, vmcp.yaml %o, want 600 and 600", rmMode(t, mcpPath), rmMode(t, vmcpPath))
	}

	if !reflect.DeepEqual(c.log, []string{"validate", "restart"}) {
		t.Errorf("calls = %v, want [validate restart]", c.log)
	}
}

func TestMcpRemoveUnknownNameFails(t *testing.T) {
	t.Run("files unchanged", func(t *testing.T) {
		mcpPath, vmcpPath := rmFixture(t, rmTwo, rmOldYAML)

		var c rmCalls

		err := Remove("gamma", c.options(t, mcpPath, vmcpPath))
		if err == nil || !strings.Contains(err.Error(), "gamma") {
			t.Fatalf("err = %v, want a refusal naming gamma", err)
		}

		if rmRead(t, mcpPath) != rmTwo {
			t.Errorf("mcp.json changed:\n%s", rmRead(t, mcpPath))
		}

		if rmRead(t, vmcpPath) != rmOldYAML {
			t.Errorf("vmcp.yaml changed:\n%s", rmRead(t, vmcpPath))
		}

		if rmRead(t, mcpPath+".bak") != "" || rmRead(t, vmcpPath+".bak") != "" {
			t.Error("a .bak was written")
		}

		if len(c.log) != 0 {
			t.Errorf("vMCP touched: %v", c.log)
		}
	})
	t.Run("no mcp.json", func(t *testing.T) {
		dir := t.TempDir()

		var c rmCalls
		if err := Remove("alpha", c.options(t, filepath.Join(dir, "mcp.json"), filepath.Join(dir, "vmcp.yaml"))); err == nil {
			t.Fatal("unknown name accepted without mcp.json")
		}

		if entries, _ := os.ReadDir(dir); len(entries) != 0 {
			t.Errorf("files created: %v", entries)
		}

		if len(c.log) != 0 {
			t.Errorf("vMCP touched: %v", c.log)
		}
	})
}

func TestMcpRemoveRestartsHostVMCP(t *testing.T) {
	mcpPath, vmcpPath := rmFixture(t, rmTwo, rmOldYAML)

	var c rmCalls
	if err := Remove("alpha", c.options(t, mcpPath, vmcpPath)); err != nil {
		t.Fatal(err)
	}

	if !reflect.DeepEqual(c.log, []string{"validate", "restart"}) || c.last {
		t.Errorf("calls = %v, last = %v, want [validate restart] with last false", c.log, c.last)
	}
	// Config first, restart last: when the vMCP is restarted, both new files are already on disk.
	if got := rmNames(t, c.seenMCP); !reflect.DeepEqual(got, []string{"beta"}) {
		t.Errorf("mcp.json at restart = %v, want [beta]", got)
	}

	if want := rmYAMLOf(t, rmBeta); c.seenYAML != want {
		t.Errorf("vmcp.yaml at restart:\n got %q\nwant %q", c.seenYAML, want)
	}
}

func TestMcpRemoveReportsRestartError(t *testing.T) {
	mcpPath, vmcpPath := rmFixture(t, rmTwo, rmOldYAML)
	c := rmCalls{fail: errors.New("restart failed")}

	err := Remove("alpha", c.options(t, mcpPath, vmcpPath))
	if !errors.Is(err, c.fail) {
		t.Fatalf("err = %v, want the restart error", err)
	}
	// The config is written before the restart: a failed restart leaves the new config on disk.
	if got := rmNames(t, rmRead(t, mcpPath)); !reflect.DeepEqual(got, []string{"beta"}) {
		t.Errorf("mcp.json after failed restart = %v, want [beta]", got)
	}
}

func TestMcpRemoveLastBackend(t *testing.T) {
	mcpPath, vmcpPath := rmFixture(t, rmLast, rmOldYAML)

	var c rmCalls
	if err := Remove("alpha", c.options(t, mcpPath, vmcpPath)); err != nil {
		t.Fatal(err)
	}
	// No backend is left: vmcp.yaml keeps the built-in backend, validated and written, and the vMCP restarts with it.
	if !reflect.DeepEqual(c.log, []string{"validate", "restart"}) || !c.last {
		t.Errorf("calls = %v, last = %v, want [validate restart] with last true", c.log, c.last)
	}

	if !strings.Contains(c.seenYAML, builtinName) {
		t.Errorf("vmcp.yaml at restart = %q, want the built-in backend", c.seenYAML)
	}

	if got := rmRead(t, vmcpPath+".bak"); got != rmOldYAML {
		t.Errorf("vmcp.yaml.bak = %q, want the old vmcp.yaml", got)
	}

	if got := rmNames(t, c.seenMCP); !reflect.DeepEqual(got, []string{"fs"}) {
		t.Errorf("mcp.json at restart = %v, want [fs]", got)
	}
	// The stdio entry is left as it was.
	if cmd := rmServers(t, rmRead(t, mcpPath))["fs"]["command"]; cmd != "npx" {
		t.Errorf("stdio entry changed: command = %v", cmd)
	}
}

// A rerun after a crash, or a vmcp.yaml removed by hand: there is no previous file, and the last removal still must not fail.
func TestMcpRemoveLastBackendWithoutVMCPYaml(t *testing.T) {
	mcpPath, vmcpPath := rmFixture(t, `{"mcpServers": {"alpha": {"type": "http", "url": "http://127.0.0.1:8200/mcp"}}}`, "")

	var c rmCalls
	if err := Remove("alpha", c.options(t, mcpPath, vmcpPath)); err != nil {
		t.Fatal(err)
	}

	if !reflect.DeepEqual(c.log, []string{"validate", "restart"}) || !c.last {
		t.Errorf("calls = %v, last = %v, want [validate restart] with last true", c.log, c.last)
	}

	if got := rmNames(t, rmRead(t, mcpPath)); len(got) != 0 {
		t.Errorf("mcp.json servers = %v, want none", got)
	}

	if _, err := os.Stat(vmcpPath + ".bak"); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("vmcp.yaml.bak exists with no previous file: %v", err)
	}
}

// TestMcpRemoveLastKeepsVMCPYaml: removing the last url backend keeps vmcp.yaml, with the built-in backend, the old file goes to
// .bak, and the vMCP is restarted once with it to read.
func TestMcpRemoveLastKeepsVMCPYaml(t *testing.T) {
	mcpPath, vmcpPath := rmFixture(t, rmLast, rmOldYAML)

	var c rmCalls
	if err := Remove("alpha", c.options(t, mcpPath, vmcpPath)); err != nil {
		t.Fatal(err)
	}

	if !strings.Contains(rmRead(t, vmcpPath), builtinName) {
		t.Errorf("vmcp.yaml = %q, want the built-in backend", rmRead(t, vmcpPath))
	}

	if got := rmRead(t, vmcpPath+".bak"); got != rmOldYAML {
		t.Errorf("vmcp.yaml.bak = %q, want the old file", got)
	}

	if !reflect.DeepEqual(c.log, []string{"validate", "restart"}) || !c.last || !strings.Contains(c.seenYAML, builtinName) {
		t.Errorf("vMCP calls = %v, last = %v, read at restart = %q; want validate and restart with the built-in backend", c.log, c.last, c.seenYAML)
	}
}

func TestMcpRemoveKeepsBak(t *testing.T) {
	mcpPath, vmcpPath := rmFixture(t, rmTwo, rmOldYAML)

	var c rmCalls
	if err := Remove("alpha", c.options(t, mcpPath, vmcpPath)); err != nil {
		t.Fatal(err)
	}

	if got := rmRead(t, mcpPath+".bak"); got != rmTwo {
		t.Errorf("mcp.json.bak = %q, want the previous mcp.json", got)
	}

	if got := rmRead(t, vmcpPath+".bak"); got != rmOldYAML {
		t.Errorf("vmcp.yaml.bak = %q, want the previous vmcp.yaml", got)
	}
}

// A refused validation writes neither vmcp.yaml nor mcp.json, keeps no .bak, does not restart the vMCP, and returns
// the validation error. The text validated is the vmcp.yaml that would have been written.
func TestMcpRemoveValidateFailsKeepsFiles(t *testing.T) {
	mcpPath, vmcpPath := rmFixture(t, rmTwo, rmOldYAML)
	c := rmCalls{failValidate: errors.New("thv refuses the config")}

	err := Remove("alpha", c.options(t, mcpPath, vmcpPath))
	if !errors.Is(err, c.failValidate) {
		t.Fatalf("err = %v, want the validation error", err)
	}

	if rmRead(t, mcpPath) != rmTwo || rmRead(t, vmcpPath) != rmOldYAML {
		t.Errorf("files changed although validation failed:\n%s\n%s", rmRead(t, mcpPath), rmRead(t, vmcpPath))
	}

	if rmRead(t, mcpPath+".bak") != "" || rmRead(t, vmcpPath+".bak") != "" {
		t.Error("a .bak was written although validation failed")
	}

	if !reflect.DeepEqual(c.log, []string{"validate"}) {
		t.Errorf("calls = %v, want [validate] only", c.log)
	}

	if want := rmYAMLOf(t, rmBeta); c.validated != want {
		t.Errorf("validated:\n got %q\nwant %q", c.validated, want)
	}
}

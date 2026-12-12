package mcp

import (
	"errors"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

// `mcp add <nom> <url>`: the steps, then the restart of the host vMCP, which cuts the MCP sessions. Only url entries
// are stored; a bad name, credentials in the URL or a sensitive query parameter is refused.
// The helpers rmFixture, rmRead, rmMode, rmServers, rmNames, rmYAMLOf and rmBeta come from remove_test.go.

const adURL = "http://127.0.0.1:8201/mcp"

var (
	adRaw   = RawEntry{URL: adURL}
	adAlpha = Entry{Name: "alpha", URL: "http://127.0.0.1:8200/mcp", Type: "http"}
	adGamma = Entry{Name: "gamma", URL: adURL, Type: "http"}
)

// adCalls records the calls to Validate and Restart, in order, and the files as they were at Restart.
type adCalls struct {
	log          []string
	validated    string // the vmcp.yaml text given to Validate
	seenMCP      string
	seenYAML     string
	failValidate error
	failRestart  error
}

func (c *adCalls) options(t *testing.T, mcpPath, vmcpPath string) AddOptions {
	t.Helper()

	return AddOptions{
		MCP:      mcpPath,
		VMCPYaml: vmcpPath,
		Validate: func(yaml string) error {
			c.log = append(c.log, "validate")
			c.validated = yaml

			return c.failValidate
		},
		Restart: func() error {
			c.log = append(c.log, "restart")
			c.seenMCP = rmRead(t, mcpPath)
			c.seenYAML = rmRead(t, vmcpPath)

			return c.failRestart
		},
	}
}

// adRefused checks that Add refuses raw under name: an error, both files unchanged, no .bak, nothing validated and
// no restart. It returns the error so that the caller can check its message.
func adRefused(t *testing.T, name string, raw RawEntry) error {
	t.Helper()
	mcpPath, vmcpPath := rmFixture(t, rmTwo, rmOldYAML)

	var c adCalls

	err := Add(name, raw, c.options(t, mcpPath, vmcpPath))
	if err == nil {
		t.Fatalf("Add(%q, %+v) accepted", name, raw)
	}

	if rmRead(t, mcpPath) != rmTwo || rmRead(t, vmcpPath) != rmOldYAML {
		t.Errorf("files changed after a refusal:\n%s\n%s", rmRead(t, mcpPath), rmRead(t, vmcpPath))
	}

	if rmRead(t, mcpPath+".bak") != "" || rmRead(t, vmcpPath+".bak") != "" {
		t.Error("a .bak was written after a refusal")
	}

	if len(c.log) != 0 {
		t.Errorf("vMCP touched: %v", c.log)
	}

	return err
}

func TestMcpAddWritesConfig0600(t *testing.T) {
	mcpPath, vmcpPath := rmFixture(t, rmTwo, rmOldYAML)

	var c adCalls
	if err := Add("gamma", adRaw, c.options(t, mcpPath, vmcpPath)); err != nil {
		t.Fatal(err)
	}

	if rmMode(t, mcpPath) != 0o600 {
		t.Errorf("mcp.json mode %o, want 600", rmMode(t, mcpPath))
	}

	want := map[string]map[string]any{
		"alpha": {"type": "http", "url": "http://127.0.0.1:8200/mcp"},
		"beta":  {"type": "sse", "url": "https://docs.example.org/sse"},
		"gamma": {"type": "http", "url": adURL},
	}
	if got := rmServers(t, rmRead(t, mcpPath)); !reflect.DeepEqual(got, want) {
		t.Errorf("mcp.json servers = %v, want %v", got, want)
	}

	if rmRead(t, mcpPath+".bak") != rmTwo {
		t.Errorf("mcp.json.bak = %q, want the previous mcp.json", rmRead(t, mcpPath+".bak"))
	}
}

// First backend: no mcp.json and no vmcp.yaml yet. Both are created, and there is no .bak.
func TestMcpAddFirstBackend(t *testing.T) {
	dir := t.TempDir()
	mcpPath := filepath.Join(dir, "mcp.json")
	vmcpPath := filepath.Join(dir, "vmcp.yaml")

	var c adCalls
	if err := Add("delta", adRaw, c.options(t, mcpPath, vmcpPath)); err != nil {
		t.Fatal(err)
	}

	if got := rmNames(t, rmRead(t, mcpPath)); !reflect.DeepEqual(got, []string{"delta"}) {
		t.Errorf("mcp.json servers = %v, want [delta]", got)
	}

	if rmMode(t, mcpPath) != 0o600 || rmMode(t, vmcpPath) != 0o600 {
		t.Errorf("modes: mcp.json %o, vmcp.yaml %o, want 600 and 600", rmMode(t, mcpPath), rmMode(t, vmcpPath))
	}

	if rmRead(t, mcpPath+".bak") != "" || rmRead(t, vmcpPath+".bak") != "" {
		t.Error("a .bak was written for a file that did not exist")
	}
}

// vmcp.yaml is written in its own vmcp/ directory, which is created 0700, and the file is 0600.
func TestVMCPYamlInDirMode(t *testing.T) {
	state := t.TempDir()
	mcpPath := filepath.Join(state, "mcp.json")
	dir := filepath.Join(state, "vmcp")
	vmcpPath := filepath.Join(dir, "vmcp.yaml")

	var c adCalls
	if err := Add("delta", adRaw, c.options(t, mcpPath, vmcpPath)); err != nil {
		t.Fatal(err)
	}

	if rmRead(t, vmcpPath) == "" {
		t.Fatal("vmcp.yaml not written inside vmcp/")
	}

	if m := rmMode(t, dir); m != 0o700 {
		t.Errorf("vmcp/ mode %o, want 700", m)
	}

	if m := rmMode(t, vmcpPath); m != 0o600 {
		t.Errorf("vmcp.yaml mode %o, want 600", m)
	}
}

func TestMcpAddRefusesCredentialsInURL(t *testing.T) {
	err := adRefused(t, "gamma", RawEntry{URL: "https://user:pass@example.org/mcp"})
	if !strings.Contains(err.Error(), "identifiants") {
		t.Errorf("message = %v, want the credentials refusal", err)
	}
}

func TestMcpAddRefusesSensitiveQuery(t *testing.T) {
	err := adRefused(t, "gamma", RawEntry{URL: "https://example.org/mcp?token=abc"})
	if !strings.Contains(err.Error(), "token") {
		t.Errorf("message = %v, want the sensitive parameter named", err)
	}
}

func TestMcpAddRefusesBadName(t *testing.T) {
	for _, name := range []string{"Gamma", "gamma_2", "gamma 2", "", "../gamma"} {
		t.Run(name, func(t *testing.T) { adRefused(t, name, adRaw) })
	}
}

func TestMcpAddRefusesHeaders(t *testing.T) {
	err := adRefused(t, "gamma", RawEntry{URL: adURL, Headers: true})
	if !strings.Contains(err.Error(), "en-têtes") {
		t.Errorf("message = %v, want the headers refusal", err)
	}
}

// A command is never stored, and the message says that only URL entries are linked.
func TestMcpAddRefusesCommand(t *testing.T) {
	err := adRefused(t, "gamma", RawEntry{Command: "npx"})
	if !strings.Contains(err.Error(), "seules les entrées URL") {
		t.Errorf("message = %v, want the URL-only refusal", err)
	}
}

func TestMcpAddRefusesExistingName(t *testing.T) {
	err := adRefused(t, "alpha", adRaw)
	if !strings.Contains(err.Error(), "alpha") {
		t.Errorf("message = %v, want the name of the existing backend", err)
	}
}

func TestMcpAddValidateFailsKeepsFiles(t *testing.T) {
	mcpPath, vmcpPath := rmFixture(t, rmTwo, rmOldYAML)
	c := adCalls{failValidate: errors.New("thv refuses the config")}

	err := Add("gamma", adRaw, c.options(t, mcpPath, vmcpPath))
	if !errors.Is(err, c.failValidate) {
		t.Fatalf("err = %v, want the validation error", err)
	}

	if rmRead(t, mcpPath) != rmTwo || rmRead(t, vmcpPath) != rmOldYAML {
		t.Error("files changed although validation failed")
	}

	if rmRead(t, mcpPath+".bak") != "" || rmRead(t, vmcpPath+".bak") != "" {
		t.Error("a .bak was written although validation failed")
	}

	if !reflect.DeepEqual(c.log, []string{"validate"}) {
		t.Errorf("vMCP calls = %v, want [validate] only", c.log)
	}
}

func TestMcpAddWritesVMCP(t *testing.T) {
	mcpPath, vmcpPath := rmFixture(t, rmTwo, rmOldYAML)

	var c adCalls
	if err := Add("gamma", adRaw, c.options(t, mcpPath, vmcpPath)); err != nil {
		t.Fatal(err)
	}

	want := rmYAMLOf(t, adAlpha, rmBeta, adGamma)
	if rmRead(t, vmcpPath) != want {
		t.Errorf("vmcp.yaml:\n got %q\nwant %q", rmRead(t, vmcpPath), want)
	}

	if c.validated != want {
		t.Errorf("Validate got %q, want the generated vmcp.yaml", c.validated)
	}

	if rmMode(t, vmcpPath) != 0o600 {
		t.Errorf("vmcp.yaml mode %o, want 600", rmMode(t, vmcpPath))
	}

	if rmRead(t, vmcpPath+".bak") != rmOldYAML {
		t.Errorf("vmcp.yaml.bak = %q, want the old vmcp.yaml", rmRead(t, vmcpPath+".bak"))
	}
}

// A stdio entry already in mcp.json stays as it is, and is not written to vmcp.yaml.
func TestMcpAddKeepsStdioEntry(t *testing.T) {
	mcpPath, vmcpPath := rmFixture(t, rmLast, rmOldYAML)

	var c adCalls
	if err := Add("gamma", adRaw, c.options(t, mcpPath, vmcpPath)); err != nil {
		t.Fatal(err)
	}

	if cmd := rmServers(t, rmRead(t, mcpPath))["fs"]["command"]; cmd != "npx" {
		t.Errorf("stdio entry changed: command = %v", cmd)
	}

	if want := rmYAMLOf(t, adAlpha, adGamma); rmRead(t, vmcpPath) != want {
		t.Errorf("vmcp.yaml:\n got %q\nwant %q", rmRead(t, vmcpPath), want)
	}
}

func TestMcpAddRestartsHostVMCP(t *testing.T) {
	mcpPath, vmcpPath := rmFixture(t, rmTwo, rmOldYAML)

	var c adCalls
	if err := Add("gamma", adRaw, c.options(t, mcpPath, vmcpPath)); err != nil {
		t.Fatal(err)
	}

	if !reflect.DeepEqual(c.log, []string{"validate", "restart"}) {
		t.Errorf("calls = %v, want [validate restart]", c.log)
	}
	// Config first, restart last: when the vMCP is restarted, both new files are already on disk.
	if got := rmNames(t, c.seenMCP); !reflect.DeepEqual(got, []string{"alpha", "beta", "gamma"}) {
		t.Errorf("mcp.json at restart = %v, want [alpha beta gamma]", got)
	}

	if want := rmYAMLOf(t, adAlpha, rmBeta, adGamma); c.seenYAML != want {
		t.Errorf("vmcp.yaml at restart:\n got %q\nwant %q", c.seenYAML, want)
	}
}

func TestMcpAddReportsRestartError(t *testing.T) {
	mcpPath, vmcpPath := rmFixture(t, rmTwo, rmOldYAML)
	c := adCalls{failRestart: errors.New("restart failed")}

	err := Add("gamma", adRaw, c.options(t, mcpPath, vmcpPath))
	if !errors.Is(err, c.failRestart) {
		t.Fatalf("err = %v, want the restart error", err)
	}
	// The config is written before the restart: a failed restart leaves the new config on disk.
	if got := rmNames(t, rmRead(t, mcpPath)); !reflect.DeepEqual(got, []string{"alpha", "beta", "gamma"}) {
		t.Errorf("mcp.json after failed restart = %v, want [alpha beta gamma]", got)
	}
}

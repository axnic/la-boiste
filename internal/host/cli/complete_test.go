package cli

import (
	"bytes"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/axnic/boiste/internal/store"
)

// TestCompletionScriptPerShell: each announced shell prints its script; any other shell is a usage error.
func TestCompletionScriptPerShell(t *testing.T) {
	for _, sh := range []string{"bash", "zsh", "fish", "nushell"} {
		env, out, _ := fakeEnv(nil, "")
		if code := RunHost([]string{"completion", sh}, env); code != 0 {
			t.Errorf("completion %s: exit %d", sh, code)
		}

		if out.Len() == 0 {
			t.Errorf("completion %s printed nothing", sh)
		}
	}

	env, _, _ := fakeEnv(nil, "")
	if code := RunHost([]string{"completion", "powershell"}, env); code != 2 {
		t.Errorf("completion powershell: exit %d, want 2", code)
	}
}

// TestMcpNamesReadsTheConfig: the completer lists the entries of mcp.json, sorted, and nothing when the file is missing.
func TestMcpNamesReadsTheConfig(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "mcp.json")
	t.Setenv("BOISTE_ROOT", dir)
	t.Setenv("BOISTE_MCP_CONFIG", file)

	if got := mcpNames(); got != nil {
		t.Errorf("no file: %q, want none", got)
	}

	if err := os.WriteFile(file, []byte(`{"mcpServers":{"beta":{"url":"http://e/b"},"alpha":{"url":"http://e/a"}}}`), 0o600); err != nil {
		t.Fatal(err)
	}

	if got := mcpNames(); !slices.Equal(got, []string{"alpha", "beta"}) {
		t.Errorf("mcpNames = %q, want [alpha beta]", got)
	}
}

// TestCompletionIsLocal: the completers never run docker: the host tree attaches them without starting anything.
func TestCompletionIsLocal(t *testing.T) {
	var buf bytes.Buffer

	env := store.Env{Getenv: func(string) string { return "" }, Stdout: &buf, Stderr: &buf}
	if code := RunHost([]string{"mcp", "remove"}, env); code == 0 || strings.Contains(buf.String(), "docker") {
		t.Errorf("mcp remove without a name: exit %d, output %q", code, buf.String())
	}
}

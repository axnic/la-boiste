package cli

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"golang.org/x/text/message"

	"github.com/axnic/boiste/internal/clirun"
	"github.com/axnic/boiste/internal/i18n"
	"github.com/axnic/boiste/internal/store"
	"github.com/axnic/boiste/internal/ui"
)

// testP is the printer of the tests: the default language, French.
func testP() *message.Printer {
	return i18n.Printer(func(string) string { return "" })
}

// newApp returns an App whose paths all sit under a temp dir, and the output it prints. inside puts the binary in
// the agent-sandbox; otherwise it runs on the host. input is what the owner types at the prompts.
func newApp(t *testing.T, inside bool, input string) (*clirun.App, *bytes.Buffer) {
	t.Helper()

	vars, host := map[string]string(nil), "mac.local"
	if inside {
		vars, host = map[string]string{"BOISTE_INSIDE": "1"}, "boiste"
	}

	env, out, _ := fakeEnv(vars, host)
	dir := t.TempDir()
	p := store.Paths{
		Root:    filepath.Join(dir, "repo"),
		MCP:     filepath.Join(dir, "config", "mcp.json"),
		Share:   filepath.Join(dir, "state", "share"),
		VMCPDir: filepath.Join(dir, "state", "vmcp"),
	}
	// The checkout exists, as it does for a real install: the .env of the git identity is written there.
	if err := os.MkdirAll(p.Root, 0o755); err != nil {
		t.Fatal(err)
	}

	env.Stdin = strings.NewReader(input)
	return &clirun.App{P: testP(), UI: ui.New(out), Paths: p, Env: env}, out
}

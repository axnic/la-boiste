package cli

import (
	"bytes"
	"errors"
	"github.com/axnic/boiste/internal/clirun"
	"github.com/axnic/boiste/internal/mcp"
	"github.com/axnic/boiste/internal/rpc"
	"github.com/axnic/boiste/internal/store"
	"io"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/axnic/boiste/internal/ui"

	"github.com/alecthomas/kong"
)

// newMcpApp returns a Mac App whose paths all live in a temporary directory. That directory is also HOME, so
// ~/.claude.json is never the real one. mcp.json starts empty. vars are added to the environment, host is the hostname.
func newMcpApp(t *testing.T, vars map[string]string, host string) (*clirun.App, *bytes.Buffer) {
	t.Helper()
	dir := t.TempDir()
	all := map[string]string{"HOME": dir}
	maps.Copy(all, vars)
	env, out, _ := fakeEnv(all, host)
	env.Stdin = strings.NewReader("")
	p := store.Paths{
		Root:     dir,
		MCP:      filepath.Join(dir, "mcp.json"),
		VMCPYaml: filepath.Join(dir, "vmcp.yaml"),
		State:    filepath.Join(dir, "state"),
	}
	writeFile(t, p.MCP, `{"mcpServers": {}}`)

	return &clirun.App{Paths: p, Env: env, UI: ui.New(env.Stdout)}, out
}

func writeFile(t *testing.T, path, content string) {
	t.Helper()

	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
}

func readFile(t *testing.T, path string) string {
	t.Helper()

	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}

	return string(b)
}

func mustNotExist(t *testing.T, path string) {
	t.Helper()

	if _, err := os.Stat(path); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("%s should not exist (stat: %v)", path, err)
	}
}

// fakeRefresh replaces supervisorRefresh, and returns the refreshes it records, by target ("vmcp", "registry", "sandbox").
// No supervisor runs.
func fakeRefresh(t *testing.T) *[]string {
	t.Helper()

	var got []string

	swapVar(t, &supervisorRefresh, func(_ string, req *rpc.RefreshRequest) error {
		switch req.GetTarget() {
		case rpc.Target_TARGET_VMCP:
			got = append(got, "vmcp")
		case rpc.Target_TARGET_REGISTRY:
			got = append(got, "registry")
		case rpc.Target_TARGET_SANDBOX:
			got = append(got, "sandbox")
		}

		return nil
	})

	return &got
}

// fakeValidate replaces validateVMCP with one that fails with err.
func fakeValidate(t *testing.T, err error) {
	t.Helper()

	old := validateVMCP
	validateVMCP = func(string) error { return err }

	t.Cleanup(func() { validateVMCP = old })
}

// mcpRoot is the root the Mcp tree sits in, as the root CLI will hold it.
type mcpRoot struct {
	Mcp Mcp `cmd:""`
}

// errTest is the failure the fakes return.
var errTest = errors.New("test failure")

// TestMcpAddRecreatesVMCP: mcp add writes the URL to mcp.json and vmcp.yaml, then recreates the vMCP service.
func TestMcpAddRecreatesVMCP(t *testing.T) {
	fakeValidate(t, nil)
	app, _ := newMcpApp(t, nil, "mac.local")

	runs := fakeRefresh(t)
	if err := (&McpAdd{Name: "alpha", URL: "http://example.test/alpha/mcp"}).Run(app); err != nil {
		t.Fatal(err)
	}

	if !strings.Contains(readFile(t, app.Paths.MCP), "http://example.test/alpha/mcp") {
		t.Error("mcp.json does not hold the URL")
	}

	if !strings.Contains(readFile(t, app.Paths.VMCPYaml), "http://example.test/alpha/mcp") {
		t.Error("vmcp.yaml does not hold the URL")
	}

	if want := []string{"vmcp"}; !slices.Equal(*runs, want) {
		t.Errorf("restart ran %v, want %v", *runs, want)
	}
}

// TestMcpAddRefusesBadNameWritesNothing: a bad name is refused before any write or restart.
func TestMcpAddRefusesBadNameWritesNothing(t *testing.T) {
	app, _ := newMcpApp(t, nil, "mac.local")

	runs := fakeRefresh(t)
	if err := (&McpAdd{Name: "Bad_Name", URL: "http://example.test/mcp"}).Run(app); err == nil {
		t.Fatal("a bad name passed")
	}

	mustNotExist(t, app.Paths.VMCPYaml)

	if len(*runs) != 0 {
		t.Errorf("restart ran %v", *runs)
	}
}

// TestMcpAddValidateFailureKeepsFiles: a failed validation leaves mcp.json and vmcp.yaml as they were, no restart.
func TestMcpAddValidateFailureKeepsFiles(t *testing.T) {
	app, out := newMcpApp(t, nil, "mac.local")
	before := readFile(t, app.Paths.MCP)
	runs := fakeRefresh(t)
	fakeValidate(t, errTest)

	var ex ui.ExitError
	if err := (&McpAdd{Name: "alpha", URL: "http://example.test/alpha/mcp"}).Run(app); !errors.As(err, &ex) || ex.Code != 1 {
		t.Fatalf("err = %v, want exit 1 after the validation failure", err)
	}

	if !strings.Contains(out.String(), "Validation de vmcp.yaml : refusée") || !strings.Contains(out.String(), errTest.Error()) {
		t.Errorf("validation failure not printed:\n%s", out.String())
	}

	if readFile(t, app.Paths.MCP) != before {
		t.Error("mcp.json changed")
	}

	mustNotExist(t, app.Paths.VMCPYaml)

	if len(*runs) != 0 {
		t.Errorf("restart ran %v", *runs)
	}
}

// TestMcpRemoveRecreatesVMCP: removing one of two backends validates, regenerates vmcp.yaml, recreates the vMCP and
// warns that the MCP sessions in progress are cut. The validation line comes before the write line.
func TestMcpRemoveRecreatesVMCP(t *testing.T) {
	fakeValidate(t, nil)
	app, out := newMcpApp(t, nil, "mac.local")
	writeFile(t, app.Paths.MCP, `{"mcpServers": {"alpha": {"url": "http://example.test/alpha/mcp"}, "beta": {"url": "http://example.test/beta/mcp"}}}`)

	runs := fakeRefresh(t)
	if err := (&McpRemove{Name: "alpha"}).Run(app); err != nil {
		t.Fatal(err)
	}

	yaml := readFile(t, app.Paths.VMCPYaml)
	if strings.Contains(yaml, "alpha") || !strings.Contains(yaml, "http://example.test/beta/mcp") {
		t.Errorf("vmcp.yaml after remove:\n%s", yaml)
	}

	valid := strings.Index(out.String(), "✓  Validation de vmcp.yaml : valide")

	written := strings.Index(out.String(), "✓  Écriture de mcp.json : alpha retiré")
	if valid < 0 || written < valid {
		t.Errorf("validation line missing or after the write:\n%s", out.String())
	}

	if !strings.Contains(out.String(), cutWarning) {
		t.Errorf("warning missing from the output:\n%s", out.String())
	}

	if !strings.Contains(out.String(), "└─ alpha retiré.") {
		t.Errorf("summary missing:\n%s", out.String())
	}

	if want := []string{"vmcp"}; !slices.Equal(*runs, want) {
		t.Errorf("restart ran %v, want %v", *runs, want)
	}
}

// TestMcpRemoveLastKeepsVMCP: with no backend left, vmcp.yaml lists an empty backends list, the old file is kept as .bak,
// and the vMCP is restarted, not stopped; the summary says it stays up without backend.
func TestMcpRemoveLastKeepsVMCP(t *testing.T) {
	fakeValidate(t, nil)
	app, out := newMcpApp(t, nil, "mac.local")
	writeFile(t, app.Paths.MCP, `{"mcpServers": {"alpha": {"url": "http://example.test/alpha/mcp"}}}`)
	writeFile(t, app.Paths.VMCPYaml, "old\n")

	runs := fakeRefresh(t)
	if err := (&McpRemove{Name: "alpha"}).Run(app); err != nil {
		t.Fatal(err)
	}

	if _, err := os.Stat(app.Paths.VMCPYaml); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("vmcp.yaml after the last remove: %v, want no file", err)
	}

	if readFile(t, app.Paths.VMCPYaml+".bak") != "old\n" {
		t.Error("the old vmcp.yaml is not kept as .bak")
	}

	if want := []string{"vmcp"}; !slices.Equal(*runs, want) {
		t.Errorf("ran %v, want %v (restart, no stop)", *runs, want)
	}

	if !strings.Contains(out.String(), "└─ alpha retiré. Le vMCP est arrêté : aucun backend.") {
		t.Errorf("summary missing:\n%s", out.String())
	}
}

// TestMcpRemoveUnknownNameFails: an unknown name fails and runs nothing.
func TestMcpRemoveUnknownNameFails(t *testing.T) {
	app, _ := newMcpApp(t, nil, "mac.local")

	runs := fakeRefresh(t)
	if err := (&McpRemove{Name: "ghost"}).Run(app); err == nil {
		t.Fatal("an unknown name passed")
	}

	if len(*runs) != 0 {
		t.Errorf("ran %v", *runs)
	}
}

// TestMcpRemoveValidateFailureKeepsFiles: a refused validation prints the refusal in place of the removal line, ends
// with the mcp remove summary, exits 1, keeps mcp.json and vmcp.yaml as they were, and does not restart the vMCP.
func TestMcpRemoveValidateFailureKeepsFiles(t *testing.T) {
	app, out := newMcpApp(t, nil, "mac.local")
	writeFile(t, app.Paths.MCP, `{"mcpServers": {"alpha": {"url": "http://example.test/alpha/mcp"}, "beta": {"url": "http://example.test/beta/mcp"}}}`)
	writeFile(t, app.Paths.VMCPYaml, "old\n")
	before := readFile(t, app.Paths.MCP)
	runs := fakeRefresh(t)
	fakeValidate(t, errTest)

	var ex ui.ExitError
	if err := (&McpRemove{Name: "alpha"}).Run(app); !errors.As(err, &ex) || ex.Code != 1 {
		t.Fatalf("err = %v, want exit 1 after the validation failure", err)
	}

	for _, want := range []string{"✗  Validation de vmcp.yaml : refusée", errTest.Error(), "└─ ✗ mcp remove a échoué : voir ci-dessus."} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("output lacks %q:\n%s", want, out.String())
		}
	}

	if strings.Contains(out.String(), "Retrait de") {
		t.Errorf("a removal line is printed after a refused validation:\n%s", out.String())
	}

	if readFile(t, app.Paths.MCP) != before {
		t.Error("mcp.json changed")
	}

	if readFile(t, app.Paths.VMCPYaml) != "old\n" {
		t.Error("vmcp.yaml changed")
	}

	mustNotExist(t, app.Paths.VMCPYaml+".bak")

	if len(*runs) != 0 {
		t.Errorf("restart ran %v", *runs)
	}
}

// TestMcpAddWarnsSessionsCut: a successful add says that the MCP sessions in progress are cut.
func TestMcpAddWarnsSessionsCut(t *testing.T) {
	fakeValidate(t, nil)
	app, out := newMcpApp(t, nil, "mac.local")
	fakeRefresh(t)

	if err := (&McpAdd{Name: "alpha", URL: "http://example.test/alpha/mcp"}).Run(app); err != nil {
		t.Fatal(err)
	}

	if !strings.Contains(out.String(), cutWarning) {
		t.Errorf("warning missing from the output:\n%s", out.String())
	}
}

// runMcp parses args under the mcp root, as the root CLI does, and runs the selected command against app.
func runMcp(t *testing.T, app *clirun.App, args ...string) error {
	t.Helper()

	var root mcpRoot

	parser, err := kong.New(&root, kong.Name("boiste"), kong.Writers(io.Discard, io.Discard), kong.Exit(func(int) {}))
	if err != nil {
		t.Fatal(err)
	}

	ctx, err := parser.Parse(args)
	if err != nil {
		t.Fatal(err)
	}

	return ctx.Run(app)
}

const listTwo = `{"mcpServers": {"alpha": {"url": "http://example.test/alpha/mcp"}, "beta": {"command": "npx", "args": ["-y", "beta-server"]}}}`

// TestMcpKongRoutes: each sub-command reaches its command and does its work, and mcp alone is not a command.
func TestMcpKongRoutes(t *testing.T) {
	fakeValidate(t, nil)

	cases := []struct {
		name string
		args []string
		runs int
	}{
		{"add", []string{"mcp", "add", "delta", "http://example.test/delta/mcp"}, 1},
		{"remove", []string{"mcp", "remove", "alpha"}, 1},
		{"list", []string{"mcp", "list"}, 0},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			app, _ := newMcpApp(t, nil, "mac.local")
			writeFile(t, app.Paths.MCP, `{"mcpServers": {"alpha": {"url": "http://example.test/alpha/mcp"}, "beta": {"url": "http://example.test/beta/mcp"}}}`)
			runs := fakeRefresh(t)

			if err := runMcp(t, app, c.args...); err != nil {
				t.Fatal(err)
			}

			if len(*runs) != c.runs {
				t.Errorf("docker %d; want %d", len(*runs), c.runs)
			}
		})
	}

	var root mcpRoot

	parser, err := kong.New(&root, kong.Name("boiste"), kong.Writers(io.Discard, io.Discard), kong.Exit(func(int) {}))
	if err != nil {
		t.Fatal(err)
	}

	if _, err := parser.Parse([]string{"mcp"}); err == nil {
		t.Error("mcp with no sub-command parsed: the interactive menu is gone")
	}
}

// TestMcpListShowsStatus: each row carries the state of its entry: the status file when the vMCP reports it, else the
// validity of the entry. A stdio entry is skipped with its reason. Nothing is asked and nothing is written.
func TestMcpListShowsStatus(t *testing.T) {
	app, out := newMcpApp(t, nil, "mac.local")
	writeFile(t, app.Paths.MCP, listTwo)
	runs := fakeRefresh(t)
	swapVar(t, &mcpBackends, func(*clirun.App) map[string]mcp.BackendState {
		return map[string]mcp.BackendState{"alpha": {Reason: "timeout"}}
	})

	if err := runMcp(t, app, "mcp", "list"); err != nil {
		t.Fatal(err)
	}

	for _, want := range []string{"✗  alpha", "timeout", "▲  beta", "ignoré : serveur stdio, seules les URL sont reliées", "└─ 0 MCP joignable(s), 1 en échec.\n"} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("list lacks %q:\n%s", want, out.String())
		}
	}

	if len(*runs) != 0 || readFile(t, app.Paths.MCP) != listTwo {
		t.Errorf("list changed something: docker %v", *runs)
	}
}

// TestMcpListSummaryCountsOnline: the last sentence counts the entries the vMCP reports healthy and unhealthy.
func TestMcpListSummaryCountsOnline(t *testing.T) {
	const twoURLs = `{"mcpServers": {"alpha": {"url": "http://example.test/alpha/mcp"}, "gamma": {"url": "http://example.test/gamma/mcp"}}}`

	app, out := newMcpApp(t, nil, "mac.local")
	writeFile(t, app.Paths.MCP, twoURLs)
	swapVar(t, &mcpBackends, func(*clirun.App) map[string]mcp.BackendState {
		return map[string]mcp.BackendState{"alpha": {OK: true}, "gamma": {Reason: "timeout"}}
	})

	if err := runMcp(t, app, "mcp", "list"); err != nil {
		t.Fatal(err)
	}

	if !strings.HasSuffix(out.String(), "└─ 1 MCP joignable(s), 1 en échec.\n") {
		t.Errorf("last sentence wrong:\n%s", out.String())
	}
}

// TestMcpListEmpty: with no entry, the list says so and still ends.
func TestMcpListEmpty(t *testing.T) {
	app, out := newMcpApp(t, nil, "mac.local")
	writeFile(t, app.Paths.MCP, `{"mcpServers": {}}`)

	if err := runMcp(t, app, "mcp", "list"); err != nil {
		t.Fatal(err)
	}

	if !strings.Contains(out.String(), "Aucune entrée dans mcp.json") {
		t.Errorf("empty list lacks its line:\n%s", out.String())
	}
}

func TestVMCPImageFromEnv(t *testing.T) {
	if got := vmcpImage(); got != "boiste-vmcp:0.68.0" {
		t.Errorf("default = %q", got)
	}

	t.Setenv("BOISTE_VMCP_IMAGE", "boiste-e2e-vmcp:test")

	if got := vmcpImage(); got != "boiste-e2e-vmcp:test" {
		t.Errorf("override = %q", got)
	}
}

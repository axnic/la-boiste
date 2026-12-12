package cli

import (
	"errors"
	"fmt"
	"github.com/axnic/boiste/internal/clirun"
	"github.com/axnic/boiste/internal/mcp"
	"os"
	"strings"

	"github.com/axnic/boiste/internal/rpc"
	"github.com/axnic/boiste/internal/stack"
	"github.com/axnic/boiste/internal/store"
	"github.com/axnic/boiste/internal/supervisor/client"
	"github.com/axnic/boiste/internal/ui"
	"golang.org/x/text/message"
)

// The commands of `boiste mcp`: add, list and remove. They run on the host and only call the logic packages. A backend
// change recreates the vMCP service with compose.

// defaultVMCPImage is the vMCP image in which thv validates vmcp.yaml. BOISTE_VMCP_IMAGE replaces it (the e2e suite
// builds its own tag, so it never retags the image of a live install).
const defaultVMCPImage = "boiste-vmcp:0.68.0"

// vmcpImage is the image validateVMCP uses.
func vmcpImage() string {
	if v := os.Getenv("BOISTE_VMCP_IMAGE"); v != "" {
		return v
	}

	return defaultVMCPImage
}

// cutWarning ends the line of a restart: the MCP sessions in progress are cut, and the client calls initialize again.
func cutWarning(p *message.Printer) string {
	return p.Sprintf("reloaded by the supervisor, the MCP sessions in progress are cut; the clients reconnect")
}

// errShown is returned once the line of a failed step is on the screen: the caller only ends the envelope.
var errShown = errors.New("failure already shown")

// The seams the tests replace: the docker commands, and the vmcp.yaml validation.
var (
	// validateVMCP runs `thv vmcp validate` in a temporary container.
	validateVMCP = func(p *message.Printer, yaml string) error {
		bin, err := stack.Locate()
		if err != nil {
			return err
		}

		return stack.ValidateVMCP(p, bin, vmcpImage(), []byte(yaml))
	}
)

// rowState colors the glyph of a row of the list: ✓ green when linked or healthy, ✗ red when unhealthy, ▲ yellow when skipped.
var rowState = map[mcp.Kind]ui.State{mcp.Healthy: ui.OK, mcp.Linked: ui.OK, mcp.Unhealthy: ui.KO, mcp.Skipped: ui.Warn}

// summary counts the entries of the list: the ones the vMCP reports healthy and unhealthy, and the linked ones it
// reports nothing about (no status: the supervisor is not running). Skipped entries are not counted.
func summary(p *message.Printer, rows []mcp.Row) string {
	var online, failed, unknown int

	for _, r := range rows {
		switch r.Kind {
		case mcp.Healthy:
			online++
		case mcp.Unhealthy:
			failed++
		case mcp.Linked:
			unknown++
		case mcp.Skipped:
			// Neither online nor failed: a skipped entry is not counted.
		}
	}

	s := p.Sprintf("%d MCP reachable, %d failing", online, failed)
	if unknown > 0 {
		s += p.Sprintf(", %d unknown status", unknown)
	}

	return s + "."
}

// listFailed ends a command when mcp.json cannot be read: the error, then the failed verdict.
func listFailed(app *clirun.App, err error) error {
	app.UI.Line(ui.Line{State: ui.KO, Text: err.Error()})
	app.UI.Gap()
	app.UI.Fail(app.P.Sprintf("mcp failed: see above."))

	return ui.ExitError{Code: 1}
}

// rowHint is the text after a row: the reason when there is one (unhealthy, not linked), else the URL.
func rowHint(r mcp.Row) string {
	if r.Reason != "" {
		return r.Reason
	}

	return r.URL
}

// McpList is `boiste mcp list`: the entries of mcp.json with their state, then the count. It changes nothing.
type McpList struct{}

// Run prints each entry with its state, the summary last.
func (c *McpList) Run(app *clirun.App) error {
	clirun.Enter(app, app.P.Sprintf("MCP servers"), app.P.Sprintf("linked to the vMCP"))

	rows, err := mcp.List(app.P, app.Paths.MCP, mcpBackends(app))
	if err != nil {
		return listFailed(app, err)
	}

	if len(rows) == 0 {
		app.UI.Line(ui.Line{State: ui.Info, Text: app.P.Sprintf("No entry in mcp.json")})
	}

	for _, r := range rows {
		app.UI.Line(ui.Line{State: rowState[r.Kind], Label: r.Name, Text: rowHint(r)})
	}

	app.UI.Done(summary(app.P, rows))

	return nil
}

// McpAdd is `boiste mcp add <nom> <url>`.
type McpAdd struct {
	Name string
	URL  string
}

// Run links the URL to the vMCP (addEntry: validation, write, restart).
func (c *McpAdd) Run(app *clirun.App) error {
	clirun.Enter(app, app.P.Sprintf("Adding"), app.P.Sprintf("an MCP server"))

	if err := addEntry(app, c.Name, mcp.RawEntry{URL: c.URL}); err != nil {
		return endFailed(app, "mcp add", err)
	}

	app.UI.Gap()
	app.UI.Done(app.P.Sprintf("%s linked to the vMCP.", c.Name))

	return nil
}

// McpRemove is `boiste mcp remove <nom>`.
type McpRemove struct {
	Name string
}

// Run removes the backend and restarts the vMCP, which stops when none is left (mcp.Remove).
func (c *McpRemove) Run(app *clirun.App) error {
	clirun.Enter(app, app.P.Sprintf("Removing"), app.P.Sprintf("an MCP server"))

	last := false

	err := mcp.Remove(c.Name, applyOpts(app, func(noBackend bool) string {
		last = noBackend
		if noBackend {
			return app.P.Sprintf("%s removed, no backend left", c.Name)
		}

		return app.P.Sprintf("%s removed", c.Name)
	}))
	if err != nil {
		return endFailed(app, "mcp remove", actionErr(app.P, app.P.Sprintf("removal of %s", c.Name), err))
	}

	app.UI.Gap()

	if last {
		app.UI.Done(app.P.Sprintf("%s removed. The vMCP is stopped: no backend.", c.Name))
		return nil
	}

	app.UI.Done(app.P.Sprintf("%s removed.", c.Name))

	return nil
}

// addEntry links the url entry name to the vMCP as `mcp add` does (mcp.Add): validation, write, restart. Its steps are
// shown by mcp add.
func addEntry(app *clirun.App, name string, raw mcp.RawEntry) error {
	u := app.UI
	err := mcp.Add(name, raw, mcp.AddOptions{
		P: app.P, MCP: app.Paths.MCP, VMCPYaml: app.Paths.VMCPYaml,
		Validate: func(yaml string) error { return validateStep(app.P, u, validateVMCP, yaml) },
		Restart: func() error {
			u.Line(ui.Line{State: ui.OK, Text: app.P.Sprintf("writing mcp.json: %s added", name)})
			return step(app.P, u, app.P.Sprintf("Updating the vMCP"), cutWarning(app.P), func() error { return reloadSupervisor(app.P, app.Paths) })
		},
	})

	return actionErr(app.P, app.P.Sprintf("adding %s", name), err)
}

// applyOpts are the steps of a change of mcp.json that is applied to the vMCP: the validation of vmcp.yaml, the line of
// the write (written gives its text, last is true when no backend is left), then the restart under its spinner.
func applyOpts(app *clirun.App, written func(last bool) string) mcp.Options {
	u := app.UI

	return mcp.Options{
		P: app.P, MCP: app.Paths.MCP, VMCPYaml: app.Paths.VMCPYaml,
		Validate: func(yaml string) error { return validateStep(app.P, u, validateVMCP, yaml) },
		Restart: func(last bool) error {
			u.Line(ui.Line{State: ui.OK, Text: app.P.Sprintf("writing mcp.json: %s", written(last))})
			return step(app.P, u, app.P.Sprintf("Updating the vMCP"), cutWarning(app.P), func() error { return reloadSupervisor(app.P, app.Paths) })
		},
	}
}

// actionErr names the action in the line of its error. A step that failed has printed its own line (errShown), which passes
// unchanged.
func actionErr(p *message.Printer, action string, err error) error {
	if err == nil || errors.Is(err, errShown) {
		return err
	}

	return fmt.Errorf("%s", p.Sprintf("%s: %s", action, strings.TrimPrefix(err.Error(), "boiste: ")))
}

// endFailed ends the envelope of a sub-command whose step failed: the line of err in ✗ unless a step has printed it,
// then the summary of the command (exit code 1).
func endFailed(app *clirun.App, cmd string, err error) error {
	if !errors.Is(err, errShown) {
		app.UI.Line(ui.Line{State: ui.KO, Text: err.Error()})
	}

	app.UI.Gap()
	app.UI.Fail(app.P.Sprintf("%s failed: see above.", cmd))

	return ui.ExitError{Code: 1}
}

// validateStep checks the vmcp.yaml text and prints its line: ✓ when valid, ✗ with the reason under it when refused.
// A refusal returns errShown.
func validateStep(p *message.Printer, u *ui.UI, validate func(*message.Printer, string) error, yaml string) error {
	if err := validate(p, yaml); err != nil {
		u.Line(ui.Line{State: ui.KO, Text: p.Sprintf("vmcp.yaml validation: refused"), Detail: err.Error()})
		return errShown
	}

	u.Line(ui.Line{State: ui.OK, Text: p.Sprintf("vmcp.yaml validation: valid")})

	return nil
}

// step runs one restart of the vMCP under a spinner labelled label, then prints its line: ▲ with done when it passed,
// ✗ with the reason when it failed. A failure returns errShown.
func step(p *message.Printer, u *ui.UI, label, done string, fn func() error) error {
	s := u.Spin(label)
	if err := fn(); err != nil {
		s.Stop(ui.KO, p.Sprintf("failed, %s", err.Error()), "")
		return errShown
	}

	s.Stop(ui.Warn, done, "")

	return nil
}

// reloadSupervisor asks the supervisor to read mcp.json and vmcp.yaml again, and to recreate the vMCP: at once with no session
// open, at the end of the sessions otherwise. With no supervisor running nothing is sent: the next up recreates the vMCP.
func reloadSupervisor(pr *message.Printer, p store.Paths) error {
	err := supervisorRefresh(pr, p.State, &rpc.RefreshRequest{Target: rpc.Target_TARGET_VMCP})
	if errors.Is(err, client.ErrNotRunning) {
		return nil
	}

	return err
}

// mcpBackends reads the backend states; the tests replace it. backendStates is the real one.
var mcpBackends = backendStates

// backendStates is the state of each vMCP backend as the supervisor reports it, keyed by the name of its mcp.json entry. Nil when
// no supervisor answers: the list then reports the entries without a state.
func backendStates(app *clirun.App) map[string]mcp.BackendState {
	checks, err := client.Status(app.Paths.State)
	if err != nil {
		return nil
	}

	out := map[string]mcp.BackendState{}

	for _, c := range checks {
		name, ok := strings.CutPrefix(c.GetName(), "mcp ")
		if !ok {
			continue
		}

		up := c.GetVerdict() == rpc.Verdict_VERDICT_OK
		state := mcp.BackendState{OK: up}
		if !up {
			state.Reason = c.GetDetail()
		}

		out[name] = state
	}

	return out
}

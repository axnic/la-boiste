package cli

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/axnic/boiste/internal/clirun"
	"github.com/axnic/boiste/internal/exec"
	"github.com/axnic/boiste/internal/rpc"
	"github.com/axnic/boiste/internal/stack"
	"github.com/axnic/boiste/internal/supervisor/client"
	"github.com/axnic/boiste/internal/ui"
)

// sandboxConfig is the wiring of the compose config. The tests replace it; realSandboxConfig is the real one.
var sandboxConfig = realSandboxConfig

const (
	upTimeout   = 20 * time.Minute // a build can be long: a ceiling, not a budget
	stopTimeout = 2 * time.Minute
)

// Up is `boiste up`: it checks the keys and the registry files, then the supervisor recreates the agent-sandbox. It refuses
// while sessions are open, unless force.
type Up struct {
	Upgrade bool `help:"reconstruit les images, images de base retéléchargées ; les binaires se font avant, par mise run upgrade"`
	Force   bool `help:"lance malgré les sessions ouvertes"`
}

// Run starts the agent-sandbox (boiste up).
func (c Up) Run(app *clirun.App) error {
	return upCmd(app, c.Upgrade, c.Force)
}

// upCmd is up, and up --upgrade for a new image. The CLI checks what it owns (the keys, the registry files); the
// supervisor, started if need be, recreates the services. The binaries are built by mise (the upgrade task), not here.
func upCmd(app *clirun.App, upgrade, force bool) error {
	title := "Démarrage de"
	if upgrade {
		title = "Mise à jour de"
	}

	clirun.Enter(app, title, "l'agent-sandbox")

	c, err := sandboxConfig(app)
	if err != nil {
		return prerequisite(app, "up", err)
	}

	if err := c.CheckState(); err != nil {
		return prerequisite(app, "up", err)
	}

	if err := ensureZotFiles(app); err != nil {
		app.UI.Line(ui.Line{State: ui.KO, Text: "Préparation des fichiers du registre : échec", Detail: err.Error()})
		return failed(app, "up")
	}

	app.UI.Line(ui.Line{State: ui.OK, Text: "Préparation des fichiers du registre : prêts"})

	// One supervisor call builds and starts: the build and the start cannot be told apart from outside, so one line stands for both.
	if err := runStep(app, "Démarrage de l'agent-sandbox", "en marche", "échoué", func() error {
		return refreshSandbox(app, upgrade, force)
	}); err != nil {
		return failed(app, "up")
	}

	app.UI.Gap()

	if upgrade {
		app.UI.Done("Mise à jour terminée.")
	} else {
		app.UI.Done("Pour vérifier : " + app.UI.Cmd("boiste status") + ".")
	}

	return nil
}

// refreshSandbox asks the supervisor, started detached if no one answers, to recreate the agent-sandbox. A refusal while
// sessions are open comes back as the supervisor's message.
func refreshSandbox(app *clirun.App, upgrade, force bool) error {
	argv, err := supervisorArgv()
	if err != nil {
		return err
	}

	if err := supervisorEnsure(client.EnsureConfig{State: app.Paths.State, Argv: argv, Launch: client.StartDetached}); err != nil {
		return err
	}

	return supervisorRefresh(app.Paths.State, &rpc.RefreshRequest{Target: rpc.Target_TARGET_SANDBOX, Upgrade: upgrade, Force: force})
}

// Down is `boiste down`: the supervisor stops the agent-sandbox and the vMCP, then ends. Without a supervisor, the containers are
// stopped directly.
type Down struct{}

// Run stops the whole stack, volumes kept (boiste down).
func (Down) Run(app *clirun.App) error {
	clirun.Enter(app, "Arrêt de", "la pile")

	c, err := sandboxConfig(app)
	if err != nil {
		return prerequisite(app, "down", err)
	}

	// Without a supervisor, the containers are stopped directly: nothing else holds them.
	if _, err := client.Status(app.Paths.State); errors.Is(err, client.ErrNotRunning) {
		if err := runStep(app, "Arrêt des conteneurs", "", "échec", c.StopContainers); err != nil {
			return failed(app, "down")
		}

		return stopped(app)
	}

	sp := app.UI.Spin("Arrêt du superviseur")

	if err := client.Stop(app.Paths.State, false); err != nil {
		sp.Stop(ui.KO, "échec", err.Error())
		return failed(app, "down")
	}

	// The line is written once the supervisor has ended: it stops the containers before it exits.
	if !waitGone(func() (int, bool) {
		_, err := client.Status(app.Paths.State)
		return 1, err == nil
	}, stopTimeout) {
		sp.Stop(ui.KO, "délai de "+ui.Duration(stopTimeout)+" dépassé", "")
		return failed(app, "down")
	}

	sp.Stop(ui.OK, "", "")

	return stopped(app)
}

// stopped ends the envelope of down after a stop that went through.
func stopped(app *clirun.App) error {
	app.UI.Gap()
	app.UI.Done("Boiste arrêté : tous les services sont coupés, volumes conservés.")

	return nil
}

// prerequisite ends the envelope of cmd when a prerequisite fails before any step starts: its message, then the summary.
func prerequisite(app *clirun.App, cmd string, err error) error {
	app.UI.Line(ui.Line{State: ui.KO, Text: err.Error()})
	return failed(app, cmd)
}

// failed ends the envelope of cmd after a failure: a rail line, then the summary that says where the detail is (exit 1).
func failed(app *clirun.App, cmd string) error {
	app.UI.Gap()
	app.UI.Fail(cmd + " a échoué : voir ci-dessus.")

	return ui.ExitError{Code: 1}
}

// runStep runs one action of a command under a spinner labelled label, and ends its line: ✓ with okResult, or ✗ with the
// failure (see failure). It returns the error of the action, nil when it went through.
func runStep(app *clirun.App, label, okResult, failWord string, act func() error) error {
	sp := app.UI.Spin(label)

	err := act()
	if err == nil {
		sp.Stop(ui.OK, okResult, "")
		return nil
	}

	result, detail := failure(app.UI, err, failWord)
	sp.Stop(ui.KO, result, detail)

	return err
}

// failure is the result and the detail of a failed step: the word of the step, the command's name and exit code, and the end
// of its output; or the ceiling it passed. Any other error is shown as it is.
func failure(u *ui.UI, err error, word string) (result, detail string) {
	var (
		ce  *cmdError
		nst client.NotStartedError
	)

	switch {
	case errors.As(err, &ce) && ce.timeout > 0:
		return "délai de " + ui.Duration(ce.timeout) + " dépassé", ""
	case errors.As(err, &ce):
		return fmt.Sprintf("%s (%s, code %d)", word, ce.name, ce.code), ce.output
	case errors.As(err, &nst):
		return word, notStarted(u, nst)
	default:
		return word, err.Error()
	}
}

// supervisorLogTail is how many lines of the supervisor's log a failed start shows.
const supervisorLogTail = 8

// notStarted is the reason a supervisor did not answer, with the last lines of its log: the user reads them here, not in
// the file. Each line starts with its date, dim.
func notStarted(u *ui.UI, e client.NotStartedError) string {
	out := []string{fmt.Sprintf("le superviseur n'a pas démarré dans le délai de %s", e.Timeout)}

	lines, err := os.ReadFile(e.Log)
	if err != nil {
		return strings.Join(append(out, "journal illisible : "+e.Log), "\n")
	}

	all := strings.Split(strings.TrimRight(string(lines), "\n"), "\n")
	if len(all) > supervisorLogTail {
		all = all[len(all)-supervisorLogTail:]
	}

	for _, l := range all {
		out = append(out, logLine(u, l))
	}

	return strings.Join(out, "\n")
}

// logLine draws one line of the supervisor's log with its date in brackets and dim: "[2026-12-11 21:28:17] message". A line
// without a date is drawn as it is.
func logLine(u *ui.UI, l string) string {
	stamp, msg, ok := strings.Cut(l, " ")

	t, err := time.Parse(time.RFC3339, stamp)
	if !ok || err != nil {
		return l
	}

	return u.Dim("["+t.Format("2006-01-02 15:04:05")+"]") + " " + msg
}

// waitGone polls probe until it reports no live process, for at most timeout. It reports whether the process ended in time.
func waitGone(probe func() (int, bool), timeout time.Duration) bool {
	deadline := time.Now().Add(timeout)

	for {
		if _, alive := probe(); !alive {
			return true
		}

		if time.Now().After(deadline) {
			return false
		}

		time.Sleep(gonePoll)
	}
}

// gonePoll is the time between two checks of a stopping supervisor.
const gonePoll = 100 * time.Millisecond

// cmdError is a command that failed: it exited with code and output, or it passed its ceiling (timeout), then code is -1.
type cmdError struct {
	name    string        // the binary, by its base name: docker, go
	code    int           // the exit code
	output  string        // the end of its output, shown under the step
	timeout time.Duration // the ceiling it passed, 0 when it exited
}

func (e *cmdError) Error() string {
	if e.timeout > 0 {
		return fmt.Sprintf("%s : délai de %s dépassé", e.name, ui.Duration(e.timeout))
	}

	return fmt.Sprintf("%s : code %d : %s", e.name, e.code, e.output)
}

// realSandboxConfig wires stack.Config to the real docker and supervisor.
func realSandboxConfig(app *clirun.App) (stack.Config, error) {
	dockerBin, err := stack.Locate()
	if err != nil {
		return stack.Config{}, err
	}

	return stack.Config{
		Root:    app.Paths.Root,
		State:   app.Paths.State,
		Compose: stack.Compose{Bin: dockerBin, File: filepath.Join(app.Paths.Root, "compose.yaml")},
		VMCP:    true, // the vMCP is a compose service, started by up when vmcp.yaml has backends
		Run:     runCmd,
	}, nil
}

// runCmd runs one command with absolute name and fails on a non-zero exit or on its ceiling, as a cmdError. A stop has the
// short ceiling.
func runCmd(name string, args ...string) error {
	timeout := upTimeout
	if slices.Contains(args, "stop") {
		timeout = stopTimeout
	}

	res, err := exec.Run(exec.Cmd{Name: name, Args: args, Timeout: timeout})
	if errors.Is(err, context.DeadlineExceeded) {
		return &cmdError{name: filepath.Base(name), code: -1, timeout: timeout}
	}

	if err != nil {
		return err
	}

	if res.Code != 0 {
		out := strings.TrimSpace(res.Stderr)
		if out == "" {
			out = strings.TrimSpace(res.Stdout)
		}

		return &cmdError{name: filepath.Base(name), code: res.Code, output: out}
	}

	return nil
}

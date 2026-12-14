package cli

import (
	"errors"
	"github.com/axnic/la-boiste/internal/clirun"
	"github.com/axnic/la-boiste/internal/i18n"

	"github.com/axnic/la-boiste/internal/motd"
	"github.com/axnic/la-boiste/internal/rpc"
	"github.com/axnic/la-boiste/internal/supervisor/client"
	"github.com/axnic/la-boiste/internal/ui"
)

// Status is `la-boiste status`, on the host: the checks the supervisor reports for the agent-sandbox, its containers, its relay,
// its idle clock, its vMCP backends and the la-boiste-agent. It exits 1 on a KO. A supervisor that is not running is a state, not a KO.
type Status struct{}

// Run prints the state of the agent-sandbox (la-boiste status).
func (Status) Run(app *clirun.App) error {
	clirun.Enter(app, i18n.Sprintf("State of"), i18n.Sprintf("the agent-sandbox"))

	checks, err := client.Status(app.Paths.State)
	if errors.Is(err, client.ErrNotRunning) {
		app.UI.Gap()
		app.UI.Done(i18n.Sprintf("Supervisor stopped: run %s.", app.UI.Cmd("la-boiste up")))

		return nil
	}

	if err != nil {
		app.UI.Fail(err.Error())
		return ui.ExitError{Code: 1}
	}

	ko := false

	rows := make([]ui.Line, len(checks))
	for i, c := range checks {
		rows[i] = motd.CheckLine(c)
	}

	app.UI.Table(rows)

	for _, c := range checks {
		if c.Verdict == rpc.Verdict_VERDICT_KO || c.Verdict == rpc.Verdict_VERDICT_UNSPECIFIED {
			ko = true
		}
	}

	app.UI.Gap()

	if ko {
		app.UI.Fail(i18n.Sprintf("State KO: see above."))
		return ui.ExitError{Code: 1}
	}

	app.UI.Done(i18n.Sprintf("State OK."))

	return nil
}

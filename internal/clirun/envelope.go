package clirun

import (
	"github.com/axnic/la-boiste/internal/i18n"
	"github.com/axnic/la-boiste/internal/ui"
)

// Enter opens the envelope of a command: its header (ux.md §2).
func Enter(app *App, title1, title2 string) {
	app.UI.Header(title1, title2)
}

// StepFailed ends the envelope of cmd after one of its steps failed: the step's line in ✗ with err under it, then
// the summary (ux.md §9, exit code 1).
func StepFailed(app *App, cmd, step string, err error) error {
	app.UI.Line(ui.Line{State: ui.KO, Text: i18n.Sprintf("%s : failed", step), Detail: err.Error()})
	app.UI.Gap()
	app.UI.Fail(i18n.Sprintf("%s failed: see above.", cmd))

	return ui.ExitError{Code: 1}
}

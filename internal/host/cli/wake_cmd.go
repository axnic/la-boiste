package cli

import (
	"github.com/axnic/boiste/internal/clirun"
	"github.com/axnic/boiste/internal/supervisor/client"
)

// Wake is `boiste wake`: the idle timer of the supervisor. It starts the supervisor when no one answers, and its status call
// restarts the idle clock. It starts nothing else and relays nothing: `boiste ssh` does that.
type Wake struct{}

// Run is `boiste wake`.
func (Wake) Run(app *clirun.App) error {
	argv, err := supervisorArgv()
	if err != nil {
		return err
	}

	if err := client.Ensure(client.EnsureConfig{
		State:  app.Paths.State,
		Argv:   argv,
		Launch: client.StartDetached,
		P:      app.P,
	}); err != nil {
		return err
	}

	_, err = client.Status(app.Paths.State)

	return err
}

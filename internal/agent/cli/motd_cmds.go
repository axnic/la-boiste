package cli

import (
	"context"
	"fmt"

	"github.com/axnic/la-boiste/internal/clirun"
	"github.com/axnic/la-boiste/internal/motd"
)

// Motd is `la-boiste-agent motd`, the banner of the agent-sandbox shell. It exits 0 whatever it finds: a banner must never
// fail the login.
type Motd struct{}

// Run prints the banner, which carries its own header.
func (Motd) Run(app *clirun.App) error {
	fmt.Fprint(app.Env.Stdout, motd.Banner(context.Background(), app.Env))
	return nil
}

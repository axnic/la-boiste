// Package clirun is what the two command lines share: the App commands run with, the Kong runner that parses a
// command line and turns its result into an exit code, and the envelope helpers. The host command line (host/cli) and
// the agent command line (agent/cli) each build their own Kong root on top of it.
package clirun

import (
	"github.com/axnic/boiste/internal/store"
	"github.com/axnic/boiste/internal/ui"
)

// App is what a command runs with. Commands receive it from Kong; the runner and compose fields come with the
// commands that need them.
type App struct {
	UI    *ui.UI
	Paths store.Paths
	Env   store.Env
}

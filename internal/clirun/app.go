// Package clirun is what the two command lines share: the App commands run with, the runner that executes a cobra
// command tree and turns its result into an exit code, and the envelope helpers. The host command line (host/cli) and
// the agent command line (agent/cli) each build their own cobra tree on top of it.
package clirun

import (
	"golang.org/x/text/message"

	"github.com/axnic/boiste/internal/store"
	"github.com/axnic/boiste/internal/ui"
)

// App is what a command runs with. Commands receive it from the runner; the runner and compose fields come with the
// commands that need them. P is the printer of the messages.
type App struct {
	UI    *ui.UI
	Paths store.Paths
	Env   store.Env
	P     *message.Printer
}

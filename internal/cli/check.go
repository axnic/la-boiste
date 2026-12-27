package cli

import (
	"github.com/spf13/cobra"

	"la-boiste/internal/approval"
	"la-boiste/internal/diagnostic"
	"la-boiste/internal/render"
)

func newCheckCmd(a *app) *cobra.Command {
	return &cobra.Command{
		Use:     "check",
		GroupID: "inspect",
		Short:   "Check the configuration",
		Args:    maxArgs(0),
		RunE: func(_ *cobra.Command, _ []string) error {
			return runCheck(a.ui(), a.file)
		},
	}
}

// runCheck reports every problem of the configuration, and runs
// nothing. doctor checks the Host. A failed check ends with exit code 1.
func runCheck(u *render.Terminal, file string) error {
	file, abs, err := configFile(file)
	if err != nil {
		return err
	}

	name, report := diagnostic.Run(abs, approval.Unapproved)
	render.Check(u, name, file, report)

	if report.Failed() {
		return silent()
	}

	if isAgent() {
		u.Warn("AI agent: a valid file is not a validated file. Run la-boiste plan now and show it to the user.")
	}

	return nil
}

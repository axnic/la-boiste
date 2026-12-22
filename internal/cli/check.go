package cli

import (
	"context"

	"github.com/spf13/cobra"

	"la-boiste/internal/approval"
	"la-boiste/internal/diagnostic"
	"la-boiste/internal/render"
)

func newCheckCmd(a *app) *cobra.Command {
	return &cobra.Command{
		Use:     "check",
		GroupID: "inspect",
		Short:   "Check the configuration and the Host",
		Args:    maxArgs(0),
		RunE: func(cmd *cobra.Command, _ []string) error {
			return runCheck(cmd.Context(), a.ui(), a.file)
		},
	}
}

// runCheck reports every problem of the configuration and of the Host, and
// runs nothing. A failed check ends with exit code 1.
func runCheck(ctx context.Context, u *render.Terminal, file string) error {
	file, abs, err := configFile(file)
	if err != nil {
		return err
	}

	name, report := diagnostic.Run(ctx, abs, approval.Unapproved)
	render.Check(u, name, file, report)

	if report.Failed() {
		return silent()
	}

	return nil
}

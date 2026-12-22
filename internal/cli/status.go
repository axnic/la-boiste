package cli

import (
	"context"

	"github.com/spf13/cobra"

	"la-boiste/internal/environment"
	"la-boiste/internal/render"
)

// statusOptions holds the flags of status.
type statusOptions struct {
	format choice // --format
}

func newStatusCmd(a *app) *cobra.Command {
	o := &statusOptions{format: formatChoice("human", "json")}
	cmd := &cobra.Command{
		Use:     "status [NAME] [OPTIONS]",
		GroupID: "inspect",
		Short:   "Show the daemon, its services, the sandbox and what is stale",
		Args:    maxArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			env, _, err := a.environment(args, fromFile)
			if err != nil {
				return err
			}

			return o.run(cmd.Context(), env, a.ui())
		},
	}
	cmd.Flags().Var(&o.format, "format", "Output format: human or json")

	return cmd
}

func (o *statusOptions) run(ctx context.Context, env *environment.Environment, u *render.Terminal) error {
	s := env.Status(ctx)
	if o.format.v == "json" {
		return u.JSON(s)
	}

	render.Status(u, s)

	return nil
}

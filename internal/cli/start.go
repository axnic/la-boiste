package cli

import (
	"context"

	"github.com/spf13/cobra"

	"la-boiste/internal/environment"
)

func newStartCmd(a *app) *cobra.Command {
	return withAllowHelp(&cobra.Command{
		Use:     "start [NAME] [OPTIONS]",
		GroupID: "env",
		Short:   "Start the environment (builds, validates, creates the sandbox)",
		Args:    maxArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			env, _, err := a.environment(args, fromFile)
			if err != nil {
				return err
			}

			return runStart(cmd.Context(), a, env)
		},
	})
}

func runStart(ctx context.Context, a *app, env *environment.Environment) error {
	if err := env.CheckOwner(); err != nil {
		return err
	}

	if err := env.CheckVolumes(ctx); err != nil { // before the validation: a change that cannot apply needs no approval
		return err
	}

	u := a.ui()

	run, err := a.validate(env, u, "start", true, func(env *environment.Environment) []environment.Build { return env.PendingBuilds(false) })
	if err != nil {
		return err
	}

	return env.WithRunner(run).Start(ctx, newFeedback(u))
}

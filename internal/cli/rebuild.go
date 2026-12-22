package cli

import (
	"context"

	"github.com/spf13/cobra"

	"la-boiste/internal/environment"
)

func newRebuildCmd(a *app) *cobra.Command {
	return withAllowHelp(&cobra.Command{
		Use:     "rebuild [NAME] [OPTIONS]",
		GroupID: "env",
		Short:   "Create a new sandbox from rebuilt images",
		Args:    maxArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			env, _, err := a.environment(args, fromFile)
			if err != nil {
				return err
			}

			return runRebuild(cmd.Context(), a, env)
		},
	})
}

func runRebuild(ctx context.Context, a *app, env *environment.Environment) error {
	if err := env.CheckOwner(); err != nil {
		return err
	}

	if err := env.CheckVolumes(ctx); err != nil { // before the validation: a change that cannot apply needs no approval
		return err
	}

	u := a.ui()

	run, err := a.validate(env, u, "rebuild", true, (*environment.Environment).RebuildTargets)
	if err != nil {
		return err
	}

	return env.WithRunner(run).Rebuild(ctx, feedback{u})
}

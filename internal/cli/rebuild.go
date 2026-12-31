package cli

import (
	"context"

	"github.com/spf13/cobra"

	"la-boiste/internal/environment"
)

func newRebuildCmd(a *app) *cobra.Command {
	var noCache bool

	cmd := withAllowHelp(&cobra.Command{
		Use:     "rebuild [NAME] [OPTIONS]",
		GroupID: "env",
		Short:   "Rebuild the images and replace the main MicroVM",
		Args:    maxArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			env, _, err := a.environment(args, fromFile)
			if err != nil {
				return err
			}

			if noCache {
				env = env.WithoutCache()
			}

			return runRebuild(cmd.Context(), a, env)
		},
	})
	cmd.Flags().BoolVar(&noCache, "no-cache", false, "Run every step of the builds again")

	return cmd
}

func runRebuild(ctx context.Context, a *app, env *environment.Environment) error {
	if err := env.CheckOwner(); err != nil {
		return err
	}

	if err := env.CheckVolumes(ctx); err != nil { // before the validation: a change that cannot apply needs no approval
		return err
	}

	u := a.ui()

	// The user validates the keys of the "auto" known hosts, so they come first.
	if err := env.Lock(ctx, newFeedback(u), false); err != nil {
		return err
	}

	run, err := a.validate(env, u, "rebuild", true, nil, (*environment.Environment).RebuildTargets)
	if err != nil {
		return err
	}

	env, f := env.WithRunner(run), newFeedback(u)

	return f.finish(ctx, env, env.Rebuild(ctx, f))
}

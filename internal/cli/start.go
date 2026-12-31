package cli

import (
	"context"

	"github.com/spf13/cobra"

	"la-boiste/internal/environment"
)

func newStartCmd(a *app) *cobra.Command {
	var skipBuild bool

	cmd := withAllowHelp(&cobra.Command{
		Use:     "start [NAME] [OPTIONS]",
		GroupID: "env",
		Short:   "Start the sandbox (validates, builds, creates the MicroVMs)",
		Args:    maxArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			env, _, err := a.environment(args, fromFile)
			if err != nil {
				return err
			}

			return runStart(cmd.Context(), a, env, skipBuild)
		},
	})
	cmd.Flags().BoolVar(&skipBuild, "skip-build", false, "Keep the images that exist, and apply the other changes")

	return cmd
}

func runStart(ctx context.Context, a *app, env *environment.Environment, skipBuild bool) error {
	if err := env.CheckOwner(); err != nil {
		return err
	}

	if err := env.CheckVolumes(ctx); err != nil { // before the validation: a change that cannot apply needs no approval
		return err
	}

	u := a.ui()

	command, missing := "start", env.MissingImage()
	builds := func(env *environment.Environment) []environment.Build { return env.PendingBuilds(false) }

	if skipBuild {
		if missing != nil { // before the validation too
			return missing
		}

		command, builds = "start --skip-build", func(*environment.Environment) []environment.Build { return nil }
	}

	var skip *bool // where the user can answer "s"
	if missing == nil {
		skip = &skipBuild
	}

	// The user validates the keys of the "auto" known hosts, so they come first.
	if err := env.Lock(ctx, newFeedback(u), false); err != nil {
		return err
	}

	run, err := a.validate(env, u, command, true, skip, builds)
	if err != nil {
		return err
	}

	if skipBuild {
		env = env.WithoutBuild()
	}

	env, f := env.WithRunner(run), newFeedback(u)

	return f.finish(ctx, env, env.Start(ctx, f))
}

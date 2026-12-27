package cli

import (
	"context"

	"github.com/spf13/cobra"

	"la-boiste/internal/environment"
	"la-boiste/internal/render"
)

// buildOptions holds the flags of build.
type buildOptions struct {
	all     bool // --all
	noCache bool // --no-cache
}

func newBuildCmd(a *app) *cobra.Command {
	o := &buildOptions{}
	cmd := withAllowHelp(&cobra.Command{
		Use:     "build [NAME] [OPTIONS]",
		GroupID: "env",
		Short:   "Build the missing and stale images, without starting",
		Args:    maxArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			env, _, err := a.environment(args, fromFile)
			if err != nil {
				return err
			}

			if o.noCache { // a current image too: its packages can be old
				o.all, env = true, env.WithoutCache()
			}

			return o.run(cmd.Context(), a, env)
		},
	})
	cmd.Flags().BoolVar(&o.all, "all", false, "Build every image, not only the missing and stale ones")

	cmd.Flags().BoolVar(&o.noCache, "no-cache", false, "Build every image, and run every step again")

	return cmd
}

// run builds the images and starts nothing: the next start uses them.
func (o *buildOptions) run(ctx context.Context, a *app, env *environment.Environment) error {
	if err := env.CheckOwner(); err != nil {
		return err
	}

	u := a.ui()

	run, err := a.validate(env, u, "build", false, nil, func(env *environment.Environment) []environment.Build { return env.PendingBuilds(o.all) })
	if err != nil {
		return err
	}

	result, err := env.WithRunner(run).Build(ctx, newFeedback(u), o.all)
	if err != nil {
		return err
	}

	render.Built(u, result)

	return nil
}

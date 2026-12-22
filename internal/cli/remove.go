package cli

import (
	"context"

	"github.com/spf13/cobra"

	"la-boiste/internal/environment"
	"la-boiste/internal/render"
)

func newRemoveCmd(a *app) *cobra.Command {
	return &cobra.Command{
		Use:     "remove [NAME]",
		Aliases: []string{"rm"},
		GroupID: "env",
		Short:   "Remove the sandbox, its images and the state",
		Args:    maxArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			env, _, err := a.environment(args, fromFrozen)
			if err != nil {
				return err
			}

			return runRemove(cmd.Context(), env, a.ui())
		},
	}
}

func runRemove(ctx context.Context, env *environment.Environment, u *render.Terminal) error {
	steps, err := env.Remove(ctx)

	lines := make([]render.Step, 0, len(steps))
	for _, s := range steps {
		lines = append(lines, render.EnvironmentStep(s))
	}

	u.Steps(lines...)

	return err
}

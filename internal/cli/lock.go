package cli

import (
	"context"

	"github.com/spf13/cobra"

	"la-boiste/internal/environment"
	"la-boiste/internal/render"
)

// lockOptions holds the flags of lock.
type lockOptions struct {
	update bool // --update
}

func newLockCmd(a *app) *cobra.Command {
	o := &lockOptions{}
	cmd := &cobra.Command{
		Use:     "lock [OPTIONS]",
		GroupID: "use",
		Short:   `Resolve the "auto" host keys of Boistefile.lock`,
		Args:    maxArgs(0),
		RunE: func(cmd *cobra.Command, args []string) error {
			env, _, err := a.environment(args, fromFile)
			if err != nil {
				return err
			}

			return o.run(cmd.Context(), env, a.ui())
		},
	}
	cmd.Flags().BoolVar(&o.update, "update", false, "Resolve the keys already in Boistefile.lock again")

	return cmd
}

func (o *lockOptions) run(ctx context.Context, env *environment.Environment, u *render.Terminal) error {
	if len(env.Spec.KnownHosts()) == 0 {
		u.Info("no knownHosts in the file: nothing to resolve")

		return nil
	}

	if err := env.Lock(ctx, newFeedback(u), o.update); err != nil {
		return err
	}

	u.Info("Boistefile.lock is up to date (la-boiste lock --update resolves again)")

	return nil
}

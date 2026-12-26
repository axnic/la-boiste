package cli

import (
	"github.com/spf13/cobra"
)

func newStopCmd(a *app) *cobra.Command {
	return &cobra.Command{
		Use:     "stop [NAME]",
		GroupID: "env",
		Short:   "Stop the environment",
		Args:    maxArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			env, _, err := a.environment(args, fromFrozen)
			if err != nil {
				return err
			}

			return env.Stop(cmd.Context(), newFeedback(a.ui()))
		},
	}
}

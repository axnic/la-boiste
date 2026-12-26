package cli

import (
	"log/slog"
	"os"

	"github.com/spf13/cobra"

	"la-boiste/internal/approval"
	"la-boiste/internal/environment"
	"la-boiste/internal/runtime/state"
)

// newDaemonCmd is hidden: it is the process that start spawns.
func newDaemonCmd() *cobra.Command {
	return &cobra.Command{
		Use:                "daemon <STATE_DIR>",
		Short:              "The process of start",
		Hidden:             true,
		DisableFlagParsing: true,
		PersistentPreRun:   func(*cobra.Command, []string) {}, // the daemon handles its signals
		RunE: func(_ *cobra.Command, args []string) error {
			slog.SetDefault(slog.New(slog.NewTextHandler(os.Stderr, nil)))

			dir := state.Dir(args[0])

			return environment.RunDaemon(dir, approval.Runner(dir), func(command string) (bool, error) {
				pending, err := approval.Pending(dir, []string{command})

				return len(pending) == 0, err
			})
		},
	}
}

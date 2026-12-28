// Package cli is the command line of la boiste:
//
//	la-boiste [-c FILE] <COMMAND> [NAME] [OPTIONS]
//
// The commands are init, doctor, start, stop, rebuild, build, remove, list, status, plan,
// check, logs, ssh, port-forward, lock, volume, image and system. onboarding is hidden: it is for AI agents. Two are internal: connect (the SSH
// ProxyCommand) and daemon (the process that start spawns). Each command has
// its file.
//
// This package parses the command line, asks the user, and shows the results
// with internal/render. It has no logic of its own: internal/environment,
// internal/diagnostic and internal/approval do the work.
package cli

import (
	"context"
	"fmt"
	"io"
	"os"
	"os/signal"
	"syscall"

	"github.com/spf13/cobra"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"

	"la-boiste/internal/telemetry"
)

// Version is the version that --version shows. cmd/la-boiste sets it.
var Version = "dev"

// Main runs the command line args and returns the exit code. stdin gives the
// answers of the user.
func Main(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	cobra.EnableCommandSorting = false // the order of the help is the one of newRoot

	a := newApp(stdin, stdout, stderr)
	root := newRoot(a)
	root.SetOut(stdout)
	root.SetErr(stderr)
	root.SetArgs(a.stripAllows(root, args))

	// Telemetry is off without an OTLP endpoint in the OTEL_* variables.
	shutdown, terr := telemetry.Init(context.Background(), Version)
	if terr != nil {
		_, _ = fmt.Fprintf(stderr, "la-boiste: telemetry is off: %v\n", terr) // a failed write to stderr has no remedy
	}

	defer func() { _ = shutdown(context.Background()) }() // best effort: a flush that fails changes no result

	ctx, span := telemetry.Tracer().Start(context.Background(), "la_boiste.command")
	defer span.End()

	cmd, err := root.ExecuteContextC(ctx)
	if cmd != nil {
		span.SetName("la_boiste." + cmd.Name()) // the name of the command only: no argument, no path
	}

	if err == nil {
		return 0
	}

	// The type of the error, not its text: a message may hold a value of the user.
	span.SetAttributes(attribute.String("error.type", fmt.Sprintf("%T", err)))
	span.SetStatus(codes.Error, "command failed")

	if a.envName != "" {
		err = environmentError(err, a.envName)
	}

	return report(a.ui(), flagError(cmd, err))
}

// newRoot is the command line: the root command, its global flags and its
// groups of commands. The flags go to a.
func newRoot(a *app) *cobra.Command {
	root := &cobra.Command{
		Use:     "la-boiste [OPTIONS] <COMMAND>",
		Short:   "Run AI coding agents in a MicroVM sandbox",
		Version: Version,
		Long: `la-boiste: run AI coding agents in a MicroVM sandbox.

The commands on one sandbox take its <NAME>: la-boiste stop quickstart.
Without a name, they use --config, or the Boistefile of the folder.`,
		Args:                       cobra.ArbitraryArgs,
		SilenceErrors:              true,
		SilenceUsage:               true,
		TraverseChildren:           true,
		DisableFlagsInUseLine:      true,
		SuggestionsMinimumDistance: 2,
		CompletionOptions:          cobra.CompletionOptions{HiddenDefaultCmd: false},
		// Ctrl-C and TERM cancel the calls to the daemon. The first one gives the
		// signals back, so that a second one stops what does not look at the context.
		PersistentPreRun: func(cmd *cobra.Command, _ []string) {
			ctx, stop := signal.NotifyContext(cmd.Context(), os.Interrupt, syscall.SIGTERM)
			context.AfterFunc(ctx, stop)
			cmd.SetContext(ctx)
		},
		RunE: func(cmd *cobra.Command, args []string) error {
			if len(args) == 0 {
				cmd.SetOut(cmd.ErrOrStderr())
				cmd.Help() //nolint:errcheck // the help goes to the terminal

				return silentError{2}
			}

			return unknownSub(cmd, args[0])
		},
	}
	pf := root.PersistentFlags()
	pf.StringVarP(&a.file, "config", "c", "", "Configuration `FILE` (default: Boistefile, then Boistefile.cue)")
	pf.Var(&a.color, "color", "When to use colours: auto, always or never")

	// The order of the groups and of the commands is the order of the help
	// and of the suggestions.
	root.AddGroup(
		&cobra.Group{ID: "begin", Title: "Get started:"},
		&cobra.Group{ID: "env", Title: "Sandbox:"},
		&cobra.Group{ID: "inspect", Title: "Inspect:"},
		&cobra.Group{ID: "use", Title: "Use:"},
		&cobra.Group{ID: "host", Title: "Host:"},
	)
	root.AddCommand(
		newInitCmd(a),
		newOnboardingCmd(a),
		newDoctorCmd(a),
		newStartCmd(a),
		newStopCmd(a),
		newRebuildCmd(a),
		newBuildCmd(a),
		newRemoveCmd(a),
		newListCmd(a),
		newStatusCmd(a),
		newPlanCmd(a),
		newCheckCmd(a),
		newLogsCmd(a),
		newSSHCmd(a),
		newPortForwardCmd(a),
		newLockCmd(a),
		newVolumeCmd(a),
		newImageCmd(a),
		newSystemCmd(a),
		newConnectCmd(a),
		newDaemonCmd(),
	)

	for _, cmd := range root.Commands() {
		cmd.DisableFlagsInUseLine = true
	}

	addCompletion(root)

	return root
}

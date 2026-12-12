package clirun

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
	"golang.org/x/text/message"

	"github.com/axnic/boiste/internal/store"
	"github.com/axnic/boiste/internal/ui"
)

// ExitStatusError ends the process with Code and prints nothing: `supervisor run` returns supervisor.ExitIdle this way.
// Run turns it into the exit code of the process.
type ExitStatusError struct{ Code int }

func (e ExitStatusError) Error() string { return fmt.Sprintf("exit %d", e.Code) }

// Action is the RunE of a command: it builds the App when the command runs, not when the command line is parsed, so that
// --help needs no path. Its errors are the command's own (Execute tells them from the usage errors of cobra).
func Action(env store.Env, run func(app *App, args []string) error) func(*cobra.Command, []string) error {
	return func(cmd *cobra.Command, args []string) error {
		app, ok := cmd.Context().Value(appKey{}).(*App)
		if !ok {
			var err error
			if app, err = buildApp(env); err != nil {
				return failure{err}
			}
		}

		if err := run(app, args); err != nil {
			return failure{err}
		}

		return nil
	}
}

// appKey carries an App in a context: the tests run commands with their own App.
type appKey struct{}

// WithApp returns ctx carrying app, which the commands run with instead of the App of the environment.
func WithApp(ctx context.Context, app *App) context.Context {
	return context.WithValue(ctx, appKey{}, app)
}

// Invoke runs root with args under ctx and returns the error of the command, which Execute would print and turn into
// an exit code. The tests use it.
func Invoke(ctx context.Context, root *cobra.Command, args ...string) error {
	root.SetArgs(args)
	root.SetOut(io.Discard)
	root.SetErr(io.Discard)
	root.SilenceErrors = true
	root.SilenceUsage = true

	return root.ExecuteContext(ctx)
}

// failure marks an error returned by a command. Any other error of Execute is a usage error.
type failure struct{ err error }

func (f failure) Error() string { return f.err.Error() }
func (f failure) Unwrap() error { return f.err }

// Execute runs root with args (without the program name) and writes its output to env. It returns the exit code: 2 for
// a usage error, 1 for a failed command, and the code of an ExitStatusError or ui.ExitError as it is. With no argument
// it prints the help.
func Execute(root *cobra.Command, args []string, env store.Env) int {
	if len(args) == 0 {
		args = []string{"--help"}
	}

	root.SetArgs(args)
	root.SetOut(env.Stdout)
	root.SetErr(env.Stderr)
	root.SilenceErrors = true
	root.SilenceUsage = true

	err := root.Execute()
	if err == nil {
		return 0
	}

	f, ok := errors.AsType[failure](err)
	if !ok {
		printErr(env.Stderr, root.Name(), err)
		return 2
	}

	err = f.err
	if st, ok := errors.AsType[ExitStatusError](err); ok {
		return st.Code
	}

	// The envelope has already said why: nothing more is printed.
	if ex, ok := errors.AsType[ui.ExitError](err); ok {
		return ex.Code
	}

	printErr(env.Stderr, root.Name(), err)

	return 1
}

// printErr writes err as one line on w, prefixed with the name of the binary unless the message already starts with "boiste"
// (mcp, wake and up write their own).
func printErr(w io.Writer, name string, err error) {
	msg := err.Error()
	if !strings.HasPrefix(msg, "boiste") {
		msg = name + ": " + msg
	}

	fmt.Fprintln(w, msg)
}

// buildApp builds what the commands run with: the UI on the terminal, the paths of this checkout, the environment.
func buildApp(env store.Env) (*App, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return nil, err
	}

	exe, err := os.Executable()
	if err != nil {
		return nil, err
	}

	paths, err := store.ResolvePaths(env, home, exe)
	if err != nil {
		return nil, err
	}

	return &App{UI: ui.New(env.Stdout), Paths: paths, Env: env, P: env.P}, nil
}

// NewRoot is the root command of a binary: no arguments of its own, and no completion command of cobra's (boiste has
// its own, see the completion command). desc is the translated description.
func NewRoot(p *message.Printer, name, desc string) *cobra.Command {
	root := Group(p, name, desc)
	root.CompletionOptions.DisableDefaultCmd = true
	carapace.Gen(root)
	root.AddCommand(completionCmd(p, root))

	return root
}

// completionCmd is `completion SHELL`: the script that completes the commands of root in SHELL. The script is generated
// by carapace, which knows bash, zsh, fish and nushell.
func completionCmd(p *message.Printer, root *cobra.Command) *cobra.Command {
	return &cobra.Command{
		Use:       "completion SHELL",
		Short:     p.Sprintf("script of the command completion, for bash, zsh, fish or nushell"),
		Args:      cobra.MatchAll(cobra.ExactArgs(1), cobra.OnlyValidArgs),
		ValidArgs: []string{"bash", "zsh", "fish", "nushell"},
		RunE: func(cmd *cobra.Command, args []string) error {
			gen, _, err := root.Find([]string{"_carapace"})
			if err != nil {
				return err
			}

			gen.SetOut(cmd.OutOrStdout())
			gen.SetErr(cmd.ErrOrStderr())

			gen.Run(gen, args)

			return nil
		},
	}
}

// Group is a command that holds sub-commands. Alone it prints its help and is a usage error (exit 2), as the sub-command
// is missing; a word that is not one of its sub-commands is a usage error too (cobra's Args). desc is the translated
// description; p formats the error of a missing sub-command.
func Group(p *message.Printer, name, desc string) *cobra.Command {
	return &cobra.Command{
		Use:          name,
		Short:        desc,
		Args:         cobra.NoArgs,
		SilenceUsage: true,
		RunE: func(cmd *cobra.Command, _ []string) error {
			if err := cmd.Help(); err != nil {
				return err
			}

			return fmt.Errorf("%s", p.Sprintf("%s : give a sub-command", cmd.CommandPath()))
		},
	}
}

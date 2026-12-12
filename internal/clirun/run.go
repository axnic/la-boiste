package clirun

import (
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/alecthomas/kong"

	"github.com/axnic/boiste/internal/store"
	"github.com/axnic/boiste/internal/ui"
)

// ExitStatusError ends the process with Code and prints nothing: `supervisor run` returns supervisor.ExitIdle this way.
// Run turns it into the exit code of the process.
type ExitStatusError struct{ Code int }

func (e ExitStatusError) Error() string { return fmt.Sprintf("exit %d", e.Code) }

// Run parses args (without the program name) against root, runs the command, writes the help and the errors to env,
// and returns the exit code: 2 for a usage error, 1 for any other failure, and the code of an ExitStatusError as it
// is. With no argument it prints the help. name is the binary, desc its one-line description.
func Run(root any, name, desc string, args []string, env store.Env) int {
	if len(args) == 0 {
		args = []string{"--help"}
	}

	exit := -1

	parser, err := kong.New(root,
		kong.Name(name),
		kong.Description(desc),
		kong.Writers(env.Stdout, env.Stderr),
		// Kong would end the process after --help; the code is kept and Parse returns it.
		kong.Exit(func(code int) { exit = code }),
	)
	if err != nil {
		printErr(env.Stderr, name, err)
		return 1
	}

	ctx, err := parser.Parse(args)

	if exit >= 0 {
		return exit
	}

	if err != nil {
		printErr(env.Stderr, name, err)
		return 2
	}

	app, err := buildApp(env)
	if err != nil {
		printErr(env.Stderr, name, err)
		return 1
	}

	if err := ctx.Run(app); err != nil {
		if st, ok := errors.AsType[ExitStatusError](err); ok {
			return st.Code
		}
		// The envelope has already said why: nothing more is printed.
		if ex, ok := errors.AsType[ui.ExitError](err); ok {
			return ex.Code
		}

		printErr(env.Stderr, name, err)

		return 1
	}

	return 0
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

	return &App{UI: ui.New(env.Stdout), Paths: paths, Env: env}, nil
}

package cli

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"golang.org/x/term"

	"la-boiste/internal/approval"
	"la-boiste/internal/environment"
	"la-boiste/internal/render"
)

// app holds what the commands share. Main makes one for each run.
type app struct {
	file           string // the value of --config
	color          choice // the value of --color
	stdin          io.Reader
	stdout, stderr io.Writer
	// allowed holds the IDs validated by --allow-<id> or by a "y" in the
	// terminal. Main fills it from the command line before cobra parses the
	// flags.
	allowed approval.Allowed
	// in reads the answers of the user. It is shared: a second reader would
	// lose what the first one buffered.
	in *bufio.Reader
	// envName is the environment that environment loaded. Main gives this
	// name to the errors of the command.
	envName string
}

func newApp(stdin io.Reader, stdout, stderr io.Writer) *app {
	return &app{
		color:   choice{name: "color", meta: "WHEN", v: "auto", allowed: []string{"auto", "always", "never"}},
		stdin:   stdin,
		stdout:  stdout,
		stderr:  stderr,
		allowed: approval.Allowed{},
		in:      bufio.NewReader(stdin),
	}
}

// ui is the terminal. Call it after cobra parses the flags: it reads --color.
func (a *app) ui() *render.Terminal { return render.New(a.stdout, a.stderr, a.color.v) }

// isTerminal reports a terminal on the standard input.
func (a *app) isTerminal() bool { return isTTY(a.stdin) }

// canAsk reports that a question can be asked: the user can answer it (standard
// input) and can see it (standard output).
func (a *app) canAsk() bool { return a.isTerminal() && isTTY(a.stdout) }

// isTTY reports that stream is a terminal.
func isTTY(stream any) bool {
	f, ok := stream.(*os.File)

	return ok && term.IsTerminal(int(f.Fd()))
}

// environment loads the environment of a command on one environment. The
// first argument is its name, unless it starts with "-". Without a name, it
// is the file of --config, or the Boistefile of the folder. load says how a
// name loads. It returns the arguments after the name.
func (a *app) environment(args []string, load byName) (*environment.Environment, []string, error) {
	var name string
	if len(args) > 0 && !strings.HasPrefix(args[0], "-") {
		name, args = args[0], args[1:]
	}

	env, err := envFor(a.file, name, load)
	if err != nil {
		return nil, nil, environmentError(err, name)
	}

	a.envName = env.Spec.Name

	return env, args, nil
}

// byName says how a command loads an environment that it gets by its name.
type byName int

const (
	// fromFile loads the configuration file recorded at the last start: the
	// command works with the current configuration.
	fromFile byName = iota
	// fromFrozen loads the frozen copy of the last start: the command works
	// when the file moved or is gone (stop, remove, logs, ssh).
	fromFrozen
)

// envFor loads the environment of a command: by its name (as load says), or
// from --config, or from the Boistefile of the folder.
func envFor(file, name string, load byName) (*environment.Environment, error) {
	if name != "" {
		if file != "" {
			return nil, badUsage("a name and --config together: give one")
		}

		if load == fromFrozen {
			return environment.FrozenByName(name)
		}

		return environment.ByName(name)
	}

	_, abs, err := configFile(file)
	if err != nil {
		return nil, err
	}

	return environment.Load(abs)
}

// configFile is the configuration file of a command without a name: file
// (--config), or the one of the current folder, Boistefile then
// Boistefile.cue. It returns the file as given and its absolute path.
func configFile(file string) (given, abs string, err error) {
	if file == "" {
		file, err = discover()
		if err != nil {
			return "", "", err
		}
	}

	abs, err = filepath.Abs(file)
	if err != nil {
		return "", "", fmt.Errorf("find %s: %w", file, err)
	}

	return file, abs, nil
}

// discover finds the configuration of the current folder.
func discover() (string, error) {
	for _, n := range []string{"Boistefile", "Boistefile.cue"} {
		if _, err := os.Stat(n); err == nil {
			return n, nil
		}
	}

	return "", cliError("no Boistefile or Boistefile.cue in this folder", "", "go to the folder of the sandbox, use '--config <FILE>', or run 'la-boiste list' to see the sandboxes already started on this Host")
}

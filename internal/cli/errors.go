package cli

import (
	"errors"
	"fmt"
	"os"
	"strings"

	"la-boiste/internal/environment"
	"la-boiste/internal/grammar"
	"la-boiste/internal/render"
)

// silentError ends the command with its exit code and no message: it was shown.
type silentError struct{ code int }

func (silentError) Error() string { return "" }

// report prints the error and gives the exit code: 3 when the user must
// validate, 2 for a usage error, 1 for the others.
func report(u *render.Terminal, err error) int {
	if needsUser, ok := errors.AsType[*needsUserError](err); ok {
		render.NeedsValidation(u.Err, u.ErrPen, needsUser.validation, isAgent())

		return 3
	}

	if silentErr, ok := errors.AsType[silentError](err); ok {
		return silentErr.code
	}

	_, _ = fmt.Fprint(u.Err, render.FormatError(u.ErrPen, err)) // the exit code tells it too
	if cliErr, ok := errors.AsType[*render.Error](err); ok {
		return cliErr.Code
	}

	return 1
}

// isAgent reports an AI agent: LB_AGENT=1, or the variable of a known agent.
func isAgent() bool {
	for _, v := range []string{"LB_AGENT", "CLAUDECODE", "AI_AGENT", "GEMINI_CLI", "CURSOR_AGENT", "CODEX_SANDBOX"} {
		if os.Getenv(v) != "" {
			return true
		}
	}

	return false
}

// needsUserError is the error of a command that needs a validation and has no
// terminal: it exits with code 3. render.NeedsValidation shows it.
type needsUserError struct {
	validation render.Validation
}

// Error counts the things to validate.
func (n *needsUserError) Error() string {
	verb := " need"
	if len(n.validation.Items) == 1 {
		verb = " needs"
	}

	return grammar.Count(len(n.validation.Items), "thing") + verb + " the validation of the user"
}

// environmentError gives the errors of internal/environment the words of the
// CLI: the flags and the commands that solve them. name is the environment.
func environmentError(err error, name string) error {
	var (
		gone   *environment.FileGoneError
		owner  *environment.OwnerError
		build  *environment.BuildError
		volume *environment.VolumeMismatchError
		image  *environment.MissingImageError
	)
	switch {
	case errors.Is(err, environment.ErrNotFound):
		tip := render.SimilarTip("sandbox", name, environment.Names())
		if tip != "" {
			tip += "  (la-boiste list shows all of them)"
		} else {
			tip = "la-boiste list shows the sandboxes of this Host"
		}

		return usageErr("", fmt.Sprintf("no sandbox named '%s'", name), name, tip) // flagError adds the usage line
	case errors.Is(err, environment.ErrNeverStarted):
		return fmt.Errorf("%s was never started: go to its folder, or use --config <file>", name)
	case errors.As(err, &gone):
		return fmt.Errorf("the file of %s is gone (%s): use --config <file>, or la-boiste remove %s", name, gone.File, name)
	case errors.Is(err, environment.ErrRunning):
		return cliError(fmt.Sprintf("%s is running", name), name, fmt.Sprintf("run 'la-boiste stop %s' first", name))
	case errors.As(err, &owner):
		return fmt.Errorf("%w: run la-boiste remove there, or rename this sandbox", owner)
	case errors.As(err, &volume):
		return volumeError(volume)
	case errors.As(err, &image):
		return cliError(fmt.Sprintf("the image '%s' is not built yet: nothing to start with", image.Image), "", "run 'la-boiste start' without --skip-build")
	case errors.As(err, &build):
		first, _, _ := strings.Cut(build.Err.Error(), "\n")

		return cliError(fmt.Sprintf("the image '%s' did not build (%s). Nothing was stopped or started.", build.Image, first), "", "")
	}

	return err
}

// volumeError tells which volumes have another kind or size on the Host, and
// how to apply the change. msb keeps a volume as it was created, and rebuild
// keeps the volumes: the user must remove them, with their data.
func volumeError(err *environment.VolumeMismatchError) error {
	var lines, names []string
	for _, v := range err.Volumes {
		lines = append(lines, fmt.Sprintf("'%s' is %s on the Host, the file declares %s", v.Name, v.Have, v.Want))
		names = append(names, v.Name)
	}

	return &render.Error{
		Msg:   "a volume cannot change its kind or its size: " + strings.Join(lines, "; "),
		Word:  names[0],
		Extra: "Nothing was changed. rebuild keeps the volumes, so it cannot apply this change.",
		Tip:   fmt.Sprintf("save the data, then run 'la-boiste stop', 'la-boiste volume rm %s' and 'la-boiste start'", strings.Join(names, " ")),
		Code:  1,
	}
}

// The four kinds of error, each with its exit code. Build them with these
// constructors; report picks the exit code from the kind.

// cliError is a failure shown like clap does, with the word at fault and a tip
// (either can be empty): exit code 1.
func cliError(msg, word, tip string) *render.Error {
	return &render.Error{Msg: msg, Word: word, Tip: tip, Code: 1}
}

// usageErr is a wrong command line, shown with the usage line: exit code 2.
// An empty usage is the one of the command: flagError adds it.
func usageErr(usage, msg, word, tip string) *render.Error {
	return &render.Error{Msg: msg, Word: word, Tip: tip, Usage: usage, Code: 2}
}

// badUsage is a wrong command line, shown with the usage line of the
// command: exit code 2.
func badUsage(msg string) error { return &render.Error{Msg: msg, Code: 2} }

// silent ends the command with exit code 1 and no message: it was shown.
func silent() error { return silentError{1} }

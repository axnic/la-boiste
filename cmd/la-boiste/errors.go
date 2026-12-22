package main

import (
	"errors"
	"fmt"
	"os"
	"strings"

	"la-boiste/cmd/la-boiste/approval"
	"la-boiste/internal/environment"
	"la-boiste/internal/render"
)

// silentError ends the command with its exit code and no message: it was shown.
type silentError struct{ code int }

func (silentError) Error() string { return "" }

// report prints the error and gives the exit code: 3 when the user must
// validate, 2 for a usage error, 1 for the others.
func report(u *render.Terminal, err error) int {
	if needsUser, ok := errors.AsType[*needsUserError](err); ok {
		_, _ = fmt.Fprint(u.Err, needsUser.render(isAgent())) // the exit code tells it too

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
// terminal: it exits with code 3. It shows the changes and the IDs to give.
type needsUserError struct {
	diff     string // the plan, as start shows it
	items    []approval.Item
	cmd      string // start, build or rebuild: the command to run again
	deferred bool   // the builds are not listed yet: see approval.PendingError
	color    render.Pen
}

func (n *needsUserError) Error() string {
	return fmt.Sprintf("%d thing(s) need the validation of the user", len(n.items))
}

// render is the message: the changes, one line per item with its ID, and the
// command line that validates them all. agent: the reader is an AI agent, told
// to ask the user.
func (n *needsUserError) render(agent bool) string {
	paint := n.color.S

	var b strings.Builder

	title := "Validation needed (no terminal): the user must validate these changes."
	if agent {
		title = "ASK THE USER, do not continue on your own (no terminal): these changes need the validation of the user."
	}

	fmt.Fprintf(&b, "%s\n\n%s\n", paint("1;33", title), n.diff)
	fmt.Fprintln(&b, paint("2", "Give each id to "+n.cmd+" with --allow-<id>:"))

	var flags []string

	for _, it := range n.items {
		fmt.Fprintf(&b, "  %s  %s %s\n", paint("36", it.ID), paint("2", fmt.Sprintf("%-7s", it.Kind)), it.What)
		flags = append(flags, "--allow-"+it.ID)
	}

	fmt.Fprintf(&b, "%s %s\n", paint("1", "la-boiste "+n.cmd), strings.Join(flags, " "))

	if n.deferred {
		b.WriteString("Images to build are listed in the next run, once these commands are validated (a build can depend on a command).\n")
	}

	if agent {
		b.WriteString("Show the changes to the user and run this only when the user has validated them. There is no flag that validates everything.\n")
	}

	return b.String()
}

// environmentError gives the errors of internal/environment the words of the
// CLI: the flags and the commands that solve them. name is the environment.
func environmentError(err error, name string) error {
	var (
		gone  *environment.FileGoneError
		owner *environment.OwnerError
		build *environment.BuildError
	)
	switch {
	case errors.Is(err, environment.ErrNotFound):
		tip := similarTip("environment", name, environment.Names())
		if tip != "" {
			tip += "  (la-boiste list shows all of them)"
		} else {
			tip = "la-boiste list shows the environments of this Host"
		}

		return cliError(fmt.Sprintf("no environment named '%s'", name), name, tip)
	case errors.Is(err, environment.ErrNeverStarted):
		return fmt.Errorf("%s was never started: go to its folder, or use --config <file>", name)
	case errors.As(err, &gone):
		return fmt.Errorf("the file of %s is gone (%s): use --config <file>, or la-boiste remove %s", name, gone.File, name)
	case errors.Is(err, environment.ErrRunning):
		return cliError(fmt.Sprintf("%s is running", name), name, fmt.Sprintf("run 'la-boiste stop %s' first", name))
	case errors.As(err, &owner):
		return fmt.Errorf("%w: run la-boiste remove there, or rename this environment", owner)
	case errors.As(err, &build):
		first, _, _ := strings.Cut(build.Err.Error(), "\n")

		return fmt.Errorf("the image '%s' did not build (%s). Nothing was started.", build.Image, first)
	}

	return err
}

// The four kinds of error, each with its exit code. Build them with these
// constructors; report picks the exit code from the kind.

// cliError is a failure shown like clap does, with the word at fault and a tip
// (either can be empty): exit code 1.
func cliError(msg, word, tip string) *render.Error {
	return &render.Error{Msg: msg, Word: word, Tip: tip, Code: 1}
}

// usageErr is a wrong command line, shown with the usage line: exit code 2.
func usageErr(usage, msg, word, tip string) *render.Error {
	return &render.Error{Msg: msg, Word: word, Tip: tip, Usage: usage, Code: 2}
}

// badUsage is a wrong command line with no usage line: exit code 2.
func badUsage(msg string) error { return &render.Error{Msg: msg, Code: 2} }

// silent ends the command with exit code 1 and no message: it was shown.
func silent() error { return silentError{1} }

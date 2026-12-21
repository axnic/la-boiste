package main

import (
	"errors"
	"fmt"
	"os"
	"strings"

	"la-boiste/internal/ui"
)

// usageError is a wrong command line: exit code 2.
type usageError struct{ msg string }

func (u usageError) Error() string { return u.msg }

// silentError ends the command with its exit code and no message: it was shown.
type silentError struct{ code int }

func (silentError) Error() string { return "" }

// report prints the error and gives the exit code: 3 when the user must
// validate, 2 for a usage error, 1 for the others.
func report(u *ui.UI, err error) int {
	var nu *needsUser
	if errors.As(err, &nu) {
		fmt.Fprint(u.Err, nu.render(isAgent()))
		return 3
	}
	var se silentError
	if errors.As(err, &se) {
		return se.code
	}
	fmt.Fprint(u.Err, ui.RenderError(u.ErrPen, err))
	var ce *ui.Error
	if errors.As(err, &ce) {
		return ce.Code
	}
	if errors.As(err, new(usageError)) {
		return 2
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

// needsUser is the error of a command that needs a validation and has no
// terminal: it exits with code 3. It shows the changes and the IDs to give.
type needsUser struct {
	diff     string
	items    []item
	cmd      string
	deferred bool // the builds are not listed yet: see validate
	color    ui.Pen
}

func (n *needsUser) Error() string {
	return fmt.Sprintf("%d thing(s) need the validation of the user", len(n.items))
}

func (n *needsUser) render(agent bool) string {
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
		fmt.Fprintf(&b, "  %s  %s %s\n", paint("36", it.id), paint("2", fmt.Sprintf("%-7s", it.kind)), it.what)
		flags = append(flags, "--allow-"+it.id)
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

// The four kinds of error, each with its exit code. Build them with these
// constructors; report picks the exit code from the kind.

// cliError is a failure shown like clap does, with the word at fault and a tip
// (either can be empty): exit code 1.
func cliError(msg, word, tip string) *ui.Error {
	return &ui.Error{Msg: msg, Word: word, Tip: tip, Code: 1}
}

// usageErr is a wrong command line, shown with the usage line: exit code 2.
func usageErr(usage, msg, word, tip string) *ui.Error {
	return &ui.Error{Msg: msg, Word: word, Tip: tip, Usage: usage, Code: 2}
}

// badUsage is a wrong command line with no usage line: exit code 2.
func badUsage(msg string) error { return usageError{msg} }

// silent ends the command with exit code 1 and no message: it was shown.
func silent() error { return silentError{1} }

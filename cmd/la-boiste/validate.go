package main

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"regexp"
	"strings"

	"golang.org/x/term"

	"la-boiste/cmd/la-boiste/approval"
	"la-boiste/internal/config"
	"la-boiste/internal/environment"
	"la-boiste/internal/render"
)

// Validation. What changes the environment must be validated by the user: a new
// or changed command, an image to build, a change of the plan (network, volumes,
// values, images). In a terminal, start asks. With no terminal, start prints the
// changes with an ID for each thing to validate and exits with code 3; the user
// validates with start --allow-<id> (one flag per ID). There is no --yes and no
// flag that validates everything: a script cannot start the sandbox with changes
// that nobody validated. approval.Validation decides what to validate; this file
// asks the user.

var allowFlagRe = regexp.MustCompile(`^--?allow-([0-9a-f]{16})$`)

// takeAllows removes the --allow-<id> flags from args and records their IDs in
// allowed.
func takeAllows(args []string, allowed approval.Allowed) []string {
	var rest []string

	for _, a := range args {
		if m := allowFlagRe.FindStringSubmatch(a); m != nil {
			allowed[m[1]] = true

			continue
		}

		rest = append(rest, a)
	}

	return rest
}

// isTerminal reports a terminal on the standard input: a question can be asked.
func isTerminal() bool { return term.IsTerminal(int(os.Stdin.Fd())) }

// confirmed asks a question on w and reads the answer on in: only "y" or
// "yes" is a yes.
func confirmed(in *bufio.Reader, w io.Writer, prompt string) bool {
	_, _ = fmt.Fprint(w, prompt) // a lost question gets no answer: a no
	a, _ := in.ReadString('\n')  // no answer is a no
	a = strings.ToLower(strings.TrimSpace(a))

	return a == "y" || a == "yes"
}

// validate gets the validation of the user before cmd (start, build or
// rebuild) changes env. withChanges: the changes of the plan are validated too.
// builds gives the images to build. It returns the runner of the approved
// commands (see approval.Validation.Run).
func (b builder) validate(env *environment.Environment, u *render.Terminal, cmd string, withChanges bool, builds func(*environment.Environment) []environment.Build) (config.Runner, error) {
	v := approval.Validation{Env: env, Allowed: b.allowed, WithChanges: withChanges}
	if isTerminal() {
		v.Ask = func(items []approval.Item) error { return b.ask(env, u, withChanges, items) }
	}

	run, err := v.Run(builds)
	if pending, ok := errors.AsType[*approval.PendingError](err); ok {
		lock, _ := env.LockFile() // an unreadable lock file shows no host key

		items := make([]render.Pending, 0, len(pending.Items))
		for _, it := range pending.Items {
			items = append(items, render.Pending{ID: it.ID, Kind: string(it.Kind), What: it.What})
		}

		return nil, &needsUserError{render.Validation{
			Plan: env.Plan(lock), Options: planOptions(env, !withChanges),
			Items: items, Command: cmd, Deferred: pending.Deferred,
		}}
	}

	return run, err
}

// ask validates in the terminal: each command, then the changes and the builds
// together. Anything but "y" cancels the run.
func (b builder) ask(env *environment.Environment, u *render.Terminal, withChanges bool, items []approval.Item) error {
	cancel := errors.New("cancelled: nothing was started")

	var cmds, rest []approval.Item

	for _, it := range items {
		if it.Kind == approval.KindCommand {
			cmds = append(cmds, it)
		} else {
			rest = append(rest, it)
		}
	}

	if len(cmds) > 0 {
		u.Info(fmt.Sprintf("%d command(s) run on the Host (sh -c): approve?", len(cmds)))

		for i, c := range cmds {
			if !confirmed(b.in, u.Out, fmt.Sprintf("  [%d/%d] %s   [y/N] ", i+1, len(cmds), c.What)) {
				return cancel
			}
		}
	}

	if len(rest) == 0 {
		return nil
	}

	lock, err := env.LockFile()
	if err != nil {
		return err
	}

	render.PlanText(u.Out, env.Plan(lock), u.Pen, planOptions(env, !withChanges))

	count := map[approval.Kind]int{}
	for _, it := range rest {
		count[it.Kind]++
		if it.Kind == approval.KindBuild {
			u.Info("  build " + it.What)
		}
	}

	var counts []string

	for _, kind := range []approval.Kind{approval.KindChange, approval.KindBuild} {
		if count[kind] > 0 {
			counts = append(counts, fmt.Sprintf("%d %s(s)", count[kind], kind))
		}
	}

	if !confirmed(b.in, u.Out, fmt.Sprintf("\nValidate %s? [y/N] ", strings.Join(counts, " and "))) {
		return cancel
	}

	return nil
}

// planOptions shows the changes of the plan since the last start, with the
// approved commands of env. imagesOnly: only what a build would build.
func planOptions(env *environment.Environment, imagesOnly bool) render.PlanOptions {
	approved, _ := approval.Load(env.Dir) // unreadable approvals: every command shows as new

	return render.PlanOptions{Images: imagesOnly, Approved: approved}
}

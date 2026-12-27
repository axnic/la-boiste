package cli

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"strings"

	"la-boiste/internal/approval"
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
// asks the user. allow.go reads the --allow-<id> flags.

// confirmed asks a question on w and reads the answer on in: only "y" or
// "yes" is a yes.
func confirmed(in *bufio.Reader, w io.Writer, prompt string) bool {
	got := answer(in, w, prompt)

	return got == "y" || got == "yes"
}

// answer asks a question on w and reads a line on in, in lowercase.
func answer(in *bufio.Reader, w io.Writer, prompt string) string {
	_, _ = fmt.Fprint(w, prompt) // a lost question gets no answer: a no

	line, err := in.ReadString('\n')
	if err != nil && line == "" {
		return "n" // the end of the input is a no, and not Enter
	}

	return strings.ToLower(strings.TrimSpace(line))
}

// validate gets the validation of the user before cmd (start, build or
// rebuild) changes env. withChanges: the changes of the plan are validated too.
// builds gives the images to build. It returns the runner of the approved
// commands (see approval.Validation.Run). skip, when it is not nil, offers to
// skip the builds in the question, and gets the answer.
func (a *app) validate(env *environment.Environment, u *render.Terminal, cmd string, withChanges bool, skip *bool, builds func(*environment.Environment) []environment.Build) (config.Runner, error) {
	v := approval.Validation{Env: env, Allowed: a.allowed, WithChanges: withChanges}
	if a.isTerminal() {
		v.Ask = func(items []approval.Item) error { return a.ask(env, u, withChanges, skip, items) }
	}

	run, err := v.Run(builds)
	if pending, ok := errors.AsType[*approval.PendingError](err); ok {
		lock, _ := env.LockFile() // an unreadable lock file shows no host key

		items := make([]render.Pending, 0, len(pending.Items))
		for _, it := range pending.Items {
			items = append(items, render.Pending{ID: it.ID, Kind: string(it.Kind), What: it.What, Host: it.Host})
		}

		return nil, &needsUserError{render.Validation{
			Plan: env.Plan(lock), Options: planView(env, !withChanges),
			Items: items, Command: cmd, Deferred: pending.Deferred,
		}}
	}

	return run, err
}

// errCancelled ends a run that the user refused to validate.
var errCancelled = errors.New("cancelled: nothing was started")

// ask validates in the terminal: each command, then the changes and the builds
// together. "s" validates the changes only, when skip is not nil. Any other
// answer than "y" cancels the run.
func (a *app) ask(env *environment.Environment, u *render.Terminal, withChanges bool, skip *bool, items []approval.Item) error {
	var cmds, rest []approval.Item

	for _, it := range items {
		if it.Kind == approval.KindCommand {
			cmds = append(cmds, it)
		} else {
			rest = append(rest, it)
		}
	}

	if err := a.askCommands(u, cmds); err != nil {
		return err
	}

	if len(rest) == 0 {
		return nil
	}

	lock, err := env.LockFile()
	if err != nil {
		return err
	}

	render.PlanText(u.Out, env.Plan(lock), u.Pen, planView(env, !withChanges))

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

	question := fmt.Sprintf("\nValidate %s? ", strings.Join(counts, " and "))
	if skip == nil || count[approval.KindBuild] == 0 {
		skip, question = nil, question+"[y/N] "
	} else {
		question += "[y/n/(S)kip build] "
	}

	return validated(a.in, u.Out, question, skip)
}

// validated asks the question. "s", "skip" or Enter, the default, sets skip when
// it is not nil.
func validated(in *bufio.Reader, w io.Writer, question string, skip *bool) error {
	switch got := answer(in, w, question); {
	case got == "y" || got == "yes":
		return nil
	case (got == "" || got == "s" || got == "skip") && skip != nil:
		*skip = true

		return nil
	}

	return errCancelled
}

// askCommands asks the user to approve each command, in a box of its own. The
// notes that hold for every command come in the first box that needs them.
func (a *app) askCommands(u *render.Terminal, cmds []approval.Item) error {
	if len(cmds) == 0 {
		return nil
	}

	u.Info(fmt.Sprintf("Need some approval %s\n", u.Pen.Dim(fmt.Sprintf("(%d command(s) run on the Host, sh -c)", len(cmds)))))

	env, advice := true, true

	for i, c := range cmds {
		box := render.CommandBox{Lead: fmt.Sprintf("%d/%d", i+1, len(cmds)), Command: c.What, Host: c.Host, Env: env && c.Host != nil, Advice: advice && c.Host != nil && c.Host.Unsandboxed}
		env, advice = env && c.Host == nil, advice && !box.Advice

		render.WriteGrouped(u.Out, u.Pen, render.CommandGrouped(u.Pen, box))

		if !confirmed(a.in, u.Out, "") {
			return errCancelled
		}

		u.Info("")
	}

	return nil
}

// planView shows the changes of the plan since the last start, with the
// approved commands of env. imagesOnly: only what a build would build.
func planView(env *environment.Environment, imagesOnly bool) render.PlanOptions {
	approved, _ := approval.Load(env.Dir) // unreadable approvals: every command shows as new

	return render.PlanOptions{Images: imagesOnly, Approved: approved}
}

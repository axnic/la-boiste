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

// validate gets the validation of the user before cmd (start, build or
// rebuild) changes env. withChanges: the changes of the plan are validated too.
// builds gives the images to build. It returns the runner of the approved
// commands (see approval.Validation.Run). skip, when it is not nil, offers to
// skip the builds in the question, and gets the answer.
func (a *app) validate(env *environment.Environment, u *render.Terminal, cmd string, withChanges bool, skip *bool, builds func(*environment.Environment) []environment.Build) (config.Runner, error) {
	v := approval.Validation{Env: env, Allowed: a.allowed, WithChanges: withChanges}
	if a.canAsk() {
		// Counted before Run, which adds what the user approves now. With
		// unreadable approvals, the count is 0 and Run reports the error.
		approved := 0

		if set, err := approval.Load(env.Dir); err == nil {
			for _, c := range env.Spec.Commands() {
				if set[c] {
					approved++
				}
			}
		}

		v.Ask = func(items []approval.Item) error { return a.ask(env, u, withChanges, skip, approved, items) }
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
// together. "s" validates the changes only, when skip is not nil. "n" and the
// end of the input cancel the run. approved is the number of commands that need
// no question.
func (a *app) ask(env *environment.Environment, u *render.Terminal, withChanges bool, skip *bool, approved int, items []approval.Item) error {
	var cmds, rest []approval.Item

	for _, it := range items {
		if it.Kind == approval.KindCommand {
			cmds = append(cmds, it)
		} else {
			rest = append(rest, it)
		}
	}

	if err := a.askCommands(u, approved, cmds); err != nil {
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

	question := fmt.Sprintf("Validate %s?", strings.Join(counts, " and "))

	if count[approval.KindBuild] == 0 {
		skip = nil
	}

	u.Info("")

	return validated(a.in, u.Out, question, skip)
}

// validated asks the question. When skip is not nil, the question offers to skip
// the builds, which is then the default, and skip gets the answer. Lines before
// the question then say what each answer does.
func validated(in *bufio.Reader, w io.Writer, question string, skip *bool) error {
	const skipBuild = "skip build"

	q := render.Confirmation(question)
	if skip != nil {
		q = render.NewQuestion(question, []string{render.Yes, render.No, skipBuild}, skipBuild)

		_, _ = fmt.Fprint(w, "  y      apply the changes and build\n"+
			"  Enter  apply the changes, keep the current images (s)\n"+
			"  n      cancel, change nothing\n")
	}

	switch q.Ask(in, w) {
	case render.Yes:
		return nil
	case skipBuild:
		*skip = true

		return nil
	}

	return errCancelled
}

// askCommands asks the user to approve each command, in a box of its own. The
// notes that hold for every command come in the first box that needs them.
func (a *app) askCommands(u *render.Terminal, approved int, cmds []approval.Item) error {
	if len(cmds) == 0 {
		return nil
	}

	if approved > 0 {
		u.Info(fmt.Sprintf("✔ %d command(s) already approved for this sandbox", approved))
	}

	u.Info(fmt.Sprintf("Need some approval %s\n", u.Pen.Dim(fmt.Sprintf("(%d command(s) run on the Host, sh -c)", len(cmds)))))

	env, advice := true, true

	for i, c := range cmds {
		box := render.CommandBox{Lead: fmt.Sprintf("%d/%d", i+1, len(cmds)), Command: c.What, Host: c.Host, Env: env && c.Host != nil, Advice: advice && c.Host != nil && c.Host.Unsandboxed}
		env, advice = env && c.Host == nil, advice && !box.Advice

		render.WriteGrouped(u.Out, u.Pen, render.CommandGrouped(u.Pen, box))

		if render.Approve.Read(a.in, u.Out) != render.Yes {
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

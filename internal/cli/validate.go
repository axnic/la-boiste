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
	_, _ = fmt.Fprint(w, prompt)     // a lost question gets no answer: a no
	answer, _ := in.ReadString('\n') // no answer is a no
	answer = strings.ToLower(strings.TrimSpace(answer))

	return answer == "y" || answer == "yes"
}

// validate gets the validation of the user before cmd (start, build or
// rebuild) changes env. withChanges: the changes of the plan are validated too.
// builds gives the images to build. It returns the runner of the approved
// commands (see approval.Validation.Run).
func (a *app) validate(env *environment.Environment, u *render.Terminal, cmd string, withChanges bool, builds func(*environment.Environment) []environment.Build) (config.Runner, error) {
	v := approval.Validation{Env: env, Allowed: a.allowed, WithChanges: withChanges}
	if a.isTerminal() {
		v.Ask = func(items []approval.Item) error { return a.ask(env, u, withChanges, items) }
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
// together. Anything but "y" cancels the run.
func (a *app) ask(env *environment.Environment, u *render.Terminal, withChanges bool, items []approval.Item) error {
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

	if !confirmed(a.in, u.Out, fmt.Sprintf("\nValidate %s? [y/N] ", strings.Join(counts, " and "))) {
		return errCancelled
	}

	return nil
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

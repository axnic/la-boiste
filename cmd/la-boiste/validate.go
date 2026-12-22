package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"regexp"
	"slices"
	"strings"

	"la-boiste/cmd/la-boiste/approval"
	"la-boiste/internal/config/lockfile"
	"la-boiste/internal/environment"
	"la-boiste/internal/render"
)

// Validation. What changes the environment must be validated by the user: a new
// or changed command, an image to build, a change of the plan (network, volumes,
// values, images). In a terminal, start asks. With no terminal, start prints the
// changes with an ID for each thing to validate and exits with code 3; the user
// validates with start --allow-<id> (one flag per ID). There is no --yes and no
// flag that validates everything: a script cannot start the sandbox with changes
// that nobody validated. An ID comes from the thing itself (approval.ID): it is
// the same each time, and a changed thing has a new one.

// allowed holds the IDs validated by --allow-<id> or by a "y" in the terminal.
var allowed = map[string]bool{}

var allowFlagRe = regexp.MustCompile(`^--?allow-([0-9a-f]{16})$`)

// takeAllows removes the --allow-<id> flags from args and records their IDs.
func takeAllows(args []string) []string {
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

// item is a thing to validate.
type item struct{ kind, what, id string }

var stdin = bufio.NewReader(os.Stdin)

// confirmed asks a question on w and reads the answer: only "y" or "yes" is a yes.
func confirmed(w io.Writer, prompt string) bool {
	fmt.Fprint(w, prompt)
	a, _ := stdin.ReadString('\n') // no answer is a no
	a = strings.ToLower(strings.TrimSpace(a))
	return a == "y" || a == "yes"
}

// unvalidated keeps the items that the user has not validated yet.
func unvalidated(items []item) []item {
	return slices.DeleteFunc(slices.Clone(items), func(it item) bool { return allowed[it.id] })
}

// validation asks the user to validate what a command changes.
type validation struct {
	env *environment.Environment
	u   *render.Terminal
	cmd string // the command, for the messages: start, build or rebuild
	// withChanges: the changes of the plan are validated too (start, rebuild).
	// Without them (build), the plan shows the images only.
	withChanges bool
}

// commandItems lists the new or changed commands, and the commands themselves.
func (v validation) commandItems() ([]item, []string, error) {
	pending, err := approval.Pending(v.env.Dir, v.env.Spec.Commands())
	if err != nil {
		return nil, nil, err
	}
	var out []item
	for _, c := range pending {
		out = append(out, item{"command", c, approval.ID("command", c)})
	}
	return out, pending, nil
}

// changeItems lists the changes of the plan since the last start. A plan never
// runs a command, so this needs no approval.
func (v validation) changeItems() ([]item, error) {
	changes, err := v.env.Changes()
	if err != nil {
		return nil, err
	}
	var out []item
	for _, c := range changes {
		out = append(out, item{"change", render.ChangeSummary(c), approval.ID("change", string(c.Section), strings.Join(render.ChangeLines(c), "\n"))})
	}
	return out, nil
}

// buildItems lists the builds. The ID of a build comes from the hash of the
// inputs of the image, and an input can be the output of a command (the git
// signing key): call it only when every command is approved.
func (v validation) buildItems(builds []environment.Build) ([]item, error) {
	var out []item
	for _, b := range builds {
		hash, err := v.env.InputHash(b.Image)
		if err != nil {
			return nil, err
		}
		out = append(out, item{"build", fmt.Sprintf("%s (%s)", b.Image, b.Reason), approval.ID("build", b.Image, hash)})
	}
	return out, nil
}

// validate asks for the validation of what changes (see the top of this file)
// before anything is stopped, built or started, in two steps: the commands (and
// the changes of the plan), then the builds. A build depends on the output of a
// command, so what to build is known only when every command is approved; with
// no terminal, the builds come in the next run. builds gives the images to
// build (it is called late, for the same reason). On success, the runner of
// the environment runs the approved commands.
func (v validation) validate(builds func() []environment.Build) error {
	if err := v.env.Dir.Create(); err != nil {
		return err
	}
	tty := isTerminal()
	cmds, pending, err := v.commandItems()
	if err != nil {
		return err
	}
	var changes []item
	if v.withChanges {
		if changes, err = v.changeItems(); err != nil {
			return err
		}
	}
	if todo := unvalidated(cmds); len(todo) > 0 {
		if !tty {
			return v.needsUser(slices.Concat(todo, unvalidated(changes)), true)
		}
		if err := v.ask(todo); err != nil {
			return err
		}
	}
	var ok []string // the commands validated are saved: they may run now
	for _, c := range pending {
		if allowed[approval.ID("command", c)] {
			ok = append(ok, c)
		}
	}
	if err := approval.Add(v.env.Dir, ok); err != nil {
		return err
	}
	v.env.Run = approval.Runner(v.env.Dir)
	bld, err := v.buildItems(builds())
	if err != nil {
		return err
	}
	if todo := unvalidated(slices.Concat(changes, bld)); len(todo) > 0 {
		if !tty {
			return v.needsUser(todo, false)
		}
		return v.ask(todo)
	}
	return nil
}

// ask validates in the terminal: each command, then the changes and the builds
// together. Anything but "y" cancels the run.
func (v validation) ask(todo []item) error {
	cancel := fmt.Errorf("cancelled: nothing was started")
	out := v.u.Out
	var cmds, rest []item
	for _, it := range todo {
		if it.kind == "command" {
			cmds = append(cmds, it)
		} else {
			rest = append(rest, it)
		}
	}
	if len(cmds) > 0 {
		fmt.Fprintf(out, "%d command(s) run on the Host (sh -c): approve?\n", len(cmds))
		for i, c := range cmds {
			if !confirmed(out, fmt.Sprintf("  [%d/%d] %s   [y/N] ", i+1, len(cmds), c.what)) {
				return cancel
			}
			allowed[c.id] = true
		}
	}
	if len(rest) == 0 {
		return nil
	}
	lock, err := v.env.LockFile()
	if err != nil {
		return err
	}
	v.writePlan(out, v.u.Pen, lock)
	var counts []string
	for _, it := range rest {
		if it.kind == "build" {
			fmt.Fprintf(out, "  build %s\n", it.what)
		}
	}
	for _, kind := range []string{"change", "build"} {
		if n := countKind(rest, kind); n > 0 {
			counts = append(counts, fmt.Sprintf("%d %s(s)", n, kind))
		}
	}
	if !confirmed(out, fmt.Sprintf("\nValidate %s? [y/N] ", strings.Join(counts, " and "))) {
		return cancel
	}
	for _, it := range rest {
		allowed[it.id] = true
	}
	return nil
}

// countKind counts the items of one kind.
func countKind(items []item, kind string) int {
	n := 0
	for _, it := range items {
		if it.kind == kind {
			n++
		}
	}
	return n
}

// writePlan writes the changes of the plan since the last start on w.
func (v validation) writePlan(w io.Writer, pen render.Pen, lock *lockfile.Lock) {
	approved, _ := approval.Load(v.env.Dir) // unreadable approvals: every command shows as new
	render.PlanText(w, v.env.Plan(lock), pen, render.PlanOptions{Images: !v.withChanges, Approved: approved})
}

// needsUser is the error that lists the items to validate, with no terminal.
// deferred: the builds are not listed yet (see validate).
func (v validation) needsUser(todo []item, deferred bool) error {
	lock, _ := v.env.LockFile() // an unreadable lock file shows no host key
	var b strings.Builder
	v.writePlan(&b, v.u.ErrPen, lock)
	return &needsUser{strings.TrimLeft(b.String(), "\n"), todo, v.cmd, deferred, v.u.ErrPen}
}

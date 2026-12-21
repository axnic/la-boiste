package main

import (
	"bufio"
	"fmt"
	"os"
	"regexp"
	"strings"

	"la-boiste/internal/approve"
	"la-boiste/internal/image"
	"la-boiste/internal/lock"
	"la-boiste/internal/plan"
)

// Validation. What changes the environment must be validated by the user: a new
// or changed command, an image to build, a change of the plan (network, volumes,
// values, images). In a terminal, start asks. With no terminal, start prints the
// changes with an ID for each thing to validate and exits with code 3; the user
// validates with start --allow-<id> (one flag per ID). There is no --yes and no
// flag that validates everything: a script cannot start the sandbox with changes
// that nobody validated. An ID comes from the thing itself (approve.ID): it is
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

// commandItems lists the new or changed commands.
func (e *environment) commandItems() ([]item, []string, error) {
	pending, err := approve.Pending(e.dir, e.spec.Commands())
	if err != nil {
		return nil, nil, err
	}
	var out []item
	for _, c := range pending {
		out = append(out, item{"command", c, approve.ID("command", c)})
	}
	return out, pending, nil
}

// changeItems lists the changes of the plan since the last start. A plan never
// runs a command, so this needs no approval.
func (e *environment) changeItems() ([]item, error) {
	lk, err := lock.Load(lock.Path(e.file))
	if err != nil {
		return nil, err
	}
	approved, _ := approve.Load(e.dir)
	var out []item
	for _, c := range plan.Changes(e.spec, e.frozen(), lk, approved) {
		n := map[byte]int{}
		for _, l := range c.Lines {
			n[l[0]]++
		}
		var cnt []string
		for _, m := range []byte("+~-") {
			if n[m] > 0 {
				cnt = append(cnt, fmt.Sprintf("%c%d", m, n[m]))
			}
		}
		out = append(out, item{"change", fmt.Sprintf("%s (%s)", c.Title, strings.Join(cnt, " ")), approve.ID("change", c.Key, strings.Join(c.Lines, "\n"))})
	}
	return out, nil
}

// buildItems lists the builds (name -> why). The ID of a build comes from the
// hash of the inputs of the image, and an input can be the output of a command
// (the git signing key): call it only when every command is approved.
func (e *environment) buildItems(builds map[string]string) ([]item, error) {
	var out []item
	for _, t := range e.imageTargets() {
		if why, ok := builds[t.name]; ok {
			h, err := image.Hash(t.img, e.imageOptions())
			if err != nil {
				return nil, err
			}
			out = append(out, item{"build", fmt.Sprintf("%s (%s)", t.name, why), approve.ID("build", t.name, h)})
		}
	}
	return out, nil
}

func (e *environment) unvalidated(items []item) []item {
	var out []item
	for _, it := range items {
		if !allowed[it.id] {
			out = append(out, it)
		}
	}
	return out
}

// validate asks for the validation of what changes (see the top of this file)
// before anything is stopped, built or started, in two steps: the commands (and
// the changes of the plan), then the builds. A build depends on the output of a
// command, so what to build is known only when every command is approved; with
// no terminal, the builds come in the next run. cmd names the command for the
// message. builds gives the images to build, with why (it is called late, for
// the same reason).
func (e *environment) validate(cmd string, builds func() map[string]string, changes bool) error {
	if err := e.dir.Create(); err != nil {
		return err
	}
	tty := isTerminal()
	cmds, pending, err := e.commandItems()
	if err != nil {
		return err
	}
	var chg []item
	if changes {
		if chg, err = e.changeItems(); err != nil {
			return err
		}
	}
	if todo := e.unvalidated(cmds); len(todo) > 0 {
		if !tty {
			return e.needsUser(cmd, append(todo, e.unvalidated(chg)...), true)
		}
		if err := e.ask(todo); err != nil {
			return err
		}
	}
	var ok []string // the commands validated are saved: they may run now
	for _, c := range pending {
		if allowed[approve.ID("command", c)] {
			ok = append(ok, c)
		}
	}
	if err := approve.Add(e.dir, ok); err != nil {
		return err
	}
	approve.Install(e.dir)
	bld, err := e.buildItems(builds())
	if err != nil {
		return err
	}
	if todo := e.unvalidated(append(chg, bld...)); len(todo) > 0 {
		if !tty {
			return e.needsUser(cmd, todo, false)
		}
		return e.ask(todo)
	}
	return nil
}

// ask validates in the terminal: each command, then the changes and the builds
// together. Anything but "y" cancels the run.
func (e *environment) ask(todo []item) error {
	yes := func(prompt string) bool {
		fmt.Print(prompt)
		a, _ := stdin.ReadString('\n')
		a = strings.ToLower(strings.TrimSpace(a))
		return a == "y" || a == "yes"
	}
	cancel := fmt.Errorf("cancelled: nothing was started")
	var cmds, rest []item
	for _, it := range todo {
		if it.kind == "command" {
			cmds = append(cmds, it)
		} else {
			rest = append(rest, it)
		}
	}
	if len(cmds) > 0 {
		fmt.Printf("%d command(s) run on the Host (sh -c): approve?\n", len(cmds))
		for i, c := range cmds {
			if !yes(fmt.Sprintf("  [%d/%d] %s   [y/N] ", i+1, len(cmds), c.what)) {
				return cancel
			}
			allowed[c.id] = true
		}
	}
	if len(rest) > 0 {
		if err := e.printChanges(); err != nil {
			return err
		}
		var q []string
		for _, it := range rest {
			if it.kind == "build" {
				fmt.Printf("  build %s\n", it.what)
			}
		}
		for _, k := range []string{"change", "build"} {
			n := 0
			for _, it := range rest {
				if it.kind == k {
					n++
				}
			}
			if n > 0 {
				q = append(q, fmt.Sprintf("%d %s(s)", n, k))
			}
		}
		if !yes(fmt.Sprintf("\nValidate %s? [y/N] ", strings.Join(q, " and "))) {
			return cancel
		}
		for _, it := range rest {
			allowed[it.id] = true
		}
	}
	return nil
}

// printChanges writes the changes of the plan since the last start.
func (e *environment) printChanges() error {
	lk, err := lock.Load(lock.Path(e.file))
	if err != nil {
		return err
	}
	approved, _ := approve.Load(e.dir)
	plan.Render(os.Stdout, e.spec, e.frozen(), lk, approved, e.planOptions(os.Stdout, false))
	return nil
}

// needsUser is the error of a command that needs a validation and has no
// terminal: it exits with code 3. It shows the changes and the IDs to give.
type needsUser struct {
	diff     string
	items    []item
	cmd      string
	deferred bool // the builds are not listed yet: see validate
	color    bool
}

func (n *needsUser) Error() string {
	return fmt.Sprintf("%d thing(s) need the validation of the user", len(n.items))
}

func (e *environment) needsUser(cmd string, todo []item, deferred bool) error {
	lk, _ := lock.Load(lock.Path(e.file))
	approved, _ := approve.Load(e.dir)
	var b strings.Builder
	o := e.planOptions(os.Stderr, false)
	plan.Render(&b, e.spec, e.frozen(), lk, approved, o)
	return &needsUser{strings.TrimLeft(b.String(), "\n"), todo, cmd, deferred, o.Color}
}

func (n *needsUser) render(agent bool) string {
	paint := func(code, text string) string {
		if !n.color {
			return text
		}
		return "\x1b[" + code + "m" + text + "\x1b[0m"
	}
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

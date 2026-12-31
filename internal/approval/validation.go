package approval

import (
	"crypto/rand"
	"fmt"
	"slices"

	"la-boiste/internal/config"
	"la-boiste/internal/environment"
	"la-boiste/internal/grammar"
	"la-boiste/internal/plan"
	"la-boiste/internal/render"
	"la-boiste/internal/runtime/state"
)

// Kind is the kind of thing that an Item asks the user to validate.
type Kind string

// Kinds of items. The value is a part of the ID: do not change it.
const (
	KindCommand Kind = "command" // a new or changed command of the configuration: it runs on the Host
	KindChange  Kind = "change"  // a change of the plan since the last start
	KindBuild   Kind = "build"   // an image to build
)

// Item is one thing that the user must validate before a command changes an
// environment.
type Item struct {
	Kind Kind
	What string          // the text that the user reads
	Host *config.HostMCP // a command of Host MCP servers: what the user must know before saying yes; not part of the ID
	ID   string          // see ID: the user gives it back with --allow-<id>
}

// Allowed is the set of the item IDs that the user validated.
type Allowed map[string]bool

// Missing returns the items that are not in a, in their order.
func (a Allowed) Missing(items []Item) []Item {
	return slices.DeleteFunc(slices.Clone(items), func(it Item) bool { return a[it.ID] })
}

// PendingError tells that the user must validate items, and that nobody can
// be asked: there is no terminal.
type PendingError struct {
	Items []Item
	// Deferred tells that the builds are not in Items yet. An image can take
	// the output of a command as an input, so what to build is known only when
	// every command is approved: the builds come in the next run.
	Deferred bool
}

func (e *PendingError) Error() string {
	verb := " need"
	if len(e.Items) == 1 {
		verb = " needs"
	}

	return grammar.Count(len(e.Items), "thing") + verb + " the validation of the user"
}

// Validation gets the validation of the user before a command changes an
// environment: the new or changed commands, the changes of the plan and the
// images to build. A validated thing keeps its ID until it changes, so the
// user validates it once.
type Validation struct {
	Env *environment.Environment
	// Allowed holds the IDs validated so far. Run adds the IDs that Ask
	// validates.
	Allowed Allowed
	// WithChanges tells to validate the changes of the plan too (start,
	// rebuild). Without it (build), only the commands and the builds.
	WithChanges bool
	// Ask asks the user to validate items. It returns an error when the user
	// refuses one. It is nil when there is no terminal: Run then returns a
	// *PendingError.
	Ask func(items []Item) error
}

// Run gets the validation in two steps: the commands (with the changes of the
// plan), then the builds. builds gives the images to build of the environment
// it receives. Run calls it only when every command is approved, with the
// runner of the approved commands, because the ID of a build hashes the inputs
// of the image, and an input can be the output of a command. On success, Run
// saves the approved commands and returns their runner: the caller gives it to
// the environment (see environment.Environment.WithRunner).
func (v Validation) Run(builds func(*environment.Environment) []environment.Build) (config.Runner, error) {
	if err := v.Env.Dir.Create(); err != nil {
		return nil, err
	}

	pending, err := Pending(v.Env.Dir, v.Env.Spec.Commands())
	if err != nil {
		return nil, err
	}

	commands := commandItems(v.Env.Spec, pending)

	var changes []Item
	if v.WithChanges {
		if changes, err = changeItems(v.Env); err != nil {
			return nil, err
		}
	}

	if todo := v.Allowed.Missing(commands); len(todo) > 0 {
		if v.Ask == nil {
			return nil, &PendingError{Items: slices.Concat(todo, v.Allowed.Missing(changes)), Deferred: true}
		}

		if err := v.ask(todo); err != nil {
			return nil, err
		}
	}

	approved := slices.DeleteFunc(pending, func(c string) bool { return !v.Allowed[ID(KindCommand, c)] })
	if err := Add(v.Env.Dir, approved); err != nil {
		return nil, err
	}

	run := Runner(v.Env.Dir)
	env := v.Env.WithRunner(run)

	builtItems, err := buildItems(env, builds(env))
	if err != nil {
		return nil, err
	}

	todo := v.Allowed.Missing(slices.Concat(changes, builtItems))
	switch {
	case len(todo) == 0:
		return run, nil
	case v.Ask == nil:
		return nil, &PendingError{Items: todo}
	}

	if err := v.ask(todo); err != nil {
		return nil, err
	}

	return run, nil
}

// ask asks the user, and records the IDs of the items when the user validates.
func (v Validation) ask(items []Item) error {
	if err := v.Ask(items); err != nil {
		return err
	}

	for _, it := range items {
		v.Allowed[it.ID] = true
	}

	return nil
}

// commandItems is one item per command that is not approved.
func commandItems(spec *config.Spec, pending []string) []Item {
	out := make([]Item, 0, len(pending))
	for _, c := range pending {
		out = append(out, Item{Kind: KindCommand, What: c, ID: ID(KindCommand, c), Host: spec.HostMCP(c)})
	}

	return out
}

// changeItems is one item per change of the plan since the last start. A plan
// never runs a command, so this needs no approval.
func changeItems(env *environment.Environment) ([]Item, error) {
	changes, err := env.Changes()
	if err != nil {
		return nil, err
	}

	out := make([]Item, 0, len(changes))
	for _, c := range changes {
		salt := ""
		if c.Hidden() {
			if salt, err = saltOf(env.Dir); err != nil {
				return nil, err
			}
		}

		out = append(out, changeItem(c, salt))
	}

	return out, nil
}

// changeItem is the item of one change. The ID hashes the canonical form of
// the change (plan.Change.Canonical), not the text that the user reads: a new
// look of the plan keeps the approvals, and a change of a value asks again.
// The IDs given before this form hashed the text of the plan: these approvals
// were asked once again.
// salt is for a change that holds a hidden literal, "" for another one.
func changeItem(c plan.Change, salt string) Item {
	if salt != "" {
		return Item{Kind: KindChange, What: render.ChangeSummary(c), ID: ID(KindChange, string(c.Section), c.Canonical(), salt)}
	}

	return Item{Kind: KindChange, What: render.ChangeSummary(c), ID: ID(KindChange, string(c.Section), c.Canonical())}
}

// buildItems is one item per image to build. The ID hashes the inputs of the
// image: a new input asks again.
func buildItems(env *environment.Environment, builds []environment.Build) ([]Item, error) {
	out := make([]Item, 0, len(builds))
	for _, b := range builds {
		hash, err := env.InputHash(b.Image)
		if err != nil {
			return nil, err
		}

		what := fmt.Sprintf("%s (%s)", b.Image, render.BuildReason(b.Reason))
		out = append(out, Item{Kind: KindBuild, What: what, ID: ID(KindBuild, b.Image, hash)})
	}

	return out, nil
}

// saltFile holds a random text of the environment. The IDs are printed and go
// to logs: without it, a short secret can be guessed from the ID of its change.
const saltFile = "approval-salt"

func saltOf(d state.Dir) (string, error) {
	if d.Exists(saltFile) {
		return d.Read(saltFile)
	}

	salt := rand.Text()

	return salt, d.WriteFile(saltFile, []byte(salt))
}

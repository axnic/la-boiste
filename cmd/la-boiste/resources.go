package main

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"

	"la-boiste/internal/render"
)

// volume and image work on the Host, not on one environment: remove keeps the
// volumes (they hold the data of the user), so they need their own commands. A
// volume is "<environment>_<volume>" in msb (an environment name holds no "_"); an
// image is "lb-<environment>-<sandbox|mcp-server>:<hash>".

// resource is the ls, rm and prune commands of one kind of thing on the Host.
type resource[T any] struct {
	kind  string // "volume" or "image": the word of the messages and of the steps (capitalized)
	items func(ctx context.Context) ([]T, error)
	name  func(T) string // what ls -q prints, and what rm names

	head    [][2]string // the header of the table of ls
	row     func(T) [][2]string
	prune   func(T) bool // what prune removes
	nothing string       // what prune says when there is nothing to remove

	// rm: the names are normalized, matched against the items, and an unknown one is refused.
	normalize func(string) string // nil: as given
	match     func(it T, name string) bool
	noName    *render.Error // refused when rm has no name
	unknown   string        // the message of an unknown name, with %s for the name

	guard   func(todo []T) error // refuses a removal that must not happen now; nil: none
	confirm bool                 // -y, or a question in a terminal
	remove  func(ctx context.Context, it T) (size int64, note string, err error)
	// stopOnFail ends at the first failure, with no total; otherwise the others
	// are removed and the failure comes at the end.
	stopOnFail bool
}

// ls lists the items.
func (r resource[T]) ls(ctx context.Context, u *render.Terminal, format string, quiet bool) error {
	items, err := r.items(ctx)
	if err != nil {
		return err
	}

	switch {
	case quiet:
		for _, it := range items {
			u.Info(r.name(it))
		}
	case format == "json":
		if items == nil {
			items = []T{}
		}

		return u.JSON(items)
	default:
		rows := [][][2]string{r.head}
		for _, it := range items {
			rows = append(rows, r.row(it))
		}

		u.Table(rows)
	}

	return nil
}

// rm removes the named items (sub is "rm"), or the ones nothing uses ("prune").
func (r resource[T]) rm(ctx context.Context, u *render.Terminal, in *bufio.Reader, sub string, names []string, yes bool) error {
	items, err := r.items(ctx)
	if err != nil {
		return err
	}

	var todo []T
	if sub == "prune" {
		todo = slices.DeleteFunc(items, func(it T) bool { return !r.prune(it) })
		if len(todo) == 0 {
			u.Steps(render.Step{Sym: render.Skip, Kind: r.title(), Verb: "Clean", Extra: r.nothing})

			return nil
		}
	} else if todo, err = r.named(items, names); err != nil {
		return err
	}

	if r.guard != nil {
		if err := r.guard(todo); err != nil {
			return err
		}
	}

	if r.confirm && !yes {
		if err := r.confirmRemoval(u, in, todo); err != nil {
			return err
		}
	}

	return r.removeAll(ctx, u, todo)
}

// title is the kind with a capital letter: the kind of the steps.
func (r resource[T]) title() string { return strings.ToUpper(r.kind[:1]) + r.kind[1:] }

// named gives the items that names designate, in the order of names. An
// unknown name is refused, with the similar names.
func (r resource[T]) named(items []T, names []string) ([]T, error) {
	if len(names) == 0 {
		return nil, r.noName
	}

	var todo []T

	for _, n := range names {
		if r.normalize != nil {
			n = r.normalize(n)
		}

		found := false

		for _, it := range items {
			if r.match(it, n) {
				todo, found = append(todo, it), true
			}
		}

		if !found {
			return nil, r.unknownName(items, n)
		}
	}

	return todo, nil
}

// unknownName is the error of a name that designates no item.
func (r resource[T]) unknownName(items []T, name string) error {
	all := make([]string, 0, len(items))
	for _, it := range items {
		all = append(all, r.name(it))
	}

	tip := similarTip(r.kind, name, all)
	if tip == "" {
		tip = "la-boiste " + r.kind + " ls shows them"
	}

	return cliError(fmt.Sprintf(r.unknown, name), name, tip)
}

// confirmRemoval asks the user before the removal. Without a terminal, it
// refuses: -y is then the only way to remove.
func (r resource[T]) confirmRemoval(u *render.Terminal, in *bufio.Reader, todo []T) error {
	names := make([]string, 0, len(todo))
	for _, it := range todo {
		names = append(names, r.name(it))
	}

	list := strings.Join(names, ", ")
	if !isTerminal() {
		return cliError(fmt.Sprintf("this would remove %s and its data", list), "", "run it in a terminal to confirm, or add '-y'")
	}

	if !confirmed(in, u.Out, fmt.Sprintf("Remove %s and the data in it? [y/N] ", list)) {
		return errors.New("not confirmed: nothing was removed")
	}

	return nil
}

// removeAll removes the items, shows a step for each one and the space
// reclaimed. A failure is shown in its step, so the error it returns is silent.
func (r resource[T]) removeAll(ctx context.Context, u *render.Terminal, todo []T) error {
	kind := r.title()
	failed := false

	var total int64

	for _, it := range todo {
		size, note, err := r.remove(ctx, it)
		if err != nil {
			u.Steps(render.Step{Sym: render.Failed, Kind: kind, Name: r.name(it), Verb: "Failed", Extra: err.Error()})

			if r.stopOnFail {
				return silent()
			}

			failed = true

			continue
		}

		total += size

		u.Steps(render.Step{Sym: render.Done, Kind: kind, Name: r.name(it), Verb: "Removed", Extra: note})
	}

	u.Info(fmt.Sprintf("\n%s %s", u.Pen.S("1", "Total reclaimed space:"), render.Bytes(total)))

	if failed {
		return silent()
	}

	return nil
}

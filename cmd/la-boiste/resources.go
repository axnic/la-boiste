package main

import (
	"context"
	"flag"
	"fmt"
	"strings"

	"la-boiste/internal/ui"
)

// volume and image work on the Host, not on one environment: remove keeps the
// volumes (they hold the data of the user), so they need their own commands. A
// volume is "<environment>_<volume>" in msb (an environment name holds no "_"); an
// image is "lb-<environment>-<sandbox|mcp-server>:<hash>".

// subcommand finds the subcommand of volume or image, with its aliases.
func subcommand(parent string, args []string, subs map[string]string) (string, []string, error) {
	if len(args) == 0 {
		return "", nil, &ui.Error{Msg: "a subcommand is required: ls, rm or prune", Usage: "la-boiste " + parent + " <COMMAND>", Code: 2}
	}
	if c, ok := subs[args[0]]; ok {
		return c, args[1:], nil
	}
	names := []string{"ls", "rm", "prune"}
	return "", nil, &ui.Error{Msg: fmt.Sprintf("unrecognized subcommand '%s'", args[0]), Word: args[0], Tip: similarTip("subcommand", args[0], names), Usage: "la-boiste " + parent + " <COMMAND>", Code: 2}
}

var subs = map[string]string{"ls": "ls", "list": "ls", "rm": "rm", "remove": "rm", "prune": "prune"}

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
	noName    ui.Error // refused when rm has no name
	unknown   string   // the message of an unknown name, with %s for the name

	guard   func(todo []T) error // refuses a removal that must not happen now; nil: none
	confirm bool                 // -y, or a question in a terminal
	remove  func(ctx context.Context, it T) (size int64, note string, err error)
	// stopOnFail ends at the first failure, with no total; otherwise the others
	// are removed and the failure comes at the end.
	stopOnFail bool
}

func (r resource[T]) run(ctx context.Context, u *ui.UI, args []string) error {
	sub, rest, err := subcommand(r.kind, args, subs)
	if err != nil {
		return err
	}
	items, err := r.items(ctx)
	if err != nil {
		return err
	}
	if sub == "ls" {
		return r.list(u, rest, items)
	}
	return r.rm(ctx, u, sub, rest, items)
}

func (r resource[T]) list(u *ui.UI, args []string, items []T) error {
	var format string
	var quiet bool
	if _, err := parseFlags(r.kind+" ls", args, 0, func(fs *flag.FlagSet) {
		fs.StringVar(&format, "format", "human", "")
		fs.BoolVar(&quiet, "q", false, "")
	}); err != nil {
		return err
	}
	if err := oneOf(r.kind+" ls", "format", format, "human", "json"); err != nil {
		return err
	}
	switch {
	case quiet:
		for _, it := range items {
			fmt.Fprintln(u.Out, r.name(it))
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

func (r resource[T]) rm(ctx context.Context, u *ui.UI, sub string, args []string, items []T) error {
	var yes bool
	names, err := parseFlags(r.kind+" "+sub, args, 1<<10, func(fs *flag.FlagSet) {
		if r.confirm {
			fs.BoolVar(&yes, "y", false, "")
		}
	})
	if err != nil {
		return err
	}
	kind := strings.ToUpper(r.kind[:1]) + r.kind[1:]
	var todo []T
	if sub == "prune" {
		for _, it := range items {
			if r.prune(it) {
				todo = append(todo, it)
			}
		}
		if len(todo) == 0 {
			u.Steps(step(ui.Skip, kind, "", "Clean", r.nothing))
			return nil
		}
	} else {
		if len(names) == 0 {
			e := r.noName
			return &e
		}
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
				var all []string
				for _, it := range items {
					all = append(all, r.name(it))
				}
				tip := similarTip(r.kind, n, all)
				if tip == "" {
					tip = "la-boiste " + r.kind + " ls shows them"
				}
				return &ui.Error{Msg: fmt.Sprintf(r.unknown, n), Word: n, Tip: tip, Code: 1}
			}
		}
	}
	if r.guard != nil {
		if err := r.guard(todo); err != nil {
			return err
		}
	}
	if r.confirm && !yes {
		var l []string
		for _, it := range todo {
			l = append(l, r.name(it))
		}
		if !isTerminal() {
			return tipError(fmt.Sprintf("this would remove %s and its data", strings.Join(l, ", ")), "run it in a terminal to confirm, or add '-y'")
		}
		fmt.Fprintf(u.Out, "Remove %s and the data in it? [y/N] ", strings.Join(l, ", "))
		a, _ := stdin.ReadString('\n')
		if a = strings.ToLower(strings.TrimSpace(a)); a != "y" && a != "yes" {
			return fmt.Errorf("not confirmed: nothing was removed")
		}
	}
	failed := false
	var total int64
	for _, it := range todo {
		size, note, err := r.remove(ctx, it)
		if err != nil {
			u.Steps(step(ui.Failed, kind, r.name(it), "Failed", err.Error()))
			if r.stopOnFail {
				return silentError{}
			}
			failed = true
			continue
		}
		total += size
		u.Steps(step(ui.Done, kind, r.name(it), "Removed", note))
	}
	fmt.Fprintf(u.Out, "\n%s %s\n", u.Pen.S("1", "Total reclaimed space:"), ui.Bytes(total))
	if failed {
		return silentError{}
	}
	return nil
}

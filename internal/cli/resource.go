package cli

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"la-boiste/internal/render"
)

// volume and image work on the Host, not on one sandbox: remove keeps the
// volumes (they hold the data of the user), so they need their own commands.
// This file holds what they share: the commands ls, rm and prune, and the
// helpers that list and remove.

// resourceKind is volume or image: the words of its commands and what they do.
type resourceKind struct {
	name, short, rmUse string // rmUse: the usage line of rm
	ls                 func(ctx context.Context, u *render.Terminal, o *resourceOptions) error
	// remove removes the named things, or with prune the ones that nothing
	// uses.
	remove func(ctx context.Context, u *render.Terminal, o *resourceOptions, prune bool, names []string) error
	asks   bool // rm and prune ask first, and take -y
}

// resourceOptions holds the flags of ls, rm and prune.
type resourceOptions struct {
	format choice // ls --format
	sort   choice // ls --sort
	quiet  bool   // ls -q
	yes    bool   // rm and prune -y
}

// newResourceCmd is volume or image, with ls, rm and prune.
func newResourceCmd(a *app, k resourceKind) *cobra.Command {
	parent := &cobra.Command{
		Use:                        k.name + " <COMMAND>",
		GroupID:                    "host",
		Short:                      k.short,
		Args:                       cobra.ArbitraryArgs,
		SuggestionsMinimumDistance: 2,
		DisableFlagsInUseLine:      true,
		RunE: func(cmd *cobra.Command, args []string) error {
			if len(args) == 0 {
				return usageErr(cmd.UseLine(), "a subcommand is required: ls, rm or prune", "", "")
			}

			return unknownSub(cmd, args[0])
		},
	}
	o := &resourceOptions{
		format: formatChoice("human", "json"),
		sort:   choice{name: "sort", meta: "KEY", v: "name", allowed: []string{"name", "size", "date"}},
	}

	ls := &cobra.Command{
		Use:     "ls [OPTIONS]",
		Aliases: []string{"list"},
		Short:   "List the " + k.name + "s",
		Args:    maxArgs(0),
		RunE: func(cmd *cobra.Command, _ []string) error {
			return k.ls(cmd.Context(), a.ui(), o)
		},
	}
	ls.Flags().Var(&o.format, "format", "Output format: human or json")
	ls.Flags().Var(&o.sort, "sort", "Order: name (by sandbox, then by name), size (largest first) or date (newest first)")
	ls.Flags().BoolVarP(&o.quiet, "quiet", "q", false, "Print the names only")

	rm := &cobra.Command{
		Use:     strings.TrimPrefix(k.rmUse, "la-boiste "+k.name+" "),
		Aliases: []string{"remove"},
		Short:   "Remove " + k.name + "s",
		Args:    cobra.ArbitraryArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			return k.remove(cmd.Context(), a.ui(), o, false, args)
		},
	}

	prune := &cobra.Command{
		Use:   "prune [OPTIONS]",
		Short: "Remove the " + k.name + "s that no sandbox uses",
		Args:  maxArgs(0), // a name would not narrow what is removed
		RunE: func(cmd *cobra.Command, _ []string) error {
			return k.remove(cmd.Context(), a.ui(), o, true, nil)
		},
	}
	if k.asks {
		for _, cmd := range []*cobra.Command{rm, prune} {
			cmd.Flags().BoolVarP(&o.yes, "yes", "y", false, "Remove without asking")
		}
	}

	for _, cmd := range []*cobra.Command{ls, rm, prune} {
		cmd.DisableFlagsInUseLine = true
		parent.AddCommand(cmd)
	}

	return parent
}

// listing is how ls shows one kind of thing on the Host.
type listing[T any] struct {
	name  func(T) string                    // what -q prints
	json  func(*render.Terminal, []T) error // --format json
	table func(*render.Terminal, []T)       // the default format
	size  func(T) int64                     // for --sort size
	date  func(T) time.Time                 // for --sort date
}

// ls shows items: their names with -q, JSON, or a table. They come by sandbox
// and by name: another order keeps it for equal items.
func (l listing[T]) ls(u *render.Terminal, items []T, o *resourceOptions) error {
	switch o.sort.v {
	case "size":
		slices.SortStableFunc(items, func(a, b T) int { return cmp.Compare(l.size(b), l.size(a)) })
	case "date":
		slices.SortStableFunc(items, func(a, b T) int { return l.date(b).Compare(l.date(a)) })
	}

	switch {
	case o.quiet:
		for _, it := range items {
			u.Info(l.name(it))
		}
	case o.format.v == "json":
		if items == nil {
			items = []T{}
		}

		return l.json(u, items)
	default:
		l.table(u, items)
	}

	return nil
}

// named gives the items that names designate (match), in the order of names.
// An unknown name is refused with unknown (a message with %s for the name)
// and the similar names of the kind.
func named[T any](items []T, names []string, name func(T) string, kind, unknown string, match func(T, string) bool) ([]T, error) {
	var todo []T

	for _, n := range names {
		found := false

		for _, it := range items {
			if match(it, n) {
				todo, found = append(todo, it), true
			}
		}

		if found {
			continue
		}

		all := make([]string, 0, len(items))
		for _, it := range items {
			all = append(all, name(it))
		}

		tip := render.SimilarTip(kind, n, all)
		if tip == "" {
			tip = "la-boiste " + kind + " ls shows them"
		}

		return nil, cliError(fmt.Sprintf(unknown, n), n, tip)
	}

	return todo, nil
}

// confirmRemoval asks the user before the removal of what. Without a
// terminal, it refuses: -y is then the only way to remove.
func confirmRemoval(a *app, u *render.Terminal, what string) error {
	if !a.canAsk() {
		return cliError(fmt.Sprintf("this would remove %s", what), "", "run it in a terminal to confirm, or add '-y'")
	}

	if render.Confirmation(fmt.Sprintf("Remove %s?", what)).Ask(a.in, u.Out) != render.Yes {
		return errors.New("not confirmed: nothing was removed")
	}

	return nil
}

// removeAll removes todo with remove, which gives the size freed and the note
// of the step. It shows a step for each one and the space reclaimed, if known. A failure
// is shown in its step, so the error it returns is silent. stopOnFail ends at
// the first failure, with no total; otherwise the others are removed and the
// failure comes at the end.
func removeAll[T any](u *render.Terminal, kind string, todo []T, name func(T) string, stopOnFail bool, remove func(T) (int64, string, error)) error {
	failed := false

	var total int64

	for _, it := range todo {
		size, note, err := remove(it)
		if err != nil {
			u.Steps(render.Step{Sym: render.Failed, Kind: kind, Name: name(it), Verb: "Failed", Extra: err.Error()})

			if stopOnFail {
				return silent()
			}

			failed = true

			continue
		}

		total += size

		u.Steps(render.Step{Sym: render.Done, Kind: kind, Name: name(it), Verb: "Removed", Extra: note})
	}

	if total > 0 {
		render.Reclaimed(u, total)
	}

	if failed {
		return silent()
	}

	return nil
}

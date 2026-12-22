package main

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/spf13/cobra"

	"la-boiste/internal/environment"
	"la-boiste/internal/render"
)

// volume and image work on the Host, not on one environment: remove keeps the
// volumes (they hold the data of the user), so they need their own commands. A
// volume is "<environment>_<volume>" in msb (an environment name holds no "_"); an
// image is "lb-<environment>-<sandbox|mcp-server>:<hash>".

// hostKind is volume or image: the words of its commands and what they do.
type hostKind struct {
	name, short, rmUse string // rmUse: the usage line of rm
	ls                 func(ctx context.Context, u *render.Terminal, format string, quiet bool) error
	// remove removes the named things, or with prune the ones that nothing
	// uses. yes is -y.
	remove func(ctx context.Context, u *render.Terminal, prune bool, names []string, yes bool) error
	asks   bool // rm and prune ask first, and take -y
}

// hostCmd is volume or image, with ls, rm and prune.
func (b builder) hostCmd(k hostKind) *cobra.Command {
	parent := &cobra.Command{
		Use: k.name + " <COMMAND>", GroupID: "host", Short: k.short, Args: cobra.ArbitraryArgs,
		SuggestionsMinimumDistance: 2, DisableFlagsInUseLine: true,
		RunE: func(c *cobra.Command, args []string) error {
			if len(args) == 0 {
				return usageErr(c.UseLine(), "a subcommand is required: ls, rm or prune", "", "")
			}

			return unknownSub(c, args[0])
		},
	}
	format := &choice{name: "format", v: "human", allowed: []string{"human", "json"}}

	var quiet, yes bool

	ls := &cobra.Command{
		Use: "ls [OPTIONS]", Aliases: []string{"list"}, Short: "List the " + k.name + "s", Args: maxArgs(0),
		RunE: func(c *cobra.Command, _ []string) error { return k.ls(c.Context(), b.newUI(), format.v, quiet) },
	}
	ls.Flags().Var(format, "format", "Output format: human or json")
	ls.Flags().BoolVarP(&quiet, "q", "q", false, "Print the names only")

	rm := &cobra.Command{
		Use: strings.TrimPrefix(k.rmUse, "la-boiste "+k.name+" "), Aliases: []string{"remove"}, Short: "Remove " + k.name + "s", Args: cobra.ArbitraryArgs,
		RunE: func(c *cobra.Command, args []string) error { return k.remove(c.Context(), b.newUI(), false, args, yes) },
	}

	prune := &cobra.Command{
		Use: "prune [OPTIONS]", Short: "Remove the " + k.name + "s that no environment uses", Args: cobra.ArbitraryArgs,
		RunE: func(c *cobra.Command, args []string) error { return k.remove(c.Context(), b.newUI(), true, args, yes) },
	}
	if k.asks {
		for _, c := range []*cobra.Command{rm, prune} {
			c.Flags().BoolVarP(&yes, "y", "y", false, "Remove without asking")
		}
	}

	for _, c := range []*cobra.Command{ls, rm, prune} {
		c.DisableFlagsInUseLine = true
		parent.AddCommand(c)
	}

	return parent
}

// listing is how ls shows one kind of thing on the Host.
type listing[T any] struct {
	name  func(T) string                    // what -q prints
	json  func(*render.Terminal, []T) error // --format json
	table func(*render.Terminal, []T)       // the default format
}

// ls shows items: their names with -q, JSON, or a table.
func (l listing[T]) ls(u *render.Terminal, items []T, format string, quiet bool) error {
	switch {
	case quiet:
		for _, it := range items {
			u.Info(l.name(it))
		}
	case format == "json":
		if items == nil {
			items = []T{}
		}

		return l.json(u, items)
	default:
		l.table(u, items)
	}

	return nil
}

// --- volume --------------------------------------------------------------------

// volumeName is what -q prints and rm names: the name of the volume in msb.
func volumeName(v environment.Volume) string { return v.Name }

// volumeLs is la-boiste volume ls.
func volumeLs(ctx context.Context, u *render.Terminal, format string, quiet bool) error {
	volumes, err := environment.Volumes(ctx)
	if err != nil {
		return err
	}

	l := listing[environment.Volume]{name: volumeName, json: jsonOf[environment.Volume], table: render.Volumes}

	return l.ls(u, volumes, format, quiet)
}

// removeVolumes is la-boiste volume rm and prune. The volumes hold the data of
// the user: it refuses a volume that a running sandbox uses, and asks first
// unless yes. The first failure ends it.
func (b builder) removeVolumes(ctx context.Context, u *render.Terminal, prune bool, names []string, yes bool) error {
	volumes, err := environment.Volumes(ctx)
	if err != nil {
		return err
	}

	var todo []environment.Volume

	if prune {
		todo = slices.DeleteFunc(volumes, func(v environment.Volume) bool { return v.Status == environment.VolumeInUse })
		if len(todo) == 0 {
			u.Steps(render.Step{Sym: render.Skip, Kind: "Volume", Verb: "Clean", Extra: "nothing to prune: every volume is declared by an environment"})

			return nil
		}
	} else {
		if len(names) == 0 {
			return usageErr("la-boiste volume rm <NAME>... [OPTIONS]", "a volume name is required", "", "la-boiste volume ls shows them")
		}

		for i, n := range names {
			names[i] = strings.Replace(n, "/", "_", 1) // "quickstart/cache" names the volume "quickstart_cache"
		}

		todo, err = named(volumes, names, volumeName, "volume", "no volume named '%s'",
			func(v environment.Volume, n string) bool { return v.Name == n })
		if err != nil {
			return err
		}
	}

	for _, v := range todo {
		if v.IsBusy() {
			return cliError(fmt.Sprintf("the volume '%s' belongs to %s, which is running", v.Name, v.Environment), v.Name, fmt.Sprintf("run 'la-boiste stop %s' first", v.Environment))
		}
	}

	if !yes {
		if err := confirmRemoval(b.in, u, todo, volumeName); err != nil {
			return err
		}
	}

	return removeAll(u, "Volume", todo, volumeName, true, func(v environment.Volume) (int64, string, error) {
		size := v.Size(ctx) // before: a removed volume has no size
		if err := v.Remove(ctx); err != nil {
			return 0, "", err
		}

		return size, render.Bytes(size), nil
	})
}

// --- image ---------------------------------------------------------------------

// imageName is what -q prints and rm names: the reference of the image.
func imageName(i environment.HostImage) string { return i.Ref }

// imageLs is la-boiste image ls.
func imageLs(_ context.Context, u *render.Terminal, format string, quiet bool) error {
	images, err := environment.HostImages()
	if err != nil {
		return err
	}

	l := listing[environment.HostImage]{name: imageName, json: render.ImagesJSON, table: render.Images}

	return l.ls(u, images, format, quiet)
}

// removeImages is la-boiste image rm and prune. An image can be built again:
// it does not ask, and a failure does not stop the others.
func removeImages(_ context.Context, u *render.Terminal, prune bool, names []string, _ bool) error {
	images, err := environment.HostImages()
	if err != nil {
		return err
	}

	var todo []environment.HostImage

	if prune {
		todo = slices.DeleteFunc(images, func(i environment.HostImage) bool { return i.Status == environment.HostImageCurrent })
		if len(todo) == 0 {
			u.Steps(render.Step{Sym: render.Skip, Kind: "Image", Verb: "Clean", Extra: "nothing to prune: every image is the current one of an environment"})

			return nil
		}
	} else {
		if len(names) == 0 {
			return usageErr("la-boiste image rm <IMAGE|NAME>...", "an image or an environment name is required", "", "la-boiste image ls shows them")
		}

		// A name is an image, or every image of an environment.
		todo, err = named(images, names, imageName, "image", "no image or environment named '%s'",
			func(i environment.HostImage, n string) bool { return i.Ref == n || i.Environment == n })
		if err != nil {
			return err
		}
	}

	return removeAll(u, "Image", todo, imageName, false, func(i environment.HostImage) (int64, string, error) {
		if err := i.Remove(); err != nil {
			return 0, "", err
		}

		note := render.Bytes(i.Bytes)
		if i.Status == environment.HostImageCurrent {
			note += "   the next start builds it again"
		}

		return i.Bytes, note, nil
	})
}

// --- shared --------------------------------------------------------------------

// jsonOf writes items as they are: their JSON form is the output.
func jsonOf[T any](u *render.Terminal, items []T) error { return u.JSON(items) }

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

// confirmRemoval asks the user before the removal of todo. Without a
// terminal, it refuses: -y is then the only way to remove.
func confirmRemoval[T any](in *bufio.Reader, u *render.Terminal, todo []T, name func(T) string) error {
	names := make([]string, 0, len(todo))
	for _, it := range todo {
		names = append(names, name(it))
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

// removeAll removes todo with remove, which gives the size freed and the note
// of the step. It shows a step for each one and the space reclaimed. A failure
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

	render.Reclaimed(u, total)

	if failed {
		return silent()
	}

	return nil
}

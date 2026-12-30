package cli

import (
	"context"
	"slices"

	"github.com/spf13/cobra"

	"la-boiste/internal/environment"
	"la-boiste/internal/grammar"
	"la-boiste/internal/render"
)

// system measures and frees the space that la-boiste uses on the Host. The
// exact size of a volume needs a read of all its files, so only these commands
// do it, with a spinner: volume ls stays fast.

func newSystemCmd(a *app) *cobra.Command {
	parent := &cobra.Command{
		Use:                        "system <COMMAND>",
		GroupID:                    "host",
		Short:                      "Measure or free the disk space (df, prune)",
		Args:                       cobra.ArbitraryArgs,
		SuggestionsMinimumDistance: 2,
		RunE: func(cmd *cobra.Command, args []string) error {
			if len(args) == 0 {
				return usageErr(cmd.UseLine(), "a subcommand is required: df or prune", "", "")
			}

			return unknownSub(cmd, args[0])
		},
	}

	format := formatChoice("human", "json")
	df := &cobra.Command{
		Use:                   "df [OPTIONS]",
		Short:                 "Measure the space of the images and the volumes",
		Args:                  maxArgs(0),
		DisableFlagsInUseLine: true,
		RunE: func(cmd *cobra.Command, _ []string) error {
			return systemDF(cmd.Context(), a.ui(), format.v)
		},
	}
	df.Flags().Var(&format, "format", "Output format: human or json")

	o := systemPrune{}
	prune := &cobra.Command{
		Use:                   "prune [OPTIONS]",
		Short:                 "Remove the images that no sandbox uses",
		Args:                  maxArgs(0),
		DisableFlagsInUseLine: true,
		RunE: func(cmd *cobra.Command, _ []string) error {
			return o.run(cmd.Context(), a, a.ui())
		},
	}
	prune.Flags().BoolVar(&o.volumes, "volumes", false, "Remove the volumes that no sandbox uses too, with their data")
	prune.Flags().BoolVarP(&o.yes, "yes", "y", false, "Remove without asking")

	parent.AddCommand(df, prune)

	return parent
}

func systemDF(ctx context.Context, u *render.Terminal, format string) error {
	images, err := environment.HostImages()
	if err != nil {
		return err
	}

	volumes, err := environment.Volumes(ctx)
	if err != nil {
		return err
	}

	if err := measure(ctx, u, volumes); err != nil {
		return err
	}

	if format == "json" {
		return render.SystemDFJSON(u, images, volumes)
	}

	render.SystemDF(u, images, volumes)

	return nil
}

// measure sets the space that each volume uses, with a spinner.
// ponytail: one volume and one file at a time; walk in parallel if it is too slow.
func measure(ctx context.Context, u *render.Terminal, volumes []environment.Volume) error {
	for i := range volumes {
		stop := u.Progress("Volume", volumeName(volumes[i]), "Measuring")
		err := volumes[i].Measure(ctx)

		stop()

		if err != nil {
			return err
		}
	}

	return nil
}

// systemPrune holds the flags of system prune.
type systemPrune struct {
	volumes bool // --volumes: the volumes hold the data of the user, so not by default
	yes     bool // -y
}

// unused is an image or a volume to remove.
type unused struct {
	kind, name string
	bytes      int64
	remove     func() error
}

func (o systemPrune) run(ctx context.Context, a *app, u *render.Terminal) error {
	todo, err := o.find(ctx, u)
	if err != nil {
		return err
	}

	if len(todo) == 0 {
		u.Steps(render.Step{Sym: render.Skip, Kind: "System", Verb: "Clean", Extra: "nothing to prune"})

		return nil
	}

	name := func(t unused) string { return t.name }

	if !o.yes {
		volumes := 0

		for _, t := range todo {
			if t.kind == "volume" {
				volumes++
			}

			u.Info("  " + t.kind + " " + t.name + "  " + render.Bytes(t.bytes))
		}

		if err := confirmRemoval(a, u, pruned(len(todo)-volumes, volumes)); err != nil {
			return err
		}
	}

	return removeAll(u, "System", todo, name, false, func(t unused) (int64, string, error) {
		return t.bytes, render.Bytes(t.bytes), t.remove()
	})
}

// pruned says what system prune removes: its list is just above.
func pruned(images, volumes int) string {
	what := grammar.Count(images, "image")
	if volumes > 0 {
		what += " and " + grammar.Count(volumes, "volume") + " with their data"
	}

	return what
}

// find lists the unused images and, with --volumes, the unused volumes with
// the space that they use. A volume of an environment that runs stays.
func (o systemPrune) find(ctx context.Context, u *render.Terminal) ([]unused, error) {
	images, err := environment.HostImages()
	if err != nil {
		return nil, err
	}

	var todo []unused

	for _, i := range images {
		if i.Status != environment.HostImageCurrent {
			todo = append(todo, unused{"image", i.Name(), i.Bytes, i.Remove})
		}
	}

	if !o.volumes {
		return todo, nil
	}

	volumes, err := environment.Volumes(ctx)
	if err != nil {
		return nil, err
	}

	volumes = slices.DeleteFunc(volumes, func(v environment.Volume) bool {
		return v.Status == environment.VolumeInUse || v.IsBusy()
	})
	if err := measure(ctx, u, volumes); err != nil {
		return nil, err
	}

	for _, v := range volumes {
		todo = append(todo, unused{"volume", volumeName(v), v.Used, func() error { return v.Remove(ctx) }})
	}

	return todo, nil
}

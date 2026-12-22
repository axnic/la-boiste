package cli

import (
	"context"
	"fmt"
	"slices"
	"strings"

	"github.com/spf13/cobra"

	"la-boiste/internal/environment"
	"la-boiste/internal/render"
)

// A volume is "<environment>_<volume>" in msb (an environment name holds no
// "_").

func newVolumeCmd(a *app) *cobra.Command {
	cmd := newResourceCmd(a, resourceKind{
		name:  "volume",
		short: "List or remove the volumes (ls, rm, prune)",
		rmUse: "la-boiste volume rm <NAME>... [OPTIONS]",
		ls:    volumeLs,
		remove: func(ctx context.Context, u *render.Terminal, o *resourceOptions, prune bool, names []string) error {
			return removeVolumes(ctx, a, u, prune, names, o.yes)
		},
		asks: true,
	})
	cmd.Aliases = []string{"vol"}

	return cmd
}

// volumeName is what -q prints and rm names: the name of the volume in msb.
func volumeName(v environment.Volume) string { return v.Name }

// volumeLs is la-boiste volume ls.
func volumeLs(ctx context.Context, u *render.Terminal, o *resourceOptions) error {
	volumes, err := environment.Volumes(ctx)
	if err != nil {
		return err
	}

	l := listing[environment.Volume]{name: volumeName, json: jsonOf[environment.Volume], table: render.Volumes}

	return l.ls(u, volumes, o.format.v, o.quiet)
}

// removeVolumes is la-boiste volume rm and prune. The volumes hold the data of
// the user: it refuses a volume that a running sandbox uses, and asks first
// unless yes. The first failure ends it.
func removeVolumes(ctx context.Context, a *app, u *render.Terminal, prune bool, names []string, yes bool) error {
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
		if err := confirmRemoval(a, u, todo, volumeName); err != nil {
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

package cli

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"la-boiste/internal/environment"
	"la-boiste/internal/render"
)

// A volume is "<environment>_<volume>" in msb (an environment name holds no
// "_"), and "<environment>@<volume>" for the user.

func newVolumeCmd(a *app) *cobra.Command {
	cmd := newResourceCmd(a, resourceKind{
		name:  "volume",
		short: "List or remove the volumes (ls, rm, prune)",
		rmUse: "la-boiste volume rm <[SANDBOX@]VOLUME>... [OPTIONS]",
		ls:    volumeLs,
		remove: func(ctx context.Context, u *render.Terminal, o *resourceOptions, prune bool, names []string) error {
			return removeVolumes(ctx, a, u, prune, names, o.yes)
		},
		asks: true,
	})
	cmd.Aliases = []string{"vol"}

	return cmd
}

// volumeName is what -q prints and rm takes.
func volumeName(v environment.Volume) string { return v.Environment + "@" + v.ConfigName }

// volumeLs is la-boiste volume ls.
func volumeLs(ctx context.Context, u *render.Terminal, o *resourceOptions) error {
	volumes, err := environment.Volumes(ctx)
	if err != nil {
		return err
	}

	l := listing[environment.Volume]{name: volumeName, json: render.VolumesJSON, table: render.Volumes,
		size: func(v environment.Volume) int64 { return v.Capacity }, date: func(v environment.Volume) time.Time { return v.Created }}

	return l.ls(u, volumes, o)
}

// bareVolumeName turns the name of a volume in the configuration ("orca") into
// its full name ("daily@orca"), and also its name in msb ("daily_orca"). A name
// that is not a bare name, or that no volume has, stays as it is. Two
// environments with the same volume make it an error.
func bareVolumeName(volumes []environment.Volume, n string) (string, error) {
	var found []string

	for _, v := range volumes {
		if v.Name == n {
			return volumeName(v), nil
		}

		if v.ConfigName == n {
			found = append(found, volumeName(v))
		}
	}

	switch len(found) {
	case 0:
		return n, nil
	case 1:
		return found[0], nil
	}

	return "", cliError(fmt.Sprintf("the name '%s' is the volume of %d sandboxes", n, len(found)), n, "write <sandbox>@<volume>, like "+found[0])
}

// volumesNamed finds the volumes that "volume rm" names: "<env>@<volume>",
// "<env>/<volume>", "<env>_<volume>" or the bare name of volume ls.
func volumesNamed(volumes []environment.Volume, names []string) ([]environment.Volume, error) {
	if len(names) == 0 {
		return nil, usageErr("la-boiste volume rm <[SANDBOX@]VOLUME>... [OPTIONS]", "a volume name is required", "", "la-boiste volume ls shows them")
	}

	for i, n := range names {
		var err error
		if names[i], err = bareVolumeName(volumes, n); err != nil {
			return nil, err
		}
	}

	return named(volumes, names, volumeName, "volume", "no volume named '%s'",
		func(v environment.Volume, n string) bool {
			return volumeName(v) == n || v.Environment+"/"+v.ConfigName == n
		})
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
			u.Steps(render.Step{Sym: render.Skip, Kind: "Volume", Verb: "Clean", Extra: "nothing to prune: every volume is declared by a sandbox"})

			return nil
		}
	} else {
		if todo, err = volumesNamed(volumes, names); err != nil {
			return err
		}
	}

	for _, v := range todo {
		if v.IsBusy() {
			return cliError(fmt.Sprintf("the volume '%s' belongs to %s, which is running", volumeName(v), v.Environment), volumeName(v), fmt.Sprintf("run 'la-boiste stop %s' first", v.Environment))
		}
	}

	if !yes {
		names := make([]string, 0, len(todo))
		for _, v := range todo {
			names = append(names, volumeName(v))
		}

		if err := confirmRemoval(a, u, strings.Join(names, ", ")+" and the data in it"); err != nil {
			return err
		}
	}

	return removeAll(u, "Volume", todo, volumeName, true, func(v environment.Volume) (int64, string, error) {
		if err := v.Remove(ctx); err != nil {
			return 0, "", err
		}

		return 0, "", nil // the space is not measured: see system prune
	})
}

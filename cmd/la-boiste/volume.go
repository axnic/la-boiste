package main

import (
	"context"
	"fmt"
	"strings"

	"la-boiste/internal/environment"
	"la-boiste/internal/render"
)

// volumeColor is the colour of each status in the table of volume ls.
var volumeColor = map[environment.VolumeStatus]string{
	environment.VolumeInUse:      "32",
	environment.VolumeUndeclared: "33",
	environment.VolumeOrphan:     "33",
}

// volumeRes is la-boiste volume: the volumes hold the data of the user, so rm
// and prune ask first and refuse a volume that a running sandbox uses.
var volumeRes = resource[environment.Volume]{
	kind:  "volume",
	items: environment.Volumes,
	name:  func(v environment.Volume) string { return v.Name },
	head:  [][2]string{{"VOLUME", "1"}, {"ENVIRONMENT", "1"}, {"KIND", "1"}, {"STATUS", "1"}},
	row: func(v environment.Volume) [][2]string {
		return [][2]string{{v.Name, ""}, {v.Environment, ""}, {v.Kind, ""}, {string(v.Status), volumeColor[v.Status]}}
	},
	prune:   func(v environment.Volume) bool { return v.Status != environment.VolumeInUse },
	nothing: "nothing to prune: every volume is declared by an environment",

	// "quickstart/cache" names the volume "quickstart_cache".
	normalize: func(n string) string { return strings.Replace(n, "/", "_", 1) },
	match:     func(v environment.Volume, n string) bool { return v.Name == n },
	noName:    usageErr("la-boiste volume rm <NAME>... [OPTIONS]", "a volume name is required", "", "la-boiste volume ls shows them"),
	unknown:   "no volume named '%s'",

	guard: func(todo []environment.Volume) error {
		for _, v := range todo {
			if v.IsBusy() {
				return cliError(fmt.Sprintf("the volume '%s' belongs to %s, which is running", v.Name, v.Environment), v.Name, fmt.Sprintf("run 'la-boiste stop %s' first", v.Environment))
			}
		}

		return nil
	},
	confirm: true,
	remove: func(ctx context.Context, v environment.Volume) (int64, string, error) {
		n := v.Size(ctx) // before: a removed volume has no size
		if err := v.Remove(ctx); err != nil {
			return 0, "", err
		}

		return n, render.Bytes(n), nil
	},
	stopOnFail: true,
}

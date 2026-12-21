package main

import (
	"context"
	"fmt"
	"io/fs"
	"path/filepath"
	"strings"

	ms "github.com/superradcompany/microsandbox/sdk/go"

	"la-boiste/internal/config"
	"la-boiste/internal/state"
	"la-boiste/internal/ui"
)

// envDeclares gives, by environment, the volumes of its last start.
func envDeclares() map[string]map[string]bool {
	out := map[string]map[string]bool{}
	for _, n := range environmentNames() {
		d, _ := state.Open(n)
		out[n] = map[string]bool{}
		if spec, _, err := config.ReadFrozen(d.F(state.Frozen)); err == nil {
			for v := range spec.Volumes {
				out[n][v] = true
			}
		}
	}
	return out
}

type volItem struct {
	Name   string `json:"name"`
	Env    string `json:"environment"`
	Volume string `json:"volume"`
	Kind   string `json:"kind"`
	Status string `json:"status"` // in use, undeclared (the file no longer declares it) or orphan (its environment is gone)
	vol    *ms.Volume
}

// volumeBytes is the space a volume takes on the Host: msb says it for a disk,
// and for a folder it is the sum of its files.
func volumeBytes(ctx context.Context, v *ms.Volume) int64 {
	if info, err := v.Info(ctx); err == nil && info.UsedBytes != nil {
		return int64(*info.UsedBytes)
	}
	var n int64
	filepath.WalkDir(v.Path(), func(_ string, d fs.DirEntry, err error) error { //nolint:errcheck // a file that vanishes counts for nothing
		if err == nil && !d.IsDir() {
			if fi, err := d.Info(); err == nil {
				n += fi.Size()
			}
		}
		return nil
	})
	return n
}

func volumeItems(ctx context.Context) ([]volItem, error) {
	all, err := ms.ListVolumes(ctx)
	if err != nil {
		return nil, err
	}
	decl := envDeclares()
	var out []volItem
	for _, v := range all {
		env, vol, ok := strings.Cut(v.Name(), "_")
		if !ok {
			continue // not a volume of la-boiste
		}
		it := volItem{Name: v.Name(), Env: env, Volume: vol, Kind: string(v.Kind()), vol: v}
		switch d, exists := decl[env]; {
		case !exists:
			it.Status = "orphan"
		case !d[vol]:
			it.Status = "undeclared"
		default:
			it.Status = "in use"
		}
		out = append(out, it)
	}
	return out, nil
}

// volumes returns the msb volumes of this environment: "<name>_<volume>"
// (names hold no "_", so the prefix is exact), by their name in the file.
func (e *environment) volumes(ctx context.Context) (map[string]*ms.Volume, error) {
	all, err := ms.ListVolumes(ctx)
	if err != nil {
		return nil, err
	}
	out := map[string]*ms.Volume{}
	for _, v := range all {
		if n, ok := strings.CutPrefix(v.Name(), e.spec.Name+"_"); ok && !strings.Contains(n, "_") {
			out[n] = v
		}
	}
	return out, nil
}

var volumeRes = resource[volItem]{
	kind:  "volume",
	items: volumeItems,
	name:  func(it volItem) string { return it.Name },
	head:  [][2]string{{"VOLUME", "1"}, {"ENVIRONMENT", "1"}, {"KIND", "1"}, {"STATUS", "1"}},
	row: func(it volItem) [][2]string {
		code := map[string]string{"in use": "32", "undeclared": "33", "orphan": "33"}[it.Status]
		return [][2]string{{it.Name, ""}, {it.Env, ""}, {it.Kind, ""}, {it.Status, code}}
	},
	prune:   func(it volItem) bool { return it.Status != "in use" },
	nothing: "nothing to prune: every volume is declared by an environment",

	normalize: func(n string) string { return strings.Replace(n, "/", "_", 1) },
	match:     func(it volItem, n string) bool { return it.Name == n },
	noName:    ui.Error{Msg: "a volume name is required", Tip: "la-boiste volume ls shows them", Usage: "la-boiste volume rm <NAME>... [OPTIONS]", Code: 2},
	unknown:   "no volume named '%s'",

	guard: func(todo []volItem) error {
		for _, it := range todo { // a running environment uses its volumes
			if d, _ := state.Open(it.Env); d != "" {
				if alive, _ := d.Alive(); alive {
					return &ui.Error{Msg: fmt.Sprintf("the volume '%s' belongs to %s, which is running", it.Name, it.Env), Word: it.Name, Tip: fmt.Sprintf("run 'la-boiste stop %s' first", it.Env), Code: 1}
				}
			}
		}
		return nil
	},
	confirm: true,
	remove: func(ctx context.Context, it volItem) (int64, string, error) {
		n := volumeBytes(ctx, it.vol) // before: a removed volume has no size
		if err := it.vol.Destroy(ctx); err != nil {
			return 0, "", err
		}
		return n, ui.Bytes(n), nil
	},
	stopOnFail: true,
}

func volumeCmd(u *ui.UI, args []string) error { return volumeRes.run(context.Background(), u, args) }

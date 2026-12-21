package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io/fs"
	"path/filepath"
	"regexp"
	"strings"

	ms "github.com/superradcompany/microsandbox/sdk/go"

	"la-boiste/internal/config"
	"la-boiste/internal/image"
	"la-boiste/internal/state"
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

// --- volume ---------------------------------------------------------------------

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

func volumeCmd(u *ui.UI, args []string) error {
	sub, rest, err := subcommand("volume", args, subs)
	if err != nil {
		return err
	}
	ctx := context.Background()
	items, err := volumeItems(ctx)
	if err != nil {
		return err
	}
	switch sub {
	case "ls":
		var format string
		var quiet bool
		if _, err := parseFlags("volume ls", rest, 0, func(fs *flag.FlagSet) {
			fs.StringVar(&format, "format", "human", "")
			fs.BoolVar(&quiet, "q", false, "")
		}); err != nil {
			return err
		}
		if err := oneOf("volume ls", "format", format, "human", "json"); err != nil {
			return err
		}
		switch {
		case quiet:
			for _, it := range items {
				fmt.Fprintln(u.Out, it.Name)
			}
		case format == "json":
			if items == nil {
				items = []volItem{}
			}
			return u.JSON(items)
		default:
			rows := [][][2]string{{{"VOLUME", "1"}, {"ENVIRONMENT", "1"}, {"KIND", "1"}, {"STATUS", "1"}}}
			for _, it := range items {
				code := map[string]string{"in use": "32", "undeclared": "33", "orphan": "33"}[it.Status]
				rows = append(rows, [][2]string{{it.Name, ""}, {it.Env, ""}, {it.Kind, ""}, {it.Status, code}})
			}
			u.Table(rows)
		}
		return nil
	case "rm", "prune":
		var yes bool
		names, err := parseFlags("volume "+sub, rest, 1<<10, func(fs *flag.FlagSet) { fs.BoolVar(&yes, "y", false, "") })
		if err != nil {
			return err
		}
		var todo []volItem
		if sub == "prune" {
			for _, it := range items {
				if it.Status != "in use" {
					todo = append(todo, it)
				}
			}
			if len(todo) == 0 {
				u.Steps(step(ui.Skip, "Volume", "", "Clean", "nothing to prune: every volume is declared by an environment"))
				return nil
			}
		} else {
			if len(names) == 0 {
				return &ui.Error{Msg: "a volume name is required", Tip: "la-boiste volume ls shows them", Usage: "la-boiste volume rm <NAME>... [OPTIONS]", Code: 2}
			}
			for _, n := range names {
				n = strings.Replace(n, "/", "_", 1)
				found := false
				for _, it := range items {
					if it.Name == n {
						todo, found = append(todo, it), true
					}
				}
				if !found {
					var all []string
					for _, it := range items {
						all = append(all, it.Name)
					}
					tip := similarTip("volume", n, all)
					if tip == "" {
						tip = "la-boiste volume ls shows them"
					}
					return &ui.Error{Msg: fmt.Sprintf("no volume named '%s'", n), Word: n, Tip: tip, Code: 1}
				}
			}
		}
		for _, it := range todo { // a running environment uses its volumes
			if d, _ := state.Open(it.Env); d != "" {
				if alive, _ := d.Alive(); alive {
					return &ui.Error{Msg: fmt.Sprintf("the volume '%s' belongs to %s, which is running", it.Name, it.Env), Word: it.Name, Tip: fmt.Sprintf("run 'la-boiste stop %s' first", it.Env), Code: 1}
				}
			}
		}
		if !yes {
			var l []string
			for _, it := range todo {
				l = append(l, it.Name)
			}
			if !isTerminal() {
				return tipError(fmt.Sprintf("this would remove %s and its data", strings.Join(l, ", ")), "run it in a terminal to confirm, or add '-y'")
			}
			fmt.Fprintf(u.Out, "Remove %s and the data in it? [y/N] ", strings.Join(l, ", "))
			a, _ := stdin.ReadString('\n')
			if a = strings.ToLower(strings.TrimSpace(a)); a != "y" && a != "yes" {
				return errors.New("not confirmed: nothing was removed")
			}
		}
		var total int64
		for _, it := range todo {
			n := volumeBytes(ctx, it.vol) // before: a removed volume has no size
			if err := it.vol.Destroy(ctx); err != nil {
				u.Steps(step(ui.Failed, "Volume", it.Name, "Failed", err.Error()))
				return silentError{}
			}
			total += n
			u.Steps(step(ui.Done, "Volume", it.Name, "Removed", ui.Bytes(n)))
		}
		fmt.Fprintf(u.Out, "\n%s %s\n", u.Pen.S("1", "Total reclaimed space:"), ui.Bytes(total))
	}
	return nil
}

// --- image ----------------------------------------------------------------------

var imageRe = regexp.MustCompile(`^lb-(.+)-(sandbox|mcp-.+):([0-9a-f]+)$`)

type imgItem struct {
	Ref    string `json:"image"`
	Env    string `json:"environment"`
	Kind   string `json:"kind"` // sandbox or mcp-<server>
	Hash   string `json:"hash"`
	Size   string `json:"size"`
	Status string `json:"status"` // current, replaced (a newer build is recorded) or orphan (its environment is gone)
	bytes  int64
}

func imageItems() ([]imgItem, error) {
	all, err := image.List()
	if err != nil {
		return nil, err
	}
	envs := map[string]bool{}
	for _, n := range environmentNames() {
		envs[n] = true
	}
	var out []imgItem
	for _, i := range all {
		m := imageRe.FindStringSubmatch(i.Ref)
		if m == nil {
			continue // not built by la-boiste
		}
		it := imgItem{Ref: i.Ref, Env: m[1], Kind: m[2], Hash: m[3], Size: ui.Bytes(i.Bytes), bytes: i.Bytes}
		switch {
		case !envs[m[1]]:
			it.Status = "orphan"
		default:
			d, _ := state.Open(m[1])
			if image.Ref(d, imageState(m[2])) == i.Ref {
				it.Status = "current"
			} else {
				it.Status = "replaced"
			}
		}
		out = append(out, it)
	}
	return out, nil
}

// imageState is the name an image has in the state folder: the sandbox is "sandbox".
func imageState(kind string) string { return kind }

func imageCmd(u *ui.UI, args []string) error {
	sub, rest, err := subcommand("image", args, subs)
	if err != nil {
		return err
	}
	items, err := imageItems()
	if err != nil {
		return err
	}
	switch sub {
	case "ls":
		var format string
		var quiet bool
		if _, err := parseFlags("image ls", rest, 0, func(fs *flag.FlagSet) {
			fs.StringVar(&format, "format", "human", "")
			fs.BoolVar(&quiet, "q", false, "")
		}); err != nil {
			return err
		}
		if err := oneOf("image ls", "format", format, "human", "json"); err != nil {
			return err
		}
		switch {
		case quiet:
			for _, it := range items {
				fmt.Fprintln(u.Out, it.Ref)
			}
		case format == "json":
			if items == nil {
				items = []imgItem{}
			}
			return u.JSON(items)
		default:
			rows := [][][2]string{{{"IMAGE", "1"}, {"ENVIRONMENT", "1"}, {"KIND", "1"}, {"SIZE", "1"}, {"STATUS", "1"}}}
			for _, it := range items {
				code := map[string]string{"current": "32", "replaced": "33", "orphan": "33"}[it.Status]
				rows = append(rows, [][2]string{{it.Ref, ""}, {it.Env, ""}, {it.Kind, ""}, {it.Size, ""}, {it.Status, code}})
			}
			u.Table(rows)
		}
		return nil
	case "rm", "prune":
		names, err := parseFlags("image "+sub, rest, 1<<10, nil)
		if err != nil {
			return err
		}
		var todo []imgItem
		if sub == "prune" {
			for _, it := range items {
				if it.Status != "current" {
					todo = append(todo, it)
				}
			}
			if len(todo) == 0 {
				u.Steps(step(ui.Skip, "Image", "", "Clean", "nothing to prune: every image is the current one of an environment"))
				return nil
			}
		} else {
			if len(names) == 0 {
				return &ui.Error{Msg: "an image or an environment name is required", Tip: "la-boiste image ls shows them", Usage: "la-boiste image rm <IMAGE|NAME>...", Code: 2}
			}
			for _, n := range names { // an image, or all the images of an environment
				found := false
				for _, it := range items {
					if it.Ref == n || it.Env == n {
						todo, found = append(todo, it), true
					}
				}
				if !found {
					var all []string
					for _, it := range items {
						all = append(all, it.Ref)
					}
					tip := similarTip("image", n, all)
					if tip == "" {
						tip = "la-boiste image ls shows them"
					}
					return &ui.Error{Msg: fmt.Sprintf("no image or environment named '%s'", n), Word: n, Tip: tip, Code: 1}
				}
			}
		}
		failed := false
		var total int64
		for _, it := range todo {
			if err := image.RemoveRef(it.Ref); err != nil {
				u.Steps(step(ui.Failed, "Image", it.Ref, "Failed", err.Error()))
				failed = true
				continue
			}
			note := it.Size
			if it.Status == "current" {
				note += "   the next start builds it again"
			}
			total += it.bytes
			u.Steps(step(ui.Done, "Image", it.Ref, "Removed", note))
		}
		fmt.Fprintf(u.Out, "\n%s %s\n", u.Pen.S("1", "Total reclaimed space:"), ui.Bytes(total))
		if failed {
			return silentError{}
		}
	}
	return nil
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

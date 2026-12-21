package main

import (
	"context"
	"regexp"

	"la-boiste/internal/image"
	"la-boiste/internal/state"
	"la-boiste/internal/ui"
)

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
			if image.Ref(d, m[2]) == i.Ref {
				it.Status = "current"
			} else {
				it.Status = "replaced"
			}
		}
		out = append(out, it)
	}
	return out, nil
}

var imageRes = resource[imgItem]{
	kind:  "image",
	items: func(context.Context) ([]imgItem, error) { return imageItems() },
	name:  func(it imgItem) string { return it.Ref },
	head:  [][2]string{{"IMAGE", "1"}, {"ENVIRONMENT", "1"}, {"KIND", "1"}, {"SIZE", "1"}, {"STATUS", "1"}},
	row: func(it imgItem) [][2]string {
		code := map[string]string{"current": "32", "replaced": "33", "orphan": "33"}[it.Status]
		return [][2]string{{it.Ref, ""}, {it.Env, ""}, {it.Kind, ""}, {it.Size, ""}, {it.Status, code}}
	},
	prune:   func(it imgItem) bool { return it.Status != "current" },
	nothing: "nothing to prune: every image is the current one of an environment",

	match:   func(it imgItem, n string) bool { return it.Ref == n || it.Env == n }, // an image, or all the images of an environment
	noName:  ui.Error{Msg: "an image or an environment name is required", Tip: "la-boiste image ls shows them", Usage: "la-boiste image rm <IMAGE|NAME>...", Code: 2},
	unknown: "no image or environment named '%s'",

	remove: func(_ context.Context, it imgItem) (int64, string, error) {
		if err := image.RemoveRef(it.Ref); err != nil {
			return 0, "", err
		}
		note := it.Size
		if it.Status == "current" {
			note += "   the next start builds it again"
		}
		return it.bytes, note, nil
	},
}

func imageCmd(u *ui.UI, args []string) error { return imageRes.run(context.Background(), u, args) }

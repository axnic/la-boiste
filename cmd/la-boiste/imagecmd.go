package main

import (
	"context"

	"la-boiste/internal/environment"
	"la-boiste/internal/render"
)

// imageView is a line of image ls: an image of the Host with its size in words.
// The fields and their order are the JSON output of image ls --format json.
type imageView struct {
	Ref         string `json:"image"`
	Environment string `json:"environment"`
	Kind        string `json:"kind"` // sandbox or mcp-<server>
	Hash        string `json:"hash"`
	Size        string `json:"size"`
	Status      string `json:"status"`
	image       environment.HostImage
}

// imageViews lists the images that la-boiste built.
func imageViews(context.Context) ([]imageView, error) {
	images, err := environment.HostImages()
	if err != nil {
		return nil, err
	}

	var out []imageView
	for _, i := range images {
		out = append(out, imageView{
			Ref:         i.Ref,
			Environment: i.Environment,
			Kind:        i.Kind,
			Hash:        i.Hash,
			Size:        render.Bytes(i.Bytes),
			Status:      string(i.Status),
			image:       i,
		})
	}

	return out, nil
}

// imageColor is the colour of each status in the table of image ls.
var imageColor = map[string]string{
	string(environment.HostImageCurrent):  "32",
	string(environment.HostImageReplaced): "33",
	string(environment.HostImageOrphan):   "33",
}

// imageRes is la-boiste image. An image can be built again: rm and prune do
// not ask.
var imageRes = resource[imageView]{
	kind:  "image",
	items: imageViews,
	name:  func(v imageView) string { return v.Ref },
	head:  [][2]string{{"IMAGE", "1"}, {"ENVIRONMENT", "1"}, {"KIND", "1"}, {"SIZE", "1"}, {"STATUS", "1"}},
	row: func(v imageView) [][2]string {
		return [][2]string{{v.Ref, ""}, {v.Environment, ""}, {v.Kind, ""}, {v.Size, ""}, {v.Status, imageColor[v.Status]}}
	},
	prune:   func(v imageView) bool { return v.image.Status != environment.HostImageCurrent },
	nothing: "nothing to prune: every image is the current one of an environment",

	// A name is an image, or every image of an environment.
	match:   func(v imageView, n string) bool { return v.Ref == n || v.Environment == n },
	noName:  usageErr("la-boiste image rm <IMAGE|NAME>...", "an image or an environment name is required", "", "la-boiste image ls shows them"),
	unknown: "no image or environment named '%s'",

	remove: func(_ context.Context, v imageView) (int64, string, error) {
		if err := v.image.Remove(); err != nil {
			return 0, "", err
		}

		note := v.Size
		if v.image.Status == environment.HostImageCurrent {
			note += "   the next start builds it again"
		}

		return v.image.Bytes, note, nil
	},
}

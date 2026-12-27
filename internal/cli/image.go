package cli

import (
	"context"
	"slices"
	"time"

	"github.com/spf13/cobra"

	"la-boiste/internal/environment"
	"la-boiste/internal/render"
)

// An image is "lb-<environment>-<sandbox|mcp-server>:<hash>" in msb, and
// "<environment>@<sandbox|mcp-server>:<hash>" for the user.

func newImageCmd(a *app) *cobra.Command {
	return newResourceCmd(a, resourceKind{
		name:   "image",
		short:  "List or remove the images built by la-boiste (ls, rm, prune)",
		rmUse:  "la-boiste image rm <SANDBOX[@IMAGE]>...",
		ls:     imageLs,
		remove: removeImages,
	})
}

// imageName is what -q prints and rm takes.
func imageName(i environment.HostImage) string { return i.Name() }

// imageLs is la-boiste image ls.
func imageLs(_ context.Context, u *render.Terminal, o *resourceOptions) error {
	images, err := environment.HostImages()
	if err != nil {
		return err
	}

	l := listing[environment.HostImage]{name: imageName, json: render.ImagesJSON, table: render.Images,
		size: func(i environment.HostImage) int64 { return i.Bytes }, date: func(i environment.HostImage) time.Time { return i.Created }}

	return l.ls(u, images, o)
}

// removeImages is la-boiste image rm and prune. An image can be built again:
// it does not ask, and a failure does not stop the others.
func removeImages(_ context.Context, u *render.Terminal, _ *resourceOptions, prune bool, names []string) error {
	images, err := environment.HostImages()
	if err != nil {
		return err
	}

	var todo []environment.HostImage

	if prune {
		todo = slices.DeleteFunc(images, func(i environment.HostImage) bool { return i.Status == environment.HostImageCurrent })
		if len(todo) == 0 {
			u.Steps(render.Step{Sym: render.Skip, Kind: "Image", Verb: "Clean", Extra: "nothing to prune: every image is the current one of a sandbox"})

			return nil
		}
	} else {
		if len(names) == 0 {
			return usageErr("la-boiste image rm <SANDBOX[@IMAGE]>...", "an image or a sandbox name is required", "", "la-boiste image ls shows them")
		}

		// A name is an image, or every image of an environment.
		todo, err = named(images, names, imageName, "image", "no image or sandbox named '%s'",
			environment.HostImage.IsNamed)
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

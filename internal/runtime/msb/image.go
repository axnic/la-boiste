package msb

import (
	"bytes"
	"context"
	"slices"
	"time"

	ms "github.com/superradcompany/microsandbox/sdk/go"
)

// Image is an image in the store of msb.
type Image struct {
	Ref     string
	Bytes   int64     // 0 when msb does not know the size
	Created time.Time // zero when msb does not know it
}

// ImageExists reports whether the store holds ref. An error reads as absent.
func ImageExists(ctx context.Context, ref string) bool {
	_, err := ms.Image.Get(ctx, ref)

	return err == nil
}

// Images lists the store. On error, it returns the images read so far.
func Images(ctx context.Context) ([]Image, error) {
	handles, err := ms.Image.List(ctx)

	var out []Image // nil when empty, as the callers print it

	for _, h := range handles {
		img := Image{Ref: h.Reference(), Created: h.CreatedAt()}
		if b := h.SizeBytes(); b != nil {
			img.Bytes = *b
		}

		out = append(out, img)
	}

	return out, err
}

// RemoveImage removes ref from the store. msb refuses to remove an image that a
// sandbox uses, and it compares the content: a sandbox made from another
// reference of the same content blocks ref too. RemoveImage then removes ref
// alone, and the other reference keeps the content.
func RemoveImage(ctx context.Context, ref string) error {
	err := ms.Image.Remove(ctx, ref, false)
	if !ms.IsKind(err, ms.ErrImageInUse) || !hasTwin(ctx, ref) || isUsed(ctx, ref) {
		return err
	}

	// ponytail: two removals at the same time can each count on the other
	// reference. A lock of the store is the fix, if it happens.
	return ms.Image.Remove(ctx, ref, true)
}

// hasTwin reports whether another reference has the content of ref.
func hasTwin(ctx context.Context, ref string) bool {
	image, err := ms.Image.Get(ctx, ref)
	if err != nil {
		return false
	}

	all, _ := ms.Image.List(ctx) // no list: no twin

	return slices.ContainsFunc(all, func(h *ms.ImageHandle) bool {
		return h.Reference() != ref && h.ManifestDigest() != "" && h.ManifestDigest() == image.ManifestDigest()
	})
}

// isUsed reports whether a sandbox was made from ref itself. When msb cannot
// tell, it is.
func isUsed(ctx context.Context, ref string) bool {
	var options []ms.SandboxListOption

	for {
		page, err := ms.ListSandboxesWith(ctx, options...)
		if err != nil {
			return true
		}

		for _, sb := range page.Sandboxes {
			cfg, err := sb.Config(ctx)
			if err != nil || bytes.Contains(cfg.Spec.Image, []byte(`"`+ref+`"`)) {
				return true
			}
		}

		if page.NextCursor == nil {
			return false
		}

		options = []ms.SandboxListOption{ms.WithListCursor(*page.NextCursor)}
	}
}

// LoadImage loads the image archive tar into the store, tagged ref.
func LoadImage(ctx context.Context, tar, ref string) error {
	_, err := ms.Image.Load(ctx, tar, ref)

	return err
}

// SaveImage writes ref to tar, as a Docker image archive.
func SaveImage(ctx context.Context, ref, tar string) error {
	return ms.Image.Save(ctx, []string{ref}, tar, ms.ImageArchiveDocker)
}

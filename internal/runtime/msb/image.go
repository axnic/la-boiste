package msb

import (
	"context"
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

// RemoveImage removes ref from the store. msb refuses to remove an image that
// a sandbox uses.
func RemoveImage(ctx context.Context, ref string) error {
	return ms.Image.Remove(ctx, ref, false)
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

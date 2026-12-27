package msb

import (
	"context"
	"time"

	ms "github.com/superradcompany/microsandbox/sdk/go"
)

// Volume is a named volume of msb.
type Volume struct {
	v *ms.Volume
}

// Volumes lists the named volumes of msb.
func Volumes(ctx context.Context) ([]*Volume, error) {
	all, err := ms.ListVolumes(ctx)
	if err != nil {
		return nil, err
	}

	out := make([]*Volume, 0, len(all))
	for _, v := range all {
		out = append(out, &Volume{v: v})
	}

	return out, nil
}

// RemoveVolume removes the volume name.
func RemoveVolume(ctx context.Context, name string) error { return ms.RemoveVolume(ctx, name) }

// Name is the name of the volume.
func (v *Volume) Name() string { return v.v.Name() }

// Kind is "dir" or "disk".
func (v *Volume) Kind() string { return string(v.v.Kind()) }

// Path is where the volume lives on the Host: a folder, or the image file of
// a disk.
func (v *Volume) Path() string { return v.v.Path() }

// Created is when msb made the volume, or the zero time when it does not know.
func (v *Volume) Created(ctx context.Context) time.Time {
	info, err := v.v.Info(ctx)
	if err != nil || info.CreatedAt == nil {
		return time.Time{}
	}

	return *info.CreatedAt
}

// CapacityMiB is the size of a disk volume, in MiB. ok is false when msb does
// not know it (a directory volume).
func (v *Volume) CapacityMiB(ctx context.Context) (n uint32, ok bool) {
	info, err := v.v.Info(ctx)
	if err != nil || info.CapacityBytes == nil {
		return 0, false
	}

	return uint32(*info.CapacityBytes >> 20), true //nolint:gosec // a volume holds less than 4 PiB
}

// Destroy removes the volume and its data.
func (v *Volume) Destroy(ctx context.Context) error { return v.v.Destroy(ctx) }

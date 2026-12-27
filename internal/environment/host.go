package environment

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"syscall"
	"time"

	"la-boiste/internal/config"
	"la-boiste/internal/image"
	"la-boiste/internal/runtime/msb"
	"la-boiste/internal/runtime/state"
)

// The volumes and the images stay on the Host after Remove: a volume holds the
// data of the user, and an image can serve the next start. This file finds them
// and tells which environment still uses them.

// VolumeStatus tells whether an environment still declares a volume.
type VolumeStatus string

// Statuses of a volume.
const (
	VolumeInUse      VolumeStatus = "in use"     // the last start of its environment declares it
	VolumeUndeclared VolumeStatus = "undeclared" // its environment no longer declares it
	VolumeOrphan     VolumeStatus = "orphan"     // its environment is gone
)

// Volume is a volume of an environment on the Host. msb names it
// "<environment>_<volume>": an environment name holds no "_".
type Volume struct {
	Name        string       `json:"name"`
	Environment string       `json:"sandbox"`
	ConfigName  string       `json:"volume"` // its name in the configuration
	Kind        string       `json:"kind"`
	Status      VolumeStatus `json:"status"`
	Capacity    int64        `json:"-"` // the size of a disk, as msb gives it; 0 for a dir
	Created     time.Time    `json:"-"` // zero when msb does not know it
	Used        int64        `json:"-"` // the space it uses on the Host: 0 before Measure
	handle      *msb.Volume
}

// Volumes lists the volumes of the environments, by environment then by name. The other volumes of msb are
// not listed. It reads no file of a volume, so it is fast: see Measure for the
// space that a volume uses.
func Volumes(ctx context.Context) ([]Volume, error) {
	all, err := msb.Volumes(ctx)
	if err != nil {
		return nil, err
	}

	declared := declaredVolumes()

	var out []Volume

	for _, handle := range all {
		env, name, ok := strings.Cut(handle.Name(), "_")
		if !ok {
			continue
		}

		v := Volume{
			Name: handle.Name(), Environment: env, ConfigName: name, Kind: handle.Kind(),
			Status: volumeStatus(declared, env, name), Created: handle.Created(ctx), handle: handle,
		}
		if v.Kind == "disk" {
			mib, _ := handle.CapacityMiB(ctx) // an unknown size shows as none
			v.Capacity = int64(mib) << 20
		}

		out = append(out, v)
	}

	slices.SortFunc(out, func(a, b Volume) int {
		return cmp.Or(cmp.Compare(a.Environment, b.Environment), cmp.Compare(a.ConfigName, b.ConfigName))
	})

	return out, nil
}

// volumeStatus is the status of the volume name of the environment env, from
// the volumes that each environment declares (see declaredVolumes).
func volumeStatus(declared map[string]map[string]bool, env, name string) VolumeStatus {
	switch names, exists := declared[env]; {
	case !exists:
		return VolumeOrphan
	case names == nil: // unreadable frozen copy: keep every volume
		return VolumeInUse
	case !names[name]:
		return VolumeUndeclared
	}

	return VolumeInUse
}

// declaredVolumes gives, by environment, the volumes of its last start. An
// environment that never started declares none. An environment with a frozen
// copy that does not read has a nil set: its volumes stay in use.
func declaredVolumes() map[string]map[string]bool {
	out := map[string]map[string]bool{}
	for _, name := range Names() {
		out[name] = map[string]bool{}

		dir, _ := state.Open(name) // the name comes from the state: it is valid

		spec, _, err := config.ReadFrozen(dir.Path(state.Frozen))
		if err != nil {
			if !errors.Is(err, fs.ErrNotExist) {
				out[name] = nil
			}

			continue
		}

		for v := range spec.Volumes {
			out[name][v] = true
		}
	}

	return out
}

// IsBusy reports whether the environment of the volume runs: its sandbox then
// uses the volume.
func (v Volume) IsBusy() bool {
	dir, _ := state.Open(v.Environment)
	if dir == "" {
		return false
	}

	alive, _ := dir.Alive() // an unreadable PID file is a stopped daemon

	return alive
}

// Measure sets Used. It reads the size of each file of the volume: a dir with
// many files takes seconds or minutes. The end of ctx stops it.
func (v *Volume) Measure(ctx context.Context) error {
	used, err := DiskUsage(ctx, v.handle.Path())
	v.Used = used

	return err
}

// DiskUsage is the space that path uses on the disk of the Host, as du counts
// it: the blocks of its files, not their length. A disk volume is a sparse
// file: a nearly empty 1 GiB disk uses a few MiB. A file that vanishes counts
// for nothing. The only error is the end of ctx.
func DiskUsage(ctx context.Context, path string) (int64, error) {
	var n int64

	err := filepath.WalkDir(path, func(_ string, d fs.DirEntry, err error) error {
		if ctx.Err() != nil {
			return ctx.Err()
		}

		if err != nil || d.IsDir() {
			return nil
		}

		if fi, err := d.Info(); err == nil {
			if st, ok := fi.Sys().(*syscall.Stat_t); ok {
				n += st.Blocks * 512 // st_blocks counts 512-byte units on Linux and macOS
			}
		}

		return nil
	})

	return n, err
}

// Remove destroys the volume and its data.
func (v Volume) Remove(ctx context.Context) error { return v.handle.Destroy(ctx) }

// hostVolume is what msb records of a volume: its kind, and the size of a
// disk.
type hostVolume struct {
	kind    string // "dir" or "disk"
	sizeMiB uint32 // 0 when msb does not know it
}

// String is "dir", or "disk <size> MiB".
func (v hostVolume) String() string {
	if v.kind == "disk" && v.sizeMiB > 0 {
		return fmt.Sprintf("disk %d MiB", v.sizeMiB)
	}

	return v.kind
}

// hostVolumes gives the msb volumes of the environment env, by their name in
// the configuration. An msb volume is "<environment>_<volume>", and a name
// holds no "_", so the prefix is exact. A test replaces it.
var hostVolumes = func(ctx context.Context, env string) (map[string]hostVolume, error) {
	all, err := msb.Volumes(ctx)
	if err != nil {
		return nil, err
	}

	out := map[string]hostVolume{}

	for _, handle := range all {
		name, ok := strings.CutPrefix(handle.Name(), env+"_")
		if !ok || strings.Contains(name, "_") {
			continue
		}

		v := hostVolume{kind: handle.Kind()}
		if v.kind == "disk" {
			v.sizeMiB, _ = handle.CapacityMiB(ctx) // an unknown size is not compared
		}

		out[name] = v
	}

	return out, nil
}

// VolumeMismatch is a volume of the Host whose kind or size is not the one of
// the configuration.
type VolumeMismatch struct {
	Name string // the name in msb: "<environment>_<volume>"
	Have string // what the Host holds: "dir" or "disk 512 MiB"
	Want string // what the configuration declares, in the same form
}

// VolumeMismatchError tells that volumes of the Host have another kind or size
// than the configuration. msb keeps a volume as it was created, and rebuild
// keeps the volumes: only the removal of the volume, with its data, applies the
// change.
type VolumeMismatchError struct {
	Volumes []VolumeMismatch
}

// Error names each volume, what the Host holds and what the configuration
// declares.
func (e *VolumeMismatchError) Error() string {
	parts := make([]string, 0, len(e.Volumes))
	for _, v := range e.Volumes {
		parts = append(parts, fmt.Sprintf("volume %s is %s on the Host, the configuration declares %s", v.Name, v.Have, v.Want))
	}

	return "environment: " + strings.Join(parts, "; ")
}

// CheckVolumes refuses a configuration that changes the kind or the size of a
// volume that exists on the Host. It returns a *VolumeMismatchError, and
// changes nothing. When msb cannot list the volumes, it returns nil.
func (e *Environment) CheckVolumes(ctx context.Context) error {
	if m := e.volumeMismatches(ctx); len(m) > 0 {
		return &VolumeMismatchError{Volumes: m}
	}

	return nil
}

// volumeMismatches lists the declared volumes that exist on the Host with
// another kind or size, by name.
func (e *Environment) volumeMismatches(ctx context.Context) []VolumeMismatch {
	if len(e.Spec.Volumes) == 0 {
		return nil
	}

	have, err := hostVolumes(ctx, e.Spec.Name)
	if err != nil {
		return nil // start reports the error of msb
	}

	var out []VolumeMismatch

	for _, name := range slices.Sorted(maps.Keys(e.Spec.Volumes)) {
		h, exists := have[name]
		if !exists {
			continue
		}

		v := e.Spec.Volumes[name]

		want := hostVolume{kind: v.Kind}
		if v.Kind == "disk" {
			want.sizeMiB, _ = config.MiB(v.Size) // the schema checked the size
		}

		if h.kind != want.kind || h.sizeMiB != 0 && h.sizeMiB != want.sizeMiB {
			out = append(out, VolumeMismatch{Name: e.Spec.Name + "_" + name, Have: h.String(), Want: want.String()})
		}
	}

	return out
}

// HostImageStatus tells whether an environment still uses an image.
type HostImageStatus string

// Statuses of an image on the Host.
const (
	HostImageCurrent  HostImageStatus = "current"  // the image of the last build of its environment
	HostImageReplaced HostImageStatus = "replaced" // a newer build of its environment is recorded
	HostImageOrphan   HostImageStatus = "orphan"   // its environment is gone
)

// hostImageRef matches the reference of an image that la-boiste built:
// "lb-<environment>-<sandbox|mcp-server>:<hash>".
var hostImageRef = regexp.MustCompile(`^lb-(.+)-(sandbox|mcp-.+):([0-9a-f]+)$`)

// HostImage is an image that la-boiste built, as msb keeps it on the Host.
type HostImage struct {
	Ref         string
	Environment string
	Kind        string // "sandbox" or "mcp-<server>"
	Hash        string
	Bytes       int64
	Created     time.Time // zero when msb does not know it
	Status      HostImageStatus
}

// HostImages lists the images that la-boiste built, by environment then by name. The other images of msb are
// not listed.
func HostImages() ([]HostImage, error) {
	all, err := images.list()
	if err != nil {
		return nil, err
	}

	envs := map[string]bool{}
	for _, name := range Names() {
		envs[name] = true
	}

	var out []HostImage

	for _, info := range all {
		m := hostImageRef.FindStringSubmatch(info.Ref)
		if m == nil {
			continue
		}

		img := HostImage{Ref: info.Ref, Environment: m[1], Kind: m[2], Hash: m[3], Bytes: info.Bytes, Created: info.Created, Status: HostImageReplaced}
		if !envs[img.Environment] {
			img.Status = HostImageOrphan
		} else if dir, _ := state.Open(img.Environment); images.ref(dir, img.Kind) == img.Ref {
			img.Status = HostImageCurrent
		}

		out = append(out, img)
	}

	slices.SortFunc(out, func(a, b HostImage) int {
		return cmp.Or(cmp.Compare(a.Environment, b.Environment), cmp.Compare(a.Ref, b.Ref))
	})

	return out, nil
}

// Name is the image as image ls shows it and as image rm takes it:
// "<sandbox>@<kind>:<hash>".
func (i HostImage) Name() string { return i.Environment + "@" + i.Kind + ":" + i.Hash }

// IsNamed reports whether n designates the image: its Name, with or without the
// hash, its reference in msb, or its sandbox, for all its images.
func (i HostImage) IsNamed(n string) bool {
	return n == i.Name() || n == i.Environment+"@"+i.Kind || n == i.Ref || n == i.Environment
}

// Remove removes the image from msb. The next start builds it again when it
// was current.
func (i HostImage) Remove() error { return image.RemoveRef(i.Ref) }

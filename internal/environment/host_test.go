package environment

import (
	"context"
	"encoding/json"
	"errors"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/gofrs/flock"

	"la-boiste/internal/config"
	"la-boiste/internal/image"
	"la-boiste/internal/runtime/state"
)

// freeze records spec as the frozen copy of the last start of its
// environment.
func freeze(t *testing.T, spec *config.Spec) {
	t.Helper()

	b, err := json.Marshal(spec)
	if err != nil {
		t.Fatal(err)
	}

	if err := mkState(t, spec.Name, "").WriteFile(state.Frozen, b); err != nil {
		t.Fatal(err)
	}
}

func TestDeclaredVolumes(t *testing.T) {
	t.Setenv("XDG_RUNTIME_DIR", t.TempDir())
	freeze(t, &config.Spec{Name: "started", Volumes: map[string]config.Volume{"data": {Kind: "dir"}, "cache": {Kind: "disk"}}})
	mkState(t, "fresh", "")

	if err := mkState(t, "broken", "").WriteFile(state.Frozen, []byte("{")); err != nil {
		t.Fatal(err)
	}

	got := declaredVolumes()
	want := map[string]map[string]bool{"started": {"data": true, "cache": true}, "fresh": {}, "broken": nil}

	if !maps.EqualFunc(got, want, maps.Equal) {
		t.Errorf("declaredVolumes() = %v, want %v", got, want)
	}
}

func TestVolumeStatus(t *testing.T) {
	declared := map[string]map[string]bool{"demo": {"data": true}, "broken": nil}

	tests := []struct {
		name     string
		env      string
		volume   string
		expected VolumeStatus
	}{
		{"declared", "demo", "data", VolumeInUse},
		{"no longer declared", "demo", "cache", VolumeUndeclared},
		{"sandbox gone", "gone", "data", VolumeOrphan},
		{"unreadable frozen copy", "broken", "data", VolumeInUse},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := volumeStatus(declared, tt.env, tt.volume); got != tt.expected {
				t.Errorf("volumeStatus(%s, %s) = %q, want %q", tt.env, tt.volume, got, tt.expected)
			}
		})
	}
}

// A volume is busy while a daemon of its environment holds the lock.
func TestVolumeIsBusy(t *testing.T) {
	t.Setenv("XDG_RUNTIME_DIR", t.TempDir())
	dir := mkState(t, "demo", "")

	tests := []struct {
		name     string
		volume   Volume
		locked   bool
		expected bool
	}{
		{"stopped sandbox", Volume{Environment: "demo"}, false, false},
		{"running sandbox", Volume{Environment: "demo"}, true, true},
		{"sandbox gone", Volume{Environment: "gone"}, false, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.locked {
				lock := flock.New(filepath.Join(string(dir), "daemon.lock"))
				if ok, err := lock.TryLock(); !ok || err != nil {
					t.Fatalf("lock: %v", err)
				}

				t.Cleanup(func() { _ = lock.Unlock() })
			}

			if got := tt.volume.IsBusy(); got != tt.expected {
				t.Errorf("IsBusy() = %v, want %v", got, tt.expected)
			}
		})
	}
}

// HostImages lists the images that la-boiste built, each with the status of
// its environment.
func TestHostImages(t *testing.T) {
	t.Setenv("XDG_RUNTIME_DIR", t.TempDir())
	mkState(t, "demo", "")

	saved := images

	t.Cleanup(func() { images = saved })

	images.list = func() ([]image.Info, error) {
		return []image.Info{
			{Ref: "lb-gone-sandbox:dddd", Bytes: 40},
			{Ref: "lb-demo-sandbox:bbbb", Bytes: 20},
			{Ref: "lb-demo-sandbox:aaaa", Bytes: 10},
			{Ref: "lb-demo-mcp-git:cccc", Bytes: 30},
			{Ref: "alpine:3", Bytes: 50},
		}, nil
	}
	images.ref = func(_ state.Dir, name string) string {
		return map[string]string{"sandbox": "lb-demo-sandbox:bbbb", "mcp-git": "lb-demo-mcp-git:cccc"}[name]
	}

	got, err := HostImages()
	if err != nil {
		t.Fatal(err)
	}

	want := []HostImage{ // by environment, then by name
		{Ref: "lb-demo-mcp-git:cccc", Environment: "demo", Kind: "mcp-git", Hash: "cccc", Bytes: 30, Status: HostImageCurrent},
		{Ref: "lb-demo-sandbox:aaaa", Environment: "demo", Kind: "sandbox", Hash: "aaaa", Bytes: 10, Status: HostImageReplaced},
		{Ref: "lb-demo-sandbox:bbbb", Environment: "demo", Kind: "sandbox", Hash: "bbbb", Bytes: 20, Status: HostImageCurrent},
		{Ref: "lb-gone-sandbox:dddd", Environment: "gone", Kind: "sandbox", Hash: "dddd", Bytes: 40, Status: HostImageOrphan},
	}
	if !slices.Equal(got, want) {
		t.Errorf("HostImages() =\n%+v\nwant\n%+v", got, want)
	}
}

// fakeVolumes makes hostVolumes give have for one test.
func fakeVolumes(t *testing.T, have map[string]hostVolume) {
	t.Helper()

	saved := hostVolumes

	t.Cleanup(func() { hostVolumes = saved })

	hostVolumes = func(context.Context, string) (map[string]hostVolume, error) { return have, nil }
}

// CheckVolumes refuses a declared volume that exists on the Host with another
// kind or size. A new volume, or a disk of unknown size, is no change.
func TestCheckVolumes(t *testing.T) {
	declared := map[string]config.Volume{"data": {Kind: "dir"}, "cache": {Kind: "disk", Size: "1G"}}

	tests := []struct {
		name string
		have map[string]hostVolume
		want []VolumeMismatch
	}{
		{name: "none on the Host", have: nil},
		{name: "same kind and size", have: map[string]hostVolume{"data": {kind: "dir"}, "cache": {kind: "disk", sizeMiB: 1024}}},
		{name: "unknown size", have: map[string]hostVolume{"cache": {kind: "disk"}}},
		{
			name: "other size",
			have: map[string]hostVolume{"cache": {kind: "disk", sizeMiB: 512}},
			want: []VolumeMismatch{{Name: "demo@cache", Have: "disk 512 MiB", Want: "disk 1024 MiB"}},
		},
		{
			name: "other kinds",
			have: map[string]hostVolume{"data": {kind: "disk", sizeMiB: 512}, "cache": {kind: "dir"}},
			want: []VolumeMismatch{
				{Name: "demo@cache", Have: "dir", Want: "disk 1024 MiB"},
				{Name: "demo@data", Have: "disk 512 MiB", Want: "dir"},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fakeVolumes(t, tt.have)

			env := &Environment{Spec: &config.Spec{Name: "demo", Volumes: declared}}

			err := env.CheckVolumes(t.Context())
			if tt.want == nil {
				if err != nil {
					t.Fatalf("CheckVolumes = %v, want nil", err)
				}

				return
			}

			mismatch, ok := errors.AsType[*VolumeMismatchError](err)
			if !ok || !slices.Equal(mismatch.Volumes, tt.want) {
				t.Fatalf("CheckVolumes = %v, want %+v", err, tt.want)
			}
		})
	}
}

// Start and Rebuild refuse a volume of another kind before they change
// anything: the daemon still runs, and no configuration is frozen.
func TestStartVolumeMismatch(t *testing.T) {
	for name, run := range map[string]func(*Environment, Reporter) error{
		"start":   func(e *Environment, rep Reporter) error { return e.Start(t.Context(), rep) },
		"rebuild": func(e *Environment, rep Reporter) error { return e.Rebuild(t.Context(), rep) },
	} {
		t.Run(name, func(t *testing.T) {
			fakeSandbox(t, "running")
			fakeImages(t, map[string]ImageState{"sandbox": ImageCurrent, "mcp-git": ImageCurrent})
			fakeVolumes(t, map[string]hostVolume{"data": {kind: "dir"}})

			env := demo(t)
			env.Spec.Volumes = map[string]config.Volume{"data": {Kind: "disk", Size: "512M"}}
			startDaemon(t, env.Dir)

			rep := &fakeReporter{}
			if _, ok := errors.AsType[*VolumeMismatchError](run(env, rep)); !ok {
				t.Fatal("want a VolumeMismatchError")
			}

			if alive, _ := env.Dir.Alive(); !alive || env.Dir.Exists(state.Frozen) || len(rep.steps)+len(rep.headers) != 0 {
				t.Errorf("alive %v, frozen %v, steps %+v, headers %q", alive, env.Dir.Exists(state.Frozen), rep.steps, rep.headers)
			}
		})
	}
}

// DiskUsage counts the blocks that the files use, not their length: a sparse
// disk of 1 GiB with little data uses little space.
func TestDiskUsage(t *testing.T) {
	dir := t.TempDir()

	sparse, err := os.Create(filepath.Join(dir, "disk.raw"))
	if err != nil {
		t.Fatal(err)
	}

	if err := sparse.Truncate(1 << 30); err != nil {
		t.Fatal(err)
	}

	if _, err := sparse.WriteAt(make([]byte, 64<<10), 0); err != nil {
		t.Fatal(err)
	}

	if err := sparse.Close(); err != nil {
		t.Fatal(err)
	}

	if err := os.WriteFile(filepath.Join(dir, "small"), []byte("abc"), 0o600); err != nil {
		t.Fatal(err)
	}

	usage := func(path string) int64 {
		t.Helper()

		n, err := DiskUsage(t.Context(), path)
		if err != nil {
			t.Fatal(err)
		}

		return n
	}

	got := usage(dir)
	if got < 64<<10 || got > 16<<20 {
		t.Errorf("DiskUsage = %d; want the blocks used (64 KiB and more), not the length (1 GiB)", got)
	}

	if file := usage(filepath.Join(dir, "disk.raw")); file < 64<<10 || file > got {
		t.Errorf("DiskUsage of the file = %d; want at most %d", file, got)
	}

	if usage(filepath.Join(dir, "gone")) != 0 {
		t.Error("a missing path uses no space")
	}

	ctx, cancel := context.WithCancel(t.Context())
	cancel()

	if _, err := DiskUsage(ctx, dir); !errors.Is(err, context.Canceled) {
		t.Errorf("DiskUsage after Ctrl-C = %v; want context.Canceled", err)
	}
}

// image rm takes the name of image ls, and shorter ones.
func TestHostImageIsNamed(t *testing.T) {
	img := HostImage{Ref: "lb-demo-mcp-git:abc", Environment: "demo", Kind: "mcp-git", Hash: "abc"}
	for n, want := range map[string]bool{
		"demo@mcp-git:abc": true, "demo@mcp-git": true, "demo": true, "lb-demo-mcp-git:abc": true,
		"demo@sandbox": false, "demo@mcp-git:abd": false, "demo@": false, "mcp-git:abc": false,
	} {
		if img.IsNamed(n) != want {
			t.Errorf("IsNamed(%q) = %v, want %v", n, !want, want)
		}
	}
}

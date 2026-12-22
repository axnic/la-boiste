package environment

import (
	"encoding/json"
	"maps"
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

	got := declaredVolumes()
	want := map[string]map[string]bool{"started": {"data": true, "cache": true}, "fresh": {}}

	if !maps.EqualFunc(got, want, maps.Equal) {
		t.Errorf("declaredVolumes() = %v, want %v", got, want)
	}
}

func TestVolumeStatus(t *testing.T) {
	declared := map[string]map[string]bool{"demo": {"data": true}}

	tests := []struct {
		name     string
		env      string
		volume   string
		expected VolumeStatus
	}{
		{"declared", "demo", "data", VolumeInUse},
		{"no longer declared", "demo", "cache", VolumeUndeclared},
		{"environment gone", "gone", "data", VolumeOrphan},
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
		{"stopped environment", Volume{Environment: "demo"}, false, false},
		{"running environment", Volume{Environment: "demo"}, true, true},
		{"environment gone", Volume{Environment: "gone"}, false, false},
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
			{Ref: "lb-demo-sandbox:aaaa", Bytes: 10},
			{Ref: "lb-demo-sandbox:bbbb", Bytes: 20},
			{Ref: "lb-demo-mcp-git:cccc", Bytes: 30},
			{Ref: "lb-gone-sandbox:dddd", Bytes: 40},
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

	want := []HostImage{
		{Ref: "lb-demo-sandbox:aaaa", Environment: "demo", Kind: "sandbox", Hash: "aaaa", Bytes: 10, Status: HostImageReplaced},
		{Ref: "lb-demo-sandbox:bbbb", Environment: "demo", Kind: "sandbox", Hash: "bbbb", Bytes: 20, Status: HostImageCurrent},
		{Ref: "lb-demo-mcp-git:cccc", Environment: "demo", Kind: "mcp-git", Hash: "cccc", Bytes: 30, Status: HostImageCurrent},
		{Ref: "lb-gone-sandbox:dddd", Environment: "gone", Kind: "sandbox", Hash: "dddd", Bytes: 40, Status: HostImageOrphan},
	}
	if !slices.Equal(got, want) {
		t.Errorf("HostImages() =\n%+v\nwant\n%+v", got, want)
	}
}

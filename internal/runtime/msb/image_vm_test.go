//go:build vm

package msb

import (
	"path/filepath"
	"testing"
)

// Two references of one content, as two sandboxes with the same file have:
// the one that no sandbox was made from goes, the other one stays.
func TestVMRemoveImageWithATwin(t *testing.T) {
	const free, used, name = "lb-twin-free:1", "lb-twin-used:1", "lb-twin"

	ctx, tar := t.Context(), filepath.Join(t.TempDir(), "i.tar")

	if err := SaveImage(ctx, "alpine:3.21", tar); err != nil {
		t.Skipf("alpine:3.21, the image of the builder, is not here: %v", err)
	}

	for _, ref := range []string{free, used} {
		if err := LoadImage(ctx, tar, ref); err != nil {
			t.Fatal(err)
		}
	}

	vm, err := Create(ctx, name, Config{Image: used, CPUs: 1, MemoryMiB: 512})
	if err != nil {
		t.Fatal(err)
	}

	vm.Close() //nolint:errcheck // release only

	if err := RemoveImage(ctx, free); err != nil || ImageExists(ctx, free) {
		t.Errorf("RemoveImage of the free reference = %v", err)
	}

	if err := RemoveImage(ctx, used); err == nil || !ImageExists(ctx, used) {
		t.Errorf("RemoveImage of the used reference = %v, want a refusal", err)
	}

	if err := Remove(ctx, name); err != nil {
		t.Fatal(err)
	}

	if err := RemoveImage(ctx, used); err != nil {
		t.Errorf("RemoveImage after the sandbox = %v", err)
	}
}

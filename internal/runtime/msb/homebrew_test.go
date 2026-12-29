package msb

import (
	"os"
	"path/filepath"
	"testing"
)

func TestHomebrewRuntime(t *testing.T) {
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}

	for _, f := range []string{"Cellar/bin/msb", "Cellar/libexec/msb", "Cellar/libexec/libkrunfw.5.dylib"} {
		p := filepath.Join(root, f)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}

		if err := os.WriteFile(p, nil, 0o755); err != nil {
			t.Fatal(err)
		}
	}

	link := filepath.Join(root, "msb")
	if err := os.Symlink(filepath.Join(root, "Cellar/bin/msb"), link); err != nil {
		t.Fatal(err)
	}

	bin, lib, ok := homebrewRuntime(link, "darwin")
	if !ok || bin != filepath.Join(root, "Cellar/libexec/msb") || lib != filepath.Join(root, "Cellar/libexec/libkrunfw.5.dylib") {
		t.Errorf("got %q %q %v", bin, lib, ok)
	}

	if _, _, ok := homebrewRuntime(link, "linux"); ok {
		t.Error("no libkrunfw.so: must not match")
	}
}

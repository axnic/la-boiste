package store

import (
	"io/fs"
	"os"
	"path/filepath"
	"testing"
)

func permOf(t *testing.T, path string) fs.FileMode {
	t.Helper()

	fi, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}

	return fi.Mode().Perm()
}

func noTmp(t *testing.T, dir string) {
	t.Helper()

	left, _ := filepath.Glob(filepath.Join(dir, "*.tmp"))
	if len(left) > 0 {
		t.Errorf("tmp files left behind: %v", left)
	}
}

func TestWriteAtomicMode0600(t *testing.T) {
	dir := t.TempDir()

	p := filepath.Join(dir, "c.json")
	if err := WriteAtomic(p, []byte(`{"a":1}`), 0o600); err != nil {
		t.Fatal(err)
	}

	if got, _ := os.ReadFile(p); string(got) != `{"a":1}` {
		t.Errorf("content = %q", got)
	}

	if m := permOf(t, p); m != 0o600 {
		t.Errorf("mode = %o, want 600", m)
	}

	noTmp(t, dir)
}

func TestWriteAtomicMode0644(t *testing.T) {
	p := filepath.Join(t.TempDir(), "vmcp.yaml")
	if err := WriteAtomic(p, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}

	if m := permOf(t, p); m != 0o644 {
		t.Errorf("mode = %o, want 644 (the requested mode, not the umask-reduced one)", m)
	}
}

func TestWriteAtomicKeepsBak(t *testing.T) {
	p := filepath.Join(t.TempDir(), "c.json")
	if err := WriteAtomic(p, []byte("one"), 0o600); err != nil {
		t.Fatal(err)
	}

	if _, err := os.Stat(p + ".bak"); !os.IsNotExist(err) {
		t.Fatalf("bak after first write: err = %v, want not exist", err)
	}

	if err := WriteAtomic(p, []byte("two"), 0o600); err != nil {
		t.Fatal(err)
	}

	if got, _ := os.ReadFile(p + ".bak"); string(got) != "one" {
		t.Errorf("bak = %q, want %q", got, "one")
	}

	if got, _ := os.ReadFile(p); string(got) != "two" {
		t.Errorf("file = %q, want %q", got, "two")
	}

	if m := permOf(t, p+".bak"); m != 0o600 {
		t.Errorf("bak mode = %o, want 600", m)
	}
}

func TestEnsureDir0700(t *testing.T) {
	d := filepath.Join(t.TempDir(), "vmcp")
	if err := EnsureDir(d, 0o700); err != nil {
		t.Fatal(err)
	}

	if m := permOf(t, d); m != 0o700 {
		t.Errorf("mode = %o, want 700", m)
	}
	// An existing directory left at a looser mode is tightened.
	loose := filepath.Join(t.TempDir(), "vmcp")
	if err := os.Mkdir(loose, 0o755); err != nil {
		t.Fatal(err)
	}

	if err := os.Chmod(loose, 0o755); err != nil {
		t.Fatal(err)
	}

	if err := EnsureDir(loose, 0o700); err != nil {
		t.Fatal(err)
	}

	if m := permOf(t, loose); m != 0o700 {
		t.Errorf("existing dir mode = %o, want 700", m)
	}
}

type cfgFixture struct {
	A int `json:"a"`
}

func TestReadJSONFallback(t *testing.T) {
	p := filepath.Join(t.TempDir(), "c.json")
	v := cfgFixture{A: 7} // the fallback, pre-filled by the caller

	found, err := ReadJSON(p, &v)
	if err != nil || found || v.A != 7 {
		t.Fatalf("absent file: found=%v err=%v v=%+v, want false, nil, fallback kept", found, err, v)
	}

	if err := WriteAtomic(p, []byte(`{"a":2}`), 0o600); err != nil {
		t.Fatal(err)
	}

	found, err = ReadJSON(p, &v)
	if err != nil || !found || v.A != 2 {
		t.Fatalf("present file: found=%v err=%v v=%+v, want true, nil, a=2", found, err, v)
	}

	if err := WriteAtomic(p, []byte("{"), 0o600); err != nil {
		t.Fatal(err)
	}

	if found, err := ReadJSON(p, &v); err == nil || !found {
		t.Errorf("invalid JSON: found=%v err=%v, want true and an error", found, err)
	}
}

func TestWriteAtomicNoPartialFile(t *testing.T) {
	dir := t.TempDir()

	p := filepath.Join(dir, "c.json")
	if err := WriteAtomic(p, []byte("old"), 0o600); err != nil {
		t.Fatal(err)
	}
	// A non-empty directory where the .bak goes makes that rename fail: the write must stop before the file changes.
	bak := p + ".bak"
	if err := os.Mkdir(bak, 0o700); err != nil {
		t.Fatal(err)
	}

	if err := os.WriteFile(filepath.Join(bak, "x"), nil, 0o600); err != nil {
		t.Fatal(err)
	}

	if err := WriteAtomic(p, []byte("new"), 0o600); err == nil {
		t.Fatal("WriteAtomic succeeded with a blocked .bak, want error")
	}

	if got, _ := os.ReadFile(p); string(got) != "old" {
		t.Errorf("file = %q after failed write, want the old content", got)
	}

	noTmp(t, dir)

	// A failing final rename (target is a directory) removes its tmp file.
	target := filepath.Join(dir, "target")
	if err := os.Mkdir(target, 0o700); err != nil {
		t.Fatal(err)
	}

	if err := writeFile(target, []byte("x"), 0o600); err == nil {
		t.Fatal("writeFile onto a directory succeeded, want error")
	}

	noTmp(t, dir)
}

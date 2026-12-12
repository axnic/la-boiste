package store

import (
	"os"
	"path/filepath"
	"testing"
)

// A secret file must leave no backup copy behind: a removed token stays out of the disk.
func TestWriteAtomicNoBakLeavesNoCopy(t *testing.T) {
	p := filepath.Join(t.TempDir(), "credentials.json")
	if err := WriteAtomicNoBak(p, []byte(`{"old":"token"}`), 0o600); err != nil {
		t.Fatal(err)
	}

	if err := WriteAtomicNoBak(p, []byte(`{}`), 0o600); err != nil {
		t.Fatal(err)
	}

	if _, err := os.Stat(p + ".bak"); err == nil {
		t.Errorf("a .bak copy was left behind: it still holds the old content")
	} else if !os.IsNotExist(err) {
		t.Fatal(err)
	}

	if fi, _ := os.Stat(p); fi.Mode().Perm() != 0o600 {
		t.Errorf("mode = %v, want 0600", fi.Mode().Perm())
	}
}

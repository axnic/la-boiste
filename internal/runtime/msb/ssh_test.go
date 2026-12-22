package msb

import (
	"os"
	"path/filepath"
	"testing"
)

func TestForgetKey(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)

	path := filepath.Join(home, ".microsandbox", "ssh", "authorized_keys")
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatal(err)
	}

	keys := "ssh-ed25519 AAAAkeep other\nssh-ed25519 AAAAgone la-boiste:env\n"
	if err := os.WriteFile(path, []byte(keys), 0o600); err != nil {
		t.Fatal(err)
	}

	if err := ForgetKey([]byte("ssh-ed25519 AAAAgone la-boiste:env\n")); err != nil {
		t.Fatal(err)
	}

	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}

	if want := "ssh-ed25519 AAAAkeep other\n"; string(got) != want {
		t.Fatalf("got %q, want %q", got, want)
	}

	if err := ForgetKey([]byte("malformed")); err != nil {
		t.Fatalf("a malformed key must change nothing: %v", err)
	}
}

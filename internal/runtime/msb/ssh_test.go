package msb

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func TestForgetKey(t *testing.T) {
	for _, custom := range []bool{false, true} {
		t.Run(fmt.Sprintf("MSB_HOME set %v", custom), func(t *testing.T) {
			home := t.TempDir()
			t.Setenv("HOME", home)
			t.Setenv("MSB_HOME", "")

			dir := filepath.Join(home, ".microsandbox")
			if custom {
				dir = filepath.Join(home, "msb")
				t.Setenv("MSB_HOME", dir)
			}

			path := filepath.Join(dir, "ssh", "authorized_keys")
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
		})
	}
}

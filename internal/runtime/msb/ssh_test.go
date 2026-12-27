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

// InstallHostKey puts the key where msb reads it, keeps an existing key, and
// ignores a missing source.
func TestInstallHostKey(t *testing.T) {
	home := t.TempDir()
	t.Setenv("MSB_HOME", home)

	src := filepath.Join(t.TempDir(), "host_key")
	if err := InstallHostKey("a", src); err != nil { // no source: nothing
		t.Fatal(err)
	}

	if _, err := os.Stat(filepath.Join(home, "sandboxes", "a")); err == nil {
		t.Error("a missing source made a folder")
	}

	if err := os.WriteFile(src, []byte("KEY1"), 0o600); err != nil {
		t.Fatal(err)
	}

	if err := InstallHostKey("a", src); err != nil {
		t.Fatal(err)
	}

	dst := filepath.Join(home, "sandboxes", "a", "ssh", "host_ed25519")

	got, err := os.ReadFile(dst)
	if err != nil || string(got) != "KEY1" {
		t.Fatalf("key = %q, %v", got, err)
	}

	if fi, _ := os.Stat(dst); fi.Mode().Perm() != 0o600 {
		t.Errorf("mode = %v, want 0600", fi.Mode().Perm())
	}

	if fi, _ := os.Stat(filepath.Dir(dst)); fi.Mode().Perm() != 0o700 {
		t.Errorf("folder mode = %v, want 0700", fi.Mode().Perm())
	}

	// A key that msb has made already stays.
	if err := os.WriteFile(src, []byte("KEY2"), 0o600); err != nil {
		t.Fatal(err)
	}

	if err := InstallHostKey("a", src); err != nil {
		t.Fatal(err)
	}

	if got, _ := os.ReadFile(dst); string(got) != "KEY1" {
		t.Errorf("an existing key was replaced: %q", got)
	}
}

// The configuration of msb can move the sandboxes to another disk: a key in the
// default folder would never be read.
func TestSandboxesDir(t *testing.T) {
	home := t.TempDir()
	t.Setenv("MSB_HOME", home)

	for config, want := range map[string]string{
		"":                                     filepath.Join(home, "sandboxes"),
		`{"paths": {"cache": "/disk/cache"}}`:  filepath.Join(home, "sandboxes"),
		`{"paths": {"sandboxes": "/disk/sb"}}`: "/disk/sb",
	} {
		if err := os.WriteFile(filepath.Join(home, "config.json"), []byte(config), 0o600); err != nil {
			t.Fatal(err)
		}

		if got, err := SandboxesDir(); err != nil || got != want {
			t.Errorf("config %q: %q, %v; want %q", config, got, err, want)
		}
	}
}

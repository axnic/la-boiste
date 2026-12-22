package environment

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"la-boiste/internal/runtime/state"
)

// smoke is a configuration file of the examples that loads with no network.
const smoke = "../../examples/smoke/Boistefile.cue"

func load(t *testing.T) *Environment {
	t.Helper()

	abs, err := filepath.Abs(smoke)
	if err != nil {
		t.Fatal(err)
	}

	env, err := Load(abs)
	if err != nil {
		t.Fatalf("load %s: %v", smoke, err)
	}

	return env
}

// mkState makes the state directory of name, with the configuration file
// recorded in it ("" for none).
func mkState(t *testing.T, name, file string) state.Dir {
	t.Helper()

	dir, err := state.Open(name)
	if err != nil {
		t.Fatal(err)
	}

	if err := dir.Create(); err != nil {
		t.Fatal(err)
	}

	if file != "" {
		if err := dir.WriteFile(fileRecord, []byte(file)); err != nil {
			t.Fatal(err)
		}
	}

	return dir
}

func TestByName(t *testing.T) {
	t.Setenv("XDG_RUNTIME_DIR", t.TempDir())
	env := load(t)
	mkState(t, "fresh", "")
	mkState(t, "moved", "/nonexistent/Boistefile")
	mkState(t, "started", env.File)
	mkState(t, "_builder", "")

	for _, name := range []string{"nosuch", "_builder", "a/b"} {
		if _, err := ByName(name); !errors.Is(err, ErrNotFound) {
			t.Errorf("ByName(%q) = %v, want ErrNotFound", name, err)
		}
	}

	if _, err := ByName("fresh"); !errors.Is(err, ErrNeverStarted) {
		t.Errorf("ByName(fresh) = %v, want ErrNeverStarted", err)
	}

	var gone *FileGoneError
	if _, err := ByName("moved"); !errors.As(err, &gone) || gone.File != "/nonexistent/Boistefile" {
		t.Errorf("ByName(moved) = %v, want a FileGoneError", err)
	}

	if got, err := ByName("started"); err != nil || got.File != env.File {
		t.Errorf("ByName(started) = %v, %v", got, err)
	}
	// stop and remove work with no file: the frozen copy, or the name only.
	if got, err := FrozenByName("moved"); err != nil || got.Spec.Name != "moved" || got.File != "/nonexistent/Boistefile" {
		t.Errorf("FrozenByName(moved) = %+v, %v", got, err)
	}

	if got := Names(); !slices.Equal(got, []string{"fresh", "moved", "started"}) {
		t.Errorf("Names() = %q", got)
	}
}

// A second file with the name of an environment is refused, with the owner named.
func TestCheckOwner(t *testing.T) {
	t.Setenv("XDG_RUNTIME_DIR", t.TempDir())

	env := load(t)
	if err := env.CheckOwner(); err != nil {
		t.Fatal(err)
	}

	mkState(t, env.Spec.Name, "/elsewhere/Boistefile.cue")

	var owner *OwnerError
	if err := env.CheckOwner(); !errors.As(err, &owner) || owner.Owner != "/elsewhere/Boistefile.cue" || owner.Name != env.Spec.Name {
		t.Fatalf("CheckOwner = %v; want an OwnerError that names the owner", err)
	}
}

func TestConfigChanged(t *testing.T) {
	t.Setenv("XDG_RUNTIME_DIR", t.TempDir())
	env := load(t)
	mkState(t, env.Spec.Name, "")

	if env.configChanged(false) || !env.configChanged(true) {
		t.Error("no frozen copy: the answer is the one given")
	}

	if err := os.WriteFile(env.Dir.Path(state.Frozen), env.json, 0o600); err != nil {
		t.Fatal(err)
	}

	if env.configChanged(true) {
		t.Error("same configuration: not changed")
	}

	if err := os.WriteFile(env.Dir.Path(state.Frozen), []byte(`{"name":"x"}`), 0o600); err != nil {
		t.Fatal(err)
	}

	if !env.configChanged(false) {
		t.Error("other frozen copy: changed")
	}
}

func TestErrorMessages(t *testing.T) {
	tests := []struct {
		name     string
		err      error
		expected string
	}{
		{"file gone", &FileGoneError{File: "/a/Boistefile"}, "environment: configuration file gone: /a/Boistefile"},
		{"owner", &OwnerError{Name: "demo", Owner: "/b/Boistefile"}, `the name "demo" belongs to /b/Boistefile`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.err.Error(); got != tt.expected {
				t.Errorf("Error() = %q, want %q", got, tt.expected)
			}
		})
	}
}

// Lock with no "auto" host key resolves nothing and reports nothing.
func TestLockNothingToResolve(t *testing.T) {
	t.Setenv("XDG_RUNTIME_DIR", t.TempDir())

	rep := &fakeReporter{}
	if err := load(t).Lock(t.Context(), rep, true); err != nil || len(rep.infos)+len(rep.steps) != 0 {
		t.Errorf("Lock = %v, infos %q, steps %+v", err, rep.infos, rep.steps)
	}
}

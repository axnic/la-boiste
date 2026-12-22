package main

import (
	"io"
	"path/filepath"
	"strings"
	"testing"

	"la-boiste/internal/config"
	"la-boiste/internal/runtime/state"
)

func loadEnv(t *testing.T, file string) *environment {
	t.Helper()
	abs, _ := filepath.Abs(file)
	e, err := load(abs)
	if err != nil {
		t.Fatalf("%s: %v", file, err)
	}
	return e
}

func TestSimilar(t *testing.T) {
	if got := similar("satus", []string{"start", "stop", "status"}); len(got) == 0 || got[0] != "status" {
		t.Errorf("satus: %v", got)
	}
	if got := similar("frobnicate", []string{"start", "stop", "status"}); len(got) != 0 {
		t.Errorf("frobnicate: %v", got)
	}
	if tip := similarTip("subcommand", "lst", []string{"list", "prune"}); tip != "a similar subcommand exists: 'list'" {
		t.Errorf("tip: %q", tip)
	}
}

func TestSandboxStale(t *testing.T) {
	dir := state.Dir(t.TempDir())
	e := &environment{spec: &config.Spec{}, dir: dir}
	if e.sandboxStale("running") {
		t.Error("no hash file: not stale")
	}
	dir.WriteFile(state.SandboxHash, []byte(e.spec.SandboxHash())) //nolint:errcheck
	if e.sandboxStale("running") {
		t.Error("same configuration: not stale")
	}
	for name, mod := range map[string]func(*config.Spec){
		"network":   func(s *config.Spec) { s.AllowOutbound = []string{"a.example.com"} },
		"resources": func(s *config.Spec) { s.Sandbox.Resources.CPUs = 4 },
		"mounts":    func(s *config.Spec) { s.Sandbox.Mounts = map[string]config.Volume{"/x": {Name: "x"}} },
		"env":       func(s *config.Spec) { s.Sandbox.Env = map[string]config.Value{"A": {Literal: "1"}} },
	} {
		e.spec = &config.Spec{}
		mod(e.spec)
		if !e.sandboxStale("running") {
			t.Errorf("%s change not detected", name)
		}
		if e.sandboxStale("absent") {
			t.Errorf("%s: no sandbox, nothing to be stale", name)
		}
	}
}

// A second file with the name of an environment is refused, with the owner named.
func TestCheckOwner(t *testing.T) {
	t.Setenv("XDG_RUNTIME_DIR", t.TempDir())
	e := loadEnv(t, "../../examples/smoke/Boistefile.cue")
	if err := e.checkOwner(); err != nil {
		t.Fatal(err)
	}
	e.dir.Create()                                                   //nolint:errcheck // test
	e.dir.WriteFile(fileRecord, []byte("/elsewhere/Boistefile.cue")) //nolint:errcheck // test
	if err := e.checkOwner(); err == nil || !strings.Contains(err.Error(), "/elsewhere/Boistefile.cue") {
		t.Fatalf("checkOwner = %v; want an error that names the owner", err)
	}
}

// --allow-<id> takes the IDs out of the arguments; nothing else validates.
func TestTakeAllows(t *testing.T) {
	allowed = map[string]bool{}
	rest := takeAllows([]string{"--allow-0123456789abcdef", "--all", "--allow-yes", "-allow-fedcba9876543210"})
	if len(rest) != 2 || rest[0] != "--all" || rest[1] != "--allow-yes" {
		t.Errorf("rest = %q: only --allow-<16 hex digits> is taken", rest)
	}
	if !allowed["0123456789abcdef"] || !allowed["fedcba9876543210"] || len(allowed) != 2 {
		t.Errorf("allowed = %v", allowed)
	}
	if code := run([]string{"start", "--yes"}, io.Discard, io.Discard); code != 2 {
		t.Errorf("start --yes: exit code %d; --yes must not exist", code)
	}
}

// The message shows the changes, one ID per thing and the command to run; for an
// agent it says to ask the user.
func TestNeedsUserRender(t *testing.T) {
	n := &needsUser{"network\n  + sandbox a.com:443\n", []item{{"command", "fnox get X", "aaaaaaaaaaaaaaaa"}, {"build", "sandbox (not built yet)", "bbbbbbbbbbbbbbbb"}}, "start", true, false}
	for _, agent := range []bool{false, true} {
		s := n.render(agent)
		for _, want := range []string{"+ sandbox a.com:443", "aaaaaaaaaaaaaaaa  command", "la-boiste start --allow-aaaaaaaaaaaaaaaa --allow-bbbbbbbbbbbbbbbb"} {
			if !strings.Contains(s, want) {
				t.Errorf("agent=%v: missing %q in:\n%s", agent, want, s)
			}
		}
		if !strings.Contains(s, "next run, once these commands are validated") {
			t.Errorf("agent=%v: the builds come in the next run:\n%s", agent, s)
		}
		if agent != strings.Contains(s, "ASK THE USER") {
			t.Errorf("agent=%v: title:\n%s", agent, s)
		}
	}
}

package main

import (
	"errors"
	"fmt"
	"io"
	"strings"
	"testing"

	"la-boiste/cmd/la-boiste/approval"
	"la-boiste/internal/environment"
)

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

// The errors of internal/environment keep the words of the CLI.
func TestEnvironmentError(t *testing.T) {
	t.Setenv("XDG_RUNTIME_DIR", t.TempDir())

	for _, c := range []struct {
		name     string
		err      error
		expected string
	}{
		{"not found", fmt.Errorf("find x: %w", environment.ErrNotFound), "no environment named 'x'"},
		{"never started", fmt.Errorf("load x: %w", environment.ErrNeverStarted), "x was never started: go to its folder, or use --config <file>"},
		{"file gone", &environment.FileGoneError{File: "/a/Boistefile"}, "the file of x is gone (/a/Boistefile): use --config <file>, or la-boiste remove x"},
		{"running", fmt.Errorf("remove x: %w", environment.ErrRunning), "x is running"},
		{"owner", &environment.OwnerError{Name: "x", Owner: "/b/Boistefile"}, `the name "x" belongs to /b/Boistefile: run la-boiste remove there, or rename this environment`},
		{"build", fmt.Errorf("start x: %w", &environment.BuildError{Image: "sandbox", Err: errors.New("exit 1\nlog")}), "the image 'sandbox' did not build (exit 1). Nothing was started."},
		{"other", errors.New("boom"), "boom"},
	} {
		t.Run(c.name, func(t *testing.T) {
			if got := environmentError(c.err, "x").Error(); got != c.expected {
				t.Errorf("got %q, want %q", got, c.expected)
			}
		})
	}
}

// --allow-<id> takes the IDs out of the arguments; nothing else validates.
func TestTakeAllows(t *testing.T) {
	allowed := approval.Allowed{}

	rest := takeAllows([]string{"--allow-0123456789abcdef", "--all", "--allow-yes", "-allow-fedcba9876543210"}, allowed)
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
	n := &needsUserError{"network\n  + sandbox a.com:443\n", []approval.Item{
		{Kind: approval.KindCommand, What: "fnox get X", ID: "aaaaaaaaaaaaaaaa"},
		{Kind: approval.KindBuild, What: "sandbox (not built yet)", ID: "bbbbbbbbbbbbbbbb"},
	}, "start", true, false}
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

package cli

import (
	"errors"
	"fmt"
	"strings"
	"testing"

	"la-boiste/internal/environment"
	"la-boiste/internal/render"
)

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
		{"build", fmt.Errorf("start x: %w", &environment.BuildError{Image: "sandbox", Err: errors.New("exit 1\nlog")}), "the image 'sandbox' did not build (exit 1). Nothing was stopped or started."},
		{"other", errors.New("boom"), "boom"},
	} {
		t.Run(c.name, func(t *testing.T) {
			if got := environmentError(c.err, "x").Error(); got != c.expected {
				t.Errorf("got %q, want %q", got, c.expected)
			}
		})
	}
}

// A known variable of an AI agent, or LB_AGENT, tells that an agent runs.
func TestIsAgent(t *testing.T) {
	vars := []string{"LB_AGENT", "CLAUDECODE", "AI_AGENT", "GEMINI_CLI", "CURSOR_AGENT", "CODEX_SANDBOX"}
	for _, v := range vars {
		t.Setenv(v, "")
	}

	if isAgent() {
		t.Fatal("isAgent with no variable set")
	}

	for _, v := range vars {
		t.Run(v, func(t *testing.T) {
			t.Setenv(v, "1")

			if !isAgent() {
				t.Errorf("isAgent with %s set: false", v)
			}
		})
	}
}

// A volume with another kind or size names the volume and the way out: its
// removal, as rebuild keeps the volumes.
func TestVolumeMismatchError(t *testing.T) {
	err := environmentError(&environment.VolumeMismatchError{Volumes: []environment.VolumeMismatch{
		{Name: "x_cache", Have: "disk 512 MiB", Want: "disk 1024 MiB"},
		{Name: "x_data", Have: "dir", Want: "disk 512 MiB"},
	}}, "x")

	rendered := render.FormatError(false, err)
	for _, want := range []string{
		"a volume cannot change its kind or its size: 'x_cache' is disk 512 MiB on the Host, the file declares disk 1024 MiB; 'x_data' is dir",
		"Nothing was changed.",
		"'la-boiste volume rm x_cache x_data'",
	} {
		if !strings.Contains(rendered, want) {
			t.Errorf("no %q in:\n%s", want, rendered)
		}
	}
}

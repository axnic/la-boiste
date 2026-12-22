package cli

import (
	"errors"
	"fmt"
	"testing"

	"la-boiste/internal/environment"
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

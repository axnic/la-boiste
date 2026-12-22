package cli

import (
	"errors"
	"fmt"
	"io"
	"strings"
	"testing"

	"la-boiste/internal/approval"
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

	if code := Main([]string{"start", "--yes"}, strings.NewReader(""), io.Discard, io.Discard); code != 2 {
		t.Errorf("start --yes: exit code %d; --yes must not exist", code)
	}
}

package cli

import (
	"io"
	"strings"
	"testing"

	"la-boiste/internal/approval"
)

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

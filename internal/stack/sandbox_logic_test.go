package stack

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const dockerBin = "/usr/local/bin/docker"

// rec fakes the external steps. Each command is appended to calls in order. A command whose line holds failOn fails.
type rec struct {
	calls  []string
	failOn string
}

func (r *rec) run(name string, args ...string) error {
	line := strings.Join(append([]string{name}, args...), " ")

	r.calls = append(r.calls, line)
	if r.failOn != "" && strings.Contains(line, r.failOn) {
		return errors.New("fake failure")
	}

	return nil
}

// fixture is a Config on temp dirs: a repo root and a state dir that does not exist yet. The compose file path is the one of
// the repo root, as in the real wiring.
func fixture(t *testing.T, r *rec) Config {
	t.Helper()
	root := t.TempDir()

	return Config{
		Root:    root,
		State:   filepath.Join(t.TempDir(), "state"),
		Compose: Compose{Bin: dockerBin, File: filepath.Join(root, "compose.yaml")},
		Run:     r.run,
	}
}

// writeVMCPYaml marks the backends as present (wake's rule): state/vmcp/vmcp.yaml exists.
func writeVMCPYaml(t *testing.T, state string) {
	t.Helper()

	if err := os.MkdirAll(filepath.Join(state, "vmcp"), 0o700); err != nil {
		t.Fatal(err)
	}

	if err := os.WriteFile(filepath.Join(state, "vmcp", "vmcp.yaml"), []byte("backends: []\n"), 0o600); err != nil {
		t.Fatal(err)
	}
}

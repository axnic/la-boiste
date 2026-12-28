package environment

import (
	"fmt"
	"os"
	"path/filepath"
)

// Preview loads a file that is not written yet.
func Preview(content []byte) (*Environment, error) {
	dir, err := os.MkdirTemp("", "la-boiste-onboard-")
	if err != nil {
		return nil, fmt.Errorf("make a temporary folder: %w", err)
	}

	defer func() { _ = os.RemoveAll(dir) }() // best effort: a copy of a file with no secret

	path := filepath.Join(dir, "Boistefile.cue")
	if err := os.WriteFile(path, content, 0o600); err != nil {
		return nil, fmt.Errorf("write a temporary file: %w", err)
	}

	return Load(path)
}

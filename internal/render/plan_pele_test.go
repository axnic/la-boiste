package render

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// SVG tells what is missing, and themes what Pele draws.
func TestSVG(t *testing.T) {
	bin, root := t.TempDir(), t.TempDir()
	t.Setenv("PATH", bin)
	t.Setenv("LB_PELE_ROOT", root)

	if _, err := SVG(t.Context(), "flowchart LR", false); !errors.Is(err, ErrNoNode) {
		t.Errorf("no node: err = %v, want ErrNoNode", err)
	}

	// A fake node: it writes an SVG and ignores the script.
	if err := os.WriteFile(filepath.Join(bin, "node"), []byte("#!/bin/sh\ncat >/dev/null\nprintf '<svg style=\"x\">'\n"), 0o700); err != nil {
		t.Fatal(err)
	}

	if _, err := SVG(t.Context(), "flowchart LR", false); !errors.Is(err, ErrNoPele) {
		t.Errorf("no pele: err = %v, want ErrNoPele", err)
	}

	js := filepath.Join(root, "pele", "dist", "pele.js")
	if err := os.MkdirAll(filepath.Dir(js), 0o700); err != nil {
		t.Fatal(err)
	}

	if err := os.WriteFile(js, nil, 0o600); err != nil {
		t.Fatal(err)
	}

	svg, err := SVG(t.Context(), "flowchart LR", true)
	if err != nil || !strings.HasPrefix(svg, `<svg style="--pele-bg:#1c1c1c;`) {
		t.Errorf("SVG = %q, %v: want the dark theme", svg, err)
	}
}

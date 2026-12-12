package agent

import (
	"os"
	"path/filepath"
	"testing"
)

// The repositories are the .git entries up to three levels under ~/work; deeper ones are not counted.
func TestCountReposStopsAtDepthThree(t *testing.T) {
	root := t.TempDir()
	for _, dir := range []string{"a/.git", "b/c/.git", "d/e/f/.git"} {
		if err := os.MkdirAll(filepath.Join(root, dir), 0o755); err != nil {
			t.Fatal(err)
		}
	}

	if n := countRepos(root); n != 2 {
		t.Fatalf("countRepos = %d, want 2", n)
	}
}

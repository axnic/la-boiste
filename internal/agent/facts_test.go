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

// The git user and email are read from the agent's own git config, in its home.
func TestReadFactsReadsGitIdentity(t *testing.T) {
	home := t.TempDir()
	if err := os.MkdirAll(filepath.Join(home, ".config", "git"), 0o755); err != nil {
		t.Fatal(err)
	}

	cfg := "[user]\n\tname = Ana\n\temail = ana@example.org\n"
	if err := os.WriteFile(filepath.Join(home, ".config", "git", "config"), []byte(cfg), 0o600); err != nil {
		t.Fatal(err)
	}

	f := ReadFacts(home)
	if f.GitUser != "Ana" || f.GitEmail != "ana@example.org" {
		t.Errorf("git identity = %q, %q; want Ana, ana@example.org", f.GitUser, f.GitEmail)
	}
}

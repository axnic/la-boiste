package environment

import (
	"os"
	"testing"
)

func TestLastLines(t *testing.T) {
	path := t.TempDir() + "/build.log"
	if err := os.WriteFile(path, []byte("a\nb\nc\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	if got := lastLines(path, 2); len(got) != 2 || got[0] != "b" || got[1] != "c" {
		t.Errorf("lastLines = %q", got)
	}

	if got := lastLines(path+".missing", 2); len(got) != 1 || got[0] != "" {
		t.Errorf("missing file: %q", got)
	}
}

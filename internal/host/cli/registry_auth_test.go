package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestOldInstallGetsHtpasswd: an install from before auth has a config.json and no htpasswd. up and wake must add the auth
// once, or that registry stays open to pushes.
func TestOldInstallGetsHtpasswd(t *testing.T) {
	app, _, _ := regTestApp(t, nil, "mac.local", nil)
	if err := os.MkdirAll(app.Paths.ZotDir, 0o700); err != nil {
		t.Fatal(err)
	}

	old := filepath.Join(app.Paths.ZotDir, "config.json")
	if err := os.WriteFile(old, []byte("{}\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	if err := ensureZotFiles(app); err != nil {
		t.Fatal(err)
	}

	if _, err := os.Stat(filepath.Join(app.Paths.ZotDir, "htpasswd")); err != nil {
		t.Fatalf("no htpasswd written for an old install: %v", err)
	}

	if b := readFileT(t, old); !strings.Contains(b, `"auth"`) {
		t.Errorf("config.json still without auth:\n%s", b)
	}
}

package registry

import (
	"encoding/json"
	"github.com/axnic/boiste/internal/i18n"
	"os"
	"path/filepath"
	"testing"
)

// TestZotAuthIsOnWithoutRepositories: with no repository declared, auth must still be on, and the "**" rule must refuse
// every repository to anonymous clients. Without it, zot 2.1.23 lets a push through after a reload.
func TestZotAuthIsOnWithoutRepositories(t *testing.T) {
	b, err := ZotConfig(i18n.Default(), Config{}, "http")
	if err != nil {
		t.Fatal(err)
	}

	var doc struct {
		HTTP struct {
			Auth struct {
				Htpasswd struct {
					Path string `json:"path"`
				} `json:"htpasswd"`
			} `json:"auth"`
			AccessControl struct {
				Repositories map[string]struct {
					AnonymousPolicy []string `json:"anonymousPolicy"`
				} `json:"repositories"`
			} `json:"accessControl"`
		} `json:"http"`
	}
	if err := json.Unmarshal(b, &doc); err != nil {
		t.Fatal(err)
	}

	if got := doc.HTTP.Auth.Htpasswd.Path; got != "/etc/zot/htpasswd" {
		t.Errorf("htpasswd path %q, want /etc/zot/htpasswd", got)
	}

	deny, ok := doc.HTTP.AccessControl.Repositories["**"]
	if !ok {
		t.Fatal(`no "**" rule: an undeclared repository would take pushes`)
	}

	if len(deny.AnonymousPolicy) != 0 {
		t.Errorf(`"**" grants anonymous %v, want nothing`, deny.AnonymousPolicy)
	}
}

// TestHtpasswdCreatedEmptyAndKept: the htpasswd file is written empty with mode 0600, and a later write keeps what is in it.
func TestHtpasswdCreatedEmptyAndKept(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "zot")
	if err := os.Mkdir(dir, 0o700); err != nil {
		t.Fatal(err)
	}

	if err := WriteZotFiles(i18n.Default(), dir, Config{}, "http"); err != nil {
		t.Fatal(err)
	}

	pass := filepath.Join(dir, "htpasswd")
	if m := mode(t, pass); m != 0o600 {
		t.Errorf("htpasswd mode %v, want 0600", m)
	}

	if b, _ := os.ReadFile(pass); len(b) != 0 {
		t.Fatalf("htpasswd written with content %q, want empty", b)
	}

	if err := os.WriteFile(pass, []byte("ops:x\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	if err := WriteZotFiles(i18n.Default(), dir, Config{}, "http"); err != nil {
		t.Fatal(err)
	}

	if b, _ := os.ReadFile(pass); string(b) != "ops:x\n" {
		t.Errorf("htpasswd rewritten by a later write: %q", b)
	}
}

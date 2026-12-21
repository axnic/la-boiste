package provision

import (
	"strings"
	"testing"

	"la-boiste/internal/config"
)

func TestGitConfig(t *testing.T) {
	c, err := GitConfig("Ada", "ada@example.org", "ssh-ed25519 AAAA ada")
	if err != nil {
		t.Fatal(err)
	}
	for _, w := range []string{`name = "Ada"`, `email = "ada@example.org"`, `signingkey = "key::ssh-ed25519 AAAA ada"`, "format = ssh", "gpgsign = true"} {
		if !strings.Contains(c, w) {
			t.Errorf("missing %q in\n%s", w, c)
		}
	}
	c, _ = GitConfig("Ada", "a@b", "")
	if strings.Contains(c, "gpgsign") {
		t.Error("no key: no signing")
	}
	for _, bad := range []string{"a\nb", `a"b`, `a\b`} {
		if _, err := GitConfig(bad, "e", ""); err == nil {
			t.Errorf("%q must be refused", bad)
		}
	}
}

func TestChowns(t *testing.T) {
	s := &Service{spec: &config.Spec{}}
	s.spec.Sandbox.Mounts = map[string]config.Volume{
		"/home/agent/docker": {Kind: "disk"},
		"/home/agent/work":   {Kind: "dir"},
		"/var/lib/docker":    {Kind: "disk"},
	}
	got := s.chowns()
	if len(got) != 1 || !strings.Contains(got[0], "chown agent:agent '/home/agent/docker'") {
		t.Fatalf("got %q", got)
	}
}

func TestShq(t *testing.T) {
	if shq("a'b") != `'a'\''b'` {
		t.Fatal(shq("a'b"))
	}
}

func TestConfigsKeepTokenOutOfCommands(t *testing.T) {
	for _, c := range append([]string{podmanSteps, CAInstall}, dockerSteps...) {
		if strings.Contains(c, "la-boiste:") {
			t.Errorf("proxy URL in a command: %s", c)
		}
	}
	if !strings.Contains(string(PodmanDropIn("http://u:t@h")), "http_proxy = false") {
		t.Error("drop-in must hide the proxy from containers")
	}
}

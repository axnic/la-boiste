package sandbox

import (
	"os/exec"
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
	p := &Provisioner{spec: &config.Spec{}}
	p.spec.Sandbox.Mounts = map[string]config.Volume{
		"/home/agent/docker": {Kind: "disk"},
		"/home/agent/work":   {Kind: "dir"},
		"/var/lib/docker":    {Kind: "disk"},
	}

	got := p.chowns()
	if len(got) != 1 || !strings.Contains(got[0], "chown agent:agent '/home/agent/docker'") {
		t.Fatalf("got %q", got)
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

func TestTrunc(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name, in string
		n        int
		want     string
	}{
		{"short", " ok \n", 5, "ok"},
		{"exact", "abcde", 5, "abcde"},
		{"cut", "abcdef", 5, "abcde..."},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if got := Trunc(tt.in, tt.n); got != tt.want {
				t.Errorf("Trunc(%q, %d) = %q, want %q", tt.in, tt.n, got, tt.want)
			}
		})
	}
}

// The network of the sandbox is its rules; a rule turns on the TLS
// interception, which msb needs to let HTTPS through.
func TestNetwork(t *testing.T) {
	t.Parallel()

	open := &config.Spec{AllowOutbound: []string{"a.example.com"}}
	if n := network(open); len(n.Allow) != 1 || n.TLS == nil {
		t.Errorf("network with a rule = %+v, want the rule and TLS", n)
	}

	if n := network(&config.Spec{}); len(n.Allow) != 0 || n.TLS != nil {
		t.Errorf("network with no rule = %+v, want nothing", n)
	}
}

func TestLbguestFile(t *testing.T) {
	for goarch, want := range map[string]string{"arm64": "lbguest/lbguest-arm64.bin", "amd64": "lbguest/lbguest-amd64.bin"} {
		if got := lbguestFile(goarch); got != want {
			t.Errorf("%s: %s, want %s", goarch, got, want)
		}
	}
}

func TestJavaTrustParses(t *testing.T) {
	if out, err := exec.Command("sh", "-n", "-c", javaTrust).CombinedOutput(); err != nil {
		t.Fatalf("%v: %s", err, out)
	}
}

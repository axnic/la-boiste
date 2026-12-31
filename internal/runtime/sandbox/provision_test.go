package sandbox

import (
	"context"
	"os"
	"os/exec"
	"strings"
	"testing"

	"la-boiste/internal/config"
)

func TestGuestFileRender(t *testing.T) {
	f := config.GuestFile{
		Content: "key = {{k}}\n",
		Values:  map[string]config.Value{"k": {Literal: " ssh-ed25519 AAAA ada \n"}},
	}

	got, err := f.Render(nil)
	if err != nil || got != "key = ssh-ed25519 AAAA ada\n" {
		t.Fatalf("got %q, %v", got, err)
	}

	for _, bad := range []string{"a\nb", `a"b`, `a\b`} {
		f.Values["k"] = config.Value{Literal: bad}
		if _, err := f.Render(nil); err == nil {
			t.Errorf("%q must be refused", bad)
		}
	}
}

func TestWriteFileRefusesPath(t *testing.T) {
	p := &Provisioner{spec: &config.Spec{}}
	for _, bad := range []string{"etc/x", "/etc/../x"} {
		if err := p.writeFile(context.Background(), nil, bad, "x", ""); err == nil {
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
	for _, c := range []string{podmanConfSteps((&config.Sandbox{}).Account()), dockerConfSteps, CAInstall} {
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

// The "java-ca" step of the library is a shell script: it must parse.
func TestJavaCAParses(t *testing.T) {
	b, err := os.ReadFile("../../config/boiste/mise/lang/java.cue")
	if err != nil {
		t.Fatal(err)
	}

	_, rest, _ := strings.Cut(string(b), `run: #"""`)
	script, _, _ := strings.Cut(rest, `"""#`)
	script = strings.ReplaceAll(script, `\#(#msbCA)`, "/.msb/tls/ca.pem") // the interpolation of CUE

	if out, err := exec.Command("sh", "-n", "-c", script).CombinedOutput(); err != nil {
		t.Fatalf("%v: %s", err, out)
	}
}

// A folder that is created under /home/agent goes to the agent user, from the
// outside in, and only when it does not exist; the file too. Elsewhere nothing
// is chowned.
func TestMkParentsAndChown(t *testing.T) {
	agent := (&config.Sandbox{}).Account()

	got := mkParents(agent, "/home/agent/.cargo/config.toml")
	for _, want := range []string{
		"{ [ -d '/home/agent/.cargo' ] || { mkdir '/home/agent/.cargo' && { ! id agent >/dev/null 2>&1 || chown agent:agent '/home/agent/.cargo'; }; }; }",
	} {
		if got != want {
			t.Errorf("got %q, want %q", got, want)
		}
	}

	deep := mkParents(agent, "/home/agent/.config/a/b.toml")
	if strings.Contains(deep, "'/home/agent' ") || strings.Index(deep, "'/home/agent/.config'") > strings.Index(deep, "'/home/agent/.config/a'") {
		t.Errorf("order or scope: %q", deep)
	}

	if got := mkParents(agent, "/etc/x/y"); got != "mkdir -p '/etc/x'" {
		t.Errorf("outside the home: %q", got)
	}

	if got := mkParents(agent, "/home/agent/f"); got != "mkdir -p '/home/agent'" {
		t.Errorf("a file at the root of the home has no folder to create: %q", got)
	}

	if got := chmodChown(agent, "/home/agent/.npmrc", "0600"); !strings.Contains(got, "chmod 0600 '/home/agent/.npmrc'") || !strings.Contains(got, "chown agent:agent '/home/agent/.npmrc'") {
		t.Errorf("file under the home: %q", got)
	}

	node := config.User{Name: "node", Home: "/srv/node", UID: 1001, GID: 1002}
	if got := chmodChown(node, "/srv/node/f", "0600"); !strings.Contains(got, "! id node ") || !strings.Contains(got, "chown 1001:1002 '/srv/node/f'") {
		t.Errorf("a declared user: %q", got)
	}

	if got := chmodChown(agent, "/etc/x", "0644"); strings.Contains(got, "chown") {
		t.Errorf("file outside the home: %q", got)
	}
}

// The mode is checked in Go too: the frozen copy is not trusted.
func TestWriteFileRefusesMode(t *testing.T) {
	p := &Provisioner{spec: &config.Spec{}}
	for _, bad := range []string{"644", "0644; rm -rf /", "0888", "0644\n", "'0644'", "0o644", "00644"} {
		if err := p.writeFile(context.Background(), nil, "/etc/x", "x", bad); err == nil {
			t.Errorf("mode %q must be refused", bad)
		}
	}
}

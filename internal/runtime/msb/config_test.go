package msb

import (
	"testing"

	ms "github.com/superradcompany/microsandbox/sdk/go"
)

func TestRule(t *testing.T) {
	t.Parallel()

	for in, want := range map[string]struct{ dest, port, proto string }{
		"github.com":        {"github.com", "", "tcp"},
		"*.example.org":     {".example.org", "", "tcp"},
		"a.example.com:443": {"a.example.com", "443", "tcp"},
		"10.0.0.0/8:80/udp": {"10.0.0.0/8", "80", "udp"},
		"192.168.1.5":       {"192.168.1.5", "", "tcp"},
	} {
		got := rule(in)
		if got.Destination != want.dest || got.Port != want.port || string(got.Protocols[0]) != want.proto {
			t.Errorf("%s: got %+v", in, got)
		}
	}
}

func TestNetworkConfig(t *testing.T) {
	t.Parallel()

	if c := (&Network{IsOpen: true, Allow: []string{"x"}}).config(); c.DefaultEgress != ms.PolicyActionAllow || c.Rules != nil || c.TLS != nil {
		t.Errorf("open: %+v", c)
	}

	c := (&Network{Allow: []string{"a.example.com"}, TLS: &TLS{}}).config()
	if c.DefaultEgress != ms.PolicyActionDeny || len(c.Rules) != 1 || c.TLS == nil || c.HTTP == nil || c.HTTP.DenyResponse ||
		c.SecretViolationAction != ms.ViolationActionBlockAndLog {
		t.Errorf("closed: %+v", c)
	}
	// A nil HTTP config keeps the JSON answers of msb (secret_policy_denied).
	if c := (&Network{HasDenyResponse: true}).config(); c.HTTP != nil || c.TLS != nil {
		t.Errorf("deny response: %+v", c)
	}
}

func TestMounts(t *testing.T) {
	t.Parallel()

	m := mounts(map[string]Mount{
		"/home/agent/d": {Volume: "env_d", Owner: &Owner{UID: 1000, GID: 1000}},
		"/data":         {Volume: "env_d", Readonly: true},
		"/home/agent/k": {Volume: "env_k", IsDisk: true, SizeMiB: 2048},
		"/etc/f":        {Bind: "/real/f", Readonly: true},
	})
	if d := m["/home/agent/d"]; d.Named != "env_d" || d.Owner == nil || d.Owner.UID != 1000 || d.Readonly || d.NamedKind != ms.VolumeKindDir {
		t.Errorf("dir with owner: %+v", d)
	}

	if d := m["/data"]; d.Owner != nil || !d.Readonly {
		t.Errorf("dir: %+v", d)
	}

	if k := m["/home/agent/k"]; k.NamedKind != ms.VolumeKindDisk || k.SizeMiB != 2048 || k.Owner != nil {
		t.Errorf("disk: %+v", k)
	}

	if f := m["/etc/f"]; f.Bind != "/real/f" || !f.Readonly {
		t.Errorf("file: %+v", f)
	}
}

func TestSecrets(t *testing.T) {
	t.Parallel()

	e := secrets([]Secret{{Name: "TOKEN", Value: "v", SendTo: []string{"api.example.com"}}})
	if len(e) != 1 || e[0].EnvVar != "TOKEN" || e[0].Placeholder != "LB_PH_TOKEN" || e[0].Allow[0] != "api.example.com" {
		t.Fatalf("%+v", e)
	}
}

package loader

import (
	"os"
	"strings"
	"testing"
)

const overlay = `
mcp: test: network: rules: [{ports: ["4443"]}]
mcp: test: network: tls: {upstreamCaCerts: ["/tmp/ca.pem"], interceptedPorts: [443, 4443]}
mcp: test: volumes: "/run/kube/token": bind: "/tmp/t"
mcp: test: volumes: "/run/kubedir": bind: "/tmp/d"
`

func load(t *testing.T, extra string) (map[string]MCP, error) {
	t.Helper()
	tpl, err := os.ReadFile("../../testdata/template.cue")
	if err != nil {
		t.Fatal(err)
	}
	return Parse("template.cue", tpl, []byte(overlay), []byte(extra))
}

func TestTemplate(t *testing.T) {
	m, err := load(t, "")
	if err != nil {
		t.Fatal(err)
	}
	mc := m["test"]
	if img, err := mc.ImageRef(); err != nil || img != "alpine:3.21" {
		t.Fatalf("image %q %v", img, err)
	}
	opts, err := mc.SandboxOptions(func(string) string { return "lbsec-unit-value" })
	if err != nil || len(opts) != 2 {
		t.Fatalf("options %d %v", len(opts), err)
	}
	if n := mc.NetworkConfig(); len(n.Rules) != 3 || n.TLS == nil {
		t.Fatalf("network %+v", n)
	}
	if p := mc.Plan("test"); strings.Contains(p, "lbsec-unit-value") || !strings.Contains(p, "secret MCP_API_TOKEN") {
		t.Fatalf("plan:\n%s", p)
	}
	if _, err := mc.SandboxOptions(func(string) string { return "" }); err == nil {
		t.Fatal("missing host variable accepted")
	}
}

func TestRefused(t *testing.T) {
	for name, extra := range map[string]string{
		"unknown key":    `mcp: test: colour: "red"`,
		"literal secret": `mcp: test: secrets: MCP_API_TOKEN: from: "lbsec-literal"`,
		"no allow":       `mcp: test: secrets: OTHER: from: env: "X"`,
		"bad violation":  `mcp: test: secrets: MCP_API_TOKEN: onViolation: "ignore"`,
	} {
		if _, err := load(t, extra); err == nil {
			t.Errorf("%s: accepted", name)
		}
	}
}

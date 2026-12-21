package plan

import (
	"bytes"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"la-boiste/internal/config"
	"la-boiste/internal/lock"
)

func TestLocal(t *testing.T) {
	for rule, want := range map[string]bool{
		"api.example.com":      false,
		"8.8.8.8":              false,
		"8.8.8.0/24:53/udp":    false,
		"192.168.1.10":         true,
		"10.0.0.0/8:443":       true,
		"172.16.4.4":           true,
		"172.32.0.1":           false,
		"127.0.0.1:8080":       true,
		"169.254.169.254":      true,
		"0.0.0.0/0":            true, // covers the local network too
		"printer.local":        true,
		"*.corp.internal:443":  true,
		"host.docker.internal": true,
		"example.com:443/udp":  false,
		"1.1.1.1/32":           false,
	} {
		if got := Local(rule); got != want {
			t.Errorf("Local(%q) = %v, want %v", rule, got, want)
		}
	}
}

const canary = "CANARY-SECRET-VALUE-9f3a"

// Every example prints a plan, and no secret value shows in it: not the
// environment variables, and not the literals.
func TestNoSecretInPlan(t *testing.T) {
	files, _ := filepath.Glob("../../examples/*/Boistefile.cue")
	if len(files) == 0 {
		t.Fatal("no example")
	}
	envName := regexp.MustCompile(`"env":"([^"]+)"`)
	for _, f := range files {
		v, err := config.Load(f)
		if err != nil {
			t.Fatalf("%s: %v", f, err)
		}
		spec, js, err := config.Decode(v, filepath.Dir(f))
		if err != nil {
			t.Fatal(err)
		}
		for _, m := range envName.FindAllSubmatch(js, -1) {
			t.Setenv(string(m[1]), canary)
		}
		var buf bytes.Buffer
		Render(&buf, spec, nil, &lock.Lock{KnownHosts: map[string][]lock.Key{}}, nil, Options{All: true})
		if strings.Contains(buf.String(), canary) {
			t.Errorf("%s: the plan shows a secret value", f)
		}
		if !strings.Contains(buf.String(), "changes to "+spec.Name) {
			t.Errorf("%s: no plan", f)
		}
	}
}

func TestLiteralAndCommands(t *testing.T) {
	spec := &config.Spec{Name: "x"}
	spec.Sandbox.Env = map[string]config.Value{
		"LIT": {Literal: "literal-canary"},
		"CMD": {From: &config.Source{Command: "pass show x"}},
	}
	spec.Sandbox.Secrets = map[string]config.Secret{"TOK": {From: config.Source{Env: "TOK"}, SendTo: []string{"a.example.com"}}}
	spec.Sandbox.AllowOutbound = []string{"192.168.0.0/16", "a.example.com"}
	var buf bytes.Buffer
	Render(&buf, spec, nil, &lock.Lock{KnownHosts: map[string][]lock.Key{}}, map[string]bool{}, Options{})
	out := buf.String()
	for _, want := range []string{`command "pass show x"`, "# needs approval", `"192.168.0.0/16",`, "# opens the local network", `"TOK" = {`, `env "TOK"`, `send_to = ["a.example.com"]`} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %q in:\n%s", want, out)
		}
	}
	if strings.Contains(out, "literal-canary") {
		t.Error("a literal value is printed")
	}
}

// Visual marks an addition, a change and a removal against the old configuration.
func TestVisualDiff(t *testing.T) {
	spec := func(rules ...string) *config.Spec {
		s := &config.Spec{Name: "x"}
		s.Sandbox.AllowOutbound = rules
		s.Sandbox.Resources.Memory = "1G"
		return s
	}
	var b strings.Builder
	Visual(&b, spec("new.one.com"), spec("old.two.org"), nil, false)
	out := b.String()
	for _, want := range []string{"flowchart LR", "class n_net_one_com added", "class n_net_two_org removed", "stroke:#cf222e,stroke-width:3px,stroke-dasharray:5 3", "linkStyle"} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %q in:\n%s", want, out)
		}
	}
	b.Reset()
	changedEnv, base := spec("a.example.com"), spec("a.example.com")
	changedEnv.Sandbox.Env = map[string]config.Value{"X": {Literal: "1"}}
	Visual(&b, changedEnv, base, nil, false)
	if !strings.Contains(b.String(), "class n_sb changed") {
		t.Errorf("a change of the sandbox turns it orange:\n%s", b.String())
	}
	b.Reset()
	Visual(&b, spec("a.example.com"), spec("a.example.com"), map[string]bool{"sandbox": true}, false)
	if !strings.Contains(b.String(), "class n_sb changed") {
		t.Errorf("a stale image turns the sandbox orange:\n%s", b.String())
	}
	b.Reset()
	Visual(&b, spec("a.example.com", "example.com:443", "b.example.com"), nil, nil, false)
	if out := b.String(); strings.Count(out, "curv-trap") != 1 {
		t.Errorf("a domain, its subdomains and its ports share one node:\n%s", out)
	}
	b.Reset()
	Visual(&b, spec("a.example.com"), nil, nil, false)
	if out := b.String(); !strings.Contains(out, "class n_net_example_com added") || !strings.Contains(out, "linkStyle 0 stroke:#2da44e") {
		t.Errorf("no baseline: everything is added:\n%s", out)
	}
}

// The dark theme changes the colours of the diff and the theme of the diagram.
func TestVisualDark(t *testing.T) {
	var b strings.Builder
	s := &config.Spec{Name: "x"}
	Visual(&b, s, nil, nil, true)
	if out := b.String(); !strings.Contains(out, "theme: dark") || strings.Contains(out, "#dafbe1") {
		t.Errorf("dark diagram:\n%s", out)
	}
}

// ForPele and PeleTheme adapt the text and the SVG for Pele.
func TestPele(t *testing.T) {
	d := ForPele("flowchart LR\n  a@{ shape: x, label: \"`**a**`\" }\n  a -->|\"`**(allow)**`\"| b")
	if strings.Contains(d, "label: \"`") || !strings.Contains(d, "|\"`**(allow)**`\"|") || !strings.Contains(d, "interpolate step") {
		t.Errorf("ForPele:\n%s", d)
	}
	svg := PeleTheme(`<svg style="max-width:100%"><g class="pele-edge-label" data-id="x"><rect x="1" rx="3" fill="var(--_bg)"/></g>`, true)
	if !strings.Contains(svg, "--pele-bg:#1c1c1c") || !strings.Contains(svg, `rx="9" fill="var(--_bg)" stroke="var(--_b)"`) {
		t.Errorf("PeleTheme:\n%s", svg)
	}
}

// Render marks a new line "+" and a gone line "-" against the last start, and groups the network by domain.
func TestRenderDiff(t *testing.T) {
	spec := func(rule, src string) *config.Spec {
		s := &config.Spec{Name: "x"}
		s.Sandbox.AllowOutbound = []string{rule}
		s.Sandbox.Secrets = map[string]config.Secret{"TOK": {From: config.Source{Command: src}, SendTo: []string{"a.com"}}}
		return s
	}
	var b strings.Builder
	Render(&b, spec("a.new.com:443", "pass show v2"), spec("b.old.org:443", "pass show v1"), &lock.Lock{}, map[string]bool{"pass show v1": true}, Options{Hashes: map[string]ImageHash{"sandbox": {Now: "bbbbbbbbbbbbbbbbbb", Built: "aaaaaaaaaaaaaaaaaa"}}})
	for _, want := range []string{
		"# sandbox will be updated in-place", "  ~ sandbox {",
		`~ hash = "aaaaaaaaaaaa" -> "bbbbbbbbbbbb"   # start rebuilds it`,
		`~ allow_outbound = [`, `+ "a.new.com:443",`, `- "b.old.org:443",`,
		`~ "TOK" = {`, `~ from    = command "pass show v1" -> command "pass show v2"   # needs approval`, "# (1 unchanged attribute(s) hidden)",
		"Plan: 0 to add, 1 to change, 0 to remove, 1 to build.",
	} {
		if !strings.Contains(b.String(), want) {
			t.Errorf("missing %q in:\n%s", want, b.String())
		}
	}
	b.Reset()
	Render(&b, spec("a.com", "x"), spec("a.com", "x"), &lock.Lock{}, nil, Options{})
	if !strings.Contains(b.String(), "No changes") {
		t.Errorf("no change must say so:\n%s", b.String())
	}
	b.Reset()
	Render(&b, spec("a.com", "x"), nil, &lock.Lock{}, map[string]bool{"x": true}, Options{})
	if !strings.Contains(b.String(), "# sandbox will be created") || strings.Contains(b.String(), "needs approval") {
		t.Errorf("a first start creates; an approved command has no remark:\n%s", b.String())
	}
}

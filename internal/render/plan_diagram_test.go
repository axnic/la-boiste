package render

import (
	"strings"
	"testing"

	"la-boiste/internal/config"
	"la-boiste/internal/plan"
)

// mermaid draws the diagram of s against old, as the command does.
func mermaid(w *strings.Builder, s, old *config.Spec, stale map[string]bool, dark bool) {
	Mermaid(w, plan.NewDiagram(s, old, stale), dark)
}

// Mermaid marks an addition, a change and a removal against the old configuration.
func TestVisualDiff(t *testing.T) {
	spec := func(rules ...string) *config.Spec {
		s := &config.Spec{Name: "x"}
		s.Sandbox.AllowOutbound = rules
		s.Sandbox.Resources.Memory = "1G"

		return s
	}

	var b strings.Builder
	mermaid(&b, spec("new.one.com"), spec("old.two.org"), nil, false)

	out := b.String()
	for _, want := range []string{"flowchart LR", "class n_net_one_com added", "class n_net_two_org removed", "stroke:#cf222e,stroke-width:3px,stroke-dasharray:5 3", "linkStyle"} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %q in:\n%s", want, out)
		}
	}

	b.Reset()

	changedEnv, base := spec("a.example.com"), spec("a.example.com")
	changedEnv.Sandbox.Env = map[string]config.Value{"X": {Literal: "1"}}
	mermaid(&b, changedEnv, base, nil, false)

	if !strings.Contains(b.String(), "class n_sb changed") {
		t.Errorf("a change of the sandbox turns it orange:\n%s", b.String())
	}

	b.Reset()
	mermaid(&b, spec("a.example.com"), spec("a.example.com"), map[string]bool{"sandbox": true}, false)

	if !strings.Contains(b.String(), "class n_sb changed") {
		t.Errorf("a stale image turns the sandbox orange:\n%s", b.String())
	}

	b.Reset()
	mermaid(&b, spec("a.example.com", "example.com:443", "b.example.com"), nil, nil, false)

	if out := b.String(); strings.Count(out, "curv-trap") != 1 {
		t.Errorf("a domain, its subdomains and its ports share one node:\n%s", out)
	}

	b.Reset()
	mermaid(&b, spec("a.example.com"), nil, nil, false)

	if out := b.String(); !strings.Contains(out, "class n_net_example_com added") || !strings.Contains(out, "linkStyle 0 stroke:#2da44e") {
		t.Errorf("no baseline: everything is added:\n%s", out)
	}
}

// The dark theme changes the colours of the diff and the theme of the diagram.
func TestVisualDark(t *testing.T) {
	var b strings.Builder

	s := &config.Spec{Name: "x"}
	mermaid(&b, s, nil, nil, true)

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

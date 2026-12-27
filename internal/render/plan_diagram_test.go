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

// The width of a line grows with what it opens, also for an edge that did not change.
func TestVisualReach(t *testing.T) {
	for _, c := range []struct {
		name     string
		w        config.Workload
		old, new string // the style of the line: kept, then added
	}{
		{"host", config.Workload{AllowOutbound: []string{"example.com:443"}}, "", "stroke:#2da44e,stroke-width:3px"},
		{"address", config.Workload{AllowOutbound: []string{"10.0.0.5/32:22"}}, "", "stroke:#2da44e,stroke-width:3px"},
		{"range", config.Workload{AllowOutbound: []string{"10.0.0.0/8:22", "10.0.0.5:22"}}, "stroke-width:7px", "stroke:#2da44e,stroke-width:7px"},
		{"denied range", config.Workload{DenyOutbound: []string{"10.0.0.0/8"}}, "stroke:#cf222e", "stroke:#2da44e,stroke-width:3px"},
		{"public", config.Workload{Profiles: []string{"public"}}, "stroke-width:14px", "stroke:#2da44e,stroke-width:14px"},
		{"private and an address", config.Workload{Profiles: []string{"private"}, AllowOutbound: []string{"10.0.0.5:22"}}, "stroke-width:14px", "stroke:#2da44e,stroke-width:14px"},
	} {
		s := &config.Spec{Name: "x"}
		s.Sandbox.Workload = c.w

		var kept, added strings.Builder
		mermaid(&kept, s, s, nil, false)
		mermaid(&added, s, nil, nil, false)

		if c.name == "public" {
			var removed strings.Builder
			mermaid(&removed, &config.Spec{Name: "x"}, s, nil, false)

			if want := "stroke:#cf222e,stroke-width:14px,stroke-dasharray:28 14"; !strings.Contains(removed.String(), want) {
				t.Errorf("removed: no %q in:\n%s", want, removed.String())
			}
		}

		// Edge 0 is the ADE, edge 1 the network.
		if _, got, _ := strings.Cut(kept.String(), "linkStyle 1 "); strings.TrimSpace(got) != c.old {
			t.Errorf("%s, kept: %q, want %q", c.name, got, c.old)
		}

		if _, got, _ := strings.Cut(added.String(), "linkStyle 1 "); strings.TrimSpace(got) != c.new {
			t.Errorf("%s, added: %q, want %q", c.name, got, c.new)
		}
	}
}

// The builds that download from the same target share one line. A build with
// other rules, or a new one, has its own.
func TestVisualGroupsBuilds(t *testing.T) {
	spec := func(servers map[string][]string) *config.Spec {
		s := &config.Spec{Name: "x"}
		s.Sandbox.Image.Build = &config.Build{AllowOutbound: []string{"a.example.com:443", "b.example.com:443"}}
		s.Toolset.MCP.Servers = map[string]config.MCPServer{}

		for name, rules := range servers {
			srv := config.MCPServer{}
			srv.Image.Ref = "alpine:3.21"
			srv.Image.Build = &config.Build{AllowOutbound: rules}
			s.Toolset.MCP.Servers[name] = srv
		}

		return s
	}

	all := []string{"a.example.com:443", "b.example.com:443"}
	old := spec(map[string][]string{"one": all, "two": all, "part": all[:1]})

	var b strings.Builder
	mermaid(&b, spec(map[string][]string{"one": all, "two": all, "part": all[:1], "new": all}), old, nil, false)

	out := b.String()
	for _, want := range []string{"`**build** sandbox, MCP one, two`", "`**(build)** MCP part: a.example.com:443`", "`**build** MCP new`"} {
		if strings.Count(out, want) != 1 {
			t.Errorf("want one %s in:\n%s", want, out)
		}
	}

	if n := strings.Count(out, "n_builder -->"); n != 3 {
		t.Errorf("%d build lines, want 3:\n%s", n, out)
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

// forPele adapts the text for Pele, and HTML holds the page.
func TestPele(t *testing.T) {
	d := forPele("flowchart LR\n  a@{ shape: x, label: \"`**a**`\" }\n  a -->|\"`**(allow)**`\"| b")
	if strings.Contains(d, "label: \"`") || !strings.Contains(d, "|\"`**(allow)**`\"|") || !strings.Contains(d, "interpolate step") {
		t.Errorf("forPele:\n%s", d)
	}

	page := HTML("flowchart LR\n  a --> b", true)
	if !strings.Contains(page, "--pele-bg:#1c1c1c") || !strings.Contains(page, "a --&gt; b") || !strings.Contains(page, "Pele 1.13.0") || strings.Contains(page, "<script src") {
		t.Errorf("HTML:\n%.600s", page)
	}
}

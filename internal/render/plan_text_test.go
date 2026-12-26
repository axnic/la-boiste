package render

import (
	"bytes"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"la-boiste/internal/config"
	"la-boiste/internal/config/lockfile"
	"la-boiste/internal/plan"
)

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
		PlanText(&buf, plan.Diff(spec, nil, &lockfile.Lock{KnownHosts: map[string][]lockfile.Key{}}, nil, ""), Pen(false), PlanOptions{All: true})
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
	PlanText(&buf, plan.Diff(spec, nil, &lockfile.Lock{KnownHosts: map[string][]lockfile.Key{}}, nil, ""), Pen(false), PlanOptions{Approved: map[string]bool{}})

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

// PlanText marks a new line "+" and a gone line "-" against the last start, and groups the network by domain.
func TestRenderDiff(t *testing.T) {
	spec := func(rule, src string) *config.Spec {
		s := &config.Spec{Name: "x"}
		s.Sandbox.AllowOutbound = []string{rule}
		s.Sandbox.Secrets = map[string]config.Secret{"TOK": {From: config.Source{Command: src}, SendTo: []string{"a.com"}}}

		return s
	}

	var b strings.Builder

	hashes := map[string]plan.ImageHash{"sandbox": {Now: "bbbbbbbbbbbbbbbbbb", Built: "aaaaaaaaaaaaaaaaaa"}}
	PlanText(&b, plan.Diff(spec("a.new.com:443", "pass show v2"), spec("b.old.org:443", "pass show v1"), &lockfile.Lock{}, hashes, ""), Pen(false), PlanOptions{Approved: map[string]bool{"pass show v1": true}})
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

	// An empty list says that there is no network, also when it was not empty.
	empty := &config.Spec{Name: "x"}
	empty.Toolset.MCP.Servers = map[string]config.MCPServer{"m": {Image: config.Image{Ref: "i"}}}

	b.Reset()
	PlanText(&b, plan.Diff(empty, spec("b.old.org:443", "x"), &lockfile.Lock{}, nil, ""), Pen(false), PlanOptions{})
	for _, want := range []string{
		"  + mcp \"m\" {", "+ allow_outbound = []   # no network\n      - allow_outbound = [\n          - \"b.old.org:443\",\n        ]",
	} {
		if !strings.Contains(b.String(), want) {
			t.Errorf("missing %q in:\n%s", want, b.String())
		}
	}

	b.Reset()
	PlanText(&b, plan.Diff(spec("a.com", "x"), spec("a.com", "x"), &lockfile.Lock{}, nil, ""), Pen(false), PlanOptions{})
	if !strings.Contains(b.String(), "No changes") {
		t.Errorf("no change must say so:\n%s", b.String())
	}

	b.Reset()
	PlanText(&b, plan.Diff(spec("a.com", "x"), nil, &lockfile.Lock{}, nil, ""), Pen(false), PlanOptions{Approved: map[string]bool{"x": true}})
	if !strings.Contains(b.String(), "# sandbox will be created") || strings.Contains(b.String(), "needs approval") {
		t.Errorf("a first start creates; an approved command has no remark:\n%s", b.String())
	}
}

// ChangeSummary counts the entries of a change by mark, in the order + ~ -.
func TestChangeSummary(t *testing.T) {
	t.Parallel()

	entries := func(marks ...plan.Mark) []plan.Entry {
		out := make([]plan.Entry, 0, len(marks))
		for _, m := range marks {
			out = append(out, plan.Entry{Mark: m})
		}

		return out
	}

	tests := []struct {
		name   string
		change plan.Change
		want   string
	}{
		{"one mark", plan.Change{Section: plan.SectionNetwork, Entries: entries(plan.Added)}, "network (+1)"},
		{"every mark", plan.Change{Section: plan.SectionVolumes, Entries: entries(plan.Removed, plan.Changed, plan.Added, plan.Changed)}, "volumes (+1 ~2 -1)"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if got := ChangeSummary(tt.change); got != tt.want {
				t.Errorf("ChangeSummary = %q, want %q", got, tt.want)
			}
		})
	}
}

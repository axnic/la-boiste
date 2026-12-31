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

// unbox gives back the text of a Plan box as the blocks wrote it: no frame,
// and the indent of the blocks. A test of a block looks at it, and the golden
// files look at the box.
func unbox(s string) string {
	var out []string

	for _, l := range strings.Split(strings.TrimSuffix(s, "\n"), "\n") {
		switch {
		case strings.HasPrefix(l, "┌"):
		case strings.HasPrefix(l, "└─"):
			if f := strings.TrimSpace(strings.TrimPrefix(l, "└─")); f != "" {
				out = append(out, "", f)
			}
		case strings.HasPrefix(l, "│   "):
			out = append(out, "  "+strings.TrimPrefix(l, "│   "))
		case l == "│":
			out = append(out, "")
		default:
			out = append(out, l)
		}
	}

	return strings.Join(out, "\n") + "\n"
}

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

		if !strings.Contains(buf.String(), "Plan · "+spec.Name) {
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
	for _, want := range []string{`"LIT" = "literal-canary"`, `command "pass show x"`, "# needs approval", `"192.168.0.0/16",`, "# opens the local network", `"TOK" = {`, `env "TOK"`, `send_to = ["a.example.com"]`} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %q in:\n%s", want, out)
		}
	}

	if strings.Contains(out, "CANARY") {
		t.Error("a secret value is printed")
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
	got := unbox(b.String())

	for _, want := range []string{
		"# sandbox will be updated in-place", "  ~ sandbox {",
		`~ hash = "aaaaaaaaaaaa" -> "bbbbbbbbbbbb"   # start rebuilds it`,
		`~ allow_outbound = [`, `+ "a.new.com:443",`, `- "b.old.org:443",`,
		`~ "TOK" = {`, `~ from    = command "pass show v1" -> command "pass show v2"   # needs approval`, "# (1 unchanged attribute hidden)",
		"Plan: 0 to add, 1 to change, 0 to remove, 1 to build.",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %q in:\n%s", want, got)
		}
	}

	// An empty list says that there is no network, also when it was not empty.
	empty := &config.Spec{Name: "x"}
	empty.Toolset.MCP.Servers = map[string]config.MCPServer{"m": {Image: config.Image{Ref: "i"}}}

	b.Reset()
	PlanText(&b, plan.Diff(empty, spec("b.old.org:443", "x"), &lockfile.Lock{}, nil, ""), Pen(false), PlanOptions{})
	got = unbox(b.String())

	for _, want := range []string{
		"  + mcp \"m\" {", "+ allow_outbound = []   # no network\n      - allow_outbound = [\n          - \"b.old.org:443\",\n        ]",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %q in:\n%s", want, got)
		}
	}

	b.Reset()
	PlanText(&b, plan.Diff(spec("a.com", "x"), spec("a.com", "x"), &lockfile.Lock{}, nil, ""), Pen(false), PlanOptions{})
	if !strings.Contains(b.String(), "No changes") {
		t.Errorf("no change must say so:\n%s", b.String())
	}

	b.Reset()
	PlanText(&b, plan.Diff(spec("a.com", "x"), nil, &lockfile.Lock{}, nil, ""), Pen(false), PlanOptions{Approved: map[string]bool{"x": true}})
	if !strings.Contains(b.String(), "# sandbox will be created") || !strings.Contains(b.String(), "# approved") || strings.Contains(b.String(), "needs approval") {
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

// The Host MCP servers that no known sandbox wraps share one box, with their
// commands in a column and one hint for nono.
func TestSandboxWarningsBox(t *testing.T) {
	spec := &config.Spec{Name: "x"}
	spec.Toolset.MCP.Servers = map[string]config.MCPServer{
		"kubernetes": {Command: "mise exec github:containers/kubernetes-mcp-server@0.2.0 -- kubernetes-mcp-server"},
		"grafana":    {Command: "tsh mcp connect grafana-mcp"},
		"safe":       {Command: "nono run --silent -- tsh mcp connect safe"},
	}

	var b strings.Builder
	PlanText(&b, plan.Diff(spec, spec, &lockfile.Lock{}, nil, ""), Pen(false), PlanOptions{Approved: map[string]bool{}})

	expected := `No changes: x is as at the last start.

┌ 2 MCP servers run on the Host · unsandboxed
│   Your rights, Host files visible, network not filtered.
│
│     grafana     tsh mcp connect grafana-mcp
│     kubernetes  mise exec github:containers/kubernetes-mcp-server@0.2.0 -- kubernetes-mcp-server
│
│   → With nono: nono run --silent --allow-cwd -- <command>
│     (add needed --allow / --profile, and test)
└─
`
	if got := b.String(); got != expected {
		t.Errorf("got:\n%s\nwant:\n%s", got, expected)
	}
}

// The lists of the build are in image.build, as in the Boistefile.
func TestBuildListsAreInTheImage(t *testing.T) {
	spec := &config.Spec{Name: "x"}
	spec.Sandbox.Image.Dockerfile = &config.Dockerfile{Inline: "FROM alpine"}
	spec.Sandbox.Image.Build = &config.Build{
		Resources:     config.Resources{CPUs: 2, Memory: "4G"},
		AllowOutbound: []string{"a.example.com:443"},
		Secrets:       map[string]config.FromSource{"NPM": {From: config.Source{Env: "NPM_TOKEN"}}},
	}

	var buf bytes.Buffer
	PlanText(&buf, plan.Diff(spec, nil, &lockfile.Lock{}, nil, ""), Pen(false), PlanOptions{})

	want := `    + image          = {
        + source     = "dockerfile"
        + dockerfile = "inline"
        + build      = {
            + resources      = {
                + cpus   = 2
                + memory = "4G"
              }
            + allow_outbound = [
                + "a.example.com:443",
              ]
            + secrets        = {
                + "NPM" = env "NPM_TOKEN"
              }
          }
      }
`
	if got := strings.ReplaceAll(buf.String(), "│   ", ""); !strings.Contains(got, want) {
		t.Errorf("got:\n%s\nwant the image as:\n%s", got, want)
	}
}

// The plan names the file of the values that the Boistefile does not write, also
// when nothing changed.
func TestSharedFiles(t *testing.T) {
	spec := &config.Spec{Name: "x"}
	p := plan.Diff(spec, spec, &lockfile.Lock{}, nil, "")
	p.Shared = []config.SharedFile{{File: "../shared/net.cue", Fields: []string{"sandbox.env.TZ"}}}

	var b bytes.Buffer
	PlanText(&b, p, Pen(false), PlanOptions{})

	if got := b.String(); !strings.Contains(got, "│   ../shared/net.cue\n│     sandbox.env.TZ\n") {
		t.Errorf("got:\n%s", got)
	}
}

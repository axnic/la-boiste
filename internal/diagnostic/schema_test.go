package diagnostic

import (
	"os"
	"path/filepath"
	"testing"

	"la-boiste/internal/config"
)

// configuration writes a configuration file and checks it.
func configuration(t *testing.T, body string) (*config.Spec, []Check) {
	t.Helper()

	file := filepath.Join(t.TempDir(), "Boistefile.cue")
	if err := os.WriteFile(file, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}

	doc, err := config.Load(file)

	return Configuration(doc, err, file)
}

// checkNamed returns the check with a name, or fails the test.
func checkNamed(t *testing.T, checks []Check, name string) Check {
	t.Helper()

	for _, c := range checks {
		if c.Name == name {
			return c
		}
	}

	t.Fatalf("no check %q in %+v", name, checks)

	return Check{}
}

func TestConfigurationValid(t *testing.T) {
	spec, checks := configuration(t, "package lb\nname: \"x\"\nsandbox: image: from: \"i\"\n")
	if spec == nil || spec.Name != "x" || checks != nil {
		t.Errorf("spec = %+v, checks = %+v; want the spec and no check", spec, checks)
	}
}

// Every schema error is reported, in its check, with the line that is wrong.
func TestConfigurationSchema(t *testing.T) {
	spec, checks := configuration(t, "package lb\nname: \"x\"\nsandbox: {image: from: \"i\", allowOutbound: [\"a.example.com:99999\", 3]}\n")
	if spec != nil {
		t.Fatal("an invalid file has no spec")
	}

	network := checkNamed(t, checks, "Network")

	want := []Problem{
		{Path: []string{"sandbox", "allowOutbound"}, Leaf: "0", Line: `"a.example.com:99999",`, Message: invalidRule},
		{Path: []string{"sandbox", "allowOutbound"}, Leaf: "1", Line: "3,", Message: invalidRule},
	}
	if len(network.Problems) != len(want) {
		t.Fatalf("both rules must be reported: %+v", network.Problems)
	}

	for i, p := range network.Problems {
		w := want[i]
		if p.Leaf != w.Leaf || p.Line != w.Line || p.Message != w.Message || len(p.Path) != 2 || p.Path[0] != w.Path[0] || p.Path[1] != w.Path[1] {
			t.Errorf("problem %d = %+v; want %+v", i, p, w)
		}
	}

	for _, name := range []string{"Commands", "Host keys"} {
		if c := checkNamed(t, checks, name); c.Result() != Skipped {
			t.Errorf("%s = %+v; want skipped", name, c)
		}
	}

	if c := checkNamed(t, checks, "Volumes"); c.Result() != Passed {
		t.Errorf("Volumes = %+v; want passed", c)
	}
}

// A syntax error shows the line before, the wrong line and the line after.
func TestConfigurationSyntax(t *testing.T) {
	_, checks := configuration(t, "package lb\nname: \"x\"\nsandbox: {image: from: \"i\"\nfoo: [\n")
	c := checkNamed(t, checks, "Configuration")

	e := c.Excerpt
	if c.Result() != Failed || e == nil {
		t.Fatalf("Configuration = %+v; want a failure with an excerpt", c)
	}

	if e.File != "Boistefile.cue" || e.Line != 4 || e.First != 3 || len(e.Lines) != 3 || e.Lines[1] != "foo: [" {
		t.Errorf("excerpt = %+v", e)
	}

	if other := checkNamed(t, checks, "Other checks"); other.Result() != Skipped {
		t.Errorf("Other checks = %+v; want skipped", other)
	}
}

func TestShorten(t *testing.T) {
	long := "conflicting values 3 and {" + string(make([]byte, 100)) + "}"
	if got := shorten(long); got != "invalid value 3: it does not satisfy the schema" {
		t.Errorf("shorten(conflict) = %q", got)
	}

	if got := shorten("field not allowed"); got != "field not allowed" {
		t.Errorf("shorten(short) = %q", got)
	}
}

// A conflict on sandbox.image.from in a file that calls #use tells to pass
// #install: false; other image errors and files without #use have no tip.
func TestConfigurationImageTip(t *testing.T) {
	const use = "package lb\nimport \"la-boiste.dev/boiste\"\nname: \"x\"\nvolumes: claude: kind: \"dir\"\n" +
		"sandbox: (boiste.claude.#use & {#state: volumes.claude}).out\n"

	for _, tt := range []struct {
		name, body, want string
	}{
		{"use and reference", use + "sandbox: image: from: \"alpine:3.21\"\n", useImageTip},
		{"use and Dockerfile", use + "sandbox: image: from: dockerfile: inline: \"FROM alpine\"\n", useImageTip},
		{"use and other image error", use + "sandbox: image: foo: 1\n", ""},
		{"no use", "package lb\nname: \"x\"\nsandbox: image: from: 3\n", ""},
	} {
		t.Run(tt.name, func(t *testing.T) {
			_, checks := configuration(t, tt.body)

			image := checkNamed(t, checks, "Image")
			if image.Result() != Failed {
				t.Fatalf("Image = %+v; want a failure", image)
			}

			if image.Tip != tt.want {
				t.Errorf("tip = %q; want %q", image.Tip, tt.want)
			}
		})
	}
}

// An error in an MCP server is reported once, on the field at fault: never as
// a conflict of "transport" with the other transport.
func TestConfigurationMCPServer(t *testing.T) {
	const head = "package lb\nname: \"x\"\nsandbox: image: from: \"i\"\ntoolset: mcp: servers: fake: {\n\timage: from: \"a\"\n"

	for _, tt := range []struct {
		name, body, check string
		want              Problem
	}{
		{"bad rule, stdio", "\ttransport: \"stdio\"\n\tallowOutbound: [\"a.example.com:99999\"]\n}\n", "Network",
			Problem{Leaf: "0", Line: `"a.example.com:99999",`, Message: invalidRule}},
		{"bad rule, http", "\ttransport: \"streamable-http\"\n\tport: 80\n\tallowOutbound: [\"a.example.com:99999\"]\n}\n", "Network",
			Problem{Leaf: "0", Line: `"a.example.com:99999",`, Message: invalidRule}},
		{"port of stdio", "\ttransport: \"stdio\"\n\tport: 80\n}\n", "MCP servers",
			Problem{Leaf: "port", Line: "port: 80", Message: "field not allowed"}},
		{"no port", "\ttransport: \"streamable-http\"\n}\n", "MCP servers",
			Problem{Leaf: "port", Line: "port: {", Message: "field is required but not present"}},
		{"unknown transport", "\ttransport: \"http\"\n}\n", "MCP servers",
			Problem{Leaf: "transport", Line: `transport: "http"`, Message: `invalid value "http" (out of bound =~"^(stdio|streamable-http)$")`}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			_, checks := configuration(t, head+tt.body)

			var all []Problem
			for _, c := range checks {
				all = append(all, c.Problems...)
			}

			p := checkNamed(t, checks, tt.check).Problems
			if len(all) != 1 || len(p) != 1 || p[0].Leaf != tt.want.Leaf || p[0].Line != tt.want.Line || p[0].Message != tt.want.Message {
				t.Errorf("problems %+v; want only %+v in %s", all, tt.want, tt.check)
			}
		})
	}
}

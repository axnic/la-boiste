package diagnostic

import (
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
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
	spec, checks := configuration(t, "package lb\nname: \"x\"\nsandbox: {image: from: \"i\", allowOutbound: {\"a.example.com:99999\": true, \"b.example.com:0\": true}}\n")
	if spec != nil {
		t.Fatal("an invalid file has no spec")
	}

	network := checkNamed(t, checks, "Network")

	want := []Problem{
		{Path: []string{"sandbox", "allowOutbound"}, Leaf: `"a.example.com:99999"`, Line: `"a.example.com:99999"`, Message: invalidRule},
		{Path: []string{"sandbox", "allowOutbound"}, Leaf: `"b.example.com:0"`, Line: `"b.example.com:0"`, Message: invalidRule},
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

// The schema refuses IPv6 on purpose: an IPv6 rule says so, not "invalid rule".
func TestConfigurationIPv6Rule(t *testing.T) {
	_, checks := configuration(t, "package lb\nname: \"x\"\nsandbox: {image: from: \"i\", allowOutbound: {\"::1\": true, \"fe80::/10\": true, \"[::1]:443\": true, \"a.example.com:0\": true}}\n")
	network := checkNamed(t, checks, "Network")

	want := []string{ipv6Rule, ipv6Rule, ipv6Rule, invalidRule}
	if len(network.Problems) != len(want) {
		t.Fatalf("each rule must be reported: %+v", network.Problems)
	}

	for i, p := range network.Problems {
		if p.Message != want[i] {
			t.Errorf("problem %d = %+v; want %q", i, p, want[i])
		}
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
	const use = "package lb\nimport \"la-boiste.dev/boiste/agentic\"\nname: \"x\"\nvolumes: claude: kind: \"dir\"\n" +
		"sandbox: (agentic.claude.#use & {#state: volumes.claude}).out\n"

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

// dotfiles with tools gives one problem on tools that says the rule, and no
// #install: false tip: the image is managed, so it is not a conflict on from.
func TestConfigurationDotfilesAndTools(t *testing.T) {
	const body = "package lb\nimport \"la-boiste.dev/boiste/agentic\"\nname: \"x\"\nvolumes: claude: kind: \"dir\"\n" +
		"sandbox: (agentic.claude.#use & {#state: volumes.claude}).out\n" +
		"sandbox: image: from: mise: {dotfiles: repository: \"https://example.com/d\", tools: node: \"22\"}\n"

	_, checks := configuration(t, body)
	image := checkNamed(t, checks, "Image")

	want := Problem{
		Path:    []string{"sandbox", "image", "from", "mise"},
		Leaf:    "tools",
		Line:    "tools",
		Message: "dotfiles and tools cannot be set together: the tools come from the mise configuration of the dotfiles",
	}
	if len(image.Problems) != 1 || !reflect.DeepEqual(image.Problems[0], want) {
		t.Errorf("Image problems = %+v; want only %+v", image.Problems, want)
	}

	if image.Tip != "" {
		t.Errorf("tip = %q; want none", image.Tip)
	}

	if c := checkNamed(t, checks, "Configuration"); len(c.Problems) > 0 {
		t.Errorf("Configuration problems = %+v; want none", c.Problems)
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
		{"bad rule, stdio", "\ttransport: \"stdio\"\n\tallowOutbound: {\"a.example.com:99999\": true}\n}\n", "Network",
			Problem{Leaf: `"a.example.com:99999"`, Line: `"a.example.com:99999"`, Message: invalidRule}},
		{"bad rule, http", "\ttransport: \"streamable-http\"\n\tport: 80\n\tallowOutbound: {\"a.example.com:99999\": true}\n}\n", "Network",
			Problem{Leaf: `"a.example.com:99999"`, Line: `"a.example.com:99999"`, Message: invalidRule}},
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

// A rule across fields of the schema (an error() in a hidden field) fails its
// check, on the field that the rule is about, with the message of the rule.
func TestConfigurationRulesAcrossFields(t *testing.T) {
	const head = "package lb\nname: \"x\"\n"

	for _, tt := range []struct {
		name, body, check string
		want              Problem
	}{
		{"sendTo not open", "sandbox: {image: from: \"i\", allowOutbound: {\"github.com:443\": true}, " +
			"secrets: T: {from: env: \"T\", sendTo: {\"api.github.com\": true}}}\n", "Secrets",
			Problem{Path: []string{"sandbox"}, Leaf: "secrets", Line: "secrets",
				Message: "a sendTo host must also be open in allowOutbound: no rule opens api.github.com"}},
		{"sendTo of an MCP server", "sandbox: image: from: \"i\"\ntoolset: mcp: servers: s: {transport: \"stdio\", image: from: \"i\", " +
			"secrets: T: {from: env: \"T\", sendTo: {\"db.example.com\": true}}}\n", "Secrets",
			Problem{Path: []string{"toolset", "mcp", "servers", "s"}, Leaf: "secrets", Line: "secrets",
				Message: "a sendTo host must also be open in allowOutbound: no rule opens db.example.com"}},
		{"env and secret", "sandbox: {image: from: \"i\", allowOutbound: {\"a.example.com\": true}, env: T: \"v\", " +
			"secrets: T: {from: env: \"T\", sendTo: {\"a.example.com\": true}}}\n", "Secrets",
			Problem{Path: []string{"sandbox"}, Leaf: "secrets", Line: "secrets",
				Message: "a name is in env or in secrets, not in both: T"}},
		{"undeclared volume", "sandbox: {image: from: \"i\", mounts: \"/a\": {kind: \"dir\", name: \"nope\"}}\n", "Volumes",
			Problem{Path: []string{}, Leaf: "volumes", Line: "volumes", Message: "a mounted volume must be declared in volumes: nope"}},
		{"disk mounted twice", "volumes: d: {kind: \"disk\", size: \"1G\"}\n" +
			"sandbox: {image: from: \"i\", mounts: {\"/a\": volumes.d, \"/b\": volumes.d}}\n", "Volumes",
			Problem{Path: []string{}, Leaf: "volumes", Line: "volumes", Message: "a disk volume can be mounted one time only: d"}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			spec, checks := configuration(t, head+tt.body)
			if spec != nil {
				t.Fatal("an invalid file has no spec")
			}

			var all []Problem
			for _, c := range checks {
				all = append(all, c.Problems...)
			}

			p := checkNamed(t, checks, tt.check).Problems
			if len(all) != 1 || len(p) != 1 || !reflect.DeepEqual(p[0], tt.want) {
				t.Errorf("problems = %+v; want only %+v in %s", all, tt.want, tt.check)
			}
		})
	}
}

func TestFriendlyMessageImage(t *testing.T) {
	long := strings.Repeat("x", 50)

	if got := friendlyMessage("Image", "from", long, `"app:<version>"`); got != invalidImage {
		t.Errorf("got %q", got)
	}

	if got := friendlyMessage("Image", "from", "short", `"app"`); got != "short" {
		t.Errorf("short message changed: %q", got)
	}
}

// The old list form of a field that is a set now gets a hint, and a secret
// with no "sendTo" domain is refused.
func TestConfigurationSets(t *testing.T) {
	for _, tt := range []struct{ name, src, check, want string }{
		{"old list", "sandbox: {image: from: \"i\", allowOutbound: [\"a.example.com\"]}\n", "Network", listToSet},
		{"old list of packages", "sandbox: image: from: mise: packages: [\"jq\"]\n", "Image", listToSet},
		{"empty sendTo", "sandbox: {image: from: \"i\", secrets: T: {from: env: \"T\", sendTo: {}}}\n", "Secrets", "sendTo needs at least one domain"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			spec, checks := configuration(t, "package lb\nname: \"x\"\n"+tt.src)
			if spec != nil {
				t.Fatal("an invalid file has no spec")
			}

			var got []string
			for _, p := range checkNamed(t, checks, tt.check).Problems {
				got = append(got, p.Message)
			}

			if !slices.Contains(got, tt.want) {
				t.Errorf("messages %q; want one %q", got, tt.want)
			}
		})
	}
}

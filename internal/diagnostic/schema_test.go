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

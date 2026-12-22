package render

import (
	"bytes"
	"strings"
	"testing"

	"la-boiste/internal/plan"
)

// The message shows the changes, one ID per thing and the command to run; for
// an agent it says to ask the user.
func TestNeedsValidation(t *testing.T) {
	sandbox := plan.Owner{Type: plan.ResourceSandbox}
	v := Validation{
		Plan: plan.Plan{Name: "x", Entries: []plan.Entry{{
			Owner: sandbox, Section: plan.SectionNetwork, Attr: "allow_outbound", Shape: plan.ShapeList, Key: "a.com:443", Mark: plan.Added,
		}}},
		Items: []Pending{
			{Kind: "command", What: "fnox get X", ID: "aaaaaaaaaaaaaaaa"},
			{Kind: "build", What: "sandbox (not built yet)", ID: "bbbbbbbbbbbbbbbb"},
		},
		Command:  "start",
		Deferred: true,
	}

	for _, agent := range []bool{false, true} {
		var out bytes.Buffer
		NeedsValidation(&out, Pen(false), v, agent)

		s := out.String()
		for _, want := range []string{
			`+ "a.com:443"`,
			"  aaaaaaaaaaaaaaaa  command fnox get X\n",
			"  bbbbbbbbbbbbbbbb  build   sandbox (not built yet)\n",
			"la-boiste start --allow-aaaaaaaaaaaaaaaa --allow-bbbbbbbbbbbbbbbb\n",
			"next run, once these commands are validated",
		} {
			if !strings.Contains(s, want) {
				t.Errorf("agent=%v: missing %q in:\n%s", agent, want, s)
			}
		}

		if agent != strings.HasPrefix(s, "ASK THE USER") || strings.HasPrefix(s, "\n\n") {
			t.Errorf("agent=%v: title:\n%s", agent, s)
		}
	}
}

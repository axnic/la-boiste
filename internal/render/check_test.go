package render

import (
	"bytes"
	"strings"
	"testing"

	"la-boiste/internal/diagnostic"
)

// Problems that share objects share their lines; a list index opens a list.
func TestProblemLines(t *testing.T) {
	problems := []diagnostic.Problem{
		{Path: []string{"sandbox", "allowOutbound"}, Leaf: "0", Line: `"a.example.com:99999",`, Message: "invalid rule"},
		{Path: []string{"sandbox", "allowOutbound"}, Leaf: "1", Line: "3,", Message: "invalid rule"},
		{Path: []string{"sandbox", "mounts"}, Line: `"/k" = host file k`, Message: "the file does not exist"},
	}

	want := strings.Join([]string{
		"      sandbox {",
		"          allowOutbound = [",
		`  ✗           "a.example.com:99999",   # invalid rule`,
		"  ✗           3,   # invalid rule",
		"          ]",
		"          mounts = {",
		`  ✗           "/k" = host file k   # the file does not exist`,
		"          }",
		"      }",
	}, "\n")
	if got := strings.Join(problemLines(Pen(false), problems), "\n"); got != want {
		t.Errorf("got\n%s\nwant\n%s", got, want)
	}
}

func TestCheck(t *testing.T) {
	report := diagnostic.Report{Checks: []diagnostic.Check{
		{
			Name:    "Configuration",
			Status:  diagnostic.Failed,
			Detail:  "the file does not parse",
			Excerpt: &diagnostic.Excerpt{File: "B.cue", Line: 2, Col: 5, Message: "bad", First: 1, Lines: []string{"a", "b"}},
		},
		{Name: "Secrets", Status: diagnostic.Passed, Detail: "1 source: 1 variable", Warnings: []string{"the variable X is not set"}},
		{Name: "Image", Status: diagnostic.Passed, Problems: []diagnostic.Problem{{Path: []string{"sandbox"}, Line: "l", Message: "m"}}, Tip: "pass t."},
		{Name: "Other checks", Status: diagnostic.Skipped, Detail: "needs a valid configuration"},
	}}

	var out bytes.Buffer
	Check(&Terminal{Out: &out}, "x", "B.cue", report)

	want := `Checking x  B.cue

  ✗ Configuration  the file does not parse
      B.cue:2:5
      1 |  a
  ✗   2 |  b   # bad
  ! Secrets        1 source: 1 variable
      the variable X is not set
  ✗ Image          1 error
      sandbox {
  ✗       l   # m
      }
      Tip: pass t.

  – Other checks   needs a valid configuration

Result: 0 passed, 2 failed, 1 warning, 1 skipped (2 errors). Nothing was started.
Fix the lines marked ✗ and run la-boiste check again.
`
	if out.String() != want {
		t.Errorf("got\n%s\nwant\n%s", out.String(), want)
	}
}

func TestCheckReady(t *testing.T) {
	for _, tt := range []struct {
		name   string
		checks []diagnostic.Check
		want   string
	}{
		{"all passed", []diagnostic.Check{{Name: "Host", Status: diagnostic.Passed}}, "Result: 1 passed. x is ready: la-boiste start\n"},
		{"a warning", []diagnostic.Check{{Name: "Host", Status: diagnostic.Warning}}, "Result: 0 passed, 1 warning. x can start.\n"},
		{"a rule that does not work", []diagnostic.Check{{Name: "Network", Status: diagnostic.Passed, Warnings: []string{"w"}, DeadRules: 1}}, "Result: 0 passed, 1 warning. x can start, 1 rule does not work.\n"},
		{"rules that do not work", []diagnostic.Check{{Name: "Network", Status: diagnostic.Passed, Warnings: []string{"w", "v"}, DeadRules: 2}}, "Result: 0 passed, 1 warning. x can start, 2 rules do not work.\n"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			var out bytes.Buffer
			Check(&Terminal{Out: &out}, "x", "B.cue", diagnostic.Report{Checks: tt.checks})

			if !strings.HasSuffix(out.String(), "\n\n"+tt.want) {
				t.Errorf("got\n%s\nwant the end\n%s", out.String(), tt.want)
			}
		})
	}
}

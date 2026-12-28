package onboarding

import (
	"slices"
	"testing"
)

func TestAnswerLists(t *testing.T) {
	t.Parallel()

	for _, tt := range []struct {
		name    string
		args    []string
		refused bool
		others  []string // the languages and the Git hosts that the library does not have
	}{
		{name: "none with a git host", args: []string{"git-provider=github, none"}, refused: true},
		{name: "none with a language", args: []string{"lang=none,go"}, refused: true},
		{name: "none as an agent", args: []string{"agent=none"}, refused: true},
		{name: "none with a server", args: []string{"mcp=time, none"}, refused: true},
		{name: "one unknown git host two times", args: []string{"git-provider=gitea, gitea"}, others: []string{"gitea"}},
		{name: "one unknown language two times", args: []string{"lang=gleam,gleam"}, others: []string{"gleam"}},
		{name: "one folder two times", args: []string{"lang=gleam", "install=apk:gleam,state:.g,state:.g"}, others: []string{"gleam"}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			o, _, err := parseAnswers(Host{}, tt.args)
			if (err != nil) != tt.refused {
				t.Fatalf("parseAnswers(%q): error %v, want refused %t", tt.args, err, tt.refused)
			}

			if err == nil && !slices.Equal(slices.Concat(o.others, o.otherForges), tt.others) {
				t.Errorf("parseAnswers(%q): others %q and %q, want %q", tt.args, o.others, o.otherForges, tt.others)
			}
		})
	}
}

package cli

import (
	"bytes"
	"errors"
	"strings"
	"testing"

	"la-boiste/internal/render"
)

type fakeItem struct {
	Name   string `json:"name"`
	Status string `json:"status"`
}

func fakeName(it fakeItem) string { return it.Name }

func TestListingLs(t *testing.T) {
	l := listing[fakeItem]{
		name:  fakeName,
		json:  func(u *render.Terminal, items []fakeItem) error { return u.JSON(items) },
		table: func(u *render.Terminal, items []fakeItem) { u.Info("table of " + items[0].Name) },
	}
	items := []fakeItem{{"a", "in use"}, {"b", "orphan"}}

	tests := []struct {
		name     string
		items    []fakeItem
		format   string
		quiet    bool
		expected string
	}{
		{"quiet", items, "human", true, "a\nb\n"},
		{"json", items, "json", false, "[\n  {\n    \"name\": \"a\",\n    \"status\": \"in use\"\n  },\n  {\n    \"name\": \"b\",\n    \"status\": \"orphan\"\n  }\n]\n"},
		{"json of nothing", nil, "json", false, "[]\n"},
		{"table", items, "human", false, "table of a\n"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var out bytes.Buffer
			if err := l.ls(render.New(&out, &out, "never"), tt.items, tt.format, tt.quiet); err != nil || out.String() != tt.expected {
				t.Errorf("ls = %q, %v, want %q", out.String(), err, tt.expected)
			}
		})
	}
}

func TestNamed(t *testing.T) {
	items := []fakeItem{{"alpha", "x"}, {"beta", "x"}, {"alpha", "y"}}
	match := func(it fakeItem, n string) bool { return it.Name == n }

	got, err := named(items, []string{"beta", "alpha"}, fakeName, "thing", "no thing named '%s'", match)
	if err != nil || len(got) != 3 || got[0].Name != "beta" || got[1].Status != "x" || got[2].Status != "y" {
		t.Errorf("named = %v, %v: every match, in the order of the names", got, err)
	}

	tests := []struct {
		name string
		word string
		tip  string
	}{
		{"similar name", "alpah", "a similar thing exists: 'alpha'"},
		{"nothing similar", "zzz", "la-boiste thing ls shows them"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := named(items[:2], []string{tt.word}, fakeName, "thing", "no thing named '%s'", match)

			cliErr, ok := errors.AsType[*render.Error](err)
			if !ok || cliErr.Msg != "no thing named '"+tt.word+"'" || cliErr.Tip != tt.tip || cliErr.Code != 1 {
				t.Errorf("named(%s) = %#v", tt.word, err)
			}
		})
	}
}

func TestRemoveAll(t *testing.T) {
	items := []fakeItem{{"a", ""}, {"bad", ""}, {"c", ""}}

	remove := func(removed *[]string) func(fakeItem) (int64, string, error) {
		return func(it fakeItem) (int64, string, error) {
			if it.Name == "bad" {
				return 0, "", errors.New("busy")
			}

			*removed = append(*removed, it.Name)

			return 1024, "1.0 KiB", nil
		}
	}

	tests := []struct {
		name       string
		stopOnFail bool
		removed    string
		total      bool
	}{
		{"go on after a failure", false, "a,c", true},
		{"stop at the first failure", true, "a", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var (
				out     bytes.Buffer
				removed []string
			)

			err := removeAll(render.New(&out, &out, "never"), "Thing", items, fakeName, tt.stopOnFail, remove(&removed))
			if _, ok := errors.AsType[silentError](err); !ok {
				t.Errorf("err = %v, want a silent error: the step shows the failure", err)
			}

			if strings.Join(removed, ",") != tt.removed || !strings.Contains(out.String(), "✗ Thing    bad") {
				t.Errorf("removed %v, output:\n%s", removed, out.String())
			}

			if strings.Contains(out.String(), "Total reclaimed space: 2.0 KiB") != tt.total {
				t.Errorf("total shown %v, output:\n%s", !tt.total, out.String())
			}
		})
	}
}

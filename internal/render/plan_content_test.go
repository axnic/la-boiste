package render

import (
	"strings"
	"testing"

	"la-boiste/internal/config"
	"la-boiste/internal/config/lockfile"
	"la-boiste/internal/plan"
)

func filesSpec(files map[string]config.GuestFile) *config.Spec {
	s := &config.Spec{Name: "x"}
	s.Sandbox.Files = files

	return s
}

func TestPlanContent(t *testing.T) {
	t.Parallel()

	secret := config.GuestFile{
		Content: "token={{key}}\nplain=1\n", Mode: "0600",
		Values: map[string]config.Value{"key": {From: &config.Source{Env: "TOKEN_VALUE_NAME"}}, "lit": {Literal: "s3cr3t-literal"}},
	}
	one := func(f config.GuestFile) *config.Spec { return filesSpec(map[string]config.GuestFile{"/etc/a": f}) }

	tests := []struct {
		name     string
		now, old *config.Spec
		all      bool
		want     []string
		not      []string
	}{
		{"new file", one(config.GuestFile{Content: "a\nb\n", Mode: "0644"}), nil, false,
			[]string{"+ a\n", "+ b\n"}, nil},
		{"changed file", one(config.GuestFile{Content: "a\nc\n", Mode: "0644"}), one(config.GuestFile{Content: "a\nb\n", Mode: "0644"}), false,
			[]string{"- b\n", "+ c\n"}, nil},
		{"only the mode", one(config.GuestFile{Content: "a\n", Mode: "0600"}), one(config.GuestFile{Content: "a\n", Mode: "0644"}), false,
			nil, []string{"+ a", "- a"}},
		{"unchanged", one(config.GuestFile{Content: "a\n", Mode: "0644"}), one(config.GuestFile{Content: "a\n", Mode: "0644"}), false,
			nil, []string{"a\n"}},
		{"unchanged with all", one(config.GuestFile{Content: "secret-free\n", Mode: "0644"}), one(config.GuestFile{Content: "secret-free\n", Mode: "0644"}), true,
			[]string{"secret-free\n"}, nil},
		{"binary", one(config.GuestFile{Content: "a\x00b", Mode: "0644"}), nil, false,
			[]string{"# binary content, 3 bytes: not shown"}, []string{"\x00"}},
		{"gone file", filesSpec(nil), one(config.GuestFile{Content: "gone-text\n", Mode: "0644"}), false,
			nil, []string{"gone-text"}},
		{"secret stays a reference", one(secret), nil, false,
			[]string{"+ token={{key}}\n", "+ plain=1\n", `env "TOKEN_VALUE_NAME"`}, []string{"s3cr3t-literal"}},
		{"empty new content", one(config.GuestFile{Content: "", Mode: "0644"}), nil, false,
			[]string{"# empty content"}, []string{"unchanged line"}},
		{"content emptied", one(config.GuestFile{Content: "", Mode: "0644"}), one(config.GuestFile{Content: "a\n", Mode: "0644"}), false,
			[]string{"- a\n", "# empty content"}, []string{"unchanged line"}},
		{"crlf shown", one(config.GuestFile{Content: "a\r\nb\r\n", Mode: "0644"}), one(config.GuestFile{Content: "a\nb\n", Mode: "0644"}), false,
			[]string{"- a\n", "+ a\\r\n", "+ b\\r\n"}, []string{"u{d}"}},
		{"escapes", one(config.GuestFile{Content: "a\x1b]0;x\x07b\u202eb\n", Mode: "0644"}), nil, false,
			[]string{`+ a\u{1b}]0;x\u{7}b\u{202e}b`}, []string{"\x1b", "\u202e"}},
		{"no newline at the end", one(config.GuestFile{Content: "a", Mode: "0644"}), nil, false,
			[]string{"+ a\n", "# no newline at the end of the file"}, nil},
		{"newline added at the end", one(config.GuestFile{Content: "a\n", Mode: "0644"}), one(config.GuestFile{Content: "a", Mode: "0644"}), false,
			[]string{"# a newline is added at the end of the file"}, nil},
		{"newline removed at the end", one(config.GuestFile{Content: "a", Mode: "0644"}), one(config.GuestFile{Content: "a\n", Mode: "0644"}), false,
			[]string{"# the newline at the end of the file is removed"}, nil},
		{"text to binary", one(config.GuestFile{Content: "a\x00", Mode: "0644"}), one(config.GuestFile{Content: "a\n", Mode: "0644"}), false,
			[]string{"# was a text, now binary content, 2 bytes: not shown"}, []string{"- a"}},
		{"binary to text", one(config.GuestFile{Content: "a\n", Mode: "0644"}), one(config.GuestFile{Content: "a\x00", Mode: "0644"}), false,
			[]string{"# was binary content, 2 bytes", "+ a\n"}, nil},
		{"binary, only the mode", one(config.GuestFile{Content: "a\x00", Mode: "0600"}), one(config.GuestFile{Content: "a\x00", Mode: "0644"}), false,
			nil, []string{"binary"}},
		{"binary changed", one(config.GuestFile{Content: "b\x00", Mode: "0644"}), one(config.GuestFile{Content: "a\x00", Mode: "0644"}), false,
			[]string{"# binary content, 2 bytes: not shown"}, []string{"was a text"}},
		{"all on a changed file", one(config.GuestFile{Content: "1\n2\n3\n4\n5\n6\n7\n8\n9\nX\n", Mode: "0644"}), one(config.GuestFile{Content: "1\n2\n3\n4\n5\n6\n7\n8\n9\n10\n", Mode: "0644"}), true,
			[]string{"  1\n", "- 10\n", "+ X\n"}, []string{"unchanged line"}},
		{"folded without all", one(config.GuestFile{Content: "1\n2\n3\n4\n5\n6\n7\n8\n9\nX\n", Mode: "0644"}), one(config.GuestFile{Content: "1\n2\n3\n4\n5\n6\n7\n8\n9\n10\n", Mode: "0644"}), false,
			[]string{"# (6 unchanged line(s) hidden)", "- 10\n"}, []string{"  1\n"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			var b strings.Builder
			PlanText(&b, plan.Diff(tt.now, tt.old, &lockfile.Lock{}, nil, ""), false, PlanOptions{All: tt.all})

			got := unbox(b.String())
			for _, w := range tt.want {
				if !strings.Contains(got, w) {
					t.Errorf("missing %q in\n%s", w, got)
				}
			}

			for _, n := range tt.not {
				if strings.Contains(got, n) {
					t.Errorf("unexpected %q in\n%s", n, got)
				}
			}
		})
	}
}

// The no-terminal message shows the same text, and the previous text comes from
// the old spec.
func TestNeedsValidationContent(t *testing.T) {
	t.Parallel()

	file := func(c string) *config.Spec {
		return filesSpec(map[string]config.GuestFile{"/etc/a": {Content: c, Mode: "0644"}})
	}

	var b strings.Builder

	NeedsValidation(&b, false, Validation{
		Plan:    plan.Diff(file("keep\nnew\n"), file("keep\nold\n"), &lockfile.Lock{}, nil, ""),
		Items:   []Pending{{ID: "abc", Kind: "change", What: "values"}},
		Command: "start",
	}, false)

	got := unbox(b.String())
	for _, w := range []string{"- old\n", "+ new\n"} {
		if !strings.Contains(got, w) {
			t.Errorf("missing %q in\n%s", w, got)
		}
	}

	if strings.Contains(b.String(), "\x1b[") {
		t.Errorf("escape code without a terminal:\n%s", b.String())
	}
}

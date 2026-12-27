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

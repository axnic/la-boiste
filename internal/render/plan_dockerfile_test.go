package render

import (
	"strings"
	"testing"

	"la-boiste/internal/config"
	"la-boiste/internal/config/lockfile"
	"la-boiste/internal/plan"
)

const testDockerfile = `FROM alpine:3
# one
# two
# three
# four
RUN apk add --no-cache \
    git \
    zsh
COPY <<'EOF' /etc/motd
RUN is not an instruction here
EOF
ENV A="b" B=$HOME
`

// dockerfilePlan is the text of a plan whose image has these inputs.
func dockerfilePlan(img plan.ImageHash, pen Pen, all bool) string {
	s := &config.Spec{Name: "x"}
	s.Sandbox.Image.Dockerfile = &config.Dockerfile{Inline: img.Dockerfile}

	var b strings.Builder
	PlanText(&b, plan.Diff(s, s, &lockfile.Lock{}, map[string]plan.ImageHash{"sandbox": img}, ""), pen, PlanOptions{All: all})

	if pen {
		return b.String()
	}

	return unbox(b.String())
}

func TestPlanDockerfile(t *testing.T) {
	t.Parallel()

	edited := strings.Replace(testDockerfile, "    git \\\n", "    git \\\n    jq \\\n", 1)
	last := strings.Replace(testDockerfile, `ENV A="b"`, `ENV A="c"`, 1)

	tests := []struct {
		name string
		img  plan.ImageHash
		all  bool
		want []string
		not  []string
	}{
		{"one line added", plan.ImageHash{Now: "b", Built: "a", Dockerfile: edited, BuiltDockerfile: testDockerfile}, false,
			[]string{"          ~ Dockerfile {\n                # (4 unchanged line(s) hidden)\n                # four\n                RUN apk add --no-cache \\\n                    git \\\n              +     jq \\\n                    zsh\n                COPY <<'EOF' /etc/motd\n                RUN is not an instruction here\n                # (2 unchanged line(s) hidden)\n            }\n"},
			[]string{"build context", "FROM"}},
		{"the last line changed", plan.ImageHash{Now: "b", Built: "a", Dockerfile: last, BuiltDockerfile: testDockerfile}, false,
			[]string{"  - ENV A=\"b\" B=$HOME\n", "  + ENV A=\"c\" B=$HOME\n"}, []string{"FROM"}},
		{"context only", plan.ImageHash{Now: "b", Built: "a", Dockerfile: edited, BuiltDockerfile: edited, ContextChanged: true}, false,
			[]string{"~ the build context changed\n"}, []string{"Dockerfile {"}},
		{"all", plan.ImageHash{Now: "b", Built: "a", Dockerfile: edited, BuiltDockerfile: testDockerfile}, true,
			[]string{"FROM alpine:3\n", "+     jq \\\n", "ENV A="}, []string{"line(s) hidden"}},
		{"not built", plan.ImageHash{Now: "b", Dockerfile: edited}, false, []string{"# Dockerfile: 13 lines, la-boiste plan --all shows it"}, []string{"FROM", "is not known"}},
		{"no record", plan.ImageHash{Now: "b", Built: "a", Dockerfile: edited}, false, []string{"(the one of the last build is not known)"}, []string{"FROM"}},
		{"up to date", plan.ImageHash{Now: "a", Built: "a", Dockerfile: edited, BuiltDockerfile: edited}, false, []string{"No changes"}, []string{"Dockerfile"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got := dockerfilePlan(tt.img, false, tt.all)
			for _, w := range tt.want {
				if !strings.Contains(got, w) {
					t.Errorf("no %q in:\n%s", w, got)
				}
			}

			for _, n := range tt.not {
				if strings.Contains(got, n) {
					t.Errorf("%q in:\n%s", n, got)
				}
			}
		})
	}
}

// The user validates the text: a Dockerfile cannot hide a line with a control
// character, and the text of a heredoc has no colour of an instruction.
func TestPlanDockerfileColours(t *testing.T) {
	t.Parallel()

	now := testDockerfile + "RUN evil \x1b[2K\r\u202e ok\n"

	got := dockerfilePlan(plan.ImageHash{Now: "b", Built: "a", Dockerfile: now, BuiltDockerfile: testDockerfile}, true, true)
	for _, want := range []string{`\u{1b}[2K\u{d}\u{202e}`, "\x1b[1;34mFROM \x1b[0m", "\x1b[33m\"b\"\x1b[0m", "\x1b[36m$HOME\x1b[0m"} {
		if !strings.Contains(got, want) {
			t.Errorf("no %q in:\n%q", want, got)
		}
	}

	for _, no := range []string{"\r", "\u202e", "\x1b[2K", "\x1b[1;34mRUN \x1b[0mis not"} {
		if strings.Contains(got, no) {
			t.Errorf("%q in:\n%q", no, got)
		}
	}
}

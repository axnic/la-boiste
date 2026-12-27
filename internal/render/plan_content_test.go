package render

import (
	"regexp"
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
		{"folded without all", one(config.GuestFile{Content: "1\n2\n3\n4\n5\n6\n7\n8\n9\nX\n", Mode: "0644"}), one(config.GuestFile{Content: "1\n2\n3\n4\n5\n6\n7\n8\n9\n10\n", Mode: "0644"}), false,
			[]string{"# (6 unchanged line(s) hidden)", "- 10\n", "+ X\n"}, []string{"  1\n"}},
		{"all on a changed file", one(config.GuestFile{Content: "1\n2\n3\n4\n5\n6\n7\n8\n9\nX\n", Mode: "0644"}), one(config.GuestFile{Content: "1\n2\n3\n4\n5\n6\n7\n8\n9\n10\n", Mode: "0644"}), true,
			[]string{"  1\n", "- 10\n", "+ X\n"}, []string{"unchanged line"}},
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

// The no-terminal message shows the lines that changed, and the previous text
// comes from the old spec.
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

func TestPlanContentBlock(t *testing.T) {
	t.Parallel()

	s := filesSpec(map[string]config.GuestFile{"/etc/gitconfig": {Content: "# c\n[user]\n\tname = \"A\"\n", Mode: "0644"}})
	p := plan.Diff(s, nil, &lockfile.Lock{}, nil, "")

	// A new file shows its lines, with or without All: a heredoc closed by the hash.
	var b strings.Builder
	PlanText(&b, p, false, PlanOptions{})

	m := regexp.MustCompile(`\+ content = <<([0-9a-f]{12})`).FindStringSubmatch(unbox(b.String()))
	if m == nil {
		t.Fatalf("want a heredoc in\n%s", unbox(b.String()))
	}

	hash := m[1]

	want := "              + content = <<" + hash + "\n" +
		"                  + # c\n" +
		"                  + [user]\n" +
		"                  +     name = \"A\"\n" +
		"                " + hash + "\n"
	if got := unbox(b.String()); !strings.Contains(got, want) {
		t.Errorf("want the heredoc\n%s\nin\n%s", want, got)
	}
}

func TestHighlightFile(t *testing.T) {
	t.Parallel()

	pw := &planWriter{pen: true}

	tests := []struct {
		name, file, text string
		want             string // a piece of the first line
	}{
		{"toml comment", "/etc/a.toml", "# c\nk = 1\n", pw.pen.Dim("# c")},
		{"toml string", "/etc/a.toml", "k = \"v\"\n", pw.pen.Caution(`"v"`)},
		{"shell comment", "/home/agent/.bashrc", "# c\n", pw.pen.Dim("# c")},
		{"a string on many lines", "/etc/a.sh", "x='a\nb'\n", pw.pen.Caution("b'")},
	}

	for _, tt := range tests {
		segs := pw.fileSegments(tt.file, tt.text)
		if segs == nil {
			t.Fatalf("%s: no lexer", tt.name)
		}

		var all []string
		for _, line := range segs {
			all = append(all, pw.highlightFile(diffLine{mark: plan.Added, text: ""}, line))
		}

		if got := strings.Join(all, "\n"); !strings.Contains(got, tt.want) {
			t.Errorf("%s: got %q, want %q in it", tt.name, got, tt.want)
		}
	}

	if got := pw.highlightFile(diffLine{mark: plan.Removed, text: "[user]"}, nil); got != pw.pen.Bad("[user]") {
		t.Errorf("removed: got %q", got)
	}

	if (&planWriter{pen: false}).fileSegments("/etc/a.toml", "k = 1\n") != nil || pw.fileSegments("/etc/x.unknownext", "k") != nil {
		t.Error("no colours without a pen or a lexer")
	}
}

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
		{"one line added", plan.ImageHash{Now: "b", Built: "a", Dockerfile: edited, BuiltDockerfile: testDockerfile}, true,
			[]string{"~ hash       = <<b", "                COPY <<'EOF' /etc/motd\n", "              +     jq \\\n", "                    zsh\n", "\n            b\n"},
			[]string{"build context", "line(s) hidden"}},
		{"without all: the lines that changed", plan.ImageHash{Now: "b", Built: "a", Dockerfile: edited, BuiltDockerfile: testDockerfile}, false,
			[]string{"~ hash = <<b", "# (4 unchanged line(s) hidden)", "+     jq \\\n"}, []string{"FROM"}},
		{"the last line changed", plan.ImageHash{Now: "b", Built: "a", Dockerfile: last, BuiltDockerfile: testDockerfile}, true,
			[]string{"  - ENV A=\"b\" B=$HOME\n", "  + ENV A=\"c\" B=$HOME\n"}, nil},
		{"context only", plan.ImageHash{Now: "b", Built: "a", Dockerfile: edited, BuiltDockerfile: edited, ContextChanged: true}, false,
			[]string{"~ the build context changed\n"}, []string{"FROM"}},
		{"not built: no line is marked", plan.ImageHash{Now: "b", Dockerfile: edited}, true,
			[]string{"FROM alpine:3\n", "<<b"}, []string{"+ FROM", "+     jq"}},
		{"no record: no line is marked", plan.ImageHash{Now: "b", Built: "a", Dockerfile: edited}, true,
			[]string{"FROM alpine:3\n"}, []string{"+     jq", "- "}},
		{"not built, without all: the hash only", plan.ImageHash{Now: "b", Dockerfile: edited}, false, []string{`+ hash = "b"`}, []string{"FROM", "<<"}},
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
// character. The lexer may drop or change such characters: the text is then
// written with no colours, all of it.
func TestPlanDockerfileHidden(t *testing.T) {
	t.Parallel()

	now := testDockerfile + "RUN evil \x1b[2K\r\u202e ok\n"

	got := dockerfilePlan(plan.ImageHash{Now: "b", Built: "a", Dockerfile: now, BuiltDockerfile: testDockerfile}, true, true)
	if want := `\u{1b}[2K\u{d}\u{202e} ok`; !strings.Contains(got, want) {
		t.Errorf("no %q in:\n%q", want, got)
	}

	for _, no := range []string{"\r", "\u202e", "\x1b[2K"} {
		if strings.Contains(got, no) {
			t.Errorf("%q in:\n%q", no, got)
		}
	}
}

// The lexer of Chroma colours a Dockerfile with the colours of the Pen.
func TestPlanDockerfileColours(t *testing.T) {
	t.Parallel()

	now := strings.Replace(testDockerfile, `ENV A="b"`, `ENV A="c"`, 1)

	got := dockerfilePlan(plan.ImageHash{Now: "b", Built: "a", Dockerfile: now, BuiltDockerfile: testDockerfile}, true, true)
	for _, want := range []string{"\x1b[1;34mFROM\x1b[0m", "\x1b[33m\"c\"\x1b[0m", "\x1b[2m# one\x1b[0m"} {
		if !strings.Contains(got, want) {
			t.Errorf("no %q in:\n%q", want, got)
		}
	}
}

func TestFileSegmentsCRLF(t *testing.T) {
	t.Parallel()

	pw := &planWriter{pen: true}

	segs := pw.fileSegments("/etc/a.toml", "# c\r\nk = 1\r\n")
	if segs == nil || len(segs[0]) != 2 || segs[0][1].text != "\r" {
		t.Fatalf("CR not put back: %v", segs)
	}
}

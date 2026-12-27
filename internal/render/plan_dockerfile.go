package render

import (
	"fmt"
	"regexp"
	"strings"
	"unicode"

	"github.com/rogpeppe/go-internal/diff"

	"la-boiste/internal/plan"
)

// dockerfile writes what changes in the inputs of an image, under its hash: the
// lines of the Dockerfile that differ from the last build, and whether the build
// context changed. With the All option, it writes the whole Dockerfile.
func (pw *planWriter) dockerfile(depth int, e plan.Entry) {
	img := e.Image
	if img.Unknown || img.Dockerfile == "" || e.Mark == plan.Unchanged && !pw.o.All {
		return
	}

	if img.ContextChanged && img.Built != "" {
		pw.line(depth, plan.Changed, pw.pen.Caution("the build context changed"), "")
	}

	switch {
	case pw.o.All || img.BuiltDockerfile != "" && img.BuiltDockerfile != img.Dockerfile:
		pw.dockerfileText(depth, img)
	case img.BuiltDockerfile == "":
		text := fmt.Sprintf("# Dockerfile: %d lines, la-boiste plan --all shows it", strings.Count(img.Dockerfile, "\n"))
		if img.Built != "" {
			text += " (the one of the last build is not known)"
		}

		pw.line(depth, plan.Unchanged, pw.pen.Dim(text), "")
	}
}

// dockerfileText writes the Dockerfile with the changes since the last build. A
// new image, or one with no record, has no mark on its lines.
func (pw *planWriter) dockerfileText(depth int, img *plan.ImageHash) {
	old, mark := img.BuiltDockerfile, plan.Changed
	if old == "" || old == img.Dockerfile {
		old, mark = img.Dockerfile, plan.Unchanged
	}

	pw.line(depth, mark, "Dockerfile {", "")

	for _, l := range dockerfileLines(old, img.Dockerfile, pw.o.All) {
		if l.skipped > 0 {
			pw.line(depth+1, plan.Unchanged, pw.pen.Dim(fmt.Sprintf("# (%d unchanged line(s) hidden)", l.skipped)), "")
		} else {
			pw.line(depth+1, l.mark, pw.highlight(l), "")
		}
	}

	pw.close(depth, "}")
}

// dockerfileLine is one line of a diff, or a number of skipped lines.
type dockerfileLine struct {
	mark    plan.Mark
	text    string
	heredoc bool // the text of a file, not an instruction
	skipped int
}

// contextLines is how many lines the diff shows around a change.
const contextLines = 3

// dockerfileLines compares two Dockerfiles, line by line. all: the lines far
// from a change too.
func dockerfileLines(old, now string, all bool) []dockerfileLine {
	lines := textLines(old, now)

	// The end mark of the heredoc of each side: a removed line does not open a
	// heredoc in the new text.
	var oldEnd, newEnd string

	for i, l := range lines {
		if l.mark != plan.Added {
			lines[i].heredoc, oldEnd = heredoc(l.text, oldEnd)
		}

		if l.mark != plan.Removed {
			lines[i].heredoc, newEnd = heredoc(l.text, newEnd)
		}
	}

	return foldLines(lines, all)
}

// foldLines keeps the lines near a change, or all of them (all).
func foldLines(lines []dockerfileLine, all bool) []dockerfileLine {
	if all {
		return lines
	}

	return foldUnchanged(lines)
}

// textLines compares two texts, line by line: all the lines of the new text,
// and the removed ones.
func textLines(old, now string) []dockerfileLine {
	var out []dockerfileLine

	add := func(mark plan.Mark, text string) {
		out = append(out, dockerfileLine{mark: mark, text: text})
	}

	// The lines between two changes are not in the diff: they come from the text.
	var lines []string
	if now != "" {
		lines = strings.Split(strings.TrimSuffix(now, "\n"), "\n")
	}

	next := 0
	keep := func(until int) {
		for ; next < until && next < len(lines); next++ {
			add(plan.Unchanged, lines[next])
		}
	}

	body := string(diff.Diff("old", []byte(old), "new", []byte(now)))
	for i, l := range strings.Split(strings.TrimSuffix(body, "\n"), "\n") {
		if i < 3 || l == "" || l[0] == '\\' { // the header, and "\ No newline at end of file"
			continue
		}

		switch l[0] {
		case '@':
			var a, b, c, d int
			if n, _ := fmt.Sscanf(l, "@@ -%d,%d +%d,%d @@", &a, &b, &c, &d); n == 4 {
				if d == 0 { // an empty new side starts at the line before
					c++
				}

				keep(c - 1)
			}
		case '-':
			add(plan.Removed, l[1:])
		case '+':
			add(plan.Added, l[1:])

			next++
		default:
			add(plan.Unchanged, l[1:])

			next++
		}
	}

	keep(len(lines))

	return out
}

// foldUnchanged replaces the lines that are far from a change by their number.
func foldUnchanged(lines []dockerfileLine) []dockerfileLine {
	near := make([]bool, len(lines))

	for i, l := range lines {
		if l.mark == plan.Unchanged {
			continue
		}

		for j := max(0, i-contextLines); j <= min(len(lines)-1, i+contextLines); j++ {
			near[j] = true
		}
	}

	var out []dockerfileLine

	for i, l := range lines {
		switch {
		case near[i]:
			out = append(out, l)
		case len(out) > 0 && out[len(out)-1].skipped > 0:
			out[len(out)-1].skipped++
		default:
			out = append(out, dockerfileLine{skipped: 1})
		}
	}

	return out
}

var heredocStart = regexp.MustCompile(`<<-?["']?(\w+)["']?`)

// heredoc tells if a line is in a heredoc that ends with the line end, and gives
// the end mark for the next line ("": none).
func heredoc(line, end string) (inside bool, next string) {
	if end != "" {
		if strings.TrimLeft(line, "\t") == end {
			return true, ""
		}

		return true, end
	}

	if instruction.MatchString(line) {
		if m := heredocStart.FindStringSubmatch(line); m != nil {
			return false, m[1]
		}
	}

	return false, ""
}

var (
	instruction = regexp.MustCompile(`^\s*(?i:ADD|ARG|CMD|COPY|ENTRYPOINT|ENV|EXPOSE|FROM|HEALTHCHECK|LABEL|ONBUILD|RUN|SHELL|STOPSIGNAL|USER|VOLUME|WORKDIR)\s`)
	// A comment, a string, a variable, or a flag.
	tokens = regexp.MustCompile(`(^|\s)#.*$|"(\\.|[^"\\])*"|'[^']*'|\$\{[^}]*\}|\$\w+|(^|\s)--?[a-zA-Z][\w-]*`)
)

// highlight paints one line of a Dockerfile. A removed line is all red: only the
// text that stays or comes has the colours of the syntax.
func (pw *planWriter) highlight(l dockerfileLine) string {
	text := visible(l.text)
	if l.mark == plan.Removed {
		return pw.pen.Bad(text)
	}

	if l.heredoc { // the text of a file: its language is not known
		if strings.HasPrefix(strings.TrimSpace(text), "#") {
			return pw.pen.Dim(text)
		}

		return pw.paintMark(l.mark, text)
	}

	var out strings.Builder

	if m := instruction.FindString(text); m != "" {
		out.WriteString(pw.pen.Command(m))
		text = text[len(m):]
	}

	last := 0

	for _, m := range tokens.FindAllStringIndex(text, -1) {
		out.WriteString(pw.paintMark(l.mark, text[last:m[0]]))

		token := text[m[0]:m[1]]
		switch strings.TrimSpace(token)[0] {
		case '#':
			out.WriteString(pw.pen.Dim(token))
		case '"', '\'':
			out.WriteString(pw.pen.Caution(token))
		default:
			out.WriteString(pw.pen.Accent(token))
		}

		last = m[1]
	}

	out.WriteString(pw.paintMark(l.mark, text[last:]))

	return out.String()
}

// visible shows the characters that a terminal would hide or run: the user
// validates this text, and a Dockerfile can come from another person.
func visible(s string) string {
	var out strings.Builder

	// A line ending of Windows is shown, so that a change of line endings is seen.
	s, crlf := strings.CutSuffix(s, "\r")

	for _, r := range s {
		switch {
		case r == '\t':
			out.WriteString("    ")
		case unicode.IsPrint(r):
			out.WriteRune(r)
		default:
			fmt.Fprintf(&out, "\\u{%x}", r)
		}
	}

	if crlf {
		out.WriteString("\\r")
	}

	return out.String()
}

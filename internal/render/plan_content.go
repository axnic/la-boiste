package render

import (
	"fmt"
	"path"
	"strings"
	"unicode"

	"github.com/alecthomas/chroma/v2"
	"github.com/alecthomas/chroma/v2/lexers"
	"github.com/rogpeppe/go-internal/diff"

	"la-boiste/internal/grammar"
	"la-boiste/internal/plan"
)

// showsText tells whether the text of the content of an entry is written. With
// the All option, always. Without it, when the entry is new or changed, and only
// when the text of the last start is known (a new image, or one with no record,
// would show its whole Dockerfile) and a line changed (not only the mode).
func (pw *planWriter) showsText(e plan.Entry) bool {
	c := e.Content
	if c == nil || e.Mark == plan.Removed {
		return false
	}

	if pw.o.All {
		return true
	}

	return (e.Mark == plan.Added || e.Mark == plan.Changed && c.Sum != c.WasSum) && !c.NoDiff
}

// entryLine writes the line of an entry. For an entry with a content, the line
// is the hash of the text, and the text follows as a heredoc that the hash
// closes, the way Terraform writes one:
//
//   - content = <<c6fa08fcee06
//   - [user]
//   - name = "Your Name"
//     c6fa08fcee06
//
// The heredoc has the lines that changed, marked, with the 3 lines around each
// change and the number of the others (`# (N unchanged lines hidden)`). With
// the All option, it has the whole text. A binary content, a gone entry, or an
// entry with nothing to show has no text: the line is `content = "c6fa08fcee06"`
// and says what it is. It is the one place that shows a content, whatever the
// resource. The colours go with the name of the file.
func (pw *planWriter) entryLine(depth int, e plan.Entry, label, remark string) {
	c := e.Content
	if !pw.showsText(e) {
		pw.line(depth, e.Mark, label+" = "+pw.scalar(e), remark)

		return
	}

	if c.Binary {
		if e.Mark != plan.Changed || c.Sum != c.WasSum { // not only the mode
			remark = pw.pen.Dim("# " + binaryNote(c, e.Mark == plan.Changed))
		}

		pw.line(depth, e.Mark, label+" = "+pw.scalar(e), remark)

		return
	}

	hash := e.Value.Text[:min(len(e.Value.Text), 12)]
	if e.Mark == plan.Changed && remark == "" && e.Was.Kind == plan.ValueText {
		remark = pw.pen.Dim("# was " + e.Was.Text)
	}

	pw.line(depth, e.Mark, label+" = <<"+hash, remark)
	pw.contentLines(depth+1, e)
	pw.close(depth, hash)
}

// contentLines writes the lines of the block of a content.
func (pw *planWriter) contentLines(depth int, e plan.Entry) {
	c, changed := e.Content, e.Mark == plan.Changed
	note := func(text string) { pw.line(depth, plan.Unchanged, pw.pen.Dim("# "+text), "") }

	if c.Binary {
		note(binaryNote(c, changed))

		return
	}

	old := c.Text // an unchanged text: all its lines, with no mark

	switch {
	case c.NoDiff:
		old = c.Text
	case e.Mark == plan.Added:
		old = ""
	case changed && c.WasBinary:
		old = ""

		note(fmt.Sprintf("was binary content, %d bytes", c.WasSize))
	case changed:
		old = c.Was
	}

	if c.Text == "" {
		note("empty content")
	}

	pw.diffBody(depth, old, c.Text, c.Name, changed)
}

// diffBody writes the lines of the diff of a text, and what the lines do not
// show of its end. file: the name that gives the colours.
func (pw *planWriter) diffBody(depth int, old, text, file string, changed bool) {
	note := func(text string) { pw.line(depth, plan.Unchanged, pw.pen.Dim("# "+text), "") }
	pw.textLines(depth, old, text, note, pw.fileSegments(file, text))

	if t := endOfFile(old, text, changed); t != "" {
		note(t)
	}
}

// textLines writes the lines of a diff: the marked lines and the number of the
// others.
func (pw *planWriter) textLines(depth int, old, text string, note func(string), segs [][]segment) {
	next := 0 // the line of the new text that comes

	for _, l := range pw.fold(textLines(old, text)) {
		switch {
		case l.skipped > 0:
			note(fmt.Sprintf("(%d unchanged %s hidden)", l.skipped, grammar.Word(l.skipped, "line")))

			next += l.skipped
		default:
			var line []segment
			if l.mark != plan.Removed && next < len(segs) {
				line = segs[next]
			}

			if l.mark != plan.Removed {
				next++
			}

			pw.line(depth, l.mark, pw.highlightFile(l, line), "")
		}
	}
}

// endOfFile says what the line diff does not show: the last line has no newline,
// or its newline was added or removed.
func endOfFile(old, text string, changed bool) string {
	ends, wasEnds := strings.HasSuffix(text, "\n"), strings.HasSuffix(old, "\n")

	switch {
	case text == "":
		return ""
	case changed && old != "" && ends != wasEnds && ends:
		return "a newline is added at the end of the file"
	case changed && old != "" && ends != wasEnds:
		return "the newline at the end of the file is removed"
	case !ends:
		return "no newline at the end of the file"
	}

	return ""
}

// binaryNote is the line of a binary content: it says when a text became binary.
func binaryNote(c *plan.Content, changed bool) string {
	if changed && !c.WasBinary {
		return fmt.Sprintf("was a text, now binary content, %d bytes: not shown", c.Size)
	}

	return fmt.Sprintf("binary content, %d bytes: not shown", c.Size)
}

// segment is a piece of a line of a file with its kind of token.
type segment struct {
	kind chroma.TokenType
	text string
}

// fileSegments cuts a text into its lines of segments with the lexer that goes
// with the file name (Chroma). The whole text goes through the lexer, so a string
// or a comment on many lines is right. It returns nil with no colours, when no
// lexer knows the file, and when the pieces are not the text: a lexer can change
// or drop characters, and the user must see all of the text that they validate.
// The lines are then written as plain text.
func (pw *planWriter) fileSegments(file, text string) [][]segment {
	lexer := lexers.Match(path.Base(file))
	if !bool(pw.pen) || lexer == nil {
		return nil
	}

	// The lexer reads "\r\n" as "\n": the "\r" of each line is put back after it.
	lines := strings.Split(text, "\n")
	crlf := make([]bool, len(lines))

	for i, l := range lines {
		lines[i], crlf[i] = strings.CutSuffix(l, "\r")
	}

	it, err := chroma.Coalesce(lexer).Tokenise(nil, strings.Join(lines, "\n"))
	if err != nil {
		return nil
	}

	out := [][]segment{nil}

	for _, tok := range it.Tokens() {
		for i, part := range strings.Split(tok.Value, "\n") {
			if i > 0 {
				out = append(out, nil)
			}

			if part != "" {
				out[len(out)-1] = append(out[len(out)-1], segment{tok.Type, part})
			}
		}
	}

	if len(out) < len(lines) {
		return nil
	}

	for i, l := range lines {
		var b strings.Builder
		for _, seg := range out[i] {
			b.WriteString(seg.text)
		}

		if b.String() != l {
			return nil
		}

		if crlf[i] {
			out[i] = append(out[i], segment{chroma.Text, "\r"})
		}
	}

	return out
}

// tokenColour paints a piece of text by its kind of token, with the colours of
// the Pen: the same ones as the rest of the CLI. The other kinds keep the colour
// of the mark of the line.
func (pw *planWriter) tokenColour(kind chroma.TokenType, mark plan.Mark, text string) string {
	switch {
	case kind.InCategory(chroma.Comment):
		return pw.pen.Dim(text)
	case kind.InCategory(chroma.LiteralString):
		return pw.pen.Caution(text)
	case kind.InCategory(chroma.Keyword), kind == chroma.GenericHeading, kind == chroma.NameTag, kind == chroma.NameClass:
		return pw.pen.Command(text)
	case kind.InCategory(chroma.LiteralNumber), kind == chroma.NameAttribute, kind == chroma.NameVariable, kind == chroma.NameBuiltin:
		return pw.pen.Accent(text)
	}

	return pw.paintMark(mark, text)
}

// highlightFile paints one line of a file. A removed line is all red. segs: the
// segments of the line in the new text, nil for plain text.
func (pw *planWriter) highlightFile(l diffLine, segs []segment) string {
	if l.mark == plan.Removed {
		return pw.pen.Bad(visible(l.text))
	}

	if len(segs) == 0 {
		return pw.paintMark(l.mark, visible(l.text))
	}

	var out strings.Builder

	for _, seg := range segs {
		out.WriteString(pw.tokenColour(seg.kind, l.mark, visible(seg.text)))
	}

	return out.String()
}

// buildContext says that the build context of an image changed since its build:
// the Dockerfile does not show it.
func (pw *planWriter) buildContext(depth int, e plan.Entry) {
	if img := e.Image; img != nil && !img.Unknown && img.ContextChanged && img.Built != "" && e.Mark != plan.Unchanged {
		pw.line(depth, plan.Changed, pw.pen.Caution("the build context changed"), "")
	}
}

// diffLine is one line of a diff, or a number of skipped lines.
type diffLine struct {
	mark    plan.Mark
	text    string
	skipped int
}

// contextLines is how many lines the diff shows around a change.
const contextLines = 3

// textLines compares two texts, line by line: all the lines of the new text,
// and the removed ones.
func textLines(old, now string) []diffLine {
	var out []diffLine

	add := func(mark plan.Mark, text string) {
		out = append(out, diffLine{mark: mark, text: text})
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
func foldUnchanged(lines []diffLine) []diffLine {
	near := make([]bool, len(lines))

	for i, l := range lines {
		if l.mark == plan.Unchanged {
			continue
		}

		for j := max(0, i-contextLines); j <= min(len(lines)-1, i+contextLines); j++ {
			near[j] = true
		}
	}

	var out []diffLine

	for i, l := range lines {
		switch {
		case near[i]:
			out = append(out, l)
		case len(out) > 0 && out[len(out)-1].skipped > 0:
			out[len(out)-1].skipped++
		default:
			out = append(out, diffLine{skipped: 1})
		}
	}

	return out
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

// fold keeps the lines near a change, or all of them with the All option.
func (pw *planWriter) fold(lines []diffLine) []diffLine {
	if pw.o.All {
		return lines
	}

	return foldUnchanged(lines)
}

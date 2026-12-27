package render

import (
	"fmt"
	"strings"

	"la-boiste/internal/plan"
)

// content writes the text of a content field under its line: the lines that
// changed, with the lines around them. A new field shows all its lines. A
// binary content, or a gone entry, has no text: the plan says "binary" and gives
// the size. With the All option, it writes the whole text. It is the one place
// that shows a content, whatever the resource.
func (pw *planWriter) content(depth int, e plan.Entry) {
	c := e.Content
	if c == nil || e.Mark == plan.Removed || e.Mark == plan.Unchanged && !pw.o.All {
		return
	}

	changed := e.Mark == plan.Changed
	if changed && c.Sum == c.WasSum { // only the mode changed
		return
	}

	note := func(text string) { pw.line(depth, plan.Unchanged, pw.pen.Dim("# "+text), "") }

	if c.Binary {
		note(binaryNote(c, changed))

		return
	}

	old := c.Text // an unchanged text: all its lines, with no mark
	switch {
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

	pw.textLines(depth, old, c.Text, note)

	if text := endOfFile(old, c.Text, changed); text != "" {
		note(text)
	}
}

// textLines writes the lines of a diff: the marked lines and the number of the
// others.
func (pw *planWriter) textLines(depth int, old, text string, note func(string)) {
	for _, l := range foldLines(textLines(old, text), pw.o.All) {
		switch {
		case l.skipped > 0:
			note(fmt.Sprintf("(%d unchanged line(s) hidden)", l.skipped))
		case l.mark == plan.Removed:
			pw.line(depth, l.mark, pw.pen.Bad(visible(l.text)), "")
		default:
			pw.line(depth, l.mark, pw.paintMark(l.mark, visible(l.text)), "")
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

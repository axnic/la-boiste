package render

import (
	"fmt"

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

	if c.Binary {
		pw.line(depth, plan.Unchanged, pw.pen.Dim(fmt.Sprintf("# binary content, %d bytes: not shown", c.Size)), "")

		return
	}

	old, mark := c.Was, plan.Changed
	if e.Mark != plan.Changed {
		old, mark = c.Text, plan.Unchanged // a new text has all its lines marked by the diff below
	}

	if e.Mark == plan.Added {
		old = ""
	}

	if old == c.Text && mark == plan.Changed { // only the mode changed
		return
	}

	for _, l := range foldLines(textLines(old, c.Text), pw.o.All) {
		switch {
		case l.skipped > 0:
			pw.line(depth, plan.Unchanged, pw.pen.Dim(fmt.Sprintf("# (%d unchanged line(s) hidden)", l.skipped)), "")
		case l.mark == plan.Removed:
			pw.line(depth, l.mark, pw.pen.Bad(visible(l.text)), "")
		default:
			pw.line(depth, l.mark, pw.paintMark(l.mark, visible(l.text)), "")
		}
	}
}

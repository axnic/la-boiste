package render

import (
	"fmt"
	"io"
	"strings"

	"la-boiste/internal/diagnostic"
)

// checkNameWidth is the width of the column of the check names.
const checkNameWidth = 14

// Check writes the report of la-boiste check: a header, one line for each
// check with its problems and warnings under it, then the result line. name is
// the environment and file the configuration file as the user gave it.
func Check(u *Terminal, name, file string, r diagnostic.Report) {
	p := u.Pen
	writef(u.Out, "%s %s  %s\n\n", p.Bold("Checking"), p.Bold(name), p.Dim(file))

	for _, c := range r.Checks {
		writeCheck(u.Out, p, c)
	}

	writeln(u.Out)
	writeResult(u.Out, p, name, r.Counts())
}

// Doctor writes the report of la-boiste doctor: one line for each check of the
// Host with its fix under it, then what to do next.
func Doctor(u *Terminal, r diagnostic.Report) {
	p := u.Pen
	writef(u.Out, "%s\n\n", p.Bold("Checking the Host"))

	for _, c := range r.Checks {
		writeCheck(u.Out, p, c)
	}

	n := r.Counts()

	switch {
	case n.Failed > 0:
		writef(u.Out, "\n%s la-boiste cannot start a sandbox. Fix the lines marked %s and run la-boiste doctor again.\n", p.Error("Result:"), p.Error("✗"))
	case n.Warnings > 0:
		writef(u.Out, "\n%s la-boiste can start a sandbox, with %s.\n", p.Success("Result:"), plural(n.Warnings, "warning", "warnings"))
	default:
		writef(u.Out, "\n%s the Host is ready.\n", p.Success("Result:"))
	}
}

// statusSymbol is the mark of a check status.
func statusSymbol(s diagnostic.Status) Symbol {
	switch s {
	case diagnostic.Passed:
		return Done
	case diagnostic.Failed:
		return Failed
	case diagnostic.Warning:
		return Warn
	case diagnostic.Skipped:
		return Skip
	}

	return Skip
}

func writeCheck(w io.Writer, p Pen, c diagnostic.Check) {
	detail := c.Detail
	if n := len(c.Problems); n > 0 {
		detail = plural(n, "error", "errors")
	}

	writef(w, "  %s %s %s\n", p.Symbol(statusSymbol(c.Result())), p.Bold(fmt.Sprintf("%-*s", checkNameWidth, c.Name)), strings.TrimRight(detail, " "))

	if c.Excerpt != nil {
		for _, l := range excerptLines(p, *c.Excerpt) {
			writeln(w, l)
		}
	}

	for _, warning := range c.Warnings {
		writeln(w, "      "+p.Caution(warning))
	}

	if c.Fix != "" {
		writeln(w, "      "+p.Bold("Fix:")+" "+c.Fix)
	}

	if len(c.Problems) > 0 {
		for _, l := range problemLines(p, c.Problems) {
			writeln(w, l)
		}

		if c.Tip != "" {
			writeln(w, "      "+p.Bold("Tip:")+" "+c.Tip)
		}

		writeln(w)
	}
}

// writeResult writes the result line; after a failure, it says what to do.
func writeResult(w io.Writer, p Pen, name string, n diagnostic.Counts) {
	stats := []string{fmt.Sprintf("%d passed", n.Passed)}
	if n.Failed > 0 {
		stats = append(stats, fmt.Sprintf("%d failed", n.Failed))
	}

	if n.Warnings > 0 {
		stats = append(stats, plural(n.Warnings, "warning", "warnings"))
	}

	if n.Skipped > 0 {
		stats = append(stats, fmt.Sprintf("%d skipped", n.Skipped))
	}

	if n.Failed > 0 {
		writef(w, "%s %s (%s). Nothing was started.\nFix the lines marked %s and run la-boiste check again.\n",
			p.Error("Result:"), strings.Join(stats, ", "), plural(n.Errors, "error", "errors"), p.Error("✗"))

		return
	}

	tail := fmt.Sprintf("%s is ready: la-boiste start", p.Bold(name))

	if n.Warnings > 0 {
		dead := ""
		if n.DeadRules > 0 {
			dead = ", " + plural(n.DeadRules, "rule does not work", "rules do not work")
		}

		tail = fmt.Sprintf("%s can start%s.", p.Bold(name), dead)
	}

	writef(w, "%s %s. %s\n", p.Success("Result:"), strings.Join(stats, ", "), tail)
}

func plural(n int, one, many string) string {
	if n == 1 {
		return fmt.Sprintf("%d %s", n, one)
	}

	return fmt.Sprintf("%d %s", n, many)
}

// problemLines writes the problems in the objects that hold them, like the
// configuration does: "sandbox {", "allowOutbound = [", the wrong line in red
// with a ✗ in the margin, then the closers. Problems that share objects share
// their lines.
func problemLines(p Pen, problems []diagnostic.Problem) []string {
	var lines []string

	indent := func(depth int) string { return strings.Repeat("    ", depth) }

	var open, closers []string // the objects that are open, outermost first

	closeTo := func(depth int) {
		for len(open) > depth {
			lines = append(lines, "      "+indent(len(open)-1)+p.Dim(closers[len(closers)-1]))
			open, closers = open[:len(open)-1], closers[:len(closers)-1]
		}
	}

	for _, pr := range problems {
		// Keep the objects that the problem shares with the last one.
		shared := 0
		for shared < len(open) && shared < len(pr.Path) && open[shared] == pr.Path[shared] {
			shared++
		}

		closeTo(shared)

		for i := shared; i < len(pr.Path); i++ {
			next := pr.Leaf
			if i+1 < len(pr.Path) {
				next = pr.Path[i+1]
			}
			// The outermost object is a block; an inner one is a field that
			// holds a list or an object.
			label, closer := pr.Path[i]+" {", "}"
			switch {
			case i > 0 && diagnostic.IsListIndex(next):
				label, closer = pr.Path[i]+" = [", "]"
			case i > 0:
				label = pr.Path[i] + " = {"
			}

			lines = append(lines, "      "+indent(i)+p.Dim(label))
			open, closers = append(open, pr.Path[i]), append(closers, closer)
		}

		lines = append(lines, "  "+p.Error("✗")+"   "+indent(len(open))+p.Bad(pr.Line)+"   "+p.Bad("# "+pr.Message))
	}

	closeTo(0)

	return lines
}

// excerptLines shows the lines around a syntax error, like a compiler.
func excerptLines(p Pen, e diagnostic.Excerpt) []string {
	if len(e.Lines) == 0 {
		return []string{"      " + p.Bad(e.Message)}
	}

	lines := []string{"      " + p.Dim(fmt.Sprintf("%s:%d:%d", e.File, e.Line, e.Col))}
	for i, text := range e.Lines {
		n := e.First + i
		if n == e.Line {
			lines = append(lines, "  "+p.Error("✗")+"   "+p.Error(fmt.Sprintf("%d |", n))+"  "+p.Bad(text)+"   "+p.Bad("# "+e.Message))
		} else {
			lines = append(lines, "      "+p.Dim(fmt.Sprintf("%d |", n))+"  "+p.Dim(text))
		}
	}

	return lines
}

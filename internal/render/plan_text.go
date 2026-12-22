package render

import (
	"fmt"
	"io"
	"slices"
	"sort"
	"strconv"
	"strings"

	"la-boiste/internal/plan"
)

// PlanOptions says what PlanText shows.
type PlanOptions struct {
	All      bool            // the entries that did not change too
	Images   bool            // only the images (build): what start would build, nothing else
	Approved map[string]bool // the commands the user approved, by command: the others get a "needs approval" remark
}

// markSymbol is how the plan writes a mark: "+", "~" or "-"; "" for none.
func markSymbol(m plan.Mark) string {
	switch m {
	case plan.Added:
		return "+"
	case plan.Changed:
		return "~"
	case plan.Removed:
		return "-"
	}
	return ""
}

// markCode is the colour of a mark.
func markCode(m plan.Mark) string {
	switch m {
	case plan.Added:
		return "32"
	case plan.Changed:
		return "33"
	case plan.Removed:
		return "31"
	}
	return ""
}

// PlanText writes the plan as the changes since the last start, in the style
// of terraform plan: one block per resource, "+" new, "~" changed (old -> new),
// "-" gone. A stale image is a change: start rebuilds it.
func PlanText(w io.Writer, p plan.Plan, pen Pen, o PlanOptions) {
	pw := &planWriter{w: w, o: o, pen: pen}
	all := p.Entries
	if o.Images {
		all = slices.DeleteFunc(slices.Clone(all), func(e plan.Entry) bool { return e.Section != plan.SectionImages })
	}

	// The resources, in the order of terraform: by type, then by name.
	rank := map[plan.ResourceType]int{plan.ResourceVolume: 0, plan.ResourceRegistry: 1, plan.ResourceKnownHost: 2, plan.ResourceSandbox: 3, plan.ResourceMCP: 4}
	byOwner := map[plan.Owner][]plan.Entry{}
	var order []plan.Owner
	for _, e := range all {
		if _, ok := byOwner[e.Owner]; !ok {
			order = append(order, e.Owner)
		}
		byOwner[e.Owner] = append(byOwner[e.Owner], e)
	}
	sort.SliceStable(order, func(i, j int) bool {
		a, b := order[i], order[j]
		if a.Type != b.Type {
			return rank[a.Type] < rank[b.Type]
		}
		return a.Name < b.Name
	})

	var add, change, remove, build int
	for _, e := range all {
		if e.Image != nil && e.Mark != plan.Unchanged {
			build++
		}
	}
	var blocks []plan.Owner
	for _, owner := range order {
		switch resourceMark(byOwner[owner]) {
		case plan.Added:
			add++
		case plan.Changed:
			change++
		case plan.Removed:
			remove++
		}
		if resourceMark(byOwner[owner]) != plan.Unchanged || o.All {
			blocks = append(blocks, owner)
		}
	}
	if add+change+remove+build == 0 && !o.All {
		if o.Images {
			fmt.Fprintf(w, "No image changes: the images of %s are up to date.\n", p.Name)
		} else {
			fmt.Fprintf(w, "No changes: %s is as at the last start.\n", p.Name)
		}
		return
	}
	fmt.Fprintf(w, "%s\n%s %s  %s  %s\n", pen.S("1", "la-boiste will make these changes to "+p.Name+":"),
		pen.S("2", "Legend:"), pen.S("32", "+ add"), pen.S("33", "~ change"), pen.S("31", "- remove"))
	for _, owner := range blocks {
		pw.resource(byOwner[owner])
	}
	if o.Images {
		fmt.Fprintf(w, "\n%s %s.\n", pen.S("1", "Plan:"), pen.S("1;33", fmt.Sprintf("%d to build", build)))
		return
	}
	fmt.Fprintf(w, "\n%s %s, %s, %s, %s.\n", pen.S("1", "Plan:"), pen.S("1;32", fmt.Sprintf("%d to add", add)),
		pen.S("1;33", fmt.Sprintf("%d to change", change)), pen.S("1;31", fmt.Sprintf("%d to remove", remove)),
		pen.S("1;33", fmt.Sprintf("%d to build", build)))
}

// ChangeLines writes the entries of a change as the lines the user validates:
// "+ volume data kind "dir"", sorted so that the approval of a change does not
// depend on the order of the entries.
func ChangeLines(c plan.Change) []string {
	lines := make([]string, 0, len(c.Entries))
	for _, e := range c.Entries {
		text := strings.TrimSpace(strings.Join([]string{string(e.Type), e.Owner.Name, e.Attr, e.Key, e.Sub}, " "))
		if e.Mount != "" {
			text += " (" + string(e.Mount) + ")"
		}
		if e.Mark == plan.Changed {
			text += ": " + formatValue(e.Was) + " -> " + formatValue(e.Value)
		} else if e.Value.Kind != plan.ValueNone {
			text += " " + formatValue(e.Value)
		}
		lines = append(lines, markSymbol(e.Mark)+" "+text)
	}
	sort.Strings(lines)
	return lines
}

// ChangeSummary is the title of a change with the number of its entries by
// mark: "volumes (+1 ~2)".
func ChangeSummary(c plan.Change) string {
	n := map[plan.Mark]int{}
	for _, e := range c.Entries {
		n[e.Mark]++
	}
	var counts []string
	for _, m := range []plan.Mark{plan.Added, plan.Changed, plan.Removed} {
		if n[m] > 0 {
			counts = append(counts, fmt.Sprintf("%s%d", markSymbol(m), n[m]))
		}
	}
	return fmt.Sprintf("%s (%s)", c.Section, strings.Join(counts, " "))
}

// formatValue writes a value as the plan shows it. A literal is never shown:
// the plan does not hold it.
func formatValue(v plan.Value) string {
	switch v.Kind {
	case plan.ValueText:
		return strconv.Quote(v.Text)
	case plan.ValueHash:
		return strconv.Quote(v.Text[:min(len(v.Text), 12)])
	case plan.ValueSource:
		switch {
		case v.Source.Env != "":
			return "env " + strconv.Quote(v.Source.Env)
		case v.Source.File != "":
			return "file " + strconv.Quote(v.Source.File)
		}
		return "command " + strconv.Quote(v.Source.Command) // its approval is a remark on the line
	case plan.ValueLiteral:
		return "literal"
	case plan.ValueVolume:
		return "volume." + v.Text
	case plan.ValueHostFile:
		return "host file " + v.Text
	case plan.ValueUnknown:
		return "(known after start)"
	case plan.ValueGiven:
		return "given in the file"
	case plan.ValueWholeInternet:
		return "the whole public Internet (no list)"
	case plan.ValueStrings:
		quoted := make([]string, len(v.Items))
		for i, item := range v.Items {
			quoted[i] = strconv.Quote(item)
		}
		return "[" + strings.Join(quoted, ", ") + "]"
	}
	return ""
}

// noteText is the reason of a change, when there is one.
func noteText(e plan.Entry) string {
	switch e.Note {
	case plan.NoteAlreadyBuilt:
		return "already built"
	case plan.NoteToBuild:
		return "to build"
	case plan.NoteInputsChanged:
		return "to build: its inputs changed since the last build"
	case plan.NoteRebuilds:
		return "start rebuilds it"
	case plan.NoteResolveKey:
		return "la-boiste start or la-boiste lock resolves it"
	}
	if e.WasMount != "" {
		return string(e.Mount) + " (was " + string(e.WasMount) + ")"
	}
	return ""
}

// resourceMark is the mark of a resource (or of an attribute): Added when all
// of its entries are new, Removed when all are gone, Changed when some changed,
// Unchanged when none.
func resourceMark(entries []plan.Entry) plan.Mark {
	n := map[plan.Mark]int{}
	for _, e := range entries {
		n[e.Mark]++
	}
	switch {
	case n[plan.Added] == len(entries):
		return plan.Added
	case n[plan.Removed] == len(entries):
		return plan.Removed
	case n[plan.Added]+n[plan.Changed]+n[plan.Removed] > 0:
		return plan.Changed
	}
	return plan.Unchanged
}

// planWriter writes one text plan: it holds the output and the options so that
// the blocks of a resource do not pass them around.
type planWriter struct {
	w   io.Writer
	o   PlanOptions
	pen Pen
}

func (pw *planWriter) mark(m plan.Mark) string { return pw.pen.S(markCode(m), markSymbol(m)) }

// line writes a line at a depth: the mark sits two columns before the text.
func (pw *planWriter) line(depth int, mark plan.Mark, text, comment string) {
	pad := strings.Repeat(" ", 2+4*depth)
	m := " "
	if mark != plan.Unchanged {
		m = pw.mark(mark)
	}
	if comment != "" {
		text += "   " + comment
	}
	fmt.Fprintf(pw.w, "%s%s %s\n", pad, m, text)
}

// hidden writes how many attributes or elements a block does not show, if any.
func (pw *planWriter) hidden(depth, n int, what string) {
	if n > 0 {
		pw.line(depth, plan.Unchanged, pw.pen.S("2", fmt.Sprintf("# (%d unchanged %s(s) hidden)", n, what)), "")
	}
}

func (pw *planWriter) close(depth int, text string) {
	fmt.Fprintf(pw.w, "%s%s\n", strings.Repeat(" ", 4+4*depth), text)
}

// remark is the comment at the end of the line of an entry.
func (pw *planWriter) remark(e plan.Entry) string {
	switch note := noteText(e); {
	case note != "":
		return pw.pen.S("2", "# "+note)
	case e.OpensLocalNetwork:
		return pw.pen.S("1;33", "# opens the local network")
	case e.Mount != "":
		return pw.pen.S("2", "# "+string(e.Mount))
	case e.Command != "" && e.Mark != plan.Removed && !pw.o.Approved[e.Command]:
		return pw.pen.S("1;33", "# needs approval")
	}
	return ""
}

// scalar is the text of a value: "old -> new" for a change.
func (pw *planWriter) scalar(e plan.Entry) string {
	val := formatValue(e.Value)
	if e.Mark == plan.Changed && e.Was.Kind != plan.ValueNone {
		return pw.pen.S("1;31", formatValue(e.Was)) + " -> " + pw.pen.S("1;32", val)
	}
	switch e.Mark {
	case plan.Added:
		return pw.pen.S("32", val)
	case plan.Removed:
		return pw.pen.S("31", val)
	}
	return val
}

var attrOrder = map[string]int{"image": 0, "kind": 1, "size": 1, "username": 2, "password_from": 3, "key": 4, "env": 5, "secrets": 6, "mounts": 7,
	"allow_outbound": 8, "build_allow_outbound": 9, "build_secrets": 10, "git_sign": 11}

var blockOrder = map[string]int{"source": 0, "dockerfile": 1, "context": 2, "target": 3, "args": 4, "harness": 5, "shell": 6,
	"container_engine": 7, "tools": 8, "packages": 9, "aliases": 10, "dotfiles": 11, "known_hosts": 12, "git_name": 13,
	"git_email": 14, "git_sign": 15, "hash": 99}

func (pw *planWriter) resource(entries []plan.Entry) {
	head := entries[0]
	addr := string(head.Type)
	title := string(head.Type)
	if head.Owner.Name != "" {
		addr += "." + head.Owner.Name
		title += fmt.Sprintf(" %s", pw.pen.S("1", fmt.Sprintf("%q", head.Owner.Name)))
	}
	mark := resourceMark(entries)
	why := map[plan.Mark]string{plan.Added: "will be created", plan.Removed: "will be destroyed", plan.Changed: "will be updated in-place", plan.Unchanged: "is unchanged"}[mark]
	if pw.o.Images { // only its image is shown: the resource itself is not made by a build
		why = "image"
		if mark != plan.Unchanged {
			mark = plan.Changed
		}
	}
	fmt.Fprintf(pw.w, "\n  %s\n", pw.pen.S("1", "# "+addr+" "+why))
	pw.line(0, mark, title+" {", "")

	// Attributes, in a fixed order, then the entries of each.
	byAttr := map[string][]plan.Entry{}
	var attrs []string
	for _, e := range entries {
		if _, ok := byAttr[e.Attr]; !ok {
			attrs = append(attrs, e.Attr)
		}
		byAttr[e.Attr] = append(byAttr[e.Attr], e)
	}
	sort.SliceStable(attrs, func(i, j int) bool { return attrOrder[attrs[i]] < attrOrder[attrs[j]] })
	width, hidden := 0, 0
	var shown []string
	for _, a := range attrs {
		if resourceMark(byAttr[a]) == plan.Unchanged && !pw.o.All {
			hidden++
			continue
		}
		shown = append(shown, a)
		width = max(width, len(a))
	}
	for _, a := range shown {
		pw.attribute(1, a, byAttr[a], width)
	}
	if mark == plan.Changed {
		pw.hidden(1, hidden, "attribute")
	}
	pw.close(0, "}")
}

// attribute writes one attribute: a scalar on one line, a list or a map as a block.
func (pw *planWriter) attribute(depth int, name string, entries []plan.Entry, width int) {
	mark := resourceMark(entries)
	label := fmt.Sprintf("%-*s", width, name)
	switch entries[0].Shape {
	case plan.ShapeScalar:
		for _, e := range entries {
			pw.line(depth, e.Mark, label+" = "+pw.scalar(e), pw.remark(e))
		}
	case plan.ShapeList:
		pw.line(depth, mark, label+" = [", "")
		sort.SliceStable(entries, func(i, j int) bool {
			a, b := plan.Domain(entries[i].Key), plan.Domain(entries[j].Key)
			if a != b {
				return a < b
			}
			return entries[i].Key < entries[j].Key
		})
		hidden := 0
		for _, e := range entries {
			if e.Mark == plan.Unchanged && !pw.o.All {
				hidden++
				continue
			}
			pw.line(depth+1, e.Mark, pw.listItem(e), pw.remark(e))
		}
		pw.hidden(depth+1, hidden, "element")
		pw.close(depth, "]")
	case plan.ShapeMap:
		pw.line(depth, mark, label+" = {", "")
		keyWidth := 0
		for _, e := range entries {
			if e.Mark != plan.Unchanged || pw.o.All {
				keyWidth = max(keyWidth, len(e.Key)+2)
			}
		}
		hidden := 0
		for _, e := range entries {
			if e.Mark == plan.Unchanged && !pw.o.All {
				hidden++
				continue
			}
			pw.line(depth+1, e.Mark, fmt.Sprintf("%-*s", keyWidth, fmt.Sprintf("%q", e.Key))+" = "+pw.scalar(e), pw.remark(e))
		}
		pw.hidden(depth+1, hidden, "element")
		pw.close(depth, "}")
	case plan.ShapeBlock: // an attribute that holds attributes
		pw.line(depth, mark, label+" = {", "")
		bySub := map[string][]plan.Entry{}
		var subs []string
		for _, e := range entries {
			if _, ok := bySub[e.Sub]; !ok {
				subs = append(subs, e.Sub)
			}
			inner := e
			inner.Attr, inner.Shape, inner.Sub = e.Sub, e.SubShape, ""
			bySub[e.Sub] = append(bySub[e.Sub], inner)
		}
		sort.SliceStable(subs, func(i, j int) bool { return blockOrder[subs[i]] < blockOrder[subs[j]] })
		subWidth, hidden := 0, 0
		var shown []string
		for _, sub := range subs {
			if resourceMark(bySub[sub]) == plan.Unchanged && !pw.o.All {
				hidden++
				continue
			}
			shown = append(shown, sub)
			subWidth = max(subWidth, len(sub))
		}
		for _, sub := range shown {
			pw.attribute(depth+1, sub, bySub[sub], subWidth)
		}
		pw.hidden(depth+1, hidden, "attribute")
		pw.close(depth, "}")
	case plan.ShapeNested:
		pw.line(depth, mark, label+" = {", "")
		var keys []string
		byKey := map[string][]plan.Entry{}
		for _, e := range entries {
			if _, ok := byKey[e.Key]; !ok {
				keys = append(keys, e.Key)
			}
			byKey[e.Key] = append(byKey[e.Key], e)
		}
		hidden := 0
		for _, k := range keys {
			if resourceMark(byKey[k]) == plan.Unchanged && !pw.o.All {
				hidden++
				continue
			}
			pw.line(depth+1, resourceMark(byKey[k]), fmt.Sprintf("%q = {", k), "")
			subWidth := 0
			for _, e := range byKey[k] {
				subWidth = max(subWidth, len(e.Sub))
			}
			innerHidden := 0
			for _, e := range byKey[k] {
				if e.Mark == plan.Unchanged && !pw.o.All {
					innerHidden++
					continue
				}
				pw.line(depth+2, e.Mark, fmt.Sprintf("%-*s", subWidth, e.Sub)+" = "+pw.scalar(e), pw.remark(e))
			}
			pw.hidden(depth+2, innerHidden, "attribute")
			pw.close(depth+1, "}")
		}
		pw.hidden(depth+1, hidden, "element")
		pw.close(depth, "}")
	}
}

// listItem is an element of a list, as terraform writes it: quoted, with a comma.
func (pw *planWriter) listItem(e plan.Entry) string {
	t := fmt.Sprintf("%q,", e.Key)
	switch e.Mark {
	case plan.Added:
		return pw.pen.S("32", t)
	case plan.Removed:
		return pw.pen.S("31", t)
	}
	return t
}

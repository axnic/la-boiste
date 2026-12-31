package render

import (
	"cmp"
	"fmt"
	"io"
	"slices"
	"strconv"
	"strings"

	"la-boiste/internal/config"
	"la-boiste/internal/grammar"
	"la-boiste/internal/plan"
)

// PlanOptions says what PlanText shows.
type PlanOptions struct {
	All      bool            // the entries that did not change too
	Images   bool            // only the images (build): what start would build, nothing else
	Approved map[string]bool // the commands the user approved, by command: a command gets an "approved" or a "needs approval" remark
}

// markSymbols is how the plan writes a mark: "+", "~" or "-". A kept entry has none.
var markSymbols = map[plan.Mark]string{plan.Added: "+", plan.Changed: "~", plan.Removed: "-"}

// markCodes is the colour of a mark. A kept entry has none.
var markCodes = map[plan.Mark]string{plan.Added: "32", plan.Changed: "33", plan.Removed: "31"}

// valueCodes is the colour of the value of an added or a removed entry.
var valueCodes = map[plan.Mark]string{plan.Added: "32", plan.Removed: "31"}

func markSymbol(m plan.Mark) string { return markSymbols[m] }

// resourceRank puts the resources in the order of terraform: by type, then by name.
var resourceRank = map[plan.ResourceType]int{plan.ResourceVolume: 0, plan.ResourceRegistry: 1, plan.ResourceKnownHost: 2, plan.ResourceSandbox: 3, plan.ResourceMCP: 4}

// PlanText writes the plan as the changes since the last start, in the style
// of terraform plan: one block per resource, "+" new, "~" changed (old -> new),
// "-" gone. A stale image is a change: start rebuilds it.
func PlanText(w io.Writer, p plan.Plan, pen Pen, o PlanOptions) {
	// At each run, also when nothing changed.
	if !o.Images {
		defer sandboxWarnings(w, p.Entries, pen)
		defer sharedFiles(w, p.Shared, pen)
	}

	entries := p.Entries
	if o.Images {
		entries = slices.DeleteFunc(slices.Clone(entries), func(e plan.Entry) bool { return e.Section != plan.SectionImages })
	}

	owners, byOwner := groupByOwner(entries)

	var blocks []plan.Owner

	counts := map[plan.Mark]int{}

	for _, owner := range owners {
		mark := resourceMark(byOwner[owner])

		counts[mark]++
		if mark != plan.Unchanged || o.All {
			blocks = append(blocks, owner)
		}
	}

	build := 0

	for _, e := range entries {
		if e.Image != nil && e.Mark != plan.Unchanged {
			build++
		}
	}

	if counts[plan.Added]+counts[plan.Changed]+counts[plan.Removed]+build == 0 && !o.All {
		if o.Images {
			writef(w, "No image changes: the images of %s are up to date.\n", p.Name)
		} else {
			writef(w, "No changes: %s is as at the last start.\n", p.Name)
		}

		return
	}

	var body strings.Builder

	pw := &planWriter{w: &body, o: o, pen: pen}
	for _, owner := range blocks {
		pw.resource(byOwner[owner])
	}

	g := Grouped{
		Tone:   ToneDiff,
		Title:  "Plan · " + p.Name,
		Detail: pen.Good("+ add") + "  " + pen.Caution("~ change") + "  " + pen.Bad("- remove"),
		Body:   diffLines(body.String()),
	}

	if o.Images {
		g.Footer = fmt.Sprintf("%s %s.", pen.Bold("Plan:"), pen.Warning(fmt.Sprintf("%d to build", build)))
	} else {
		g.Footer = fmt.Sprintf("%s %s, %s, %s, %s.", pen.Bold("Plan:"), pen.Success(fmt.Sprintf("%d to add", counts[plan.Added])),
			pen.Warning(fmt.Sprintf("%d to change", counts[plan.Changed])), pen.Error(fmt.Sprintf("%d to remove", counts[plan.Removed])),
			pen.Warning(fmt.Sprintf("%d to build", build)))
	}

	WriteGrouped(w, pen, g)
}

// diffLines turns the text of the blocks into the body of the Plan box: the
// blocks come one after the other, with an empty line between them, and the
// indent that the box gives replaces their first one.
func diffLines(text string) []string {
	lines := strings.Split(strings.Trim(text, "\n"), "\n")
	for i, l := range lines {
		lines[i] = strings.TrimPrefix(l, "  ")
	}

	return lines
}

// groupByOwner gathers the entries of each resource, and lists the resources in
// the order of terraform.
func groupByOwner(entries []plan.Entry) ([]plan.Owner, map[plan.Owner][]plan.Entry) {
	byOwner := map[plan.Owner][]plan.Entry{}

	var owners []plan.Owner

	for _, e := range entries {
		if _, ok := byOwner[e.Owner]; !ok {
			owners = append(owners, e.Owner)
		}

		byOwner[e.Owner] = append(byOwner[e.Owner], e)
	}

	slices.SortStableFunc(owners, func(a, b plan.Owner) int {
		if c := cmp.Compare(resourceRank[a.Type], resourceRank[b.Type]); c != 0 {
			return c
		}

		return cmp.Compare(a.Name, b.Name)
	})

	return owners, byOwner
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

// formatValue writes a value as the plan shows it. A hidden literal (ValueLiteral)
// is never shown:
// the plan does not hold it.
func formatValue(v plan.Value) string {
	switch v.Kind {
	case plan.ValueNone:
		return ""
	case plan.ValueText:
		return strconv.Quote(v.Text)
	case plan.ValueHash:
		return strconv.Quote(v.Text[:min(len(v.Text), 12)])
	case plan.ValueSource:
		return formatSource(v.Source)
	case plan.ValueLiteral:
		return "literal"
	case plan.ValueVolume:
		return "volume." + v.Text
	case plan.ValueHostFile:
		return "host file " + v.Text
	case plan.ValueUnknown:
		return "(known after start)"
	case plan.ValueGiven: // not used any more
		return ""
	case plan.ValueWholeInternet:
		return "the whole public Internet (no list)"
	case plan.ValueRaw:
		return v.Text
	case plan.ValueStrings:
		quoted := make([]string, len(v.Items))
		for i, item := range v.Items {
			quoted[i] = strconv.Quote(item)
		}

		return "[" + strings.Join(quoted, ", ") + "]"
	}

	return ""
}

// formatSource writes where a value comes from on the Host.
func formatSource(s config.Source) string {
	switch {
	case s.Env != "":
		return "env " + strconv.Quote(s.Env)
	case s.File != "":
		return "file " + strconv.Quote(s.File)
	}

	return "command " + strconv.Quote(s.Command) // its approval is a remark on the line
}

// noteTexts is the reason of a change, by note.
var noteTexts = map[plan.Note]string{
	plan.NoteAlreadyBuilt:  "already built",
	plan.NoteToBuild:       "to build",
	plan.NoteInputsChanged: "to build: its inputs changed since the last build",
	plan.NoteRebuilds:      "start rebuilds it",
	plan.NoteResolveKey:    "la-boiste start or la-boiste lock resolves it",
	plan.NoteNoNetwork:     "no network",
}

// hiddenChange tells whether a literal that the plan hides has a new value.
func hiddenChange(e plan.Entry) bool {
	return e.Mark == plan.Changed && e.Value.Kind == plan.ValueLiteral && e.Was.Kind == plan.ValueLiteral
}

// noteText is the reason of a change, when there is one.
func noteText(e plan.Entry) string {
	if text := noteTexts[e.Note]; text != "" {
		return text
	}

	if hiddenChange(e) {
		return "the value changed"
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

func (pw *planWriter) mark(m plan.Mark) string { return pw.pen.paint(markCodes[m], markSymbols[m]) }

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

	writeln(pw.w, strings.TrimRight(pad+m+" "+text, " ")) // an empty line of a Dockerfile
}

// hidden writes how many attributes or elements a block does not show, if any.
func (pw *planWriter) hidden(depth, n int, what string) {
	if n > 0 {
		pw.line(depth, plan.Unchanged, pw.pen.Dim(fmt.Sprintf("# (%d unchanged %s hidden)", n, grammar.Word(n, what))), "")
	}
}

func (pw *planWriter) close(depth int, text string) {
	writef(pw.w, "%s%s\n", strings.Repeat(" ", 4+4*depth), text)
}

// remark is the comment at the end of the line of an entry.
func (pw *planWriter) remark(e plan.Entry) string {
	switch note := noteText(e); {
	case note != "":
		return pw.pen.Dim("# " + note)
	case e.Denied:
		return pw.pen.Dim("# denied: wins over an allowed rule")
	case e.OpensLocalNetwork:
		return pw.pen.Warning("# opens the local network")
	case e.OpensInternet:
		return pw.pen.Warning("# opens every public address and name, not the local network")
	case e.BlockedByStrict:
		return pw.pen.Warning("# does not work: strict is true")
	case e.NeedsRelaxed:
		return pw.pen.Dim("# needs strict off")
	case e.Mount != "":
		return pw.pen.Dim("# " + string(e.Mount))
	case e.Command != "" && e.Mark != plan.Removed:
		if pw.o.Approved[e.Command] {
			return pw.pen.Dim("# approved")
		}

		return pw.pen.Warning("# needs approval")
	}

	return ""
}

// paintMark paints the text of an added or a removed entry; another one keeps it as is.
func (pw *planWriter) paintMark(m plan.Mark, text string) string {
	if code, ok := valueCodes[m]; ok {
		return pw.pen.paint(code, text)
	}

	return text
}

// scalar is the text of a value: "old -> new" for a change.
func (pw *planWriter) scalar(e plan.Entry) string {
	val := formatValue(e.Value)
	if e.Mark == plan.Changed && e.Was.Kind != plan.ValueNone && !hiddenChange(e) {
		return pw.pen.Error(formatValue(e.Was)) + " -> " + pw.pen.Success(val)
	}

	return pw.paintMark(e.Mark, val)
}

var attrOrder = map[string]int{
	"image": 0, "resources": 1, "kind": 1, "size": 1, "username": 2, "password_from": 3, "push": 4, "host_command": 1, "host_folder": 2, "command": 2, "transport": 3, "port": 3, "path": 3, "reminders": 14, "key": 4, "env": 5, "secrets": 6, "mounts": 7,
	"allow_outbound": 8, "strict_hostnames": 8, "allow_private_domains": 8, "ssh_agent_key": 11, "files": 12, "provision": 13, "container_engine": 1, "user": 1,
}

var blockOrder = map[string]int{
	"source": 0, "dockerfile": 1, "context": 2, "target": 3, "args": 4, "content": 5, "build": 6, "cpus": 20, "memory": 21, "disk": 22, "hash": 99,
}

// resourceWhy is what happens to a resource, by mark.
var resourceWhy = map[plan.Mark]string{plan.Added: "will be created", plan.Removed: "will be destroyed", plan.Changed: "will be updated in-place", plan.Unchanged: "is unchanged"}

// buildAttrs are the attributes of the entries that are in image.build, with
// their names there.
var buildAttrs = map[string]string{"build_allow_outbound": "allow_outbound", "build_secrets": "secrets", "build_resources": "resources"}

// resource writes the block of one resource.
func (pw *planWriter) resource(entries []plan.Entry) {
	head := entries[0]
	addr := string(head.Type)

	title := string(head.Type)
	if head.Name != "" {
		addr += "." + head.Name
		title += fmt.Sprintf(" %s", pw.pen.Bold(fmt.Sprintf("%q", head.Name)))
	}

	mark := resourceMark(entries)

	why := resourceWhy[mark]
	if pw.o.Images { // only its image is shown: the resource itself is not made by a build
		why = "image"

		if mark != plan.Unchanged {
			mark = plan.Changed
		}
	}

	writef(pw.w, "\n  %s\n", pw.pen.Bold("# "+addr+" "+why))
	pw.line(0, mark, title+" {", "")

	// Attributes, in a fixed order, then the entries of each.
	byAttr, attrs := groupBy(entries, func(e plan.Entry) string { return e.Attr })
	// The build lists are in the image, as in the schema: image.build.
	for _, a := range attrs {
		if _, ok := buildAttrs[a]; ok {
			byAttr["image"] = append(byAttr["image"], byAttr[a]...)
		}
	}

	attrs = slices.DeleteFunc(attrs, func(a string) bool { return buildAttrs[a] != "" })
	slices.SortStableFunc(attrs, func(a, b string) int { return cmp.Compare(attrOrder[a], attrOrder[b]) })

	shown, width, hidden := pw.visibleNames(attrs, byAttr)
	for _, a := range shown {
		pw.attribute(1, a, byAttr[a], width)
	}

	if mark == plan.Changed {
		pw.hidden(1, hidden, "attribute")
	}

	pw.close(0, "}")
}

// groupBy gathers entries by a key, and lists the keys in order of first use.
func groupBy(entries []plan.Entry, key func(plan.Entry) string) (map[string][]plan.Entry, []string) {
	groups := map[string][]plan.Entry{}

	var keys []string

	for _, e := range entries {
		k := key(e)
		if _, ok := groups[k]; !ok {
			keys = append(keys, k)
		}

		groups[k] = append(groups[k], e)
	}

	return groups, keys
}

// visibleNames keeps the names whose entries changed (all of them with the All
// option). It also returns the width of the longest one and the number it hides.
func (pw *planWriter) visibleNames(names []string, groups map[string][]plan.Entry) (shown []string, width, hidden int) {
	for _, name := range names {
		if resourceMark(groups[name]) == plan.Unchanged && !pw.o.All {
			hidden++

			continue
		}

		shown = append(shown, name)
		width = max(width, len(name))
	}

	return shown, width, hidden
}

// shows tells whether an entry is written: it changed, or the All option is on.
func (pw *planWriter) shows(e plan.Entry) bool { return e.Mark != plan.Unchanged || pw.o.All }

// attribute writes one attribute: a scalar on one line, a list or a map as a block.
func (pw *planWriter) attribute(depth int, name string, entries []plan.Entry, width int) {
	label := fmt.Sprintf("%-*s", width, name)

	// A list can become a scalar ("allow_outbound = []"): a scalar gets its own line.
	var rest, build []plan.Entry

	for _, e := range entries {
		switch {
		case name == "image" && buildAttrs[e.Attr] != "":
			build = append(build, e)
		case e.Shape == plan.ShapeScalar:
			pw.entryLine(depth, e, label, pw.remark(e))

			pw.buildContext(depth, e)
		default:
			rest = append(rest, e)
		}
	}

	if len(rest) == 0 && len(build) == 0 {
		return
	}

	if len(build) > 0 { // only an image that is built has them: it is a block
		pw.blockAttribute(depth, label, rest, build)

		return
	}

	switch rest[0].Shape {
	case plan.ShapeScalar: // written above
	case plan.ShapeList:
		pw.listAttribute(depth, label, rest)
	case plan.ShapeMap:
		pw.mapAttribute(depth, label, rest)
	case plan.ShapeBlock:
		pw.blockAttribute(depth, label, rest, nil)
	case plan.ShapeNested:
		pw.nestedAttribute(depth, label, rest)
	}
}

// listAttribute writes the elements of a list, grouped by domain.
func (pw *planWriter) listAttribute(depth int, label string, entries []plan.Entry) {
	pw.line(depth, resourceMark(entries), label+" = [", "")
	slices.SortStableFunc(entries, func(a, b plan.Entry) int {
		return cmp.Or(cmp.Compare(plan.Domain(a.Key), plan.Domain(b.Key)), cmp.Compare(a.Key, b.Key))
	})

	hidden := 0

	for _, e := range entries {
		if !pw.shows(e) {
			hidden++

			continue
		}

		pw.line(depth+1, e.Mark, pw.listItem(e), pw.remark(e))
	}

	pw.hidden(depth+1, hidden, "element")
	pw.close(depth, "]")
}

// mapAttribute writes the entries of a map, with the keys aligned.
func (pw *planWriter) mapAttribute(depth int, label string, entries []plan.Entry) {
	pw.line(depth, resourceMark(entries), label+" = {", "")

	keyWidth := 0

	for _, e := range entries {
		if pw.shows(e) {
			keyWidth = max(keyWidth, len(e.Key)+2)
		}
	}

	hidden := 0

	for _, e := range entries {
		if !pw.shows(e) {
			hidden++

			continue
		}

		pw.entryLine(depth+1, e, fmt.Sprintf("%-*s", keyWidth, fmt.Sprintf("%q", e.Key)), pw.remark(e))
	}

	pw.hidden(depth+1, hidden, "element")
	pw.close(depth, "}")
}

// blockAttribute writes an attribute that holds attributes: each sub-attribute
// is written as an attribute of its own shape. build are the entries of the
// block "build" of an image.
func (pw *planWriter) blockAttribute(depth int, label string, entries, build []plan.Entry) {
	pw.line(depth, resourceMark(slices.Concat(entries, build)), label+" = {", "")

	bySub, subs := groupBy(entries, func(e plan.Entry) string { return e.Sub })
	for _, group := range bySub {
		for i, e := range group {
			group[i].Attr, group[i].Shape, group[i].Sub = e.Sub, e.SubShape, ""
		}
	}

	if len(build) > 0 {
		bySub["build"], subs = build, append(subs, "build")
	}

	slices.SortStableFunc(subs, func(a, b string) int { return cmp.Compare(blockOrder[a], blockOrder[b]) })

	shown, subWidth, hidden := pw.visibleNames(subs, bySub)
	for _, sub := range shown {
		if sub == "build" {
			pw.buildBlock(depth+1, fmt.Sprintf("%-*s", subWidth, sub), build)

			continue
		}

		pw.attribute(depth+1, sub, bySub[sub], subWidth)
	}

	pw.hidden(depth+1, hidden, "attribute")
	pw.close(depth, "}")
}

// buildBlock writes the block "build" of an image.
func (pw *planWriter) buildBlock(depth int, label string, entries []plan.Entry) {
	pw.line(depth, resourceMark(entries), label+" = {", "")

	byName, names := groupBy(entries, func(e plan.Entry) string { return buildAttrs[e.Attr] })

	shown, width, hidden := pw.visibleNames(names, byName)
	for _, name := range shown {
		pw.attribute(depth+1, name, byName[name], width)
	}

	pw.hidden(depth+1, hidden, "attribute")
	pw.close(depth, "}")
}

// nestedAttribute writes a map whose entries have sub-attributes.
func (pw *planWriter) nestedAttribute(depth int, label string, entries []plan.Entry) {
	pw.line(depth, resourceMark(entries), label+" = {", "")
	byKey, keys := groupBy(entries, func(e plan.Entry) string { return e.Key })
	hidden := 0

	for _, k := range keys {
		group := byKey[k]
		if resourceMark(group) == plan.Unchanged && !pw.o.All {
			hidden++

			continue
		}

		pw.line(depth+1, resourceMark(group), fmt.Sprintf("%q = {", k), "")

		subWidth := 0
		for _, e := range group {
			subWidth = max(subWidth, len(e.Sub))
		}

		innerHidden := 0

		for _, e := range group {
			if !pw.shows(e) {
				innerHidden++

				continue
			}

			pw.entryLine(depth+2, e, fmt.Sprintf("%-*s", subWidth, e.Sub), pw.remark(e))
		}

		pw.hidden(depth+2, innerHidden, "attribute")
		pw.close(depth+1, "}")
	}

	pw.hidden(depth+1, hidden, "element")
	pw.close(depth, "}")
}

// listItem is an element of a list, as terraform writes it: quoted, with a comma.
func (pw *planWriter) listItem(e plan.Entry) string {
	return pw.paintMark(e.Mark, fmt.Sprintf("%q,", e.Key))
}

// sharedFiles writes one box for the values that do not come from the
// Boistefile: each file, with the fields that it gives a value to.
func sharedFiles(w io.Writer, files []config.SharedFile, pen Pen) {
	if len(files) == 0 {
		return
	}

	writeln(w)

	g := Grouped{Title: "Values from other files"}
	for _, f := range files {
		g.Body = append(g.Body, pen.Bold(f.File))
		for _, field := range f.Fields {
			g.Body = append(g.Body, "  "+field)
		}
	}

	WriteGrouped(w, pen, g)
}

// sandboxWarnings writes one box for the Host commands of MCP servers with no
// known sandbox: each server with its command, and how to add nono.
func sandboxWarnings(w io.Writer, entries []plan.Entry, pen Pen) {
	var names []string

	commands := map[string]string{}

	for _, e := range entries {
		if e.Unsandboxed && e.Mark != plan.Removed {
			names = append(names, e.Name)
			commands[e.Name] = e.Command
		}
	}

	if len(names) == 0 {
		return
	}

	slices.Sort(names)

	width := 0
	for _, n := range names {
		width = max(width, len(n))
	}

	writeln(w)

	g := Grouped{Tone: ToneWarning, Title: plural(len(names), "MCP server runs", "MCP servers run") + " on the Host", Detail: "unsandboxed"}
	g.Body = append(g.Body, "Your rights, Host files visible, network not filtered.", "")

	var hints []string

	for _, n := range names {
		g.Body = append(g.Body, "  "+pen.Bold(fmt.Sprintf("%-*s", width, n))+"  "+commands[n])

		if hint := config.SandboxHint(commands[n]); !slices.Contains(hints, hint) {
			hints = append(hints, hint)
		}
	}

	g.Body = append(g.Body, "")
	for _, h := range hints {
		g.Body = append(g.Body, pen.Command("→ With nono:")+" "+h)
	}

	g.Body = append(g.Body, pen.Dim("  (add needed --allow / --profile, and test)"))
	WriteGrouped(w, pen, g)
}

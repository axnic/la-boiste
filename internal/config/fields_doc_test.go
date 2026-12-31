package config

import (
	"flag"
	"fmt"
	"os"
	"regexp"
	"slices"
	"strings"
	"testing"

	"cuelang.org/go/cue/ast"
	"cuelang.org/go/cue/format"
	"cuelang.org/go/cue/parser"
	"cuelang.org/go/cue/token"
)

var updateFields = flag.Bool("update-fields", false, "write docs/configuration/fields.md")

// TestFieldsDoc keeps docs/configuration/fields.md equal to what schema.cue
// says. To write it again: go test ./internal/config -run TestFieldsDoc -update-fields
func TestFieldsDoc(t *testing.T) {
	const page = "../../docs/configuration/fields.md"

	src, err := os.ReadFile("schema.cue")
	if err != nil {
		t.Fatal(err)
	}

	f, err := parser.ParseFile("schema.cue", src, parser.ParseComments)
	if err != nil {
		t.Fatal(err)
	}

	got := newFieldsDoc(f).render()

	if *updateFields {
		if err := os.MkdirAll("../../docs/configuration", 0o755); err != nil {
			t.Fatal(err)
		}

		if err := os.WriteFile(page, []byte(got), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	want, err := os.ReadFile(page)
	if err != nil {
		t.Fatal(err)
	}

	if string(want) != got {
		t.Error("docs/configuration/fields.md is not up to date: run go test ./internal/config -run TestFieldsDoc -update-fields")
	}
}

// fieldsDoc walks the schema from #Config. Each object gets a section, named by
// the first path that leads to it, and each other type a row in "Value types".
type fieldsDoc struct {
	defs  map[string]*ast.Field
	path  map[string]string // definition -> first path
	queue []string
	types []string
}

type fieldRow struct{ name, typ, def, text string }

var (
	docRef    = regexp.MustCompile(`#[A-Z]\w*`)
	docEscape = strings.NewReplacer("|", `\|`, "[", `\[`, "<", `\<`)
	docParams = regexp.MustCompile(` & \{[^}]*\}`)
)

func newFieldsDoc(f *ast.File) *fieldsDoc {
	d := &fieldsDoc{defs: map[string]*ast.Field{}, path: map[string]string{"#Config": ""}, queue: []string{"#Config"}}

	for _, decl := range f.Decls {
		if fd, ok := decl.(*ast.Field); ok {
			name, _, _ := ast.LabelName(fd.Label)
			d.defs[name] = fd
		}
	}

	return d
}

func (d *fieldsDoc) render() string {
	var b strings.Builder

	var order []string

	tables := map[string]string{}

	b.WriteString("# Fields of the Boistefile\n\n" +
		"<!-- Generated from internal/config/schema.cue. Do not edit: go test ./internal/config -run TestFieldsDoc -update-fields -->\n\n" +
		"Each section is an object of the file. A name in **bold** is required. `<…>` is a key that you choose.\n")

	for len(d.queue) > 0 {
		name := d.queue[0]
		d.queue = d.queue[1:]
		path := d.path[name]
		order = append(order, path)

		var s strings.Builder

		var rows []fieldRow

		d.rows(d.defs[name].Value, path, "", "", &rows)

		title := "Top level"
		if path != "" {
			title = "`" + path + "`"
		}

		fmt.Fprintf(&s, "\n## %s\n\n", title)

		if text := comment(d.defs[name]); text != "" {
			s.WriteString(text + "\n\n")
		}

		s.WriteString("| Field | Type | Default | Description |\n|---|---|---|---|\n")

		for _, r := range rows {
			fmt.Fprintf(&s, "| %s | %s | %s | %s |\n", r.name, r.typ, r.def, r.text)
		}

		tables[path] = s.String()
	}

	slices.Sort(order) // the parts of one object stay together

	for _, path := range order {
		b.WriteString(tables[path])
	}

	b.WriteString("\n## Value types\n\n| Type | Description |\n|---|---|\n")
	slices.Sort(d.types)

	for _, name := range d.types {
		fmt.Fprintf(&b, "| `%s` | %s |\n", name[1:], comment(d.defs[name]))
	}

	return b.String()
}

// rows adds the fields of an expression: a struct, or the structs that a
// disjunction or a unification holds. "when" is the condition of the fields.
func (d *fieldsDoc) rows(x ast.Expr, path, prefix, when string, out *[]fieldRow) {
	switch x := x.(type) {
	case *ast.ParenExpr:
		d.rows(x.X, path, prefix, when, out)
	case *ast.BinaryExpr:
		if x.Op == token.OR {
			when = "one of"
		}

		d.rows(x.X, path, prefix, when, out)
		d.rows(x.Y, path, prefix, when, out)
	case *ast.Ident:
		// An embedded template, like _workload.
		if def := d.defs[x.Name]; def != nil && isObject(def.Value) {
			d.rows(def.Value, path, prefix, when, out)
		}
	case *ast.StructLit:
		for _, decl := range x.Elts {
			switch decl := decl.(type) {
			case *ast.EmbedDecl:
				d.rows(decl.Expr, path, prefix, when, out)
			case *ast.Comprehension:
				d.rows(decl.Value, path, prefix, condition(decl), out)
			case *ast.Field:
				d.field(decl, path, prefix, when, out)
			}
		}
	}
}

func (d *fieldsDoc) field(f *ast.Field, path, prefix, when string, out *[]fieldRow) {
	name := label(f.Label)
	src := source(f.Value)

	if name == "" || strings.Contains(src, "error(") {
		return
	}

	full := prefix + name
	at := strings.TrimPrefix(path+"."+full, ".")
	row := fieldRow{name: "`" + strings.ReplaceAll(full, "|", "\\|") + "`", text: comment(f)}

	if f.Constraint == token.NOT {
		row.name = "**" + row.name + "**"
	}

	if when != "" {
		row.text = strings.TrimSpace("(" + when + ") " + row.text)
	}

	// An object with no name of its own: its fields go in this table.
	if s, ok := f.Value.(*ast.StructLit); ok && !strings.HasPrefix(name, "<") {
		if len(row.text) > 0 {
			row.typ = "object"
			*out = append(*out, row)
		}

		d.rows(s, path, full+".", "", out)

		return
	}

	for _, ref := range docRef.FindAllString(src, -1) {
		d.see(ref, at)
	}

	row.typ, row.def = d.typ(f.Value)
	*out = append(*out, row)
}

// see records the first path of a definition.
func (d *fieldsDoc) see(name, path string) {
	def := d.defs[name]
	if _, ok := d.path[name]; ok || def == nil {
		return
	}

	d.path[name] = path

	// Another name of an object, like #SandboxImage: the same section.
	if alias, ok := def.Value.(*ast.Ident); ok && isObject(d.defs[alias.Name].Value) {
		d.see(alias.Name, path)
		d.defs[name] = d.defs[alias.Name]

		return
	}

	if isObject(def.Value) {
		d.queue = append(d.queue, name)

		return
	}

	d.types = append(d.types, name)

	for _, ref := range docRef.FindAllString(source(def.Value), -1) {
		d.see(ref, path)
	}
}

// typ gives the type cell and the default cell of a value.
func (d *fieldsDoc) typ(x ast.Expr) (string, string) {
	src := source(x)

	var def string

	if u, ok := leftmost(x).(*ast.UnaryExpr); ok && u.Op == token.MUL {
		def = "`" + source(u.X) + "`"
		src = strings.TrimPrefix(src, source(u)+" | ")
	}

	src = docParams.ReplaceAllString(src, "")

	// A parameter of the object ("#c"): the field that uses it gives the value.
	if strings.HasPrefix(def, "`#") {
		def = ""
	}

	out := docRef.ReplaceAllStringFunc(src, func(ref string) string {
		if dd := d.defs[ref]; dd != nil && isObject(dd.Value) && d.path[ref] != "" {
			return "[" + ref[1:] + "](#" + anchor(d.path[ref]) + ")"
		}

		return ref[1:]
	})

	if !strings.Contains(out, "](") {
		out = "`" + out + "`"
	}

	return strings.ReplaceAll(out, "|", "\\|"), strings.ReplaceAll(def, "|", "\\|")
}

func leftmost(x ast.Expr) ast.Expr {
	for {
		b, ok := x.(*ast.BinaryExpr)
		if !ok {
			return x
		}

		x = b.X
	}
}

func isObject(x ast.Expr) bool {
	switch x := x.(type) {
	case *ast.StructLit:
		return true
	case *ast.BinaryExpr:
		return isObject(x.X) || isObject(x.Y)
	}

	return false
}

func label(l ast.Label) string {
	if a, ok := l.(*ast.ListLit); ok {
		return "<" + strings.ReplaceAll(strings.ReplaceAll(source(a.Elts[0]), "#", ""), `"`, "") + ">"
	}

	name, _, err := ast.LabelName(l)
	if err != nil || strings.HasPrefix(name, "_") || strings.HasPrefix(name, "#") {
		return ""
	}

	return name
}

func condition(c *ast.Comprehension) string {
	last, ok := c.Clauses[len(c.Clauses)-1].(*ast.IfClause)
	if !ok {
		return ""
	}

	cond := source(last.Condition)
	if name, ok := strings.CutSuffix(cond, " != _|_"); ok {
		return "with `" + name + "`"
	}

	if name, ok := strings.CutSuffix(cond, " == _|_"); ok {
		return "without `" + name + "`"
	}

	return "`" + cond + "`"
}

func source(n ast.Node) string {
	b, err := format.Node(n, format.Simplify())
	if err != nil {
		return ""
	}

	var lines []string

	for line := range strings.Lines(string(b)) {
		if line = strings.TrimSpace(line); line != "" && !strings.HasPrefix(line, "//") {
			lines = append(lines, line)
		}
	}

	return strings.Join(lines, " ")
}

// comment gives the comment of a field on one line.
func comment(f *ast.Field) string {
	var words []string

	for _, g := range ast.Comments(f) {
		if g.Doc {
			words = append(words, strings.Fields(g.Text())...)
		}
	}

	return docEscape.Replace(strings.Join(words, " "))
}

// anchor is the anchor that GitHub gives to a title in code.
func anchor(title string) string {
	return strings.ReplaceAll(docNotSlug.ReplaceAllString(strings.ToLower(title), ""), " ", "-")
}

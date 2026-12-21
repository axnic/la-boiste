package main

import (
	"fmt"
	"path/filepath"
	"strings"

	"cuelang.org/go/cue"

	"la-boiste/internal/config"
	"la-boiste/internal/ui"
)

// check: a list of checks, each with a symbol (✓ passed, ✗ failed, ! warning, –
// skipped) and, for a failure, the faulty object in the style of the plan with the
// invalid line in red. All the errors are shown, not the first one. A check runs no
// command and uses no network.

// problem is one error: the object that holds it (container labels, outermost
// first), the line that is wrong and why.
type problem struct {
	path []string
	line string
	msg  string
	what string // the Host path that does not exist (tests read it)
	leaf string // the last element of the path of an error of CUE: a list index tells a list from an object
}

// row is one check.
type row struct {
	name   string
	detail string
	sym    ui.Symbol
	probs  []problem
	notes  []string // warnings under the line
	raw    []string // lines that are already formatted
}

func (r *row) fail(path []string, line, msg string, what ...string) {
	p := problem{path: path, line: line, msg: msg}
	if len(what) > 0 {
		p.what = what[0]
	}
	r.probs = append(r.probs, p)
}

// checkCmd is la-boiste check.
func checkCmd(u *ui.UI, file string, args []string) error {
	if _, err := parseFlags("check", args, 0, nil); err != nil {
		return err
	}
	if file == "" {
		f, err := discover()
		if err != nil {
			return err
		}
		file = f
	}
	abs, err := filepath.Abs(file)
	if err != nil {
		return err
	}
	v, loadErr := config.Load(abs)
	name := filepath.Base(filepath.Dir(abs))
	if v.Exists() {
		if n, e := v.LookupPath(cue.ParsePath("name")).String(); e == nil && n != "" {
			name = n
		}
	}
	fmt.Fprintf(u.Out, "%s %s  %s\n\n", u.Pen.S("1", "Checking"), u.Pen.S("1", name), u.Pen.S("2", file))

	rows := append(configRows(u.Pen, v, loadErr, abs), hostRow())
	t := printRows(u, rows)
	fmt.Fprintln(u.Out)
	return t.print(u, name)
}

// configRows is the checks of the configuration: the syntax, then the schema,
// then the semantic checks, as far as the file allows.
func configRows(p ui.Pen, v cue.Value, loadErr error, abs string) []*row {
	var rows []*row
	skipped := func(why string, names ...string) {
		for _, n := range names {
			rows = append(rows, &row{name: n, detail: why, sym: ui.Skip})
		}
	}
	switch {
	case loadErr != nil && !v.Exists():
		// The file does not parse: show the lines around the error.
		r := &row{name: "Configuration", detail: "the file does not parse", sym: ui.Failed}
		_, lines := cueProblems(v, loadErr, abs)
		r.raw = sourceLines(p, lines, loadErr)
		if len(r.raw) == 0 {
			r.raw = []string{"      " + p.S("31", loadErr.Error())}
		}
		rows = append(rows, r)
		skipped("needs a valid configuration", "Other checks")
	case loadErr != nil:
		by, _ := cueProblems(v, loadErr, abs)
		for _, sec := range sections {
			r := &row{name: sec, sym: ui.Done, detail: "valid against the schema"}
			if ps := by[sec]; len(ps) > 0 {
				r.sym, r.probs = ui.Failed, ps
			}
			rows = append(rows, r)
		}
		skipped("needs a valid configuration", "Commands", "Host keys")
	default:
		spec, _, derr := config.Decode(v, filepath.Dir(abs))
		if derr != nil {
			rows = append(rows, &row{name: "Configuration", sym: ui.Failed, detail: derr.Error()})
			skipped("needs a valid configuration", "Other checks")
			break
		}
		rows = append(rows, semantic(spec, abs)...)
	}
	return rows
}

// tally counts the rows by result.
type tally struct{ pass, failed, warn, skip, errs int }

// printRows writes the rows, with the notes and the faulty lines under each,
// and counts them.
func printRows(u *ui.UI, rows []*row) tally {
	var t tally
	w := 14
	for _, r := range rows {
		if r.sym == ui.Done && len(r.notes) > 0 {
			r.sym = ui.Warn
		}
		if len(r.probs) > 0 {
			r.sym = ui.Failed
			r.detail = fmt.Sprintf("%d error", len(r.probs))
			if len(r.probs) > 1 {
				r.detail += "s"
			}
		}
		switch r.sym {
		case ui.Done:
			t.pass++
		case ui.Failed:
			t.failed++
			t.errs += max(1, len(r.probs))
		case ui.Warn:
			t.warn++
		default:
			t.skip++
		}
		fmt.Fprintf(u.Out, "  %s %s %s\n", u.Pen.Symbol(r.sym), u.Pen.S("1", fmt.Sprintf("%-*s", w, r.name)), strings.TrimRight(r.detail, " "))
		for _, n := range r.raw {
			fmt.Fprintln(u.Out, n)
		}
		for _, n := range r.notes {
			fmt.Fprintln(u.Out, "      "+u.Pen.S("33", n))
		}
		if len(r.probs) > 0 {
			for _, l := range frame(u.Pen, r.probs) {
				fmt.Fprintln(u.Out, l)
			}
			fmt.Fprintln(u.Out)
		}
	}
	return t
}

func plural(n int, one, many string) string {
	if n == 1 {
		return fmt.Sprintf("%d %s", n, one)
	}
	return fmt.Sprintf("%d %s", n, many)
}

// print writes the result line; a failed check ends with exit code 1.
func (t tally) print(u *ui.UI, name string) error {
	stats := []string{fmt.Sprintf("%d passed", t.pass)}
	if t.failed > 0 {
		stats = append(stats, fmt.Sprintf("%d failed", t.failed))
	}
	if t.warn > 0 {
		stats = append(stats, plural(t.warn, "warning", "warnings"))
	}
	if t.skip > 0 {
		stats = append(stats, fmt.Sprintf("%d skipped", t.skip))
	}
	if t.failed > 0 {
		fmt.Fprintf(u.Out, "%s %s (%s). Nothing was started.\nFix the lines marked %s and run la-boiste check again.\n",
			u.Pen.S("1;31", "Result:"), strings.Join(stats, ", "), plural(t.errs, "error", "errors"), u.Pen.S("1;31", "✗"))
		return silentError{}
	}
	tail := fmt.Sprintf("%s is ready: la-boiste start", u.Pen.S("1", name))
	if t.warn > 0 {
		tail = fmt.Sprintf("%s can start.", u.Pen.S("1", name))
	}
	fmt.Fprintf(u.Out, "%s %s. %s\n", u.Pen.S("1;32", "Result:"), strings.Join(stats, ", "), tail)
	return nil
}

// silentError ends the command with exit code 1 and no message: it was shown.
type silentError struct{}

func (silentError) Error() string { return "" }

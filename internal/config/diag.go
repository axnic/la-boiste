package config

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"cuelang.org/go/cue"
	cueerrors "cuelang.org/go/cue/errors"
	"cuelang.org/go/cue/token"
)

// Diagnostic is one error of CUE (a syntax error or a schema violation), cut
// from the CUE types so that a renderer does not need them.
type Diagnostic struct {
	Path []string // the field that is wrong, outermost first; a list index is a number
	Msg  string   // the message of CUE, as it says it
	// Where CUE puts the error: the file base name, the line and the column
	// (Line is 0 when unknown).
	File      string
	Line, Col int
	// The first line of the file that CUE points at, trimmed, and the value that
	// starts at its column ("" if none).
	Src, Tok string
}

// Doc is the configuration as Load returns it: a CUE value, so that a caller
// does not import CUE to name its type.
type Doc = cue.Value

// Name returns the name of the environment in v, or "" if v has none.
func Name(v cue.Value) string {
	if !v.Exists() {
		return ""
	}

	n, _ := v.LookupPath(cue.ParsePath("name")).String()

	return n
}

// Diagnose turns an error of Load into diagnostics. It also returns the lines of
// file (nil if it cannot be read), so that a renderer can show them.
func Diagnose(err error, file string) ([]Diagnostic, []string) {
	var lines []string
	if b, e := os.ReadFile(file); e == nil {
		lines = strings.Split(string(b), "\n")
	}

	var ds []Diagnostic

	for _, ce := range cueerrors.Errors(err) {
		f, args := ce.Msg()
		pos := ce.Position()

		d := Diagnostic{Path: ce.Path(), Msg: fmt.Sprintf(f, args...), File: filepath.Base(pos.Filename()), Line: pos.Line(), Col: pos.Column()}
		for _, p := range append([]token.Pos{pos}, ce.InputPositions()...) {
			if n := p.Line(); n > 0 && n <= len(lines) && filepath.Base(p.Filename()) == filepath.Base(file) {
				d.Src = strings.TrimSpace(lines[n-1])
				d.Tok = tokenAt(lines[n-1], p.Column())

				break
			}
		}

		ds = append(ds, d)
	}

	return ds, lines
}

// tokenAt reads the value that starts at a column of a line: a string, or a word up
// to a comma or a closing bracket.
func tokenAt(line string, col int) string {
	if col < 1 || col > len(line) {
		return ""
	}

	r := line[col-1:]
	if r[0] == '"' {
		for i := 1; i < len(r); i++ {
			switch r[i] {
			case '\\':
				i++
			case '"':
				return r[:i+1]
			}
		}

		return ""
	}

	if i := strings.IndexAny(r, ",]} "); i >= 0 {
		return r[:i]
	}

	return r
}

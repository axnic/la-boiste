package main

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"cuelang.org/go/cue"
	cueerrors "cuelang.org/go/cue/errors"
	"cuelang.org/go/cue/token"

	"la-boiste/internal/ui"
)

// numRe tells a list index from a field.
var numRe = regexp.MustCompile(`^[0-9]+$`)

// frame writes the objects of the problems: "sandbox {", "allow_outbound = [", the
// wrong line in red with a ✗ in the margin, then the closers.
func frame(p ui.Pen, probs []problem) []string {
	var lines []string
	bad := func(depth int, text, msg string) string {
		return "  " + p.S("1;31", "✗") + "   " + strings.Repeat("    ", depth) + p.S("31", text) + "   " + p.S("31", "# "+msg)
	}
	var open []string // the containers that are open: their label and closer
	var close []string
	for _, pr := range probs {
		// Keep the containers that the problem shares with the last one.
		n := 0
		for n < len(open) && n < len(pr.path) && open[n] == pr.path[n] {
			n++
		}
		for len(open) > n {
			lines = append(lines, "      "+strings.Repeat("    ", len(open)-1)+p.S("2", close[len(close)-1]))
			open, close = open[:len(open)-1], close[:len(close)-1]
		}
		for i := n; i < len(pr.path); i++ {
			label, closer := pr.path[i]+" {", "}"
			next := pr.leaf
			if i+1 < len(pr.path) {
				next = pr.path[i+1]
			}
			switch {
			case i > 0 && numRe.MatchString(next):
				label, closer = pr.path[i]+" = [", "]"
			case i > 0:
				label = pr.path[i] + " = {"
			}
			lines = append(lines, "      "+strings.Repeat("    ", i)+p.S("2", label))
			open, close = append(open, pr.path[i]), append(close, closer)
		}
		lines = append(lines, bad(len(open), pr.line, pr.msg))
	}
	for len(open) > 0 {
		lines = append(lines, "      "+strings.Repeat("    ", len(open)-1)+p.S("2", close[len(close)-1]))
		open, close = open[:len(open)-1], close[:len(close)-1]
	}
	return lines
}

// nice shortens what CUE says: a long constraint is not readable.
func nice(msg string) string {
	if strings.HasPrefix(msg, "conflicting values ") && len(msg) > 90 {
		a, _, _ := strings.Cut(strings.TrimPrefix(msg, "conflicting values "), " and ")
		return "invalid value " + a + ": it does not satisfy the schema"
	}
	if len(msg) > 100 {
		return msg[:100] + "…"
	}
	return msg
}

// section says which check a path of the configuration belongs to.
func section(path []string) string {
	for _, c := range path {
		switch c {
		case "allowOutbound", "buildAllowOutbound":
			return "Network"
		case "secrets", "env", "registries", "buildSecrets":
			return "Secrets"
		case "mounts":
			return "Volumes"
		case "image":
			return "Image"
		}
	}
	switch {
	case len(path) > 0 && path[0] == "volumes":
		return "Volumes"
	case len(path) > 1 && path[1] == "mcp":
		return "MCP servers"
	}
	return "Configuration"
}

var sections = []string{"Configuration", "Volumes", "Network", "Secrets", "Image", "MCP servers"}

// cueProblems turns the errors of CUE into problems by check. file is the
// configuration (its lines give the wrong line).
func cueProblems(v cue.Value, err error, file string) (map[string][]problem, []string) {
	by := map[string][]problem{}
	var lines []string
	if b, e := os.ReadFile(file); e == nil {
		lines = strings.Split(string(b), "\n")
	}
	seen := map[string]bool{}
	for _, ce := range cueerrors.Errors(err) {
		f, args := ce.Msg()
		msg := nice(fmt.Sprintf(f, args...))
		path := ce.Path()
		line, tok := "", ""
		all := append([]token.Pos{ce.Position()}, ce.InputPositions()...)
		for _, pos := range all {
			if n := pos.Line(); n > 0 && n <= len(lines) && filepath.Base(pos.Filename()) == filepath.Base(file) {
				line = strings.TrimSpace(lines[n-1])
				tok = tokenAt(lines[n-1], pos.Column())
				break
			}
		}
		leaf := ""
		if len(path) > 0 {
			leaf, path = path[len(path)-1], path[:len(path)-1]
		}
		if strings.HasPrefix(leaf, "_") || strings.HasPrefix(leaf, "#") { // a helper of the schema: its cause is reported elsewhere
			continue
		}
		if tok != "" {
			if numRe.MatchString(leaf) {
				line = tok + ","
			} else {
				line = leaf + ": " + tok
			}
		}
		if line == "" {
			line = leaf
		}
		key := strings.Join(path, ".") + "|" + line + "|" + msg
		if seen[key] {
			continue
		}
		seen[key] = true
		sec := section(append(append([]string{}, path...), leaf))
		if sec == "Network" && len(msg) > 40 {
			msg = "invalid rule: expected a domain, an IP or a CIDR, with an optional port (1-65535) and /udp"
		}
		by[sec] = append(by[sec], problem{path: path, line: line, msg: msg, leaf: leaf})
	}
	return by, lines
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
			if r[i] == '\\' {
				i++
			} else if r[i] == '"' {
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

// sourceLines shows the lines around a syntax error, like a compiler.
func sourceLines(p ui.Pen, lines []string, err error) []string {
	for _, ce := range cueerrors.Errors(err) {
		pos := ce.Position()
		n := pos.Line()
		if n <= 0 || n > len(lines) {
			continue
		}
		f, a := ce.Msg()
		msg := nice(fmt.Sprintf(f, a...))
		var l []string
		l = append(l, "      "+p.S("2", fmt.Sprintf("%s:%d:%d", filepath.Base(pos.Filename()), n, pos.Column())))
		for i := max(1, n-1); i <= min(len(lines), n+1); i++ {
			if i == n {
				l = append(l, "  "+p.S("1;31", "✗")+"   "+p.S("1;31", fmt.Sprintf("%d |", i))+"  "+p.S("31", lines[i-1])+"   "+p.S("31", "# "+msg))
			} else {
				l = append(l, "      "+p.S("2", fmt.Sprintf("%d |", i))+"  "+p.S("2", lines[i-1]))
			}
		}
		return l
	}
	return nil
}

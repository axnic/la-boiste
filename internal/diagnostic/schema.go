package diagnostic

import (
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"la-boiste/internal/config"
)

// listIndex matches a path element that is a list index, not a field name.
var listIndex = regexp.MustCompile(`^[0-9]+$`)

// IsListIndex reports whether a path element is a list index.
func IsListIndex(element string) bool { return listIndex.MatchString(element) }

// schemaChecks is the checks that a schema error falls in, in the order of the report.
var schemaChecks = []string{"Configuration", "Volumes", "Network", "Secrets", "Image", "MCP servers"}

// useImageTip explains a conflict on sandbox.image.from: the #use helpers
// add the managed image, so a reference or a Dockerfile cannot also be set.
const useImageTip = "#use installs the harness in the managed image. " +
	"For an image that is a reference or a Dockerfile, pass #install: false."

// invalidRule replaces the long message of CUE for a wrong network rule.
const invalidRule = "invalid rule: expected a domain, an IP or a CIDR, with an optional port (1-65535) and /udp"

// Configuration checks the syntax and the schema of the configuration file.
// doc and loadErr are the result of config.Load(file).
//
// When the file is valid, Configuration returns its decoded spec and no
// check: the caller then runs Semantic. Otherwise the spec is nil and the
// checks say what is wrong; the checks that need a valid file are skipped.
func Configuration(doc config.Doc, loadErr error, file string) (*config.Spec, []Check) {
	needsValid := func(names ...string) []Check {
		var checks []Check
		for _, n := range names {
			checks = append(checks, Check{Name: n, Status: Skipped, Detail: "needs a valid configuration"})
		}

		return checks
	}

	switch {
	case loadErr != nil && !doc.Exists():
		syntax := Check{Name: "Configuration", Status: Failed, Detail: "the file does not parse", Excerpt: excerpt(loadErr, file)}

		return nil, append([]Check{syntax}, needsValid("Other checks")...)
	case loadErr != nil:
		byCheck, source := schemaProblems(loadErr, file)

		var checks []Check

		for _, n := range schemaChecks {
			c := Check{Name: n, Status: Passed, Detail: "valid against the schema", Problems: byCheck[n]}
			if n == "Image" && imageFromConflict(c.Problems, source) {
				c.Tip = useImageTip
			}

			checks = append(checks, c)
		}

		return nil, append(checks, needsValid("Commands", "Host keys")...)
	}

	spec, _, err := config.Decode(doc, filepath.Dir(file))
	if err != nil {
		decode := Check{Name: "Configuration", Status: Failed, Detail: err.Error()}

		return nil, append([]Check{decode}, needsValid("Other checks")...)
	}

	return spec, nil
}

// schemaProblems turns the schema errors of the configuration into problems,
// by the name of their check. It also returns the lines of the file.
func schemaProblems(err error, file string) (map[string][]Problem, []string) {
	byCheck := map[string][]Problem{}
	diagnostics, lines := config.Diagnose(err, file)
	seen := map[string]bool{}

	for _, d := range diagnostics {
		msg := shorten(d.Msg)
		path, line := d.Path, d.Src

		leaf := ""
		if len(path) > 0 {
			leaf, path = path[len(path)-1], path[:len(path)-1]
		}
		// A hidden field or a definition is a helper of the schema: the error
		// that caused it is also reported on the field of the user.
		if strings.HasPrefix(leaf, "_") || strings.HasPrefix(leaf, "#") {
			continue
		}

		if d.Tok != "" {
			switch {
			case d.Tok == leaf+":": // CUE points at the label: show the whole field
				line = d.Src
			case IsListIndex(leaf):
				line = d.Tok + ","
			default:
				line = leaf + ": " + d.Tok
			}
		}

		if line == "" {
			line = leaf
		}
		// CUE reports the same error once for each branch of a disjunction.
		key := strings.Join(path, ".") + "|" + line + "|" + msg
		if seen[key] {
			continue
		}

		seen[key] = true

		name := checkOf(append(append([]string{}, path...), leaf))
		if name == "Network" && len(msg) > 40 {
			msg = invalidRule
		}

		byCheck[name] = append(byCheck[name], Problem{Path: path, Leaf: leaf, Line: line, Message: msg})
	}

	return byCheck, lines
}

// imageFromConflict reports whether the user sets sandbox.image.from in a
// file that calls a #use helper: #use also sets it, so the frequent cause is
// a missing #install: false. CUE also reports the from of #use on any error
// of the image: that line does not count.
func imageFromConflict(problems []Problem, lines []string) bool {
	callsUse := slices.ContainsFunc(lines, func(l string) bool { return strings.Contains(l, ".#use") })
	if !callsUse {
		return false
	}

	return slices.ContainsFunc(problems, func(p Problem) bool {
		atFrom := slices.Equal(p.Path, []string{"sandbox", "image"}) && p.Leaf == "from"

		return atFrom && !strings.Contains(p.Line, "#use")
	})
}

// checkOf names the check that a path of the configuration belongs to.
func checkOf(path []string) string {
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

// shorten makes a message of CUE readable: CUE prints a long constraint in full.
func shorten(msg string) string {
	if strings.HasPrefix(msg, "conflicting values ") && len(msg) > 90 {
		value, _, _ := strings.Cut(strings.TrimPrefix(msg, "conflicting values "), " and ")

		return "invalid value " + value + ": it does not satisfy the schema"
	}

	if len(msg) > 100 {
		return msg[:100] + "…"
	}

	return msg
}

// excerpt finds the place of a syntax error in file, and the lines around it.
// When no place is known, the excerpt holds the error message only.
func excerpt(err error, file string) *Excerpt {
	diagnostics, lines := config.Diagnose(err, file)
	for _, d := range diagnostics {
		n := d.Line
		if n <= 0 || n > len(lines) {
			continue
		}

		first := max(1, n-1)

		return &Excerpt{
			File:    d.File,
			Line:    n,
			Col:     d.Col,
			Message: shorten(d.Msg),
			First:   first,
			Lines:   lines[first-1 : min(len(lines), n+1)],
		}
	}

	return &Excerpt{Message: err.Error()}
}

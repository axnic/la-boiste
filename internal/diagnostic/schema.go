package diagnostic

import (
	"cmp"
	"errors"
	"io/fs"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"la-boiste/internal/config"
)

// listIndex matches a path element that is a list index, not a field name.
var listIndex = regexp.MustCompile(`^[0-9]+$`)

// IsListIndex reports whether a path element is a list index.
func IsListIndex(element string) bool { return listIndex.MatchString(element) }

// schemaChecks is the checks that a schema error falls in, in the order of the report.
var schemaChecks = []string{"Configuration", "Volumes", "Network", "Secrets", "Image", "MCP servers"}

// oldMise is the message for "image: from: mise", the form that the "mise"
// library replaced.
const oldMise = `"from: mise" does not exist any more: import "la-boiste.dev/boiste/mise" and unify mise.#Sandbox & {#mise: {...}} into sandbox (see docs/configuration/mise.md)`

// ruleFields names the field that a rule across fields of the schema is
// about, by the hidden field that holds its error().
var ruleFields = map[string]string{
	"_sendToError":           "secrets",
	"_envAndSecretError":     "secrets",
	"_undeclaredVolumeError": "volumes",
	"_diskMountedTwiceError": "volumes",
}

// invalidRule replaces the long message of CUE for a wrong network rule.
const invalidRule = "invalid rule: expected a domain, an IP or a CIDR, with an optional port (1-65535) and /udp"

// invalidImage replaces the long message of CUE for a wrong image reference.
const invalidImage = "invalid image reference: expected [host[:port]/]path[:tag][@digest], for example \"ghcr.io/org/app:1.2.3\" (no placeholder like <version>)"

// ipv6Rule replaces it for an IPv6 rule: the schema refuses IPv6 on purpose
// (docs/configuration/network.md).
const ipv6Rule = "IPv6 rules are not supported"

// listToSet is the message for the old list form of a field that is a set now.
const listToSet = `this field is a set: write {"value": true} instead of ["value"]`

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
	case errors.Is(loadErr, fs.ErrNotExist):
		missing := Check{Name: "Configuration", Status: Failed, Detail: "the file does not exist"}

		return nil, append([]Check{missing}, needsValid("Other checks")...)
	case isVersion(loadErr):
		version := Check{Name: "Configuration", Status: Failed, Detail: loadErr.Error()}

		return nil, append([]Check{version}, needsValid("Other checks")...)
	case loadErr != nil && !doc.Exists():
		syntax := Check{Name: "Configuration", Status: Failed, Detail: "the file does not parse", Excerpt: excerpt(loadErr, file)}

		return nil, append([]Check{syntax}, needsValid("Other checks")...)
	case loadErr != nil:
		byCheck, _ := schemaProblems(loadErr, file)
		if len(byCheck) == 0 {
			// Never report a file that CUE refuses as valid.
			byCheck["Configuration"] = []Problem{{Message: shorten(loadErr.Error())}}
		}

		// An error with no field is about the whole file: no other check can pass.
		if root := byCheck["Configuration"]; slices.ContainsFunc(root, func(p Problem) bool { return p.Leaf == "" && len(p.Path) == 0 }) {
			whole := Check{Name: "Configuration", Status: Failed, Problems: root}

			return nil, append([]Check{whole}, needsValid("Other checks")...)
		}

		var checks []Check

		for _, n := range schemaChecks {
			checks = append(checks, Check{Name: n, Status: Passed, Detail: "valid against the schema", Problems: byCheck[n]})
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

func isVersion(err error) bool {
	_, ok := errors.AsType[*config.VersionError](err)

	return ok
}

// schemaProblems turns the schema errors of the configuration into problems,
// by the name of their check. It also returns the lines of the file.
func schemaProblems(err error, file string) (map[string][]Problem, []string) {
	byCheck := map[string][]Problem{}
	rules := map[string][]Problem{} // not a disjunction: holdsDeeper does not apply
	diagnostics, lines := config.Diagnose(err, file)
	seen := map[string]bool{}

	for _, d := range diagnostics {
		msg := shorten(d.Msg)
		path, line := d.Path, ""

		leaf := ""
		if len(path) > 0 {
			leaf, path = path[len(path)-1], path[:len(path)-1]
		}

		rule := strings.HasPrefix(leaf, "_") && strings.HasSuffix(leaf, "Error")
		switch {
		case rule:
			// A rule across fields: its error() is in a hidden field of the
			// machine or of the root. Show it on the field that the rule is about.
			leaf = ruleFields[leaf]
			line = leaf
		case strings.HasPrefix(leaf, "_") || strings.HasPrefix(leaf, "#"):
			// Another hidden field or a definition is a helper of the schema:
			// the error that caused it is also reported on the field of the user.
			continue
		default:
			line = lineOf(d, leaf)
		}

		name := checkOf(append(append([]string{}, path...), leaf))
		msg = friendlyMessage(name, leaf, msg, d.Tok)

		msg = specialMessage(d.Msg, path, leaf, msg)

		// A rule is the key of a set: CUE refuses the key as "field not allowed".
		if r, ok := badRuleKey(path, leaf, d.Msg); ok {
			line, msg = leaf, ruleMessage(r)
		}

		// CUE reports the same error once for each branch of a disjunction.
		key := strings.Join(path, ".") + "|" + line + "|" + msg
		if seen[key] {
			continue
		}

		seen[key] = true

		p := Problem{Path: path, Leaf: leaf, Line: line, Message: msg}
		if rule {
			rules[name] = append(rules[name], p)
		} else {
			byCheck[name] = append(byCheck[name], p)
		}
	}

	for name, problems := range byCheck {
		byCheck[name] = slices.DeleteFunc(problems, func(p Problem) bool { return holdsDeeper(p, problems) })
	}

	for name, problems := range rules {
		byCheck[name] = append(byCheck[name], problems...)
	}

	return byCheck, lines
}

// specialMessage replaces the message of two known mistakes: the old
// "from: mise" form, and a list where a set is needed.
func specialMessage(raw string, path []string, leaf, msg string) string {
	switch {
	case leaf == "mise" && raw == "field not allowed" && len(path) > 0 && path[len(path)-1] == "from":
		return oldMise
	case strings.Contains(raw, "mismatched types list and struct"):
		return listToSet
	}

	return msg
}

// lineOf is the line of the configuration that a schema error is on, as the
// file writes it. leaf is the last element of the path of the error.
func lineOf(d config.Diagnostic, leaf string) string {
	switch {
	case leaf == "": // no field to name: show what the file holds there
		return cmp.Or(d.Src, d.Tok)
	case d.Tok == "":
		if d.Src != "" {
			return d.Src
		}

		return leaf
	case d.Tok == leaf+":": // CUE points at the label: show the whole field
		return d.Src
	case strings.HasSuffix(d.Tok, ":"): // CUE points at the label of a parent
		return leaf
	case IsListIndex(leaf):
		return d.Tok + ","
	default:
		return leaf + ": " + d.Tok
	}
}

// holdsDeeper reports whether another problem is in a field under the field of
// p. Then p is the summary of a disjunction ("2 errors in empty disjunction")
// or the error of another branch of it: the deeper problem is the cause.
func holdsDeeper(p Problem, problems []Problem) bool {
	field := append(slices.Clone(p.Path), p.Leaf)

	return slices.ContainsFunc(problems, func(o Problem) bool {
		return len(o.Path) >= len(field) && slices.Equal(o.Path[:len(field)], field)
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

	if len(msg) > 120 {
		return msg[:120] + "…"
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

// badRuleKey reports whether the error is a key of a set of rules that the
// schema refuses, and gives the rule.
func badRuleKey(path []string, leaf, msg string) (string, bool) {
	rule, err := strconv.Unquote(leaf)
	if err != nil || msg != "field not allowed" || len(path) == 0 || path[len(path)-1] != "allowOutbound" {
		return "", false
	}

	return rule, true
}

// ruleMessage is the message for a wrong rule or token of a rule.
func ruleMessage(rule string) string {
	if strings.Count(rule, ":") >= 2 { // "::1", "fe80::/10", "[::1]:443": no domain or IPv4 rule has two
		return ipv6Rule
	}

	return invalidRule
}

// friendlyMessage replaces the long message of CUE for a wrong rule or a wrong
// image reference.
func friendlyMessage(name, leaf, msg, tok string) string {
	switch {
	case len(msg) <= 40:
		return msg
	case name == "Network":
		return ruleMessage(tok)
	case name == "Image" && leaf == "from" && strings.HasPrefix(tok, `"`):
		return invalidImage
	}

	return msg
}

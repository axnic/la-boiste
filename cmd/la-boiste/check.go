package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"

	"cuelang.org/go/cue"
	cueerrors "cuelang.org/go/cue/errors"
	"cuelang.org/go/cue/token"

	"la-boiste/internal/approve"
	"la-boiste/internal/config"
	"la-boiste/internal/lock"
	"la-boiste/internal/plan"
	"la-boiste/internal/state"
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
		r.raw = sourceLines(u.Pen, lines, loadErr)
		if len(r.raw) == 0 {
			r.raw = []string{"      " + u.Pen.S("31", loadErr.Error())}
		}
		rows = append(rows, r)
		skipped("needs a valid configuration", "Other checks")
	case loadErr != nil:
		by, _ := cueProblems(v, loadErr, abs)
		total := 0
		for _, sec := range sections {
			r := &row{name: sec, sym: ui.Done, detail: "valid against the schema"}
			if ps := by[sec]; len(ps) > 0 {
				r.sym, r.probs = ui.Failed, ps
				total += len(ps)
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
	rows = append(rows, hostRow())

	var pass, failed, warn, skip, errs int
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
			pass++
		case ui.Failed:
			failed++
			errs += max(1, len(r.probs))
		case ui.Warn:
			warn++
		default:
			skip++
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
	count := func(n int, one, many string) string {
		if n == 1 {
			return fmt.Sprintf("%d %s", n, one)
		}
		return fmt.Sprintf("%d %s", n, many)
	}
	fmt.Fprintln(u.Out)
	stats := []string{fmt.Sprintf("%d passed", pass)}
	if failed > 0 {
		stats = append(stats, fmt.Sprintf("%d failed", failed))
	}
	if warn > 0 {
		stats = append(stats, count(warn, "warning", "warnings"))
	}
	if skip > 0 {
		stats = append(stats, fmt.Sprintf("%d skipped", skip))
	}
	if failed > 0 {
		fmt.Fprintf(u.Out, "%s %s (%s). Nothing was started.\nFix the lines marked %s and run la-boiste check again.\n",
			u.Pen.S("1;31", "Result:"), strings.Join(stats, ", "), count(errs, "error", "errors"), u.Pen.S("1;31", "✗"))
		return silentError{}
	}
	tail := fmt.Sprintf("%s is ready: la-boiste start", u.Pen.S("1", name))
	if warn > 0 {
		tail = fmt.Sprintf("%s can start.", u.Pen.S("1", name))
	}
	fmt.Fprintf(u.Out, "%s %s. %s\n", u.Pen.S("1;32", "Result:"), strings.Join(stats, ", "), tail)
	return nil
}

// silentError ends the command with exit code 1 and no message: it was shown.
type silentError struct{}

func (silentError) Error() string { return "" }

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

// hostRow checks the tools of the Host.
func hostRow() *row {
	r := &row{name: "Host", sym: ui.Done}
	var ok []string
	if b, err := exec.Command("msb", "--version").Output(); err != nil {
		r.sym, r.detail = ui.Failed, "msb is not installed (la-boiste needs it to run MicroVMs)"
		return r
	} else {
		f := strings.Fields(string(b))
		ok = append(ok, "msb "+strings.TrimPrefix(f[len(f)-1], "v"))
	}
	for _, t := range []string{"ssh", "git"} {
		if _, err := exec.LookPath(t); err != nil {
			r.sym, r.detail = ui.Warn, t+" is not installed"
			return r
		}
		ok = append(ok, t)
	}
	r.detail = strings.Join(ok, ", ")
	return r
}

// semantic checks what the schema cannot see in a valid configuration.
func semantic(s *config.Spec, file string) []*row {
	var rows []*row
	home, _ := os.UserHomeDir()
	ex := func(p string) string { // the path on the Host: ~ is the home folder
		if strings.HasPrefix(p, "~/") {
			return home + p[1:]
		}
		return p
	}
	exists := func(p string) bool {
		_, err := os.Stat(ex(p))
		return err == nil
	}
	rel := func(p string) string { return relTo(filepath.Dir(file), p) }
	rows = append(rows, &row{name: "Configuration", sym: ui.Done, detail: "parsed, valid against the schema"})

	// Volumes.
	vr := &row{name: "Volumes", sym: ui.Done}
	mounted := map[string]bool{}
	mounts := func(who string, w config.Workload) {
		for _, p := range keys(w.Mounts) {
			m := w.Mounts[p]
			if m.Kind == "file" {
				if !exists(m.Path) {
					vr.fail([]string{who, "mounts"}, fmt.Sprintf("%q = host file %s", p, rel(m.Path)), "the file does not exist", ex(m.Path))
				}
			} else {
				mounted[m.Name] = true
			}
		}
	}
	mounts("sandbox", s.Sandbox.Workload)
	for _, n := range keys(s.Toolset.MCP.Servers) {
		mounts("mcp "+n, s.Toolset.MCP.Servers[n].Workload)
	}
	vr.detail = fmt.Sprintf("%d declared, %d mounted", len(s.Volumes), len(mounted))
	rows = append(rows, vr)

	// Network.
	nr := &row{name: "Network", sym: ui.Done}
	rules, local := len(s.Allow()), 0
	for _, r := range s.Allow() {
		if plan.Local(r) {
			local++
		}
	}
	for _, n := range keys(s.Toolset.MCP.Servers) {
		rules += len(s.AllowMCP(n))
	}
	nr.detail = fmt.Sprintf("%d rules, none opens the local network", rules)
	if local > 0 {
		nr.detail = fmt.Sprintf("%d rules, %d opens the local network", rules, local)
	}
	rows = append(rows, nr)

	// Secrets, values, build secrets, registries.
	sr := &row{name: "Secrets", sym: ui.Done}
	count := 0
	src := func(path []string, label string, c config.Source) {
		count++
		switch {
		case c.File != "":
			if !exists(c.File) {
				sr.fail(path, fmt.Sprintf("%s = file %q", label, c.File), "the file does not exist", ex(c.File))
			}
		case c.Env != "":
			if _, ok := os.LookupEnv(c.Env); !ok {
				sr.notes = append(sr.notes, fmt.Sprintf("the variable %s is not set (%s)", c.Env, strings.Join(path, " ")))
			}
		}
	}
	work := func(who string, w config.Workload, allow []string) {
		for _, n := range keys(w.Env) {
			if f := w.Env[n].From; f != nil {
				src([]string{who, "env"}, fmt.Sprintf("%q", n)+" = { from", *f)
			}
		}
		for _, n := range keys(w.Secrets) {
			sec := w.Secrets[n]
			src([]string{who, "secrets", fmt.Sprintf("%q = {", n)}, "from", sec.From)
			for _, h := range sec.SendTo {
				if !opensHTTPS(allow, h) {
					sr.notes = append(sr.notes, fmt.Sprintf("%s secret %s is sent to %s, but no rule opens HTTPS (port 443, tcp) to it", who, n, h))
				}
			}
		}
	}
	work("sandbox", s.Sandbox.Workload, s.Allow())
	for _, n := range keys(s.Toolset.MCP.Servers) {
		work("mcp "+n, s.Toolset.MCP.Servers[n].Workload, s.AllowMCP(n))
	}
	for _, h := range keys(s.Toolset.Registries) {
		src([]string{"registries", fmt.Sprintf("%q = {", h)}, "password_from", s.Toolset.Registries[h].Password.From)
	}
	sr.detail = "none"
	if count > 0 {
		sr.detail = fmt.Sprintf("%d sources, files exist", count)
	}
	rows = append(rows, sr)

	// Commands to approve.
	cr := &row{name: "Commands", sym: ui.Done, detail: "none"}
	if cmds := s.Commands(); len(cmds) > 0 {
		cr.detail = fmt.Sprintf("%d, run on the Host once approved", len(cmds))
		if d, err := state.Open(s.Name); err == nil {
			if pending, _ := approve.Pending(d, cmds); len(pending) > 0 {
				cr.sym, cr.detail = ui.Warn, fmt.Sprintf("%d will ask for your approval at the first start", len(pending))
				for _, c := range pending {
					cr.notes = append(cr.notes, c)
				}
			}
		}
	}
	rows = append(rows, cr)

	// Images.
	ir := &row{name: "Image", sym: ui.Done}
	var desc []string
	img := func(who string, i config.Image) {
		switch {
		case i.Ref != "":
			desc = append(desc, who+": reference")
		case i.Dockerfile != nil:
			desc = append(desc, who+": Dockerfile")
			if d := i.Dockerfile; d.Path != "" && !exists(d.Path) {
				ir.fail([]string{who, "image", "dockerfile"}, fmt.Sprintf("path = %q", rel(d.Path)), "the file does not exist", ex(d.Path))
			} else if d.Context != "" && !exists(d.Context) {
				ir.fail([]string{who, "image", "dockerfile"}, fmt.Sprintf("context = %q", rel(d.Context)), "the folder does not exist", ex(d.Context))
			}
		default:
			h := ""
			if i.Mise != nil && len(i.Mise.Harness) > 0 {
				h = " (" + strings.Join(i.Mise.Harness, ", ") + ")"
			}
			desc = append(desc, who+": managed"+h)
		}
		if i.Build != nil {
			for _, n := range keys(i.Build.Secrets) {
				if f := i.Build.Secrets[n].From; f.File != "" && !exists(f.File) {
					ir.fail([]string{who, "image", "build secrets"}, fmt.Sprintf("%q = file %q", n, f.File), "the file does not exist", ex(f.File))
				}
			}
		}
		if m := i.Mise; m != nil && m.Git != nil && m.Git.Sign != nil && m.Git.Sign.From != nil && m.Git.Sign.From.File != "" && !exists(m.Git.Sign.From.File) {
			ir.fail([]string{who, "image", "git"}, fmt.Sprintf("sign = file %q", m.Git.Sign.From.File), "the file does not exist", ex(m.Git.Sign.From.File))
		}
	}
	img("sandbox", s.Sandbox.Image)
	for _, n := range keys(s.Toolset.MCP.Servers) {
		img("mcp "+n, s.Toolset.MCP.Servers[n].Image)
	}
	ir.detail = strings.Join(desc, ", ")
	rows = append(rows, ir)

	mr := &row{name: "MCP servers", sym: ui.Done, detail: "none"}
	if n := len(s.Toolset.MCP.Servers); n > 0 {
		mr.detail = fmt.Sprintf("%d declared", n)
	}
	rows = append(rows, mr)

	// Host keys.
	kr := &row{name: "Host keys", sym: ui.Skip, detail: `no "auto" host key`}
	if lk, err := lock.Load(lock.Path(file)); err == nil {
		auto, todo := 0, 0
		for d, v := range plan.KnownHosts(s) {
			if v == "auto" {
				auto++
				if len(lk.KnownHosts[d]) == 0 {
					todo++
				}
			}
		}
		switch {
		case todo > 0:
			kr.sym, kr.detail = ui.Warn, fmt.Sprintf(`%d "auto" host key(s) not resolved: la-boiste lock`, todo)
		case auto > 0:
			kr.sym, kr.detail = ui.Done, fmt.Sprintf(`%d "auto" host key(s) recorded in Boistefile.lock`, auto)
		}
	}
	rows = append(rows, kr)
	return rows
}

// relTo shows a path relative to the folder of the file when it is below it.
func relTo(dir, p string) string {
	if r, err := filepath.Rel(dir, p); err == nil && !strings.HasPrefix(r, "..") {
		return r
	}
	return p
}

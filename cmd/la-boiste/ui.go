package main

import (
	"fmt"
	"os"
	"regexp"
	"sort"
	"strings"

	"golang.org/x/term"
)

// The look of the output, in the style of msb (clap) and docker compose: a symbol
// for each line (done, failed, warning, nothing to do), the kind in bold, the verb
// in the past tense, the time in grey. Errors are "error:" in bold red, then a
// "tip:" in bold green, then the usage. No colour when the output is not a terminal
// or NO_COLOR is set (--color=always|never decides).

// colorMode is --color: auto, always or never.
var colorMode = "auto"

// pen paints text for one output (it knows whether that output takes colours).
type pen bool

// out and errp are the pens of the standard output and of the standard error.
var out, errp pen

func penFor(f *os.File) pen {
	return pen(colorMode == "always" || colorMode == "auto" && os.Getenv("NO_COLOR") == "" && term.IsTerminal(int(f.Fd())))
}

func initColors() { out, errp = penFor(os.Stdout), penFor(os.Stderr) }

func (p pen) s(code, text string) string {
	if !p || text == "" {
		return text
	}
	return "\x1b[" + code + "m" + text + "\x1b[0m"
}

// step is one line of the feedback: "  ✓ Image    sandbox   Built   1m16s  9aab · 307 MiB".
type step struct {
	sym                     byte // 'o' done, 'x' failed, '!' warning, '-' nothing to do
	kind, name, verb, extra string
}

func (p pen) symbol(sym byte) string {
	switch sym {
	case 'o':
		return p.s("1;32", "✓")
	case 'x':
		return p.s("1;31", "✗")
	case '!':
		return p.s("1;33", "!")
	}
	return p.s("2", "–")
}

// line formats a step; nameW is the width of the name column.
func (p pen) line(s step, nameW int) string {
	verb := map[byte]string{'o': "1;32", 'x': "1;31", '!': "1;33", '-': "2"}[s.sym]
	pad := func(code, t string, w int) string {
		return p.s(code, t) + strings.Repeat(" ", max(0, w-len(t)))
	}
	return fmt.Sprintf("  %s %s %s %s %s", p.symbol(s.sym), pad("1", s.kind, 8), pad("", s.name, nameW), pad(verb, s.verb, 10), p.s("2", s.extra))
}

// show prints steps aligned on the longest name.
func (p pen) show(steps ...step) {
	w := 0
	for _, s := range steps {
		if len(s.name) > w {
			w = len(s.name)
		}
	}
	for _, s := range steps {
		fmt.Println(strings.TrimRight(p.line(s, w), " "))
	}
}

// header is the first line of a block of steps: "[+] Starting quickstart".
func (p pen) header(verb, name string) string { return " " + p.s("1", "[+] "+verb+" "+name) }

// --- errors --------------------------------------------------------------------

// cliError is an error shown like clap does: the message, the tip, the usage.
type cliError struct {
	msg   string // the wrong word, quoted in it, is painted
	word  string
	extra string // a line under the message
	tip   string // the quoted words of the tip are painted
	usage string // the command that was typed ("" for no usage)
	code  int
}

func (c *cliError) Error() string { return c.msg }

var quotedRe = regexp.MustCompile(`'([^']*)'`)

func (c *cliError) render(p pen) string {
	var b strings.Builder
	msg := c.msg
	if c.word != "" {
		msg = strings.Replace(msg, "'"+c.word+"'", "'"+p.s("1;31", c.word)+"'", 1)
	}
	fmt.Fprintf(&b, "%s %s\n", p.s("1;31", "error:"), msg)
	if c.extra != "" {
		fmt.Fprintf(&b, "  %s\n", p.s("2", c.extra))
	}
	if c.tip != "" {
		tip := quotedRe.ReplaceAllStringFunc(c.tip, func(m string) string { return "'" + p.s("1;32", m[1:len(m)-1]) + "'" })
		fmt.Fprintf(&b, "\n  %s %s\n", p.s("1;32", "tip:"), tip)
	}
	if c.usage != "" {
		fmt.Fprintf(&b, "\n%s %s\n\nFor more information, try '%s'.\n", p.s("1;33", "Usage:"), usageLine(p, c.usage), p.s("1;34", "--help"))
	}
	return b.String()
}

// usageLine paints "la-boiste plan [OPTIONS] [NAME]": the command in bold blue, the
// arguments in green.
func usageLine(p pen, u string) string {
	f := strings.Fields(u)
	i := 0
	for i < len(f) && !strings.HasPrefix(f[i], "[") && !strings.HasPrefix(f[i], "<") {
		i++
	}
	rest := make([]string, len(f)-i)
	for j := i; j < len(f); j++ {
		rest[j-i] = p.s("32", f[j])
	}
	return strings.TrimSpace(p.s("1;34", strings.Join(f[:i], " ")) + " " + strings.Join(rest, " "))
}

// tipError gives an error a tip, like clap.
func tipError(msg, tip string) error { return &cliError{msg: msg, tip: tip, code: 1} }

// similarTip is "a similar X exists: 'a'" or "some similar Xs exist: 'a', 'b'", or "".
func similarTip(kind, word string, cands []string) string {
	s := similar(word, cands)
	for i := range s {
		s[i] = "'" + s[i] + "'"
	}
	switch len(s) {
	case 0:
		return ""
	case 1:
		return "a similar " + kind + " exists: " + s[0]
	}
	return "some similar " + kind + "s exist: " + strings.Join(s, ", ")
}

// similar gives the candidates that look like word (Jaro similarity above 0.7, the
// rule of clap), the closest first, at most three.
func similar(word string, cands []string) []string {
	type sc struct {
		s string
		v float64
	}
	var l []sc
	for _, c := range cands {
		if v := jaro(word, c); v > 0.7 && c != word {
			l = append(l, sc{c, v})
		}
	}
	sort.SliceStable(l, func(i, j int) bool { return l[i].v > l[j].v })
	var out []string
	for i := 0; i < len(l) && i < 3; i++ {
		out = append(out, l[i].s)
	}
	return out
}

func jaro(a, b string) float64 {
	ra, rb := []rune(a), []rune(b)
	if len(ra) == 0 || len(rb) == 0 {
		return 0
	}
	win := max(len(ra), len(rb))/2 - 1
	if win < 0 {
		win = 0
	}
	ma, mb := make([]bool, len(ra)), make([]bool, len(rb))
	m := 0
	for i := range ra {
		for j := max(0, i-win); j <= min(len(rb)-1, i+win); j++ {
			if !mb[j] && ra[i] == rb[j] {
				ma[i], mb[j] = true, true
				m++
				break
			}
		}
	}
	if m == 0 {
		return 0
	}
	t, k := 0, 0
	for i := range ra {
		if ma[i] {
			for !mb[k] {
				k++
			}
			if ra[i] != rb[k] {
				t++
			}
			k++
		}
	}
	mm := float64(m)
	return (mm/float64(len(ra)) + mm/float64(len(rb)) + (mm-float64(t)/2)/mm) / 3
}

// --- the commands --------------------------------------------------------------

type command struct {
	name, group, desc, args string
	aliases                 []string
}

var commands = []command{
	{"start", "Environment", "Start the environment (builds, validates, creates the sandbox)", "[NAME] [OPTIONS]", nil},
	{"stop", "Environment", "Stop the environment", "[NAME]", nil},
	{"rebuild", "Environment", "Create a new sandbox from rebuilt images", "[NAME] [OPTIONS]", nil},
	{"build", "Environment", "Build the missing and stale images, without starting", "[NAME] [OPTIONS]", nil},
	{"remove", "Environment", "Remove the sandbox, its images and the state", "[NAME]", []string{"rm"}},
	{"list", "Inspect", "List the environments of the Host", "[OPTIONS]", []string{"ls"}},
	{"status", "Inspect", "Show the daemon, the sandbox and what is stale", "[NAME] [OPTIONS]", nil},
	{"plan", "Inspect", "Show what start would change", "[NAME] [OPTIONS]", nil},
	{"check", "Inspect", "Check the configuration and the Host", "", nil},
	{"logs", "Inspect", "Show the log of the daemon", "[NAME] [OPTIONS]", nil},
	{"ssh", "Use", "Open a shell, or run one command, in the sandbox", "[NAME] [-- CMD]", nil},
	{"volume", "Host", "List or remove the volumes (ls, rm, prune)", "<COMMAND>", []string{"vol"}},
	{"image", "Host", "List or remove the images built by la-boiste (ls, rm, prune)", "<COMMAND>", nil},
	{"lock", "Use", `Resolve the "auto" host keys of Boistefile.lock`, "[OPTIONS]", nil},
}

// canonical gives the name of a command, whatever its alias.
func canonical(name string) string {
	for _, c := range commands {
		if c.name == name {
			return name
		}
		for _, a := range c.aliases {
			if a == name {
				return c.name
			}
		}
	}
	return ""
}

func commandNames() []string {
	var l []string
	for _, c := range commands {
		l = append(l, c.name)
	}
	return l
}

// usageOf is the usage line of a command ("la-boiste plan [OPTIONS] [NAME]").
func usageOf(name string) string {
	for _, c := range commands {
		if c.name == name {
			return strings.TrimSpace("la-boiste " + c.name + " " + c.args)
		}
	}
	return "la-boiste [OPTIONS] <COMMAND>"
}

// helpText is the help of la-boiste, in groups.
func helpText(p pen) string {
	var b strings.Builder
	fmt.Fprintf(&b, "la-boiste: run AI coding agents in a MicroVM sandbox\n\n%s %s\n", p.s("1;33", "Usage:"), usageLine(p, "la-boiste [OPTIONS] <COMMAND>"))
	for _, g := range []string{"Environment", "Inspect", "Use", "Host"} {
		fmt.Fprintf(&b, "\n%s\n", p.s("1;33", g+":"))
		for _, c := range commands {
			if c.group != g {
				continue
			}
			al := ""
			if len(c.aliases) > 0 {
				al = "  [aliases: " + strings.Join(c.aliases, ", ") + "]"
			}
			fmt.Fprintf(&b, "  %s %s%s\n", p.s("1;34", fmt.Sprintf("%-9s", c.name)), c.desc, al)
		}
	}
	fmt.Fprintf(&b, "\n%s\n  %s, %s %s  Configuration file (default: Boistefile, then Boistefile.cue)\n      %s %s    auto, always or never (default: auto)\n  %s, %s            Print help\n",
		p.s("1;33", "Options:"), p.s("32", "-c"), p.s("32", "--config"), p.s("32", "<FILE>"), p.s("32", "--color"), p.s("32", "<WHEN>"), p.s("32", "-h"), p.s("32", "--help"))
	fmt.Fprintf(&b, "\nThe commands on one environment take its %s: la-boiste stop quickstart\n", p.s("32", "<NAME>"))
	return b.String()
}

// home shows a path under the home folder with ~.
func home(p string) string {
	if h, err := os.UserHomeDir(); err == nil && strings.HasPrefix(p, h+"/") {
		return "~" + p[len(h):]
	}
	return p
}

// table prints rows of cells (text, colour code), aligned on the longest cell.
func table(rows [][][2]string) {
	var w []int
	for _, r := range rows {
		for i, c := range r {
			if i >= len(w) {
				w = append(w, 0)
			}
			w[i] = max(w[i], len(c[0]))
		}
	}
	for _, r := range rows {
		var line []string
		for i, c := range r {
			line = append(line, out.s(c[1], c[0])+strings.Repeat(" ", w[i]-len(c[0])))
		}
		fmt.Println(strings.TrimRight(strings.Join(line, "  "), " "))
	}
}

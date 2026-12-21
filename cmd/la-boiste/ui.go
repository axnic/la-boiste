package main

import (
	"fmt"
	"os"
	"slices"
	"sort"
	"strings"
	"time"

	"la-boiste/internal/ui"
)

// The look of the output is in internal/ui. Here: the commands, their help and
// the "did you mean" of a wrong word.

// similarTip is the tip of the candidates that look like word (see tipFor).
func similarTip(kind, word string, cands []string) string { return tipFor(kind, similar(word, cands)) }

// tipFor is "a similar X exists: 'a'" or "some similar Xs exist: 'a', 'b'", or "".
func tipFor(kind string, s []string) string {
	s = slices.Clone(s)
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
func helpText(p ui.Pen) string {
	var b strings.Builder
	fmt.Fprintf(&b, "la-boiste: run AI coding agents in a MicroVM sandbox\n\n%s %s\n", p.S("1;33", "Usage:"), p.UsageLine("la-boiste [OPTIONS] <COMMAND>"))
	for _, g := range []string{"Environment", "Inspect", "Use", "Host"} {
		fmt.Fprintf(&b, "\n%s\n", p.S("1;33", g+":"))
		for _, c := range commands {
			if c.group != g {
				continue
			}
			al := ""
			if len(c.aliases) > 0 {
				al = "  [aliases: " + strings.Join(c.aliases, ", ") + "]"
			}
			fmt.Fprintf(&b, "  %s %s%s\n", p.S("1;34", fmt.Sprintf("%-9s", c.name)), c.desc, al)
		}
	}
	fmt.Fprintf(&b, "\n%s\n  %s, %s %s  Configuration file (default: Boistefile, then Boistefile.cue)\n      %s %s    auto, always or never (default: auto)\n  %s, %s            Print help\n",
		p.S("1;33", "Options:"), p.S("32", "-c"), p.S("32", "--config"), p.S("32", "<FILE>"), p.S("32", "--color"), p.S("32", "<WHEN>"), p.S("32", "-h"), p.S("32", "--help"))
	fmt.Fprintf(&b, "\nThe commands on one environment take its %s: la-boiste stop quickstart\n", p.S("32", "<NAME>"))
	return b.String()
}

// home shows a path under the home folder with ~.
func home(p string) string {
	if h, err := os.UserHomeDir(); err == nil && strings.HasPrefix(p, h+"/") {
		return "~" + p[len(h):]
	}
	return p
}

// step is a line of feedback (see ui.Step).
func step(sym ui.Symbol, kind, name, verb, extra string) ui.Step {
	return ui.Step{Sym: sym, Kind: kind, Name: name, Verb: verb, Extra: extra}
}

// describe is the one-line description of a command.
func describe(name string) string {
	for _, c := range commands {
		if c.name == name {
			return c.desc
		}
	}
	return ""
}

// took is a duration for the feedback: "0.3s", "1m16s".
func took(since time.Time) string {
	d := time.Since(since)
	if d < 10*time.Second {
		return fmt.Sprintf("%.1fs", d.Seconds())
	}
	return d.Round(time.Second).String()
}

func words(d time.Duration) string {
	n, unit := int(d.Seconds()), "second"
	switch {
	case d < time.Second:
		return "less than a second"
	case d >= 24*time.Hour:
		n, unit = int(d.Hours()/24), "day"
	case d >= time.Hour:
		n, unit = int(d.Hours()), "hour"
	case d >= time.Minute:
		n, unit = int(d.Minutes()), "minute"
	}
	if n != 1 {
		unit += "s"
	}
	return fmt.Sprintf("%d %s", n, unit)
}

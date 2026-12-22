package main

import (
	"cmp"
	"fmt"
	"os"
	"slices"
	"strings"
	"time"

	"golang.org/x/term"

	"la-boiste/internal/render"
)

// The look of the output is in internal/render. Here: the "did you mean" of a wrong
// word, and the small formats of the feedback.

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
	slices.SortStableFunc(l, func(a, b sc) int { return cmp.Compare(b.v, a.v) })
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

// home shows a path under the home folder with ~.
func home(p string) string {
	if h, err := os.UserHomeDir(); err == nil && strings.HasPrefix(p, h+"/") {
		return "~" + p[len(h):]
	}
	return p
}

// step is a line of feedback (see render.Step).
func step(sym render.Symbol, kind, name, verb, extra string) render.Step {
	return render.Step{Sym: sym, Kind: kind, Name: name, Verb: verb, Extra: extra}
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

// isTerminal reports a terminal on the standard input: a question can be asked.
func isTerminal() bool { return term.IsTerminal(int(os.Stdin.Fd())) }

package main

import (
	"cmp"
	"os"
	"slices"
	"strings"

	"golang.org/x/term"
)

// The "did you mean" tip of a wrong word: a subcommand, a flag, a value or a
// name. It follows the rule of clap, so that the errors read like the ones of
// clap. Only the error messages of the CLI use it; the look of the output is in
// internal/render.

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

// jaro is the Jaro similarity of a and b: 1 for the same word, 0 for nothing in
// common.
func jaro(a, b string) float64 {
	ra, rb := []rune(a), []rune(b)
	if len(ra) == 0 || len(rb) == 0 {
		return 0
	}

	win := max(max(len(ra), len(rb))/2-1, 0)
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

// isTerminal reports a terminal on the standard input: a question can be asked.
func isTerminal() bool { return term.IsTerminal(int(os.Stdin.Fd())) }

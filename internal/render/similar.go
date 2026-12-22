package render

import (
	"cmp"
	"slices"
	"strings"
)

// The "did you mean" tip of a wrong word: a subcommand, a flag, a value or a
// name. It follows the rule of clap, so that the errors read like the ones of
// clap.

// SimilarTip is the tip of the candidates that look like word (see Tip).
func SimilarTip(kind, word string, candidates []string) string {
	return Tip(kind, similar(word, candidates))
}

// Tip is "a similar X exists: 'a'" or "some similar Xs exist: 'a', 'b'", or
// "" when there is no similar word.
func Tip(kind string, similar []string) string {
	quoted := make([]string, len(similar))
	for i, word := range similar {
		quoted[i] = "'" + word + "'"
	}

	switch len(quoted) {
	case 0:
		return ""
	case 1:
		return "a similar " + kind + " exists: " + quoted[0]
	}

	return "some similar " + kind + "s exist: " + strings.Join(quoted, ", ")
}

// similar gives the candidates that look like word (Jaro similarity above
// 0.7, the rule of clap), the closest first, at most three.
func similar(word string, candidates []string) []string {
	type scored struct {
		candidate string
		score     float64
	}

	var closest []scored

	for _, c := range candidates {
		if score := jaro(word, c); score > 0.7 && c != word {
			closest = append(closest, scored{c, score})
		}
	}

	slices.SortStableFunc(closest, func(a, b scored) int { return cmp.Compare(b.score, a.score) })

	out := make([]string, 0, min(len(closest), 3))
	for _, s := range closest[:min(len(closest), 3)] {
		out = append(out, s.candidate)
	}

	return out
}

// jaro is the Jaro similarity of a and b: 1 for the same word, 0 for nothing
// in common.
func jaro(a, b string) float64 {
	runesA, runesB := []rune(a), []rune(b)
	if len(runesA) == 0 || len(runesB) == 0 {
		return 0
	}

	// Two runes match when they are equal and at most window apart.
	window := max(max(len(runesA), len(runesB))/2-1, 0)
	matchedA, matchedB := make([]bool, len(runesA)), make([]bool, len(runesB))
	matches := 0

	for i := range runesA {
		for j := max(0, i-window); j <= min(len(runesB)-1, i+window); j++ {
			if !matchedB[j] && runesA[i] == runesB[j] {
				matchedA[i], matchedB[j] = true, true
				matches++

				break
			}
		}
	}

	if matches == 0 {
		return 0
	}

	// A transposition is a matched rune of a whose match in b is in another
	// order; each pair counts twice.
	transpositions, j := 0, 0

	for i := range runesA {
		if !matchedA[i] {
			continue
		}

		for !matchedB[j] {
			j++
		}

		if runesA[i] != runesB[j] {
			transpositions++
		}

		j++
	}

	m := float64(matches)

	return (m/float64(len(runesA)) + m/float64(len(runesB)) + (m-float64(transpositions)/2)/m) / 3
}

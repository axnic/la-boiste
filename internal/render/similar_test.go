package render

import (
	"math"
	"slices"
	"testing"
)

func TestSimilarTip(t *testing.T) {
	tests := []struct {
		name       string
		word       string
		candidates []string
		expected   string
	}{
		{"one similar", "lst", []string{"list", "prune"}, "a similar subcommand exists: 'list'"},
		{"closest first", "stauts", []string{"start", "stats", "status"}, "some similar subcommands exist: 'stats', 'status', 'start'"},
		{"nothing similar", "frobnicate", []string{"start", "stop", "status"}, ""},
		{"the same word", "stop", []string{"stop"}, ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := SimilarTip("subcommand", tt.word, tt.candidates); got != tt.expected {
				t.Errorf("SimilarTip(%q) = %q, want %q", tt.word, got, tt.expected)
			}
		})
	}
}

func TestSimilarAtMostThree(t *testing.T) {
	if got := similar("aaaa", []string{"aaab", "aaac", "aaad", "aaae"}); !slices.Equal(got, []string{"aaab", "aaac", "aaad"}) {
		t.Errorf("similar = %q", got)
	}
}

// The values of the definition of the Jaro similarity.
func TestJaro(t *testing.T) {
	tests := []struct {
		a, b     string
		expected float64
	}{
		{"martha", "marhta", 0.944},
		{"dixon", "dicksonx", 0.767},
		{"abc", "abc", 1},
		{"abc", "xyz", 0},
		{"", "abc", 0},
	}

	for _, tt := range tests {
		t.Run(tt.a+" "+tt.b, func(t *testing.T) {
			if got := jaro(tt.a, tt.b); math.Abs(got-tt.expected) > 0.001 {
				t.Errorf("jaro = %.3f, want %.3f", got, tt.expected)
			}
		})
	}
}

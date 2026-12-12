package ui

import (
	"io"
	"strings"
	"testing"
)

// wantBar is what Bar draws on a color terminal: the filled cells in magenta, the rest in dark gray (ux.md §4).
func wantBar(filled, width int) string {
	out := ""
	if filled > 0 {
		out += "\x1b[35m" + strings.Repeat(GlyphBar, filled) + "\x1b[0m"
	}

	if width-filled > 0 {
		out += "\x1b[38;5;237m" + strings.Repeat(GlyphBar, width-filled) + "\x1b[0m"
	}

	return out
}

// TestBar: the filled cells are the share of width, rounded to the nearest with halves up. Colors off, the bar is a plain
// line of GlyphBar of the same width.
func TestBar(t *testing.T) {
	for _, tc := range []struct {
		name        string
		value, size int64
		width       int
		filled      int
	}{
		{"vide", 0, 100, 20, 0},
		{"moitié", 50, 100, 20, 10},
		{"plein", 100, 100, 20, 20},
		{"au-delà de size", 150, 100, 20, 20},
		{"size nul", 5, 0, 20, 0},
		{"arrondi vers le bas", 9, 52, 20, 3},          // 3.46
		{"arrondi vers le haut", 12, 52, 20, 5},        // 4.62
		{"moitié arrondie vers le haut", 1, 40, 20, 1}, // 0.5
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := Plain(io.Discard, true).Bar(tc.value, tc.size, tc.width)
			if want := wantBar(tc.filled, tc.width); got != want {
				t.Errorf("Bar(%d, %d, %d) = %q, want %q", tc.value, tc.size, tc.width, got, want)
			}

			plain := Plain(io.Discard, false).Bar(tc.value, tc.size, tc.width)
			if want := strings.Repeat(GlyphBar, tc.width); plain != want {
				t.Errorf("Bar(%d, %d, %d) without colors = %q, want %q", tc.value, tc.size, tc.width, plain, want)
			}
		})
	}
}

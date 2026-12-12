package ui

import "strings"

// Bar draws a progress bar width cells wide, as pip draws its download bar: the share of value out of size in magenta,
// the rest in dark gray, both as GlyphBar. Filled cells are rounded to the nearest, halves up, and clamped to [0, width];
// size <= 0 leaves the bar empty. Without colors it is a plain line of GlyphBar.
func (u *UI) Bar(value, size int64, width int) string {
	filled := barFilled(value, size, width)

	return u.style(magenta, strings.Repeat(GlyphBar, filled)) +
		u.style(darkGray, strings.Repeat(GlyphBar, width-filled))
}

// barFilled is how many of width cells a bar showing value out of size fills.
func barFilled(value, size int64, width int) int {
	filled := 0
	if size > 0 {
		filled = int((2*value*int64(width) + size) / (2 * size))
	}

	return min(max(filled, 0), width)
}

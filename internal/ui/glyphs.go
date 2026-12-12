package ui

// Glyphs of the output, as they are drawn. The envelope is laid out on them: the rail and the corners sit in column 0. The
// state glyphs are the ones of State; the others are the frame and the prompts.
const (
	GlyphOK      = "✓"                  // done, or ok
	GlyphWarn    = "▲"                  // not blocking, to look at
	GlyphKO      = "✗"                  // blocking
	GlyphUnknown = "?"                  // the probe did not answer
	GlyphInfo    = "●"                  // a neutral fact
	GlyphSkip    = "–"                  // ignored, not applicable, or cancelled
	GlyphHint    = "»"                  // a hint, under the value of a line
	GlyphRail    = "│"                  // the line that runs down an envelope
	GlyphTop     = "┌"                  // the top corner of an envelope
	GlyphRule    = "─"                  // the rule that titles an envelope
	GlyphCorner  = "┘"                  // the end of the title rule
	GlyphEnd     = "└"                  // the bottom corner of a banner with no verdict
	GlyphBottom  = GlyphEnd + GlyphRule // the bottom corner of an envelope, before its verdict
	GlyphBar     = "━"                  // one cell of a progress bar, filled or not
)

// Package ui draws the terminal output of la-boiste as docs/fr/reference/ux.md describes it: the envelope (header, rail,
// summary), the glyph lines and their tables, the steps with a spinner, and the questions. A command gives it lines
// and states; the glyphs, colors and columns are written here and nowhere else.
package ui

import (
	"fmt"
	"io"
	"os"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

// ExitError ends a command whose envelope already says why it stopped. The caller exits with Code and prints nothing more.
type ExitError struct{ Code int }

func (e ExitError) Error() string { return fmt.Sprintf("sortie %d", e.Code) }

// State is the verdict of a line. It picks the glyph and its color (ux.md §3). Each glyph has one meaning and none is
// shared with another state.
type State int

// State values of a line. Each one has its own glyph and colour, listed beside it.
const (
	OK      State = iota // ✓ green: done, or ok
	Warn                 // ▲ yellow: not blocking, to look at
	KO                   // ✗ red: blocking
	Unknown              // ? gray: the probe did not answer
	Info                 // ● blue: a neutral fact
	Skip                 // – gray: ignored, not applicable, or cancelled
)

// Layout of a line (ux.md §5): the glyph in column 0, the label in columns 3 to 18, the value from column 19. A sub-line
// has its text in column 5.
const (
	labelWidth = 16
	valueCol   = 19
	subCol     = 5
	detailMax  = 10 // lines of an output kept under a line: the last ones, where the error is
	slow       = 5 * time.Second
)

var (
	glyphs = [...]string{GlyphOK, GlyphWarn, GlyphKO, GlyphUnknown, GlyphInfo, GlyphSkip}
	codes  = [...]string{green, yellow, red, dim, blue, dim}
	frames = [...]string{"⠴", "⠦", "⠖", "⠲"}
)

// SGR codes (ux.md §4).
const (
	bold   = "1"
	dim    = "2"
	red    = "31"
	green  = "32"
	yellow = "33"
	blue   = "94"
	cyan   = "36"
	gray   = "90"
	white  = "97"
	// magenta and darkGray are the fill and the track of Bar, as pip draws its download bar (grey23 in rich).
	magenta   = "35"
	darkGray  = "38;5;237"
	cyanB     = "1;36"
	dimItalic = "2;3"

	eraseLine = "\r\x1b[2K"
)

// Line is one line of the body. Label set makes a table row: the label in its column, the value after it. Without a
// label it is a free line: the glyph, two spaces, the text. More lines go under the value, Hint is a » line, and
// Detail is the output of a failure, under the line in sub-lines.
type Line struct {
	State  State
	Label  string
	Text   string
	More   []string
	Hint   string
	Detail string
}

// UI writes an envelope to out. Colors are used when color is set; the spinner redraws in place only on a terminal (tty).
type UI struct {
	out   io.Writer
	tty   bool
	color bool
	col   int // value column of the table being drawn by Table; 0 is valueCol
}

// New returns a UI for a command line. Colors and in-place drawing are on only for a terminal, and colors are off
// under NO_COLOR.
func New(out io.Writer) *UI {
	return newUI(out, isTerminal(out))
}

func newUI(out io.Writer, tty bool) *UI {
	return &UI{out: out, tty: tty, color: tty && os.Getenv("NO_COLOR") == ""}
}

// Plain returns a UI that only prints, with colors as the caller decides. It asks no question and draws no spinner.
// The login banner uses it: it is always colored, even when written to a file.
func Plain(out io.Writer, color bool) *UI {
	return &UI{out: out, color: color}
}

// style wraps s in an SGR sequence when colors are on.
func (u *UI) style(code, s string) string {
	if !u.color || s == "" {
		return s
	}

	return "\x1b[" + code + "m" + s + "\x1b[0m"
}

func (u *UI) rail() string { return u.style(dim, GlyphRail) }

// put writes one line, cropped to lineWidth with the rail included, and without its trailing blanks.
func (u *UI) put(line string) {
	fmt.Fprintln(u.out, strings.TrimRight(fit("", line, lineWidth), " "))
}

// title draws a title in gray.
func (u *UI) title(s string) string { return u.style(gray, s) }

// Dim draws s dim: the date of a log line.
func (u *UI) Dim(s string) string { return u.style(dim, s) }

// Cmd draws a command to run, in a hint: italic and dim, so that it stands out from the sentence.
func (u *UI) Cmd(s string) string { return u.style(dimItalic, s) }

// Header opens an envelope: the logo, title1 and title2 to the right of the rail, the rule that joins the rail, and the
// empty rail line that follows (ux.md §2).
func (u *UI) Header(title1, title2 string) {
	// The logo is two lines of six glyphs, centred in the 20 cells of the former one: the rail stays in column 22.
	u.put("   " + u.style(white, "⣇⡀ ⢀⡀ ⠄ ⢀⣀ ⣰⡀ ⢀⡀") + "   " + u.rail() + " " + u.title(title1))
	u.put("   " + u.style(white, "⠧⠜ ⠣⠜ ⠇ ⠭⠕ ⠘⠤ ⠣⠭") + "   " + u.rail() + " " + u.title(title2))
	u.put(u.style(dim, GlyphTop+strings.Repeat(GlyphRule, 21)+GlyphCorner))
	u.Gap()
}

// Gap draws the rail alone: the line between two groups, or between a question and the rest.
func (u *UI) Gap() { u.put(u.rail()) }

// Done ends the envelope with a verdict that has no glyph: "└─ text".
func (u *UI) Done(text string) {
	u.put(u.style(dim, GlyphBottom) + " " + text)
}

// Fail ends the envelope with a failed verdict: "└─ ✗ text".
func (u *UI) Fail(text string) {
	u.put(u.style(dim, GlyphBottom) + " " + u.style(red, GlyphKO) + " " + text)
}

// Close ends the login banner, which has no verdict: "└".
func (u *UI) Close() { u.put(u.style(dim, GlyphEnd)) }

// Line prints a line of the body and its sub-lines.
func (u *UI) Line(l Line) {
	glyph := u.style(codes[l.State], glyphs[l.State])
	if l.Label == "" {
		text := u.text(l.Text)

		head := glyph
		if text != "" {
			head += "  " + text
		}

		u.put(head)
		u.sub(l, subCol)

		return
	}

	head := glyph + "  " + u.style(blue, l.Label)
	if l.Text != "" {
		// A label too long for its column pushes the value right (two spaces), so the line stays on one line.
		n := utf8.RuneCountInString(l.Label)
		head += strings.Repeat(" ", max(u.valueCol()-3-n, 2)) + u.colorGlyphs(l.Text)
	}

	u.put(head)
	u.sub(l, u.valueCol())
}

func (u *UI) valueCol() int {
	if u.col == 0 {
		return valueCol
	}

	return u.col
}

// Table prints rows with one common value column: the widest label that has a value, two spaces, and never left of
// valueCol. Sub-lines follow the same column.
func (u *UI) Table(rows []Line) {
	w := labelWidth

	for _, l := range rows {
		if l.Label != "" && l.Text != "" {
			w = max(w, utf8.RuneCountInString(l.Label)+2)
		}
	}

	u.col = 3 + w
	defer func() { u.col = 0 }()

	for _, l := range rows {
		u.Line(l)
	}
}

// sub prints the sub-lines of a line: the detail (always at column 5), then the continuation values and the hint, at
// col, the value column of a table or the text column of a free line.
func (u *UI) sub(l Line, col int) {
	u.detail(l.Detail)

	prefix := u.rail() + strings.Repeat(" ", col-1)

	for _, m := range l.More {
		u.put(fit(prefix, u.colorGlyphs(m), lineWidth))
	}

	if l.Hint != "" {
		u.put(fit(prefix, u.style(dim, GlyphHint+" "+l.Hint), lineWidth))
	}
}

// detail prints an output under a line, in sub-lines at column 5, the last detailMax lines.
func (u *UI) detail(d string) {
	if d == "" {
		return
	}

	lines := strings.Split(strings.TrimRight(d, "\n"), "\n")
	if len(lines) > detailMax {
		lines = lines[len(lines)-detailMax:]
	}

	prefix := u.rail() + strings.Repeat(" ", subCol-1)
	for _, l := range lines {
		u.put(fit(prefix, l, lineWidth))
	}
}

// lineWidth is the width of a line in the terminal, the rail included: a longer line is cropped.
const lineWidth = 120

// fit returns prefix followed by s, cropped with an ellipsis so that the visible line is at most width columns. The
// SGR codes of s take no column, and a crop closes the style it may have left open.
func fit(prefix, s string, width int) string {
	room := width - visible(prefix)
	if visible(s) <= room {
		return prefix + s
	}

	var b strings.Builder

	n, inEsc := 0, false
	for _, r := range s {
		switch {
		case inEsc:
			b.WriteRune(r)

			if unicode.IsLetter(r) {
				inEsc = false
			}
		case r == '\x1b':
			inEsc = true

			b.WriteRune(r)
		case n >= room-1:
			return prefix + b.String() + "…" + reset(s)
		default:
			b.WriteRune(r)

			n++
		}
	}

	return prefix + b.String()
}

// visible is the number of columns s takes on the terminal: its runes, without the SGR codes.
func visible(s string) int {
	n, inEsc := 0, false

	for _, r := range s {
		switch {
		case inEsc:
			if unicode.IsLetter(r) {
				inEsc = false
			}
		case r == '\x1b':
			inEsc = true
		default:
			n++
		}
	}

	return n
}

// reset closes the styles of s when it has any: a crop may cut inside one.
func reset(s string) string {
	if strings.Contains(s, "\x1b") {
		return "\x1b[0m"
	}

	return ""
}

// text is the text of a free line: its glyphs colored, and after the first " : " the result, in dim (ux.md §4).
func (u *UI) text(s string) string {
	left, right, found := strings.Cut(s, " : ")
	if !found {
		return u.colorGlyphs(s)
	}

	return u.colorGlyphs(left) + " : " + u.style(dim, right)
}

// colorGlyphs colors the state glyphs that sit inside a value.
func (u *UI) colorGlyphs(s string) string {
	if !u.color {
		return s
	}

	return strings.NewReplacer(
		GlyphOK, u.style(green, GlyphOK), GlyphKO, u.style(red, GlyphKO),
		GlyphWarn, u.style(yellow, GlyphWarn), GlyphInfo, u.style(blue, GlyphInfo),
	).Replace(s)
}

// Duration formats a time as ux.md §5 does: "18 s", "1 min 42", "30 min", "2 h 05".
func Duration(d time.Duration) string {
	s := int(d.Round(time.Second) / time.Second)
	switch {
	case s < 60:
		return fmt.Sprintf("%d s", s)
	case s < 3600:
		if s%60 == 0 {
			return fmt.Sprintf("%d min", s/60)
		}

		return fmt.Sprintf("%d min %02d", s/60, s%60)
	}

	return fmt.Sprintf("%d h %02d", s/3600, s%3600/60)
}

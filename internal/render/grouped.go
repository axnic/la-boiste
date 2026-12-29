package render

import "io"

// Tone is the state of a Grouped box. It gives the colour of the whole frame
// and of the title. A tone is never the only sign of a state: the lines of the
// body carry a mark or a word too.
type Tone int

// The tones of a Grouped box.
const (
	ToneNeutral Tone = iota // a group with no state: bold
	ToneGood                // everything works: green
	ToneWarning             // something needs attention: yellow
	ToneBad                 // something failed: red
	ToneIdle                // nothing runs: grey
	ToneDiff                // a diff: cyan
)

// toneCodes is the SGR code of each tone.
var toneCodes = [...]string{ToneNeutral: "1", ToneGood: "1;32", ToneWarning: "1;33", ToneBad: "1;31", ToneIdle: "2", ToneDiff: "36"}

// Grouped is the one construct that groups related lines of the output:
// the MCP servers of an environment, the diff of a plan, the warnings about
// one thing, the approval of one command. A view builds a Grouped and hands it
// to Pen.Grouped: no view draws the frame itself.
//
//	┌ Title · detail
//	│  body line
//	│
//	└─ footer
//
// The title has no symbol.
type Grouped struct {
	Tone   Tone
	Title  string   // painted in the tone, in full
	Detail string   // after the title, in grey; may be empty
	Body   []string // lines already painted; an empty one is an empty line
	Footer string   // after the closing line: a result, a question, a hint; may be empty
	Ask    bool     // the footer is a question: no end of line after it, the caller reads the answer

	// Gutter tells that each line of Body starts with 2 columns of its own, for
	// its mark: they take the place of the padding, so that the text of every
	// box starts in the same column.
	Gutter bool
}

// Grouped writes the box on w.
func (u *Terminal) Grouped(g Grouped) { WriteGrouped(u.Out, u.Pen, g) }

// WriteGrouped writes the box on w, painted by p.
func WriteGrouped(w io.Writer, p Pen, g Grouped) {
	code := toneCodes[g.Tone]
	bar := p.paint(code, "│")

	head := p.paint(code, "┌ "+g.Title)
	if g.Detail != "" {
		head += " " + p.Dim("· "+g.Detail)
	}

	writeln(w, head)

	for _, line := range g.Body {
		if line == "" {
			writeln(w, bar)

			continue
		}

		pad := "   "
		if g.Gutter {
			pad = " "
		}

		writeln(w, bar+pad+line)
	}

	foot := p.paint(code, "└─")

	if g.Footer != "" {
		foot += " " + g.Footer
	}

	if g.Ask {
		writef(w, "%s", foot)

		return
	}

	writeln(w, foot)
}

package render

import (
	"bytes"
	"strings"
	"testing"
)

func TestGrouped(t *testing.T) {
	g := Grouped{Tone: ToneWarning, Title: "MCP servers", Detail: "5 on the Host", Body: []string{"a", "", "b"}, Footer: "Approve? [y/N]"}

	var out bytes.Buffer
	WriteGrouped(&out, Pen(false), g)

	want := "┌ MCP servers · 5 on the Host\n│   a\n│\n│   b\n└─ Approve? [y/N]\n"
	if out.String() != want {
		t.Errorf("got:\n%s\nwant:\n%s", out.String(), want)
	}

	// No detail, no body, no footer: the frame alone.
	out.Reset()
	WriteGrouped(&out, Pen(false), Grouped{Title: "Empty"})

	if want := "┌ Empty\n└─\n"; out.String() != want {
		t.Errorf("got %q, want %q", out.String(), want)
	}
}

// The whole title and the bars take the colour of the tone: the detail stays grey.
func TestGroupedColours(t *testing.T) {
	var out bytes.Buffer
	WriteGrouped(&out, Pen(true), Grouped{Tone: ToneDiff, Title: "Plan", Detail: "x", Body: []string{"a"}, Footer: "f"})

	for _, want := range []string{"\x1b[36m┌ Plan\x1b[0m", "\x1b[2m· x\x1b[0m", "\x1b[36m│\x1b[0m   a", "\x1b[36m└─\x1b[0m f"} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("missing %q in %q", want, out.String())
		}
	}
}

// The closing line of a question has the colour of the rest of the frame.
func TestGroupedQuestionCorner(t *testing.T) {
	t.Parallel()

	var out strings.Builder

	WriteGrouped(&out, Pen(true), Grouped{Tone: ToneWarning, Title: "t", Footer: "q ", Ask: true})

	if want := "\x1b[1;33m└─\x1b[0m q "; !strings.Contains(out.String(), want) {
		t.Errorf("question = %q; want %q", out.String(), want)
	}
}

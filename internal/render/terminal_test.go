package render

import (
	"bytes"
	"errors"
	"regexp"
	"strings"
	"testing"
)

func TestBytes(t *testing.T) {
	for n, want := range map[int64]string{0: "0 B", 1023: "1023 B", 1536: "1.5 KiB", 5 << 20: "5.0 MiB", 3 << 30: "3.0 GiB"} {
		if got := Bytes(n); got != want {
			t.Errorf("Bytes(%d) = %q, want %q", n, got, want)
		}
	}
}

func TestSteps(t *testing.T) {
	var b bytes.Buffer

	u := &Terminal{Out: &b}
	u.Steps(Step{Done, "Image", "sandbox", "Built", "1.2s"}, Step{Skip, "Volume", "work", "Kept", ""})

	want := "  ✓ Image    sandbox Built      1.2s\n  – Volume   work    Kept\n"
	if b.String() != want {
		t.Errorf("got\n%q\nwant\n%q", b.String(), want)
	}

	b.Reset()
	u.Step(Step{Warn, "Sandbox", "x", "Stopped", "it was not running"})

	if want := "  ! Sandbox  x              Stopped    it was not running\n"; b.String() != want {
		t.Errorf("got %q, want %q", b.String(), want)
	}
}

func TestColour(t *testing.T) {
	if got := Pen(false).Bold("x"); got != "x" {
		t.Errorf("off: %q", got)
	}

	if got := Pen(true).Success("x"); got != "\x1b[1;32mx\x1b[0m" {
		t.Errorf("on: %q", got)
	}

	if got := Pen(true).Bold(""); got != "" {
		t.Errorf("empty text stays empty: %q", got)
	}

	if got := Pen(true).Symbol(Failed); got != "\x1b[1;31m✗\x1b[0m" {
		t.Errorf("symbol: %q", got)
	}

	var b bytes.Buffer
	if PenFor(&b, "auto") || PenFor(&b, "never") || !PenFor(&b, "always") {
		t.Error("PenFor: a buffer is no terminal; always forces colours")
	}
}

// The padding counts the text, not the colours: with colours, the table has
// the same layout once the escape codes are gone.
func TestTable(t *testing.T) {
	escape := regexp.MustCompile("\x1b\\[[0-9;]*m")
	want := "NAME         STATUS\na-long-name  up\n"

	for _, on := range []bool{false, true} {
		var b bytes.Buffer

		u := &Terminal{Out: &b, Pen: Pen(on)}
		u.table([][][2]string{{{"NAME", "1"}, {"STATUS", "1"}}, {{"a-long-name", ""}, {"up", "32"}}})

		if got := escape.ReplaceAllString(b.String(), ""); got != want {
			t.Errorf("colour %v: got %q, want %q", on, got, want)
		}

		if on && !strings.Contains(b.String(), Pen(true).paint("32", "up")) {
			t.Errorf("colour on: %q has no green cell", b.String())
		}
	}
}

func TestFormatError(t *testing.T) {
	e := &Error{Msg: "unrecognized subcommand 'satus'", Word: "satus", Tip: "a similar subcommand exists: 'status'", Usage: "la-boiste [OPTIONS] <COMMAND>"}

	want := "error: unrecognized subcommand 'satus'\n\n  tip: a similar subcommand exists: 'status'\n\nUsage: la-boiste [OPTIONS] <COMMAND>\n\nFor more information, try '--help'.\n"
	if got := FormatError(false, e); got != want {
		t.Errorf("got\n%q\nwant\n%q", got, want)
	}

	if got := FormatError(false, errors.New("boom")); got != "error: boom\n" {
		t.Errorf("plain: %q", got)
	}
}

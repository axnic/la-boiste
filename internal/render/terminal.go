// Package render is the only package that knows the terminal: colours, width,
// TTY detection, JSON output. The other packages return typed data and never
// print; the commands hand that data to render.
//
// The look follows msb (clap) and docker compose: a symbol for each line (done,
// failed, warning, nothing to do), the kind in bold, the verb in the past tense,
// the time in grey. Errors are "error:" in bold red, then a "tip:" in bold
// green, then the usage. There is no colour when the output is not a terminal
// or NO_COLOR is set (--color=always|never decides).
package render

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"regexp"
	"strings"

	"golang.org/x/term"
)

// writef and writeln print on a terminal. A failed write has no remedy here (the
// reader is gone or the pipe is closed) and the commands do not check it, so the
// error is dropped in these two places only.
func writef(w io.Writer, format string, a ...any) { _, _ = fmt.Fprintf(w, format, a...) }

func writeln(w io.Writer, a ...any) { _, _ = fmt.Fprintln(w, a...) }

// Terminal is where the output goes: the standard output and error, with the colours
// of each.
type Terminal struct {
	Out, Err    io.Writer
	Pen, ErrPen Pen  // the colours of Out and Err
	tty         bool // Out is a terminal: the spinner draws
}

// New makes the Terminal of two outputs; mode is --color: auto, always or never.
func New(out, err io.Writer, mode string) *Terminal {
	colorMode.Store(mode)

	return &Terminal{Out: out, Err: err, Pen: PenFor(out, mode), ErrPen: PenFor(err, mode), tty: isTerminal(out)}
}

func isTerminal(w io.Writer) bool {
	f, ok := w.(*os.File)

	return ok && term.IsTerminal(int(f.Fd()))
}

// Pen paints text for one output (it knows whether that output takes colours).
type Pen bool

// PenFor is the pen of an output for a --color mode.
func PenFor(w io.Writer, mode string) Pen {
	return Pen(mode == "always" || mode == "auto" && os.Getenv("NO_COLOR") == "" && isTerminal(w))
}

// paint paints text with an SGR code ("1;32": bold green). The other packages
// use the methods named by role below: the codes stay in this package.
func (p Pen) paint(code, text string) string {
	if !p || text == "" {
		return text
	}

	return "\x1b[" + code + "m" + text + "\x1b[0m"
}

// Bold is for a title, a name, a header.
func (p Pen) Bold(text string) string { return p.paint("1", text) }

// Dim is for a detail, a hint, a path: grey.
func (p Pen) Dim(text string) string { return p.paint("2", text) }

// Error is for what failed: bold red.
func (p Pen) Error(text string) string { return p.paint("1;31", text) }

// Success is for what works or is done: bold green.
func (p Pen) Success(text string) string { return p.paint("1;32", text) }

// Warning is for what needs attention: bold yellow.
func (p Pen) Warning(text string) string { return p.paint("1;33", text) }

// Command is for a command that the user can type: bold blue.
func (p Pen) Command(text string) string { return p.paint("1;34", text) }

// Accent is for a value that the user copies, an ID: cyan.
func (p Pen) Accent(text string) string { return p.paint("36", text) }

// Good is for a good state or a new value: green.
func (p Pen) Good(text string) string { return p.paint("32", text) }

// Bad is for a bad state or a gone value: red.
func (p Pen) Bad(text string) string { return p.paint("31", text) }

// Caution is for a warning line or a changed value: yellow.
func (p Pen) Caution(text string) string { return p.paint("33", text) }

// pad paints t and pads it to w columns.
func (p Pen) pad(code, t string, w int) string {
	return p.paint(code, t) + strings.Repeat(" ", max(0, w-len(t)))
}

// --- steps ---------------------------------------------------------------------

// Symbol is the mark at the start of a step.
type Symbol int

// The symbols of a step.
const (
	Skip   Symbol = iota // – nothing to do
	Done                 // ✔
	Failed               // ✗
	Warn                 // !
)

func (s Symbol) code() string {
	return [...]string{Skip: "2", Done: "1;32", Failed: "1;31", Warn: "1;33"}[s]
}

// Symbol paints the mark of a symbol.
func (p Pen) Symbol(s Symbol) string {
	return p.paint(s.code(), [...]string{Skip: "–", Done: "✔", Failed: "✗", Warn: "!"}[s])
}

// Step is one line of the feedback: "  ✔ Image    sandbox   Built   1m16s  9aab · 307 MiB".
type Step struct {
	Sym                     Symbol
	Kind, Name, Verb, Extra string
}

// Line formats a step; nameW is the width of the name column.
func (p Pen) Line(s Step, nameW int) string {
	return p.layout(p.Symbol(s.Sym), s.Kind, s.Name, nameW, s.Sym.code(), s.Verb, p.Dim(s.Extra))
}

// layout is the columns of a step, the spinner included: rest is painted.
func (p Pen) layout(sym, kind, name string, nameW int, verbCode, verb, rest string) string {
	return fmt.Sprintf("  %s %s %s %s %s", sym, p.pad("1", kind, 8), p.pad("", name, nameW), p.pad(verbCode, verb, 10), rest)
}

// Header is the first line of a block of steps: "[+] Starting quickstart".
func (p Pen) Header(verb, name string) string { return " " + p.Bold("[+] "+verb+" "+name) }

// Steps prints steps aligned on the longest name.
func (u *Terminal) Steps(steps ...Step) {
	w := 0
	for _, s := range steps {
		w = max(w, len(s.Name))
	}

	for _, s := range steps {
		writeln(u.Out, strings.TrimRight(u.Pen.Line(s, w), " "))
	}
}

// Step prints one line of the feedback, the name in a column of 14.
func (u *Terminal) Step(s Step) { writeln(u.Out, strings.TrimRight(u.Pen.Line(s, 14), " ")) }

// Info prints a line on the standard output.
func (u *Terminal) Info(s string) { writeln(u.Out, s) }

// Warn prints a line on the standard error.
func (u *Terminal) Warn(s string) { writeln(u.Err, s) }

// --- table, sizes, JSON --------------------------------------------------------

// table prints rows of cells (text, colour code) aligned on the longest text
// (the colours do not count).
func (u *Terminal) table(rows [][][2]string) {
	var w []int

	for _, r := range rows {
		for i, c := range r {
			if i >= len(w) {
				w = append(w, 0)
			}

			w[i] = max(w[i], len(c[0]))
		}
	}

	for _, r := range rows {
		var line []string
		for i, c := range r {
			line = append(line, u.Pen.pad(c[1], c[0], w[i]))
		}

		writeln(u.Out, strings.TrimRight(strings.Join(line, "  "), " "))
	}
}

// Bytes is a size for the feedback: "485.4 MiB".
func Bytes(n int64) string {
	switch {
	case n >= 1<<30:
		return fmt.Sprintf("%.1f GiB", float64(n)/(1<<30))
	case n >= 1<<20:
		return fmt.Sprintf("%.1f MiB", float64(n)/(1<<20))
	case n >= 1<<10:
		return fmt.Sprintf("%.1f KiB", float64(n)/(1<<10))
	}

	return fmt.Sprintf("%d B", n)
}

// JSON writes v on the standard output, indented by two spaces.
func (u *Terminal) JSON(v any) error {
	enc := json.NewEncoder(u.Out)
	enc.SetIndent("", "  ")

	return enc.Encode(v)
}

// --- errors --------------------------------------------------------------------

// Error is an error shown like clap does: the message, the tip, the usage.
type Error struct {
	Msg   string // the wrong word, quoted in it, is painted
	Word  string
	Extra string // a line under the message
	Tip   string // the quoted words of the tip are painted
	Usage string // the command that was typed ("" for no usage)
	Code  int    // the exit code
}

// Error returns the message, so that an *Error is an error.
func (e *Error) Error() string { return e.Msg }

var quotedRe = regexp.MustCompile(`'([^']*)'`)

// Render formats the error for a pen.
func (e *Error) Render(p Pen) string {
	var b strings.Builder

	msg := e.Msg
	if e.Word != "" {
		msg = strings.Replace(msg, "'"+e.Word+"'", "'"+p.Error(e.Word)+"'", 1)
	}

	fmt.Fprintf(&b, "%s %s\n", p.Error("error:"), msg)

	if e.Extra != "" {
		fmt.Fprintf(&b, "  %s\n", p.Dim(e.Extra))
	}

	if e.Tip != "" {
		tip := quotedRe.ReplaceAllStringFunc(e.Tip, func(m string) string { return "'" + p.Success(m[1:len(m)-1]) + "'" })
		fmt.Fprintf(&b, "\n  %s %s\n", p.Success("tip:"), tip)
	}

	if e.Usage != "" {
		fmt.Fprintf(&b, "\n%s %s\n\nFor more information, try '%s'.\n", p.Warning("Usage:"), p.UsageLine(e.Usage), p.Command("--help"))
	}

	return b.String()
}

// FormatError formats any error: an *Error with its tip and usage, another one
// as "error: msg".
func FormatError(p Pen, err error) string {
	if e, ok := errors.AsType[*Error](err); ok {
		return e.Render(p)
	}

	return fmt.Sprintf("%s %v\n", p.Error("error:"), err)
}

// UsageLine paints "la-boiste plan [OPTIONS] [NAME]": the command in bold blue,
// the arguments in green.
func (p Pen) UsageLine(u string) string {
	f := strings.Fields(u)

	i := 0
	for i < len(f) && !strings.HasPrefix(f[i], "[") && !strings.HasPrefix(f[i], "<") {
		i++
	}

	rest := make([]string, len(f)-i)
	for j := i; j < len(f); j++ {
		rest[j-i] = p.Good(f[j])
	}

	return strings.TrimSpace(p.Command(strings.Join(f[:i], " ")) + " " + strings.Join(rest, " "))
}

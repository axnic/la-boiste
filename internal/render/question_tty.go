package render

import (
	"bufio"
	"io"
	"os"
	"os/signal"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync/atomic"
	"syscall"
	"time"
	"unicode/utf8"

	"golang.org/x/term"
)

// The selector: on a terminal, a question shows its choices on its own line, and
// the keys move the selection (docs/cli/commands.md#in-a-terminal).

// The keys of the selector that are not a letter.
const (
	keyLeft   = "left"
	keyRight  = "right"
	keyEnter  = "enter"
	keyCancel = "cancel"
)

// The cursor is hidden while the selector is on the screen.
const (
	hideCursor = "\x1b[?25l"
	showCursor = "\x1b[?25h"
)

// colorMode is the --color of the last New: the callers of a question give it a
// writer, not a Pen.
var colorMode atomic.Value

// enterGrace is the time after a letter in which Enter does nothing. A letter
// answers at once, and a user who types "y" then Enter from habit must not
// answer the next question too.
const enterGrace = 500 * time.Millisecond

// lastLetter is when a letter answered a question. Questions come one at a time.
var lastLetter time.Time

// sgr is a colour code: it takes no column.
var sgr = regexp.MustCompile("\x1b\\[[0-9;]*m")

// readKey reads one key. It gives "" for a key that does nothing.
func readKey(in *bufio.Reader) (string, error) {
	b, err := in.ReadByte()
	if err != nil {
		return "", err
	}

	switch b {
	case '\r', '\n':
		return keyEnter, nil
	case '\t':
		return keyRight, nil
	case 3, 4: // Ctrl-C, Ctrl-D: raw mode gives no signal and no end of input
		return keyCancel, nil
	case 0x1b:
		return readEscape(in)
	}

	return strings.ToLower(string(rune(b))), nil
}

// readEscape reads what follows an ESC byte. A terminal sends a sequence in one
// write, so an ESC with nothing behind it is the Esc key.
func readEscape(in *bufio.Reader) (string, error) {
	if in.Buffered() == 0 {
		return keyCancel, nil
	}

	b, err := in.ReadByte()
	if err != nil || b != '[' && b != 'O' {
		return "", err // Alt and a key
	}

	for in.Buffered() > 0 {
		b, err = in.ReadByte()
		if err != nil {
			return "", err
		}

		if b >= 0x40 && b <= 0x7e { // the last byte of a sequence
			switch b {
			case 'C':
				return keyRight, nil
			case 'D', 'Z': // Z: Shift-Tab
				return keyLeft, nil
			}

			break
		}
	}

	return "", nil
}

// press gives the selection after key, and whether it is the answer.
func (q Question) press(sel int, key string) (int, bool) {
	if i := slices.IndexFunc(q.choices, func(c string) bool { return c[:1] == key }); i >= 0 {
		return i, true
	}

	n := len(q.choices)

	switch key {
	case keyLeft, "h":
		return (sel + n - 1) % n, false
	case keyRight, "l":
		return (sel + 1) % n, false
	case keyEnter:
		return sel, true
	case keyCancel:
		return max(0, slices.Index(q.choices, No)), true
	}

	return sel, false
}

// selectHint is at the right of the choices.
const selectHint = "←/→ Enter"

// block is the colour of the selected choice c, black on a background: red to
// refuse or to remove, yellow to skip, else cyan.
func (q Question) block(c string) string {
	switch {
	case c == No || strings.HasPrefix(q.text, "Remove "):
		return "1;30;41"
	case c == Yes:
		return "1;30;46"
	}

	return "1;30;43"
}

// line is the question with its choices: each one is a block, the selected one
// on a colour. With no colour, the selected one is in brackets.
func (q Question) line(p Pen, sel int) string {
	var b strings.Builder

	b.WriteString(p.Bold(q.text) + " ")

	for i, c := range q.choices {
		switch {
		case bool(p) && i == sel:
			b.WriteString(" " + p.paint(q.block(c), " "+c+" "))
		case bool(p):
			b.WriteString(" " + p.Dim(" "+c+" "))
		case i == sel:
			b.WriteString(" [" + c + "]")
		default:
			b.WriteString(" " + c)
		}

		if !p && i < len(q.choices)-1 {
			b.WriteString(" ")
		}
	}

	return b.String() + "  " + p.Dim(selectHint)
}

// answered is the line that stays after the answer.
func (q Question) answered(p Pen, sel int) string {
	mark := p.paint("33", "➜ "+q.choices[sel])

	switch q.choices[sel] {
	case Yes:
		mark = p.paint("32", "✔ yes")
	case No:
		mark = p.paint("31", "✖ no")
	}

	return p.Bold(q.text) + "  " + mark
}

// erase removes the n columns before the cursor. A line that the terminal wrapped
// starts at the left edge: go up to its first row.
func erase(n, width int) string {
	if width > 0 && n >= width {
		up := ""
		if rows := (n - 1) / width; rows > 0 {
			up = "\x1b[" + strconv.Itoa(rows) + "A"
		}

		return up + "\r\x1b[J"
	}

	return "\x1b[" + strconv.Itoa(n) + "D\x1b[J"
}

// rawMode puts the terminal fd in raw mode, until restore: each key comes at
// once. A signal from another process restores the terminal too, then applies.
func rawMode(fd int, w io.Writer) (restore func(), err error) {
	state, err := term.MakeRaw(fd)
	if err != nil {
		return nil, err
	}

	sigs, done := make(chan os.Signal, 1), make(chan struct{})
	signal.Notify(sigs, syscall.SIGINT, syscall.SIGTERM, syscall.SIGHUP, syscall.SIGQUIT)

	go func() {
		select {
		case s := <-sigs:
			_ = term.Restore(fd, state)

			writef(w, showCursor)
			signal.Reset(s)
			_ = syscall.Kill(os.Getpid(), s.(syscall.Signal))
		case <-done:
		}
	}()

	writef(w, hideCursor)

	return func() {
		writef(w, showCursor)
		signal.Stop(sigs)
		close(done)

		_ = term.Restore(fd, state)
	}, nil
}

// selectOn reads the answer with the selector, when stdin and w are terminals.
// The prompt q.String()+" " is on the screen already: the selector replaces it,
// and leaves what comes before it on the line (the corner of a box). ok is false
// when there is no terminal to draw on.
func (q Question) selectOn(in *bufio.Reader, w io.Writer) (answer string, ok bool) {
	out, isFile := w.(*os.File)
	fd := int(os.Stdin.Fd())

	if !isFile || !isTerminal(w) || !term.IsTerminal(fd) {
		return "", false
	}

	restore, err := rawMode(fd, w)
	if err != nil {
		return "", false
	}

	defer func() {
		restore()

		if ok {
			writef(w, "\n") // after restore: raw mode does not return the carriage
		}
	}()

	mode, _ := colorMode.Load().(string)
	if mode == "" {
		mode = "auto"
	}

	p := PenFor(w, mode)
	width, _, _ := term.GetSize(int(out.Fd()))
	shown := utf8.RuneCountInString(q.String()) + 1
	sel := slices.Index(q.choices, q.def)

	draw := func(line string, columns int) {
		writef(w, "%s%s", erase(shown, width), line)
		shown = columns
	}

	for {
		line := q.line(p, sel)
		draw(line, utf8.RuneCountInString(sgr.ReplaceAllString(line, "")))

		key, err := readKey(in)
		if err != nil {
			key = keyCancel
		}

		if key == keyEnter && time.Since(lastLetter) < enterGrace {
			continue
		}

		var chosen bool
		if sel, chosen = q.press(sel, key); chosen {
			if len(key) == 1 {
				lastLetter = time.Now()
			}

			draw(q.answered(p, sel), 0)

			if err != nil {
				return "", true // the end of the input is no choice
			}

			return q.choices[sel], true
		}
	}
}

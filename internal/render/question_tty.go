package render

import (
	"bufio"
	"io"
	"os"
	"os/signal"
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

// colorMode is the --color of the last New: the callers of a question give it a
// writer, not a Pen.
var colorMode atomic.Value

// enterGrace is the time after a letter in which Enter does nothing. A letter
// answers at once, and a user who types "y" then Enter from habit must not
// answer the next question too.
const enterGrace = 500 * time.Millisecond

// lastLetter is when a letter answered a question. Questions come one at a time.
var lastLetter time.Time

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

// line is the question with its choices, the selected one in brackets (it shows
// with no colour too) and in reverse video. The width does not change with sel.
func (q Question) line(p Pen, sel int) string {
	var b strings.Builder

	b.WriteString(q.text)

	for i, c := range q.choices {
		if i == sel {
			b.WriteString(" " + p.paint("7", "["+c+"]"))
		} else {
			b.WriteString("  " + c + " ")
		}
	}

	return b.String()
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
func rawMode(fd int) (restore func(), err error) {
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

			signal.Reset(s)
			_ = syscall.Kill(os.Getpid(), s.(syscall.Signal))
		case <-done:
		}
	}()

	return func() {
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

	restore, err := rawMode(fd)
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
		draw(q.line(p, sel), utf8.RuneCountInString(q.line(false, sel)))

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

			draw(q.text+"  "+q.choices[sel], 0)

			if err != nil {
				return "", true // the end of the input is no choice
			}

			return q.choices[sel], true
		}
	}
}

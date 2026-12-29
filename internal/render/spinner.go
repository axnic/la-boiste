package render

import (
	"fmt"
	"io"
	"strings"
	"sync"
	"time"

	"golang.org/x/term"
)

// Spinner is the log of a build: it writes to the log and keeps the step in
// progress ("build: [dev 4/5] RUN ..." in the log). On a terminal, Run draws that step
// with a spinner and the time elapsed on one line.
type Spinner struct {
	// List draws the line in the columns of the list of a start, not in the
	// ones of the steps of a build.
	List bool

	u    *Terminal
	w    io.Writer
	mu   sync.Mutex
	step string
	part string // the end of the last write, with no new line yet
}

// Spinner makes the spinner of a build that logs to w.
func (u *Terminal) Spinner(w io.Writer) *Spinner { return &Spinner{u: u, w: w} }

// Write passes b to the log, and keeps the step in progress that b names.
func (s *Spinner) Write(b []byte) (int, error) {
	s.mu.Lock()

	s.part += string(b)
	for {
		i := strings.IndexByte(s.part, '\n')
		if i < 0 {
			break
		}

		if _, rest, ok := strings.Cut(s.part[:i], "build: "); ok {
			// A tab or a carriage return would make the line wider than the
			// terminal and break the redraw: keep single spaces only.
			s.step = strings.Join(strings.Fields(rest), " ")
		}

		s.part = s.part[i+1:]
	}
	s.mu.Unlock()

	return s.w.Write(b)
}

// Run draws "Image <name> Building" until the returned function is called. Off a
// terminal, it draws nothing.
func (s *Spinner) Run(name string, start time.Time) (stop func()) {
	return s.u.spin("Image", name, "Building", s.List, start, func() string {
		s.mu.Lock()
		defer s.mu.Unlock()

		return s.step
	})
}

// Progress draws "<kind> <name> <verb>" with a spinner and the time elapsed
// until the returned function is called. Off a terminal, it draws nothing.
func (u *Terminal) Progress(kind, name, verb string) (stop func()) {
	return u.spin(kind, name, verb, false, time.Now(), func() string { return "" })
}

// spin draws one line, with what step returns at its end, until stop.
func (u *Terminal) spin(kind, name, verb string, list bool, start time.Time, step func() string) (stop func()) {
	if !u.tty {
		return func() {}
	}

	p := u.Pen

	done, ended := make(chan struct{}), make(chan struct{})
	go func() {
		defer close(ended)

		frames := []rune("⠋⠙⠹⠸⠼⠴⠦⠧⠇⠏")

		width := 0
		if f, ok := u.Out.(interface{ Fd() uintptr }); ok {
			width, _, _ = term.GetSize(int(f.Fd()))
		}

		if width <= 0 {
			width = 80 // size unknown: cut for the smallest usual terminal
		}

		t := time.NewTicker(100 * time.Millisecond)
		defer t.Stop()

		for i := 0; ; i++ {
			step := step()
			frame := string(frames[i%len(frames)])
			elapsed := time.Since(start).Round(time.Second)

			head := fmt.Sprintf("  %s %-8s %-14s %-10s %s  ", frame, kind, name, verb, elapsed)
			if list { // the mark takes the place of the indent
				head = fmt.Sprintf("%s %-7s %-14s %-10s %s  ", frame, kind, name, verb, elapsed)
			}

			if r := []rune(step); width > 4 && len([]rune(head))+len(r) > width-1 {
				step = string(r[:max(0, width-2-len([]rune(head)))]) + "…"
			}

			line := p.layout
			if list {
				line = p.row
			}

			writef(u.Out, "\r\x1b[2K%s", line(p.Accent(frame), kind, name, 14, "1;33", verb, fmt.Sprintf("%s  %s", elapsed, p.Dim(step))))

			select {
			case <-done:
				writef(u.Out, "\r\x1b[2K")

				return
			case <-t.C:
			}
		}
	}()

	return func() { close(done); <-ended }
}

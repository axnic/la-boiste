package ui

import (
	"fmt"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"
)

// frameEvery is the time between two frames of the spinner.
const frameEvery = 100 * time.Millisecond

// interruptSelf hands an interrupt on to the rest of the process once the terminal is back: the default handler then
// ends the process, unless another handler listens to SIGINT. The tests replace it.
var interruptSelf = func() { _ = syscall.Kill(os.Getpid(), syscall.SIGINT) }

// Spinner is a step under way: its line turns with a frame until Stop (ux.md §6).
type Spinner struct {
	u     *UI
	label string
	start time.Time
	stop  chan struct{}
	done  chan struct{}

	halted   sync.Once
	sigs     chan os.Signal // interrupts, listened to on a terminal only
	released chan struct{}  // closed when the step ends, which ends onInterrupt
}

// Spin starts a step labelled label. On a terminal the frame turns until Stop. Elsewhere nothing is written until
// Stop, which writes the final line only.
func (u *UI) Spin(label string) *Spinner {
	s := &Spinner{u: u, label: label, start: time.Now(), stop: make(chan struct{}), done: make(chan struct{})}
	if !u.tty {
		close(s.done)
		return s
	}

	u.hideCursor()

	// Ctrl-C during the frame would end the process with the cursor hidden: onInterrupt gives it back first.
	s.sigs = make(chan os.Signal, 1)
	signal.Notify(s.sigs, os.Interrupt)
	s.released = make(chan struct{})

	go s.animate()
	go s.onInterrupt()

	return s
}

// Stop ends the step. Its line is drawn again as st, with result after ":" and the time taken once it passes 5 s.
// detail, for a failure, is printed under the line (ux.md §5).
func (s *Spinner) Stop(st State, result, detail string) {
	s.StopAs(s.label, st, result, detail)
}

// StopAs is Stop with the label of the final line: the step ran under its own label, its end can name more (a module).
func (s *Spinner) StopAs(label string, st State, result, detail string) {
	s.finish(label, st, result, Line{Detail: detail})
}

// StopHint is Stop with a hint: the » line is drawn as a Line draws its hint, grey under the value column, after the
// detail.
func (s *Spinner) StopHint(st State, result, detail, hint string) {
	s.finish(s.label, st, result, Line{Detail: detail, Hint: hint})
}

// finish ends the step: the final line, then the sub-lines of l, its detail and its hint, as Line prints them.
func (s *Spinner) finish(label string, st State, result string, l Line) {
	s.halt()

	if s.u.tty {
		// The step is over: a later Ctrl-C belongs to the owner of the process, not to this spinner.
		signal.Stop(s.sigs)
		close(s.released)

		fmt.Fprint(s.u.out, eraseLine)
		s.u.showCursor()
	}

	text := label
	if result != "" {
		text += " : " + result
	}

	if d := time.Since(s.start); d > slow {
		text += " (" + Duration(d) + ")"
	}

	s.u.put(s.u.style(codes[st], glyphs[st]) + "  " + s.u.text(text))
	s.u.sub(l, valueCol)
}

// halt stops the frame and waits until its last write is out. It may run twice: an interrupt and the owner's Stop can
// meet.
func (s *Spinner) halt() {
	s.halted.Do(func() { close(s.stop) })
	<-s.done
}

// onInterrupt runs while the step is on the screen. An interrupt stops the frame, erases its line and gives the cursor
// back, then goes on to the other handlers: the default one ends the process, while a step that runs ssh cancels it.
func (s *Spinner) onInterrupt() {
	if s.sigs == nil {
		return
	}

	select {
	case <-s.sigs:
	case <-s.released:
		return
	}

	s.halt()
	signal.Stop(s.sigs)
	fmt.Fprint(s.u.out, eraseLine)
	s.u.showCursor()
	interruptSelf()
}

func (s *Spinner) animate() {
	defer close(s.done)

	t := time.NewTicker(frameEvery)
	defer t.Stop()

	for n := 0; ; n++ {
		fmt.Fprintf(s.u.out, "%s%s  %s", eraseLine, s.u.style(cyan, frames[n%len(frames)]), s.label)

		select {
		case <-s.stop:
			return
		case <-t.C:
		}
	}
}

// hideCursor hides the terminal cursor while a block is redrawn in place. Otherwise the cursor moves over the block at
// each key and shows as a white box that flickers. showCursor gives it back before the answer is written.
func (u *UI) hideCursor() {
	if u.tty {
		fmt.Fprint(u.out, "\x1b[?25l")
	}
}

func (u *UI) showCursor() {
	if u.tty {
		fmt.Fprint(u.out, "\x1b[?25h")
	}
}

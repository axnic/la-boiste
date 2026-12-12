package ui

import (
	"bytes"
	"os"
	"strings"
	"syscall"
	"testing"
	"time"
)

// TestSpinnerGivesTheCursorBackOnInterrupt: Ctrl-C while the frame turns erases its line, shows the cursor again, and
// hands the interrupt on. interruptSelf is replaced: the real default handler would end the test binary.
func TestSpinnerGivesTheCursorBackOnInterrupt(t *testing.T) {
	t.Setenv("NO_COLOR", "1")

	handed := make(chan struct{})
	old := interruptSelf
	interruptSelf = func() { close(handed) }

	t.Cleanup(func() { interruptSelf = old })

	var buf bytes.Buffer

	u := newUI(&buf, true)
	u.Spin("sauvegarde") // no Stop: the interrupt ends the step

	if err := syscall.Kill(os.Getpid(), syscall.SIGINT); err != nil {
		t.Fatal(err)
	}

	select {
	case <-handed:
	case <-time.After(5 * time.Second):
		t.Fatal("the interrupt was not handed on")
	}

	if out := buf.String(); !strings.HasSuffix(out, eraseLine+"\x1b[?25h") {
		t.Errorf("after the interrupt the frame is not erased and the cursor not shown: %q", out)
	}
}

// TestSpinnerOffTerminalHandlesNothing: without a terminal the spinner listens to no signal and writes only its final
// line, so an interrupt is not held back by it.
func TestSpinnerOffTerminalHandlesNothing(t *testing.T) {
	t.Setenv("NO_COLOR", "1")

	var buf bytes.Buffer

	u := newUI(&buf, false)
	s := u.Spin("sauvegarde")

	if s.sigs != nil {
		t.Error("a spinner off the terminal listens to interrupts")
	}

	s.Stop(OK, "fait", "")

	if strings.Contains(buf.String(), "\x1b[") {
		t.Errorf("escape codes off the terminal: %q", buf.String())
	}
}

package main

import (
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"syscall"
	"time"
)

// Backoff of the keeper: it doubles after each quick exit of the daemon, and
// goes back to the minimum after a daemon that ran long enough.
const (
	backoffMin        = 500 * time.Millisecond
	backoffMax        = 10 * time.Second
	backoffResetAfter = 30 * time.Second
)

// keeper runs the daemon as a child and restarts it on each exit. It does only
// this, so it has few reasons to fail. SIGTERM stops the daemon, then the keeper.
func keeper(p paths) error {
	if err := lock(p.f("keeper.lock")); err != nil {
		return err
	}
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	term := make(chan os.Signal, 1)
	signal.Notify(term, syscall.SIGTERM, syscall.SIGINT)
	logf := func(f string, a ...any) {
		fmt.Printf("%s keeper: %s\n", time.Now().Format(time.RFC3339Nano), fmt.Sprintf(f, a...))
	}
	logf("start pid=%d", os.Getpid())
	delay := backoffMin
	for {
		cmd := exec.Command(exe, "daemon", "--state", p.dir)
		cmd.Stdout, cmd.Stderr = os.Stdout, os.Stdout
		start := time.Now()
		if err := cmd.Start(); err != nil {
			logf("daemon start failed: %v", err)
		} else {
			logf("daemon started pid=%d", cmd.Process.Pid)
			done := make(chan error, 1)
			go func() { done <- cmd.Wait() }()
			select {
			case err := <-done:
				logf("daemon exited after %s: %v", time.Since(start).Round(time.Millisecond), err)
			case s := <-term:
				logf("signal %v: stop the daemon", s)
				cmd.Process.Signal(syscall.SIGTERM) //nolint:errcheck // it may be gone
				select {
				case <-done:
				case <-time.After(15 * time.Second):
					cmd.Process.Kill() //nolint:errcheck // last resort
					<-done
				}
				logf("stop")
				return nil
			}
		}
		if time.Since(start) > backoffResetAfter {
			delay = backoffMin
		}
		logf("restart in %s", delay)
		select {
		case <-time.After(delay):
		case s := <-term:
			logf("signal %v during backoff: stop", s)
			return nil
		}
		delay = min(delay*2, backoffMax)
	}
}

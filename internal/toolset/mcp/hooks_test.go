package mcp

import (
	"fmt"
	"time"
)

// WaitUp waits until the shared servers, the HTTP processes, and the
// perClient backend sessions of at least fronts client sessions are up. The
// perClient sessions start after the client is connected (front.initialized),
// so a client that lists the tools at once can miss them.
func (a *Aggregator) WaitUp(fronts int, timeout time.Duration) error {
	end := time.Now().Add(timeout)

	for {
		bad := a.frontsDown(fronts)
		for n, bs := range a.shared {
			if bs.State() != "up" {
				bad = n
			}
		}

		for n, p := range a.procs {
			if p.State() != "up" {
				bad = n
			}
		}

		if bad == "" {
			return nil
		}

		if time.Now().After(end) {
			return fmt.Errorf("server %s is not up after %s", bad, timeout)
		}

		time.Sleep(100 * time.Millisecond)
	}
}

// frontsDown names what is not up yet among the perClient backend sessions of
// the client sessions, or returns "".
func (a *Aggregator) frontsDown(want int) string {
	per := 0

	for _, s := range a.servers {
		if s.Mode == PerClient {
			per++
		}
	}

	a.mu.Lock()
	defer a.mu.Unlock()

	if len(a.fronts) < want {
		return fmt.Sprintf("client session %d", want)
	}

	for f := range a.fronts {
		f.mu.Lock()

		n := len(f.bs)
		for name, b := range f.bs {
			if b.State() != "up" {
				f.mu.Unlock()

				return name
			}
		}
		f.mu.Unlock()

		if n < per {
			return "perClient sessions"
		}
	}

	return ""
}

// Hold stops the restarts of a server (all its backend sessions).
func (a *Aggregator) Hold(server string) { a.setHeld(server, true) }

// Release lets the aggregator restart the server.
func (a *Aggregator) Release(server string) { a.setHeld(server, false) }

func (a *Aggregator) setHeld(server string, v bool) {
	a.mu.Lock()
	a.held[server] = v
	a.mu.Unlock()
}

// BackendCount is the number of open backend sessions.
func (a *Aggregator) BackendCount() int {
	a.mu.Lock()
	defer a.mu.Unlock()

	n := len(a.shared)
	for f := range a.fronts {
		f.mu.Lock()
		n += len(f.bs)
		f.mu.Unlock()
	}

	return n
}

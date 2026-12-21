package mcp

import (
	"fmt"
	"time"
)

// WaitUp waits until the shared servers and the HTTP processes are up.
func (a *Aggregator) WaitUp(timeout time.Duration) error {
	end := time.Now().Add(timeout)
	for {
		bad := ""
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

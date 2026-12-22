package daemon

import (
	"errors"
	"net"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"la-boiste/internal/runtime/state"
)

// reportingService is a fakeService that tells a detail.
type reportingService struct{ fakeService }

func (s *reportingService) Report() state.Health {
	return state.Health{Detail: "127.0.0.1:5000", Servers: []state.ServerHealth{{Name: "git", State: "up", Tools: 3}}}
}

// shortDir is a state directory with a short path: a Unix socket path has a
// small limit, and t.TempDir can pass it on macOS.
func shortDir(t *testing.T) state.Dir {
	t.Helper()

	dir, err := os.MkdirTemp("", "lb")
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() { os.RemoveAll(dir) })

	return state.Dir(dir)
}

// The control socket gives each service in order: the outcome of its last
// provisioning, and what a Reporter tells.
func TestControl(t *testing.T) {
	var journal []string

	d := shortDir(t)
	svcs := []Service{
		&reportingService{fakeService{name: "registry", journal: &journal}},
		&fakeService{name: "provision", journal: &journal},
		&fakeService{name: "mcp", journal: &journal},
	}
	h := newHealth(svcs)
	h.set(svcs[0], nil)
	h.set(svcs[1], errors.New("docker info: no answer\nmore"))

	ln, err := serveControl(t.Context(), d, h)
	if err != nil {
		t.Fatal(err)
	}

	got, err := Ask(t.Context(), d)
	if err != nil {
		t.Fatal(err)
	}

	want := []state.Health{
		{Name: "registry", State: state.ServiceRunning, Detail: "127.0.0.1:5000", Servers: []state.ServerHealth{{Name: "git", State: "up", Tools: 3}}},
		{Name: "provision", State: state.ServiceFailed, Error: "docker info: no answer\nmore"},
		{Name: "mcp", State: state.ServiceStarting},
	}
	if !slices.EqualFunc(got, want, func(a, b state.Health) bool {
		return a.Name == b.Name && a.State == b.State && a.Detail == b.Detail && a.Error == b.Error && slices.Equal(a.Servers, b.Servers)
	}) {
		t.Errorf("Ask = %+v, want %+v", got, want)
	}

	h.reset()

	if got, _ := Ask(t.Context(), d); got[0].State != state.ServiceStarting {
		t.Errorf("after reset: %+v, want starting", got[0])
	}

	closeControl(d, ln)

	if _, err := Ask(t.Context(), d); err == nil {
		t.Error("Ask works with no daemon")
	}
}

// A daemon that accepts and never answers: Ask gives up in time.
func TestAskTimeout(t *testing.T) {
	d := shortDir(t)

	ln, err := net.Listen("unix", filepath.Join(string(d), state.Control))
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()

	go func() {
		c, err := ln.Accept()
		if err == nil {
			defer c.Close()

			time.Sleep(5 * time.Second)
		}
	}()

	start := time.Now()
	if _, err := Ask(t.Context(), d); err == nil || time.Since(start) > askTimeout+time.Second {
		t.Errorf("Ask: %v after %v, want an error within %v", err, time.Since(start), askTimeout)
	}
}

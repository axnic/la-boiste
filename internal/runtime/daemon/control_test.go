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
	return state.Health{Detail: "127.0.0.1:5000", Servers: []state.ServerHealth{{Name: "git", State: "up", Processes: 3}}}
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

// The control socket gives the setup of the sandbox, and each service in
// order: the outcome of its last provisioning, and what a Reporter tells.
func TestControl(t *testing.T) {
	var journal []string

	d := shortDir(t)
	svcs := []Service{
		&reportingService{fakeService{name: "registry", journal: &journal}},
		&fakeService{name: "ssh-agent", journal: &journal},
		&fakeService{name: "mcp", journal: &journal},
	}
	h := newHealth(svcs)

	ln, err := serveControl(t.Context(), d, h)
	if err != nil {
		t.Fatal(err)
	}

	if got, _ := Ask(t.Context(), d); got.Setup.State != state.SetupPending {
		t.Errorf("before the setup: %+v, want pending", got.Setup)
	}

	h.set(svcs[0], nil)
	h.set(svcs[1], errors.New("socket: no answer\nmore"))
	h.setUp(errors.New("docker info: no answer\nmore"))

	got, err := Ask(t.Context(), d)
	if err != nil {
		t.Fatal(err)
	}

	if want := (state.Setup{State: state.SetupFailed, Error: "docker info: no answer\nmore"}); got.Setup != want {
		t.Errorf("setup = %+v, want %+v", got.Setup, want)
	}

	want := []state.Health{
		{Name: "registry", State: state.ServiceRunning, Detail: "127.0.0.1:5000", Servers: []state.ServerHealth{{Name: "git", State: "up", Processes: 3}}},
		{Name: "ssh-agent", State: state.ServiceFailed, Error: "socket: no answer\nmore"},
		{Name: "mcp", State: state.ServiceStarting},
	}
	if !slices.EqualFunc(got.Services, want, func(a, b state.Health) bool {
		return a.Name == b.Name && a.State == b.State && a.Detail == b.Detail && a.Error == b.Error && slices.Equal(a.Servers, b.Servers)
	}) {
		t.Errorf("Ask = %+v, want %+v", got.Services, want)
	}

	h.setUp(nil)

	if got, _ := Ask(t.Context(), d); got.Setup.State != state.SetupDone {
		t.Errorf("after the setup: %+v, want done", got.Setup)
	}

	h.reset()

	if got, _ := Ask(t.Context(), d); got.Services[0].State != state.ServiceStarting || got.Setup.State != state.SetupPending {
		t.Errorf("after reset: %+v, want starting and pending", got)
	}

	closeControl(d, ln)

	if _, err := Ask(t.Context(), d); err == nil {
		t.Error("Ask works with no daemon")
	}
}

// answer serves one fixed answer on the control socket of a new state
// directory.
func answer(t *testing.T, body string) state.Dir {
	t.Helper()

	d := shortDir(t)

	ln, err := net.Listen("unix", filepath.Join(string(d), state.Control))
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() { ln.Close() })

	go func() {
		for {
			c, err := ln.Accept()
			if err != nil {
				return
			}

			c.Write([]byte(body)) //nolint:errcheck // the test reads it
			c.Close()             //nolint:errcheck // one answer
		}
	}()

	return d
}

// An answer that is not JSON of a known shape is ErrUnreadable, not a missing
// answer. The list of an older daemon still reads: its service "provision" is
// the setup.
func TestAskShapes(t *testing.T) {
	if _, err := Ask(t.Context(), answer(t, `{"setup": 3}`)); !errors.Is(err, ErrUnreadable) {
		t.Errorf("Ask of a bad answer: %v, want ErrUnreadable", err)
	}

	got, err := Ask(t.Context(), answer(t, `[{"name":"registry","state":"running"},{"name":"provision","state":"failed","error":"boom"}]`))
	if err != nil {
		t.Fatal(err)
	}

	want := state.Setup{State: state.SetupFailed, Error: "boom"}
	if got.Setup != want || len(got.Services) != 1 || got.Services[0].Name != "registry" {
		t.Errorf("Ask of an old list = %+v", got)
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

package supervisor

import (
	"fmt"
	"net"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/axnic/la-boiste/internal/exec"
)

// fakeSSH answers the ssh calls of a Forwarder and records them. checkCode is the exit of -O check (0: the master lives);
// a forward of a spec in refuse fails with the message of ssh.
type fakeSSH struct {
	calls     []string
	checkCode int
	refuse    map[string]bool
}

func (s *fakeSSH) run(args ...string) (exec.Result, error) {
	s.calls = append(s.calls, strings.Join(args, " "))
	switch {
	case slices.Contains(args, "forward") && s.refuse[args[slices.Index(args, "-L")+1]]:
		return exec.Result{Code: 255, Stderr: "Port forwarding failed\n"}, nil
	case slices.Contains(args, "check"):
		return exec.Result{Code: s.checkCode}, nil
	}

	return exec.Result{}, nil
}

// count returns how many calls contain sub.
func (s *fakeSSH) count(sub string) int {
	n := 0

	for _, c := range s.calls {
		if strings.Contains(c, sub) {
			n++
		}
	}

	return n
}

func newForwarder(t *testing.T) (*Forwarder, *fakeSSH, *[]string) {
	t.Helper()

	ssh := &fakeSSH{refuse: map[string]bool{}}

	var logs []string

	f := NewForwarder("la-boiste-direct", filepath.Join(t.TempDir(), "forward.sock"), ssh.run, func(format string, args ...any) {
		logs = append(logs, fmt.Sprintf(format, args...))
	})

	return f, ssh, &logs
}

// freePort returns a port nothing listens on, for the spec of a relay.
func freePort(t *testing.T) int {
	t.Helper()

	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()

	addr, ok := l.Addr().(*net.TCPAddr)
	if !ok {
		t.Fatalf("listener address %v is not TCP", l.Addr())
	}

	return addr.Port
}

func TestSyncStartsMasterAndRelays(t *testing.T) {
	f, ssh, _ := newForwarder(t)

	p := freePort(t)
	if err := f.Sync([]int{p}); err != nil {
		t.Fatal(err)
	}

	if ssh.count("-f -N -M") != 1 {
		t.Fatalf("master started %d times, want 1: %v", ssh.count("-f -N -M"), ssh.calls)
	}

	if ssh.count("-O forward -L "+spec(p)+" la-boiste-direct") != 1 {
		t.Fatalf("relay of %d missing: %v", p, ssh.calls)
	}

	if !f.master {
		t.Fatal("no master while the relay runs")
	}
}

func TestSecondSyncAddsNothing(t *testing.T) {
	f, ssh, _ := newForwarder(t)
	p := freePort(t)
	_ = f.Sync([]int{p})
	before := len(ssh.calls)
	_ = f.Sync([]int{p})

	if extra := ssh.calls[before:]; len(extra) != 1 || !strings.Contains(extra[0], "-O check") {
		t.Fatalf("a settled sync should only check the master, got %v", extra)
	}
}

func TestHostPortTakenIsRefused(t *testing.T) {
	f, ssh, logs := newForwarder(t)

	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()

	addr, ok := l.Addr().(*net.TCPAddr)
	if !ok {
		t.Fatalf("listener address %v is not TCP", l.Addr())
	}

	p := addr.Port
	_ = f.Sync([]int{p})
	_ = f.Sync([]int{p})

	if ssh.count("-O forward") != 0 {
		t.Fatalf("a port the host holds must not be forwarded: %v", ssh.calls)
	}

	if n := countLogs(*logs, "non relayé"); n != 1 {
		t.Fatalf("refusal logged %d times, want once: %v", n, *logs)
	}
}

// countLogs returns how many log lines contain sub.
func countLogs(logs []string, sub string) int {
	n := 0

	for _, l := range logs {
		if strings.Contains(l, sub) {
			n++
		}
	}

	return n
}

func TestRefusedPortRetriedWhenHostFrees(t *testing.T) {
	f, ssh, logs := newForwarder(t)
	p := freePort(t)

	ssh.refuse[spec(p)] = true
	if err := f.Sync([]int{p}); err != nil {
		t.Fatal(err)
	}

	if n := countLogs(*logs, "non relayé : Port forwarding failed"); n != 1 {
		t.Fatalf("ssh refusal logged %d times with its stderr, want once: %v", n, *logs)
	}

	delete(ssh.refuse, spec(p))

	_ = f.Sync([]int{p})
	if ssh.count("-O forward -L "+spec(p)) != 2 {
		t.Fatalf("the refused port must be tried again at the next sync: %v", ssh.calls)
	}

	if !f.master || !f.active[p] {
		t.Fatalf("relay not active after the retry: active=%v", f.active)
	}
}

func TestPortLeavingIsCancelled(t *testing.T) {
	f, ssh, _ := newForwarder(t)
	p := freePort(t)
	_ = f.Sync([]int{p})
	_ = f.Sync(nil)

	if ssh.count("-O cancel -L "+spec(p)) != 1 {
		t.Fatalf("relay of %d not cancelled: %v", p, ssh.calls)
	}

	if f.active[p] {
		t.Fatal("cancelled port still marked active")
	}
}

func TestDeadMasterIsReplaced(t *testing.T) {
	f, ssh, logs := newForwarder(t)
	p := freePort(t)
	_ = f.Sync([]int{p})
	ssh.checkCode = 255 // the master died with the agent-sandbox

	if err := f.Sync([]int{p}); err != nil {
		t.Fatal(err)
	}

	if ssh.count("-f -N -M") != 2 || ssh.count("-O forward -L "+spec(p)) != 2 {
		t.Fatalf("master not replaced and relay not redone: %v", ssh.calls)
	}

	if !slices.ContainsFunc(*logs, func(s string) bool { return strings.Contains(s, "relais sont perdus") }) {
		t.Fatalf("lost relays not logged: %v", *logs)
	}
}

func TestStaleMasterIsExitedFirst(t *testing.T) {
	f, ssh, _ := newForwarder(t)
	if err := f.Sync(nil); err != nil {
		t.Fatal(err)
	}

	if len(ssh.calls) < 2 || !strings.Contains(ssh.calls[0], "-O exit") || !strings.Contains(ssh.calls[1], "-f -N -M") {
		t.Fatalf("a master of an earlier supervisor must exit before a new one starts: %v", ssh.calls)
	}
}

func TestMasterStartFailureIsReturned(t *testing.T) {
	f := NewForwarder("la-boiste-direct", filepath.Join(t.TempDir(), "forward.sock"), func(args ...string) (exec.Result, error) {
		if slices.Contains(args, "-M") {
			return exec.Result{Code: 255, Stderr: "Connection refused"}, nil
		}

		return exec.Result{}, nil
	}, nil)

	err := f.Sync([]int{3001})
	if err == nil || !strings.Contains(err.Error(), "Connection refused") {
		t.Fatalf("Sync = %v, want the ssh error", err)
	}

	if f.master {
		t.Fatal("no master, no session")
	}
}

func TestCloseEndsMaster(t *testing.T) {
	f, ssh, _ := newForwarder(t)

	_ = f.Sync([]int{freePort(t)})
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}

	if ssh.count("-O exit") != 2 { // the stale check before the start, and this one
		t.Fatalf("master not exited: %v", ssh.calls)
	}

	if f.master {
		t.Fatal("master after Close")
	}

	n := len(ssh.calls)
	if err := f.Close(); err != nil || len(ssh.calls) != n {
		t.Fatalf("second Close must do nothing: err=%v calls=%v", err, ssh.calls[n:])
	}
}

func TestSpec(t *testing.T) {
	if got := spec(3001); got != "127.0.0.1:3001:127.0.0.1:3001" {
		t.Fatalf("spec = %q", got)
	}
}

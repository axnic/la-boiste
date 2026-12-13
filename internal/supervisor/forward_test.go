package supervisor

import (
	"errors"
	"fmt"
	"reflect"
	"testing"

	"github.com/axnic/la-boiste/internal/exec"
)

// listener is one line of /proc/net/tcp in LISTEN state, at ip:port (both in hex), with the socket inode.
func listener(ip, port, inode string) string {
	return fmt.Sprintf("   0: %s:%s 00000000:0000 0A 00000000:00000000 00:00000000 00000000     0        0 %s 1 0000000000000000 100 0 0 10 0\n", ip, port, inode)
}

const procNetHeader = "  sl  local_address rem_address   st tx_queue rx_queue tr tm->when retrnsmt   uid  timeout inode\n"

func TestParseLoopback(t *testing.T) {
	procNet := procNetHeader +
		listener("00000000", "0BB8", "11") + // 0.0.0.0:3000: not loopback
		listener("0100007F", "0BB9", "12") + // 127.0.0.1:3001
		listener("0100007F", "1F90", "13") + // 127.0.0.1:8080
		listener("0100007F", "0016", "14") + // sshd: never
		listener("0100007F", "0000", "15") // no port

	want := map[int]string{3001: "12", 8080: "13"}
	if got := ParseLoopback(procNet); !reflect.DeepEqual(got, want) {
		t.Fatalf("ParseLoopback = %v, want %v", got, want)
	}
}

// The agent's listeners are relayed; a client's runtime (pid 615) and a listener no readable fd holds are not.
func TestAgentListeners(t *testing.T) {
	listeners := map[int]string{3001: "2001", 8080: "2002", 6768: "2003", 9999: "2004"}

	listing := "/proc/1258/fd/3 socket:[2001]\n" +
		"/proc/700/fd/5 socket:[2002]\n" +
		"/proc/615/fd/32 socket:[2003]\n" +
		"/proc/615/exe\n"
	if got, want := agentListeners(listeners, listing), []int{3001, 8080}; !reflect.DeepEqual(got, want) {
		t.Fatalf("agentListeners = %v, want %v", got, want)
	}
}

// A socket held by the agent and by a client's runtime (a forked child) is the client's: it is not relayed.
func TestSharedWithClientRuntimeNotRelayed(t *testing.T) {
	listing := "/proc/700/fd/5 socket:[2002]\n/proc/615/fd/9 socket:[2002]\n/proc/615/exe\n"
	if got := agentListeners(map[int]string{8080: "2002"}, listing); len(got) != 0 {
		t.Fatalf("a listener the client runtime also holds was relayed: %v", got)
	}
}

// fakeForward records the relays the supervisor asks for; err is what Sync answers.
type fakeForward struct {
	syncs  [][]int
	err    error
	ports  int
	closed int
}

func (f *fakeForward) Sync(want []int) error {
	f.syncs = append(f.syncs, want)
	f.ports = len(want)

	return f.err
}

func (f *fakeForward) Ports() int { return f.ports }

func (f *fakeForward) Close() error {
	f.closed++
	return nil
}

// The relay reads the listeners of the agent-sandbox and syncs the agent's ones; the port count is what the supervisor keeps.
func TestRelayPortsSyncsAgentListeners(t *testing.T) {
	fwd := &fakeForward{}
	s := &server{cfg: Config{Forward: fwd}}
	s.cfg.InSandbox = func(argv ...string) (exec.Result, error) {
		return exec.Result{Stdout: procNetHeader +
			listener("0100007F", "0BB9", "2001") + // 127.0.0.1:3001: the agent's
			listener("0100007F", "1F90", "2002") + // 127.0.0.1:8080: the agent's
			listener("0100007F", "1A90", "2003"), // 127.0.0.1:6768: a client's runtime
		}, nil
	}
	s.cfg.InSandboxAs = func(user string, argv ...string) (exec.Result, error) {
		if user != agentUser {
			return exec.Result{Code: -1}, fmt.Errorf("unexpected user %s", user)
		}

		return exec.Result{Stdout: "/proc/1258/fd/3 socket:[2001]\n/proc/700/fd/5 socket:[2002]\n/proc/615/fd/32 socket:[2003]\n/proc/615/exe\n"}, nil
	}

	n, err := s.relayPorts()
	if err != nil || n != 2 {
		t.Fatalf("relayPorts = %d, %v; want 2, nil", n, err)
	}

	if want := [][]int{{3001, 8080}}; !reflect.DeepEqual(fwd.syncs, want) {
		t.Fatalf("relays asked = %v, want %v", fwd.syncs, want)
	}
}

// A failing relay is logged once until it clears.
func TestRelayErrorLoggedOnceUntilItClears(t *testing.T) {
	fwd := &fakeForward{err: errors.New("tunnel vers l'agent-sandbox : refusé")}
	var logs []string
	s := &server{cfg: Config{Forward: fwd, Logf: func(format string, args ...any) { logs = append(logs, fmt.Sprintf(format, args...)) }}}
	s.cfg.InSandbox = func(argv ...string) (exec.Result, error) { return exec.Result{}, nil }
	s.cfg.InSandboxAs = func(string, ...string) (exec.Result, error) { return exec.Result{}, nil }

	for range 3 {
		s.syncForwards()
	}

	fwd.err = nil
	s.syncForwards()

	if n := len(logs); n != 1 {
		t.Fatalf("logged %d times, want 1: %v", n, logs)
	}
}

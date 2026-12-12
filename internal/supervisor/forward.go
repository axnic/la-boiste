package supervisor

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"net"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/axnic/boiste/internal/exec"
	"github.com/axnic/boiste/internal/i18n"
	"golang.org/x/text/message"
)

// The port relay: the loopback listeners of the agent-sandbox are relayed to the host, on the same port. One ssh master connects
// the host to the agent-sandbox sshd; each relay is a local forward from 127.0.0.1 of the host to 127.0.0.1 of the agent-sandbox.
// The ports come from the supervisor, which reads the listeners of the agent-sandbox. A relay open does not count as activity: only an ssh session does.

// Forwarder keeps one master and its relays. Run is ssh with its arguments: the CLI runs it through exec.Run, the tests fake it.
// Sock is the control socket of the master. Host is the ssh alias of the agent-sandbox (boiste-direct: no ProxyCommand, since
// the supervisor runs only while the agent-sandbox is up).
type Forwarder struct {
	Host string
	Sock string
	Run  func(args ...string) (exec.Result, error)
	// Start runs the call that starts the master (ssh -f), whose process outlives the call: it must not hold the output
	// pipes, or Run waits for the master and kills it at the timeout. nil: Run.
	Start func(args ...string) (exec.Result, error)
	Logf  func(format string, args ...any) // nil: no log
	P     *message.Printer                 // formats the log lines and the errors; French when nil

	master  bool
	active  map[int]bool   // relayed ports
	refused map[int]string // ports the host refused, with the reason already logged; tried again at each Sync
}

// NewForwarder returns a Forwarder with no master and no relay.
func NewForwarder(host, sock string, run func(args ...string) (exec.Result, error), logf func(string, ...any)) *Forwarder {
	f := &Forwarder{Host: host, Sock: sock, Run: run, Logf: logf, P: i18n.Default()}
	f.reset()

	return f
}

// Sync makes the relays be exactly the ports in want, sorted: a new port is relayed and a port that left is cancelled. A host port
// that is taken is refused: it is logged once and tried again at the next Sync. The error is about the master only.
func (f *Forwarder) Sync(want []int) error {
	if err := f.ensureMaster(); err != nil {
		return err
	}

	for _, p := range slices.Sorted(maps.Keys(f.active)) {
		if !slices.Contains(want, p) {
			f.cancel(p)
		}
	}

	for p := range f.refused {
		if !slices.Contains(want, p) {
			delete(f.refused, p)
		}
	}

	for _, p := range want {
		if f.active[p] {
			continue
		}

		if err := f.relay(p); err != nil {
			f.refuse(p, err)
			continue
		}

		delete(f.refused, p)
		f.active[p] = true
		port := strconv.Itoa(p)
		f.logf(f.printer().Sprintf("port %s relayed: 127.0.0.1:%s of the host to the agent-sandbox", port, port))
	}

	return nil
}

// Ports is the number of relays open.
func (f *Forwarder) Ports() int {
	return len(f.active)
}

// Close ends the master, and with it every relay. Without a master it does nothing.
func (f *Forwarder) Close() error {
	if !f.master {
		return nil
	}

	res, err := f.Run("-S", f.Sock, "-O", "exit", f.Host)
	f.reset()

	if err != nil || res.Code != 0 {
		return f.failure(res, err)
	}
	// Logged here, once: a second Close (the supervisor's defer after an idle stop) has no master and writes nothing.
	f.logf(f.printer().Sprintf("relay closed"))

	return nil
}

// ensureMaster starts the master when none runs. A master that no longer answers is replaced, and its relays went with it.
func (f *Forwarder) ensureMaster() error {
	if f.master {
		res, err := f.Run("-S", f.Sock, "-O", "check", f.Host)
		if err == nil && res.Code == 0 {
			return nil
		}

		f.logf(f.printer().Sprintf("tunnel cut: the relays are lost, new tunnel (%s)", oneLineOf(res, err)))
		f.reset()
	}
	// A master left by an earlier supervisor still holds its relays: it is asked to exit first. Its error means there is none.
	_, _ = f.Run("-S", f.Sock, "-O", "exit", f.Host)
	// -f: ssh goes to the background once authenticated, and the master lives on without this process.
	// ConnectTimeout: a stopped agent-sandbox must not hold up the supervisor loop, which also runs the round that detects the stop.
	// ControlPersist=yes: without it the master ends when no channel is open, that is when no port is relayed, and the
	// supervisor starts it again at the next round. Its end is the -O exit of Close.
	// -E: the master's own log, in the state directory, says why it ends (a keepalive timeout, a reset, a signal).
	masterLog := filepath.Join(filepath.Dir(f.Sock), "forward-master.log")
	start := f.Start
	if start == nil {
		start = f.Run
	}
	res, err := start("-f", "-N", "-M", "-S", f.Sock, "-E", masterLog, "-o", "LogLevel=VERBOSE", "-o", "ControlPersist=yes", "-o", "BatchMode=yes", "-o", "ConnectTimeout=10", "-o", "ServerAliveInterval=15", "-o", "ServerAliveCountMax=3", f.Host)
	if err != nil || res.Code != 0 {
		e := f.failure(res, err)
		return i18n.Wrap(f.printer().Sprintf("tunnel to the agent-sandbox: %v", e), e)
	}

	f.master = true
	f.logf(f.printer().Sprintf("tunnel to the agent-sandbox open"))

	return nil
}

// relay opens the forward of port p. The host port must be free first: a port held by something else is refused, never
// forwarded over. An active relay of p is never asked again, so the listener here is not our own.
func (f *Forwarder) relay(p int) error {
	port := strconv.Itoa(p)
	var lc net.ListenConfig

	l, err := lc.Listen(context.Background(), "tcp", fmt.Sprintf("127.0.0.1:%d", p))
	if err != nil {
		return i18n.Wrap(f.printer().Sprintf("127.0.0.1:%s of the host unusable: %v", port, err), err)
	}

	_ = l.Close()

	res, err := f.Run("-S", f.Sock, "-O", "forward", "-L", spec(p), f.Host)
	if err != nil || res.Code != 0 {
		return f.failure(res, err)
	}

	return nil
}

func (f *Forwarder) cancel(p int) {
	port := strconv.Itoa(p)
	delete(f.active, p)

	res, err := f.Run("-S", f.Sock, "-O", "cancel", "-L", spec(p), f.Host)
	if err != nil || res.Code != 0 {
		f.logf(f.printer().Sprintf("port %s: relay not closed: %v", port, f.failure(res, err)))
		return
	}

	f.logf(f.printer().Sprintf("port %s: relay closed", port))
}

func (f *Forwarder) refuse(p int, err error) {
	port := strconv.Itoa(p)
	if f.refused[p] == err.Error() {
		return
	}

	f.refused[p] = err.Error()
	f.logf(f.printer().Sprintf("port %s not relayed: %v", port, err))
}

func (f *Forwarder) reset() {
	f.master = false
	f.active = map[int]bool{}
	f.refused = map[int]string{}
}

// printer is the printer of the messages: the one of the forwarder, French when it has none.
func (f *Forwarder) printer() *message.Printer {
	if f.P == nil {
		return i18n.Default()
	}

	return f.P
}

func (f *Forwarder) logf(msg string) {
	if f.Logf != nil {
		f.Logf("%s", msg)
	}
}

// spec is the -L argument of port p: 127.0.0.1 of the host to 127.0.0.1 of the agent-sandbox, same port.
func spec(p int) string { return fmt.Sprintf("127.0.0.1:%d:127.0.0.1:%d", p, p) }

// failure is the error of a failed ssh call: its own error, else its stderr on one line, else its exit code.
func (f *Forwarder) failure(res exec.Result, err error) error {
	switch {
	case err != nil:
		return err
	case strings.TrimSpace(res.Stderr) != "":
		return errors.New(strings.Join(strings.Fields(res.Stderr), " "))
	}

	return errors.New(f.printer().Sprintf("ssh: code %d", res.Code))
}

// syncForwards relays the loopback listeners of the agent-sandbox to the host. A failure of the relay itself is logged when it
// changes; the loop goes on, since the relay is not what keeps the agent-sandbox up.
func (s *server) syncForwards() {
	n, err := s.relayPorts()

	s.setPorts(n)

	s.fwdMu.Lock()
	defer s.fwdMu.Unlock()

	if err == nil {
		s.fwdErr = ""
		return
	}

	if msg := oneLine(err); msg != s.fwdErr {
		s.fwdErr = msg
		s.logf(s.printer().Sprintf("relay: %s", msg))
	}
}

// relayPorts reads the loopback listeners of the agent-sandbox and syncs the forward to those the agent runs. It returns the
// number of relays open.
func (s *server) relayPorts() (int, error) {
	if s.cfg.Forward == nil {
		return 0, nil
	}

	res, err := s.cfg.InSandbox("cat", "/proc/net/tcp")
	if err != nil {
		return 0, err
	}

	if res.Code != 0 {
		return 0, errors.New(s.printer().Sprintf("cat /proc/net/tcp: code %d: %s", res.Code, strings.TrimSpace(res.Stderr)))
	}

	owners, err := s.cfg.InSandboxAs(agentUser, "sh", "-c", listingScript)
	if err != nil {
		return 0, err
	}

	s.fwdMu.Lock()
	defer s.fwdMu.Unlock()

	if err := s.cfg.Forward.Sync(agentListeners(ParseLoopback(res.Stdout), owners.Stdout)); err != nil {
		return s.cfg.Forward.Ports(), err
	}

	return s.cfg.Forward.Ports(), nil
}

// ParseLoopback returns the ports the agent-sandbox listens on at 127.0.0.1, with the inode of each listening socket, from the text
// of /proc/net/tcp. A listener on 0.0.0.0 is left out, and so is sshd's port (22). Columns: local_address (hex, little-endian for the
// IP: 0100007F is 127.0.0.1) is the second, st (0A = LISTEN) the fourth, inode the tenth.
func ParseLoopback(procNet string) map[int]string {
	ports := map[int]string{}

	for line := range strings.SplitSeq(procNet, "\n") {
		f := strings.Fields(line)
		if len(f) < 10 || f[3] != "0A" {
			continue
		}

		ip, port, ok := strings.Cut(f[1], ":")
		if !ok || !strings.EqualFold(ip, "0100007F") {
			continue
		}

		n, err := strconv.ParseUint(port, 16, 16)
		if err != nil || n == 0 || n == 22 {
			continue
		}

		ports[int(n)] = f[9]
	}

	return ports
}

// agentUser is the Linux user the agent works as in the agent-sandbox: the one that holds its sockets.
const agentUser = "agent"

// listingScript runs as agentUser. It prints the socket each fd holds ("/proc/PID/fd/N socket:[INODE]") and, when the agent-sandbox
// sets BOISTE_RELAY_IGNORE_EXE (a find -lname glob, from compose.override.yaml), the processes whose executable matches it
// ("/proc/PID/exe"): a client's own runtime, whose listeners are not the agent's. find's exit is not read: it is non-zero when some
// /proc entry is unreadable.
const listingScript = `find /proc/[0-9]*/fd -maxdepth 1 -lname 'socket:*' -printf '%p %l\n' 2>/dev/null; [ -z "$BOISTE_RELAY_IGNORE_EXE" ] || find /proc/[0-9]*/exe -maxdepth 0 -lname "$BOISTE_RELAY_IGNORE_EXE" -printf '%p\n' 2>/dev/null`

// agentListeners returns the sorted ports whose listening socket is held by a process of the agent, and by no process of a client's
// runtime (the executables that BOISTE_RELAY_IGNORE_EXE matches: their listeners are the client's, not the agent's). A listener
// that no readable fd holds is not attributed, so it is not relayed. listing is the output of listingScript.
func agentListeners(listeners map[int]string, listing string) []int {
	holders := map[string][]string{} // socket inode -> pids holding it
	ignored := map[string]bool{}     // pids of a client's runtime

	for line := range strings.SplitSeq(listing, "\n") {
		f := strings.Fields(line)
		switch {
		case len(f) == 2 && strings.HasPrefix(f[1], "socket:["):
			inode := strings.TrimSuffix(strings.TrimPrefix(f[1], "socket:["), "]")
			holders[inode] = append(holders[inode], procPID(f[0]))
		case len(f) == 1:
			ignored[procPID(f[0])] = true
		}
	}

	var out []int

	for port, inode := range listeners {
		pids := holders[inode]
		if len(pids) == 0 || slices.ContainsFunc(pids, func(pid string) bool { return ignored[pid] }) {
			continue
		}

		out = append(out, port)
	}

	slices.Sort(out)

	return out
}

// procPID is the pid in a path under /proc, such as /proc/615/fd/3 or /proc/615/exe.
func procPID(path string) string {
	parts := strings.Split(path, "/")
	if len(parts) < 3 {
		return ""
	}

	return parts[2]
}

// oneLineOf is the reason an ssh call failed, on one line: its stderr, or the error.
func oneLineOf(res exec.Result, err error) string {
	if err != nil {
		return strings.Join(strings.Fields(err.Error()), " ")
	}

	return fmt.Sprintf("code %d : %s", res.Code, strings.Join(strings.Fields(res.Stderr), " "))
}

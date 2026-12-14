// Package supervisor is the host supervisor. It serves the gRPC API of the CLI on a Unix socket in the state root, and it runs
// the agent-sandbox: it starts the containers when a session opens, stops them after IdleMinutes without a session, reports
// their state, probes the la-boiste-agent and restarts it when no session is open, and relays the agent's loopback ports to the host.
// The supervisor client starts it detached. It exits when the agent-sandbox stops, after an idle stop, or on a signal.
//
// Every external action is a Config field: the real one is the function named in its comment, the tests use fakes.
package supervisor

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"net"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/axnic/la-boiste/internal/exec"
	"github.com/axnic/la-boiste/internal/i18n"
	"github.com/axnic/la-boiste/internal/rpc"
	"github.com/axnic/la-boiste/internal/stack"
	"github.com/axnic/la-boiste/internal/store"
	"github.com/axnic/la-boiste/internal/topology"
)

// RoundEvery is the period of the rounds: the containers, the la-boiste-agent, share/status and the idle clock are checked every 15 s.
const RoundEvery = 15 * time.Second

// ForwardEvery is the period of the port relay: a dev server listening on the loopback is relayed within seconds of its start.
const ForwardEvery = 5 * time.Second

// ExitIdle is the exit code after an idle stop.
const ExitIdle = 10

// ExitDocker is the exit code when docker stayed unreachable: the supervisor leaves the stack as it is, and the next la-boiste
// command starts it again once docker answers.
const ExitDocker = 11

// DockerFailures is the number of consecutive rounds in which docker did not answer, after which the supervisor exits:
// 4 rounds, one minute. Retrying longer only stacks up the timeouts of the restarts.
const DockerFailures = 4

// AgentFailures is the number of consecutive failed probes of the agent after which it is KO. A restart follows only when no
// session is open.
const AgentFailures = 10

// SocketName is the API socket, in the state root. Its lock is SocketName + ".lock", beside it.
const SocketName = "supervisor.sock"

// ErrRunning means another live supervisor holds the lock of the socket.
var ErrRunning = errors.New("supervisor already running")

// registryService is the compose service of the registry (zot), which the agent-sandbox reads as registry:5000.
const registryService = "registry"

// guardService owns the network namespace of the agent-sandbox and publishes its ssh port.
const guardService = "guard"

// buildkitService reads buildkitd.toml at its start: a registry change recreates it too.
const buildkitService = "buildkit"

// dockerService and dockerGuardService: the rootless Docker daemon of the agent and the rule of its containers.
const (
	dockerService      = "docker"
	dockerGuardService = "docker-guard"
)

// vmcpService is the compose service of the vMCP, which links the backends of mcp.json.
const vmcpService = "vmcp"

// vmcpHealthURL is the vMCP's own health check of its backends. The agent-sandbox reads it: the vMCP is on the compose network,
// and the host cannot reach the backends it links (mcp-echo, for one). A backend that is down is reported and never
// restarted, since the MCP servers are not la-boiste's job.
const vmcpHealthURL = "http://vmcp:4483/api/backends/health"

// maxSocketPath is the length of a Unix socket path on macOS, the NUL byte included.
const maxSocketPath = 104

// probeTimeout bounds one status call of the agent.
const probeTimeout = 5 * time.Second

// defaultSSHWait is how long a session waits for sshd after the containers start.
const defaultSSHWait = 180 * time.Second

// serveStopWait bounds the wait for the API server to end after the loop stops it.
const serveStopWait = 3 * time.Second

// Config is everything the supervisor touches.
type Config struct {
	State       string        // state root: the socket and its lock
	IdleMinutes int           // BOISTE_IDLE_MINUTES: 0 never stops
	SSHWait     time.Duration // how long a session waits for sshd after Start; 0 is defaultSSHWait
	// Backends reads the names of the backends the vMCP links: at start, and on Refresh(vmcp). nil: none.
	Backends func() ([]string, error)
	Share    string // the share directory of the agent-sandbox: share/status is written there. "": not written

	Start   func() error                   // brings the containers up for a session: compose up, with the registry and the vMCP
	Stop    func(services ...string) error // stack.Compose.Stop
	Restart func(service string) error     // recreates one service: compose up --force-recreate
	// Up recreates the project's services, the images rebuilt first with --pull when pull. It is what Refresh(TARGET_SANDBOX)
	// runs: the CLI's up and upgrade.
	Up func(pull bool) error
	PS func(service string) (*stack.Container, error)
	// InSandbox runs argv in the agent-sandbox (stack.Compose.Exec); InSandboxAs runs it as a user (stack.Compose.ExecAs).
	InSandbox   func(argv ...string) (exec.Result, error)
	InSandboxAs func(user string, argv ...string) (exec.Result, error)
	// Probe is the status of the agent, as its own server reports it, over mTLS. nil: no probe.
	Probe   func(ctx context.Context) ([]*rpc.Check, error)
	Forward Forward                          // nil: no port relay (the tests); tunnel.Forwarder in the CLI
	Logf    func(format string, args ...any) // nil: no log
	Signals <-chan os.Signal                 // a signal ends the supervisor; nil: none (the tests)
}

// Forward relays the loopback ports of the agent-sandbox to the host. Sync makes the relays be exactly want, sorted. Ports counts
// the relays open. Close ends the relay when the supervisor ends.
type Forward interface {
	Sync(want []int) error
	Ports() int
	Close() error
}

// server is the running supervisor: the gRPC API and the loop share it. mu guards the state; fwdMu guards the relay, and the
// stop path takes mu before fwdMu. Nothing takes them the other way round.
type server struct {
	rpc.UnimplementedSupervisorServer

	cfg     Config
	started time.Time

	mu          sync.Mutex
	startMu     sync.Mutex      // one session starts the agent-sandbox; the others wait for its sshd
	sessions    int             // open Session streams: one per ssh connection
	idleSince   time.Time       // the last moment the agent-sandbox was in use, or the last command received
	dockerFails int             // consecutive rounds in which docker did not answer the state of the agent-sandbox
	ports       int             // relays open, as the last sync left them
	pending     map[string]bool // services to recreate once no session is open: the vMCP and the registry after a Refresh
	upping      bool            // an up is running: it builds before the container exists, which is not a stop
	backends    []string
	agent       agentState
	stopped     chan struct{} // closed when the supervisor must exit
	stopOnce    sync.Once
	code        int // exit code, read once stopped is closed

	fwdMu  sync.Mutex
	fwdErr string // the last relay error logged, so a failure that stays is logged once; guarded by fwdMu
}

// agentState is what the probes of the la-boiste-agent found: its checks when it answered, and the failures in a row.
type agentState struct {
	probed bool // a probe ran, successful or not
	checks []*rpc.Check
	fails  int
	err    string
}

// Run serves the API until the supervisor exits, and returns its exit code: ExitIdle after an idle stop, 0 otherwise. It returns
// ErrRunning when another supervisor holds the socket.
func Run(cfg Config) (int, error) {
	s := &server{cfg: cfg, started: time.Now(), idleSince: time.Now(), stopped: make(chan struct{}), pending: map[string]bool{}}
	s.readBackends()

	lis, release, err := s.listen()
	if errors.Is(err, ErrRunning) {
		return 0, errors.New(i18n.Sprintf("supervisor already running"))
	}

	if err != nil {
		return 0, err
	}

	serveStop := make(chan struct{})
	serveDone := make(chan error, 1)

	go func() {
		serveDone <- rpc.ServeUnix(lis, func(r grpc.ServiceRegistrar) { rpc.RegisterSupervisorServer(r, s) }, serveStop)
	}()

	s.logf(i18n.Sprintf("supervisor ready on %s", lis.Addr()))

	code, err := s.loop(serveDone)

	s.closeRelay()
	close(serveStop)

	select {
	case <-serveDone:
	case <-time.After(serveStopWait):
	}

	release()

	return code, err
}

// loop runs the rounds and the relay until the supervisor must exit, and returns its exit code.
func (s *server) loop(serveDone <-chan error) (int, error) {
	rounds := time.NewTicker(RoundEvery)
	defer rounds.Stop()

	var forwards <-chan time.Time
	if s.cfg.Forward != nil {
		t := time.NewTicker(ForwardEvery)
		defer t.Stop()

		forwards = t.C
	}

	for {
		select {
		case sig := <-s.cfg.Signals:
			s.logf(i18n.Sprintf("signal %v: supervisor exits", sig))
			return 0, nil
		case err := <-serveDone:
			return 0, i18n.Wrap(i18n.Sprintf("API server: %v", err), err)
		case <-s.stopped:
			return s.code, nil
		case <-rounds.C:
			if code, done := s.round(time.Now()); done {
				return code, nil
			}
		case <-forwards:
			s.syncForwards()
		}
	}
}

// listen takes the lock of the socket, then binds the socket owner-only. A lock that another live supervisor holds fails at once,
// with ErrRunning. The lock is held until the returned release is called.
func (s *server) listen() (net.Listener, func(), error) {
	if err := store.EnsureDir(s.cfg.State, 0o700); err != nil {
		return nil, nil, err
	}

	ctx, cancel := context.WithTimeout(context.Background(), 0)
	defer cancel()

	lock, err := store.Acquire(ctx, filepath.Join(s.cfg.State, SocketName+".lock"))
	if errors.Is(err, context.DeadlineExceeded) {
		return nil, nil, ErrRunning
	}

	if err != nil {
		return nil, nil, err
	}

	sock := filepath.Join(s.cfg.State, SocketName)
	if len(sock) >= maxSocketPath {
		lock.Release()
		return nil, nil, fmt.Errorf("%s", i18n.Sprintf("supervisor socket: path too long (%d bytes, %d at most): %s", len(sock), maxSocketPath-1, sock))
	}

	// The lock is ours, so a socket left behind by a supervisor that died is stale.
	if err := os.Remove(sock); err != nil && !errors.Is(err, fs.ErrNotExist) {
		lock.Release()
		return nil, nil, err
	}

	lis, err := net.Listen("unix", sock)
	if err != nil {
		lock.Release()
		return nil, nil, err
	}

	if err := os.Chmod(sock, 0o600); err != nil {
		_ = lis.Close()
		lock.Release()

		return nil, nil, err
	}

	release := func() {
		_ = os.Remove(sock)
		lock.Release()
	}

	return lis, release, nil
}

// round runs one tick at now: the containers, the agent and the idle clock. It returns done with the exit code when the
// supervisor must exit.
func (s *server) round(now time.Time) (int, bool) {
	s.mu.Lock()
	upping := s.upping
	s.mu.Unlock()

	if !upping {
		c, err := s.cfg.PS(stack.AgentSandbox)
		switch {
		case err != nil:
			s.dockerFails++
			s.logf(i18n.Sprintf("agent-sandbox: state unknown (%d/%d rounds), the supervisor carries on: %v", s.dockerFails, DockerFailures, err))
			if s.dockerFails >= DockerFailures {
				s.logf(i18n.Sprintf("docker unreachable for %d rounds: the supervisor exits, the stack stays as it is; la-boiste up starts it again", DockerFailures))
				s.finishLocked(ExitDocker)

				return ExitDocker, true
			}
		case c == nil || c.State != "running":
			s.dockerFails = 0
			s.logf(i18n.Sprintf("agent-sandbox: container stopped, the supervisor exits"))
			return 0, true
		default:
			s.dockerFails = 0
		}
	}

	s.probeAgent()

	if err := s.applyPending(); err != nil {
		s.logf(i18n.Sprintf("deferred restart: %v", err))
	}

	s.writeStatus()

	s.mu.Lock()
	defer s.mu.Unlock()

	if s.sessions > 0 {
		s.idleSince = now
	}

	limit := time.Duration(s.cfg.IdleMinutes) * time.Minute
	if limit <= 0 || now.Sub(s.idleSince) < limit {
		return 0, false
	}

	if err := s.stopAllLocked(); err != nil {
		s.logf(i18n.Sprintf("idle: stop failed, retry at the next round: %v", err))
		return 0, false
	}

	s.logf(i18n.Sprintf("idle: no session for %d min, agent-sandbox stopped", s.cfg.IdleMinutes))
	s.finishLocked(ExitIdle)

	return ExitIdle, true
}

// stopAllLocked stops the whole stack, relay first: the supervisor lives as long as the agent-sandbox, and a relay outliving it
// is nothing. Two states only, on and off: the idle stop and Stop both stop guard, registry, buildkit and Docker too, as down does. The
// caller holds mu. If the stop fails, the next sync opens the relay again.
func (s *server) stopAllLocked() error {
	s.closeRelay()
	s.ports = 0

	return s.cfg.Stop(stack.AgentSandbox, "vmcp", topology.BuiltinService, guardService, registryService, buildkitService, dockerService, dockerGuardService)
}

// finishLocked ends the supervisor with code. The caller holds mu; a second call changes nothing.
func (s *server) finishLocked(code int) {
	s.stopOnce.Do(func() {
		s.code = code
		close(s.stopped)
	})
}

// touch records a command received: it restarts the idle clock. A `wake` and every status call rely on it.
func (s *server) touch() {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.idleSince = time.Now()
}

// readBackends reads the backend names again. A read that fails keeps the list the supervisor has.
func (s *server) readBackends() {
	if s.cfg.Backends == nil {
		return
	}

	names, err := s.cfg.Backends()
	if err != nil {
		s.logf(i18n.Sprintf("mcp.json: rereading the backends: %s (list kept)", oneLine(err)))
		return
	}

	s.mu.Lock()
	s.backends = names
	s.mu.Unlock()

	s.logf(i18n.Sprintf("backends reread: %d", len(names)))
}

// Status returns the checks of the supervisor, the agent-sandbox, the registry, the vMCP and its backends, the relay, the
// idle clock and the la-boiste-agent.
func (s *server) Status(_ context.Context, _ *rpc.StatusRequest) (*rpc.StatusResponse, error) {
	s.touch()

	return &rpc.StatusResponse{Checks: s.checks()}, nil
}

// Session is held open for as long as one ssh connection lives. It counts as a session from its start: the containers are
// brought up for it when sshd does not answer yet, and the first event tells the client that it can relay. The idle clock
// restarts when the last session ends.
func (s *server) Session(_ *rpc.SessionRequest, stream rpc.Supervisor_SessionServer) error {
	s.mu.Lock()
	s.sessions++
	s.mu.Unlock()

	defer s.endSession()

	send := func(step string) error { return stream.Send(&rpc.SessionEvent{Step: step}) }
	if err := s.waitSSHD(stream.Context(), send); err != nil {
		return status.Errorf(codes.Unavailable, "%v", err)
	}

	if err := stream.Send(&rpc.SessionEvent{}); err != nil {
		return err
	}

	<-stream.Context().Done()

	return nil
}

// endSession closes a session: the idle clock restarts when it was the last one.
func (s *server) endSession() {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.sessions--
	if s.sessions == 0 {
		s.idleSince = time.Now()
	}
}

// waitSSHD brings the agent-sandbox up when its sshd does not answer, and waits up to SSHWait for the banner. send tells the
// client each step begun, so that it can show it; nothing is sent when sshd already answers.
func (s *server) waitSSHD(ctx context.Context, send func(step string) error) error {
	if s.sshdUp() {
		return nil
	}

	// Sessions that arrive together must not each start the agent-sandbox: the first one starts it and waits for its
	// sshd, the others find sshd up once they hold the lock.
	s.startMu.Lock()
	defer s.startMu.Unlock()

	if s.sshdUp() {
		return nil
	}

	if err := send(i18n.Sprintf("Starting the agent-sandbox")); err != nil {
		return err
	}

	if err := s.cfg.Start(); err != nil {
		return err
	}

	if err := send(i18n.Sprintf("Waiting for sshd")); err != nil {
		return err
	}

	wait := s.cfg.SSHWait
	if wait == 0 {
		wait = defaultSSHWait
	}

	deadline := time.Now().Add(wait)
	for !s.sshdUp() {
		if time.Now().After(deadline) {
			return fmt.Errorf("%s", i18n.Sprintf("agent-sandbox not ready after %d min", int(wait.Minutes())))
		}

		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(time.Second):
		}
	}

	return nil
}

// Stop stops the agent-sandbox and the vMCP, and ends the supervisor. graceful refuses the stop while a session is open.
func (s *server) Stop(_ context.Context, req *rpc.StopRequest) (*rpc.StopResponse, error) {
	s.touch()

	s.mu.Lock()
	defer s.mu.Unlock()

	if req.GetGraceful() && s.sessions > 0 {
		return nil, status.Errorf(codes.FailedPrecondition, "%s", i18n.Sprintf("%d session(s) open: stop refused", s.sessions))
	}

	if err := s.stopAllLocked(); err != nil {
		return nil, status.Errorf(codes.Internal, "%s", i18n.Sprintf("stop: %v", err))
	}

	s.finishLocked(0)

	return &rpc.StopResponse{}, nil
}

// Refresh applies a change made in mcp.json or config.json. TARGET_VMCP reads the backends again and recreates the vMCP;
// TARGET_REGISTRY recreates the registry. Both wait for the end of the open sessions: the change is applied at the next round
// without one. TARGET_SANDBOX recreates the project's services now, and refuses while sessions are open unless force.
func (s *server) Refresh(_ context.Context, req *rpc.RefreshRequest) (*rpc.RefreshResponse, error) {
	s.touch()

	var err error

	switch req.GetTarget() {
	case rpc.Target_TARGET_VMCP:
		s.readBackends()
		err = s.syncVMCP()
	case rpc.Target_TARGET_REGISTRY:
		if err = s.restartLater(registryService); err == nil {
			err = s.restartLater(buildkitService)
		}
	case rpc.Target_TARGET_SANDBOX:
		err = s.upSandbox(req)
	default:
		err = status.Errorf(codes.InvalidArgument, "%s", i18n.Sprintf("unknown target: %v", req.GetTarget()))
	}

	s.writeStatus()

	if err != nil {
		return nil, err
	}

	return &rpc.RefreshResponse{}, nil
}

// syncVMCP applies the backends readBackends read: the vMCP is recreated. It always runs: its built-in backend stays even when no
// MCP server is left (see mcp.GenerateVMCP).
func (s *server) syncVMCP() error {
	return s.restartLater(vmcpService)
}

// restartLater marks service to be recreated, then recreates it when no session is open. With a session open, the mark waits
// for the next round that finds none.
func (s *server) restartLater(service string) error {
	s.mu.Lock()
	s.pending[service] = true
	open := s.sessions
	s.mu.Unlock()

	if open > 0 {
		s.logf(i18n.Sprintf("%s: recreation deferred, %d session(s) open", service, open))
		return nil
	}

	if err := s.applyPending(); err != nil {
		return status.Errorf(codes.Internal, "%v", err)
	}

	return nil
}

// applyPending recreates the marked services when no session is open. A service whose recreate fails stays marked.
func (s *server) applyPending() error {
	s.mu.Lock()
	if s.sessions > 0 || len(s.pending) == 0 {
		s.mu.Unlock()
		return nil
	}

	var services []string
	for svc := range s.pending {
		services = append(services, svc)
	}

	s.pending = map[string]bool{}
	s.mu.Unlock()

	slices.Sort(services)

	var first error
	for _, svc := range services {
		if err := s.cfg.Restart(svc); err != nil {
			s.mu.Lock()
			s.pending[svc] = true
			s.mu.Unlock()

			if first == nil {
				first = i18n.Wrap(i18n.Sprintf("%s: recreation: %v", svc, err), err)
			}
		}
	}

	return first
}

// upSandbox recreates the project's services with the CLI's up. It refuses while sessions are open, unless force, and the
// services it recreates clear the marks of Refresh.
func (s *server) upSandbox(req *rpc.RefreshRequest) error {
	s.touch()

	s.mu.Lock()
	open := s.sessions
	s.mu.Unlock()

	if open > 0 && !req.GetForce() {
		return status.Errorf(codes.FailedPrecondition, "%s", i18n.Sprintf("%d session(s) open: up refused (--force to force)", open))
	}

	s.readBackends()

	if s.cfg.Up == nil {
		return status.Errorf(codes.Unimplemented, "%s", i18n.Sprintf("up not configured"))
	}

	s.mu.Lock()
	s.upping = true
	s.mu.Unlock()

	err := s.cfg.Up(req.GetUpgrade())

	s.mu.Lock()
	s.upping = false
	if err == nil {
		s.pending = map[string]bool{}
	}
	s.mu.Unlock()

	if err != nil {
		return status.Errorf(codes.Internal, "%s", i18n.Sprintf("up: %v", err))
	}

	return nil
}

// probeAgent asks the agent for its status and counts the failures in a row. After AgentFailures, the agent is KO, and the
// agent-sandbox restarts when no session is open.
func (s *server) probeAgent() {
	if s.cfg.Probe == nil {
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), probeTimeout)
	checks, err := s.cfg.Probe(ctx)

	cancel()

	s.mu.Lock()
	defer s.mu.Unlock()

	s.agent.probed = true

	if err == nil {
		s.agent = agentState{probed: true, checks: checks}
		return
	}

	s.agent.fails++
	s.agent.err = oneLine(err)

	if s.agent.fails < AgentFailures {
		return
	}

	if s.sessions > 0 {
		s.logf(i18n.Sprintf("la-boiste-agent KO: %d failures, %d session(s) open: no restart", s.agent.fails, s.sessions))
		return
	}

	s.logf(i18n.Sprintf("la-boiste-agent KO: %d failures, no session: restarting the agent-sandbox", s.agent.fails))

	if err := s.cfg.Restart(stack.AgentSandbox); err != nil {
		s.logf(i18n.Sprintf("agent-sandbox: restart failed: %v", err))
		return
	}

	s.agent.fails = 0
}

// closeRelay ends the port relay, if any. It takes fwdMu only: the caller sets the port count it knows.
func (s *server) closeRelay() {
	if s.cfg.Forward == nil {
		return
	}

	s.fwdMu.Lock()
	defer s.fwdMu.Unlock()

	if err := s.cfg.Forward.Close(); err != nil {
		s.logf(i18n.Sprintf("relay: closing: %v", err))
	}
}

// setPorts records the relays open. It takes mu: the caller must not hold it.
func (s *server) setPorts(n int) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.ports = n
}

func (s *server) logf(msg string) {
	if s.cfg.Logf != nil {
		s.cfg.Logf("%s", msg)
	}
}

// sshdUp reports whether sshd listens in the agent-sandbox, from the kernel's table of its TCP sockets. The supervisor does
// not connect to sshd for it: sshd penalises a source whose connections send no authentication, and the supervisor's own
// probes would get the real sessions dropped.
func (s *server) sshdUp() bool {
	res, err := s.cfg.InSandbox("cat", "/proc/net/tcp")
	if err != nil || res.Code != 0 {
		return false
	}

	return listens(res.Stdout, 22)
}

// listens reports whether the table of /proc/net/tcp holds a socket listening (state 0A) on port.
func listens(table string, port int) bool {
	suffix := fmt.Sprintf(":%04X", port)

	for _, line := range strings.Split(table, "\n") {
		f := strings.Fields(line)
		if len(f) > 3 && strings.HasSuffix(f[1], suffix) && f[3] == "0A" {
			return true
		}
	}

	return false
}

// oneLine joins the words of err on one line: a status line holds no newline.
func oneLine(err error) string {
	return strings.Join(strings.Fields(err.Error()), " ")
}

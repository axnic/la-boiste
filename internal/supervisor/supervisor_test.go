package supervisor

import (
	"context"
	"errors"
	"github.com/axnic/la-boiste/internal/exec"
	"os"
	"reflect"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/axnic/la-boiste/internal/rpc"
	"github.com/axnic/la-boiste/internal/stack"
)

// shortDir is a state root short enough for a Unix socket: t.TempDir adds the test name, past the 104 bytes of a socket path.
func shortDir(t *testing.T) string {
	t.Helper()

	dir, err := os.MkdirTemp("", "s")
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() { _ = os.RemoveAll(dir) })

	return dir
}

// fakeSandbox is the containers and the calls the supervisor makes on them.
type fakeSandbox struct {
	state    string // compose state of the agent-sandbox
	stops    [][]string
	restarts []string
	starts   int
	down     bool // docker does not answer: PS fails
}

// newServerFor returns a server with fake containers; the state root is a fresh directory.
func newServerFor(t *testing.T, sb *fakeSandbox, cfg Config) *server {
	t.Helper()

	cfg.State = shortDir(t)
	cfg.PS = func(string) (*stack.Container, error) {
		if sb.down {
			return nil, errors.New("docker timeout")
		}

		return &stack.Container{State: sb.state}, nil
	}
	cfg.Stop = func(services ...string) error {
		sb.stops = append(sb.stops, services)
		return nil
	}
	cfg.Restart = func(service string) error {
		sb.restarts = append(sb.restarts, service)
		return nil
	}
	cfg.Start = func() error {
		sb.starts++
		return nil
	}

	return &server{cfg: cfg, started: time.Now(), idleSince: time.Now(), stopped: make(chan struct{}), pending: map[string]bool{}}
}

// The agent-sandbox stops once no session has been open for IdleMinutes, and the stop is ended with ExitIdle.
func TestIdleStopAfterLimitWithoutSession(t *testing.T) {
	sb := &fakeSandbox{state: "running"}
	s := newServerFor(t, sb, Config{IdleMinutes: 30})
	s.idleSince = time.Now().Add(-31 * time.Minute)

	code, done := s.round(time.Now())
	if !done || code != ExitIdle {
		t.Fatalf("round = %d, %v; want ExitIdle, true", code, done)
	}

	if want := [][]string{{stack.AgentSandbox, "vmcp", "mcp-boiste", guardService, registryService, buildkitService, dockerService, dockerGuardService}}; !reflect.DeepEqual(sb.stops, want) {
		t.Fatalf("stops = %v, want %v", sb.stops, want)
	}
}

// An open session keeps the agent-sandbox up, however long the idle clock says.
func TestOpenSessionKeepsItUp(t *testing.T) {
	sb := &fakeSandbox{state: "running"}
	s := newServerFor(t, sb, Config{IdleMinutes: 30})
	s.idleSince = time.Now().Add(-2 * time.Hour)
	s.sessions = 1

	if _, done := s.round(time.Now()); done || len(sb.stops) != 0 {
		t.Fatalf("stopped with a session open: done=%v stops=%v", done, sb.stops)
	}
}

// IdleMinutes 0 never stops for idleness.
func TestNoIdleStopWhenDisabled(t *testing.T) {
	sb := &fakeSandbox{state: "running"}
	s := newServerFor(t, sb, Config{IdleMinutes: 0})
	s.idleSince = time.Now().Add(-100 * time.Hour)

	if _, done := s.round(time.Now()); done || len(sb.stops) != 0 {
		t.Fatalf("idle stop with 0 minutes: done=%v stops=%v", done, sb.stops)
	}
}

// The last session closing restarts the idle clock.
func TestLastSessionRestartsIdleClock(t *testing.T) {
	s := newServerFor(t, &fakeSandbox{state: "running"}, Config{IdleMinutes: 30})
	s.sessions = 1
	s.idleSince = time.Now().Add(-time.Hour)

	s.endSession()

	if s.sessions != 0 || time.Since(s.idleSince) > time.Minute {
		t.Fatalf("after the last session: sessions=%d idle for %v", s.sessions, time.Since(s.idleSince))
	}
}

// A graceful stop is refused while a session is open; a plain stop goes on.
func TestGracefulStopRefusedWithSession(t *testing.T) {
	sb := &fakeSandbox{state: "running"}
	s := newServerFor(t, sb, Config{})
	s.sessions = 1

	_, err := s.Stop(context.Background(), &rpc.StopRequest{Graceful: true})
	if status.Code(err) != codes.FailedPrecondition {
		t.Fatalf("graceful stop with a session: %v, want FailedPrecondition", err)
	}

	if len(sb.stops) != 0 {
		t.Fatalf("stopped anyway: %v", sb.stops)
	}

	if _, err := s.Stop(context.Background(), &rpc.StopRequest{}); err != nil {
		t.Fatalf("plain stop: %v", err)
	}

	select {
	case <-s.stopped:
	default:
		t.Fatal("the supervisor did not end after a stop")
	}
}

// K consecutive failures make the agent KO, and the agent-sandbox restarts only when no session is open.
func TestAgentRestartedAfterFailuresWithoutSession(t *testing.T) {
	sb := &fakeSandbox{state: "running"}
	s := newServerFor(t, sb, Config{Probe: func(context.Context) ([]*rpc.Check, error) {
		return nil, errors.New("deadline exceeded")
	}})

	s.sessions = 1
	for range AgentFailures {
		s.probeAgent()
	}

	if len(sb.restarts) != 0 {
		t.Fatalf("restarted with a session open: %v", sb.restarts)
	}

	if c := agentChecks(s.agent); c[0].Verdict != rpc.Verdict_VERDICT_KO {
		t.Fatalf("agent with %d failures: %v, want KO", AgentFailures, c[0].Verdict)
	}

	s.sessions = 0
	s.probeAgent()

	if want := []string{stack.AgentSandbox}; !reflect.DeepEqual(sb.restarts, want) {
		t.Fatalf("restarts = %v, want %v", sb.restarts, want)
	}
}

// Refresh recreates the registry, and refuses an unknown target.
func TestRefreshRegistryAndUnknownTarget(t *testing.T) {
	sb := &fakeSandbox{state: "running"}
	s := newServerFor(t, sb, Config{})

	if _, err := s.Refresh(context.Background(), &rpc.RefreshRequest{Target: rpc.Target_TARGET_REGISTRY}); err != nil {
		t.Fatal(err)
	}

	if want := []string{registryService, buildkitService}; !reflect.DeepEqual(sb.restarts, want) {
		t.Fatalf("restarts = %v, want %v", sb.restarts, want)
	}

	if _, err := s.Refresh(context.Background(), &rpc.RefreshRequest{}); status.Code(err) != codes.InvalidArgument {
		t.Fatalf("unknown target: %v, want InvalidArgument", err)
	}
}

// A vMCP or registry refresh waits for the open sessions: the recreate runs at the first round without one.
func TestRefreshWaitsForSessionsToEnd(t *testing.T) {
	sb := &fakeSandbox{state: "running"}
	s := newServerFor(t, sb, Config{})

	s.sessions = 1

	if _, err := s.Refresh(context.Background(), &rpc.RefreshRequest{Target: rpc.Target_TARGET_VMCP}); err != nil {
		t.Fatal(err)
	}

	if len(sb.restarts) != 0 {
		t.Fatalf("restarted under a session: %v", sb.restarts)
	}

	s.sessions = 0
	if err := s.applyPending(); err != nil {
		t.Fatal(err)
	}

	if want := []string{vmcpService}; !reflect.DeepEqual(sb.restarts, want) {
		t.Fatalf("restarts = %v, want %v", sb.restarts, want)
	}
}

// up refuses while a session is open, unless forced; the forced up pulls the images when upgraded.
func TestSandboxUpRefusedUnderSessionUnlessForced(t *testing.T) {
	sb := &fakeSandbox{state: "running"}
	var pulls []bool
	s := newServerFor(t, sb, Config{Up: func(pull bool) error {
		pulls = append(pulls, pull)
		return nil
	}})

	s.sessions = 1

	if _, err := s.Refresh(context.Background(), &rpc.RefreshRequest{Target: rpc.Target_TARGET_SANDBOX}); status.Code(err) != codes.FailedPrecondition {
		t.Fatalf("up under a session: %v, want FailedPrecondition", err)
	}

	if len(pulls) != 0 {
		t.Fatalf("up ran under a session: %v", pulls)
	}

	if _, err := s.Refresh(context.Background(), &rpc.RefreshRequest{Target: rpc.Target_TARGET_SANDBOX, Force: true, Upgrade: true}); err != nil {
		t.Fatal(err)
	}

	if want := []bool{true}; !reflect.DeepEqual(pulls, want) {
		t.Fatalf("pulls = %v, want %v", pulls, want)
	}
}

// A second supervisor on the same state root fails with ErrRunning while the first holds the lock.
func TestSecondSupervisorRefused(t *testing.T) {
	cfg := Config{State: shortDir(t)}
	first := &server{cfg: cfg}

	lis, release, err := first.listen()
	if err != nil {
		t.Fatal(err)
	}

	defer release()
	defer func() { _ = lis.Close() }()

	second := &server{cfg: cfg}
	if _, _, err := second.listen(); !errors.Is(err, ErrRunning) {
		t.Fatalf("second listen: %v, want ErrRunning", err)
	}
}

// The API answers over the socket: Status lists the containers, and an open Session gets its ready event.
func TestAPIOverSocket(t *testing.T) {
	sb := &fakeSandbox{state: "running"}
	s := newServerFor(t, sb, Config{IdleMinutes: 30, InSandbox: func(...string) (exec.Result, error) {
		return exec.Result{Code: 0, Stdout: "  sl  local_address rem_address   st\n   0: 00000000:0016 00000000:0000 0A 0 0\n"}, nil
	}})

	lis, release, err := s.listen()
	if err != nil {
		t.Fatal(err)
	}

	defer release()

	serveStop := make(chan struct{})
	defer close(serveStop)

	go func() {
		_ = rpc.ServeUnix(lis, func(r grpc.ServiceRegistrar) { rpc.RegisterSupervisorServer(r, s) }, serveStop)
	}()

	conn, err := rpc.DialUnix(lis.Addr().String())
	if err != nil {
		t.Fatal(err)
	}

	defer func() { _ = conn.Close() }()

	client := rpc.NewSupervisorClient(conn)

	st, err := client.Status(context.Background(), &rpc.StatusRequest{})
	if err != nil {
		t.Fatal(err)
	}

	if len(st.Checks) == 0 || st.Checks[0].Name != "superviseur" {
		t.Fatalf("status checks = %v, want the supervisor first", st.Checks)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	sess, err := client.Session(ctx, &rpc.SessionRequest{})
	if err != nil {
		t.Fatal(err)
	}

	if _, err := sess.Recv(); err != nil {
		t.Fatalf("session ready event: %v", err)
	}

	if sb.starts != 0 {
		t.Fatalf("containers started although sshd answered: %d", sb.starts)
	}

	cancel()
}

// A round during an up does not stop the supervisor: the image is built before the container exists, and the stop would
// cancel the build.
func TestRoundDuringUpDoesNotStop(t *testing.T) {
	sb := &fakeSandbox{state: ""}
	var (
		s    *server
		done bool
	)
	s = newServerFor(t, sb, Config{Up: func(bool) error {
		_, done = s.round(time.Now())
		return nil
	}})

	if _, err := s.Refresh(context.Background(), &rpc.RefreshRequest{Target: rpc.Target_TARGET_SANDBOX}); err != nil {
		t.Fatal(err)
	}

	if done {
		t.Fatal("round during an up stopped the supervisor")
	}

	if _, stop := s.round(time.Now()); !stop {
		t.Fatal("round after the up did not stop the supervisor with the container absent")
	}
}

// Sessions that arrive together start the agent-sandbox once: the first starts it, the others wait for its sshd.
func TestSimultaneousSessionsStartOnce(t *testing.T) {
	var starts atomic.Int32
	var up atomic.Bool

	sshd := func(...string) (exec.Result, error) {
		if !up.Load() {
			return exec.Result{Stdout: "  sl  local_address rem_address   st\n"}, nil
		}

		return exec.Result{Stdout: "  sl  local_address rem_address   st\n   0: 00000000:0016 00000000:0000 0A\n"}, nil
	}
	s := &server{cfg: Config{
		InSandbox: sshd,
		SSHWait:   5 * time.Second,
		Start: func() error {
			starts.Add(1)
			time.Sleep(100 * time.Millisecond)
			up.Store(true)

			return nil
		},
	}}

	var wg sync.WaitGroup
	errs := make(chan error, 3)

	for range 3 {
		wg.Add(1)

		go func() {
			defer wg.Done()

			errs <- s.waitSSHD(context.Background(), func(string) error { return nil })
		}()
	}

	wg.Wait()
	close(errs)

	for err := range errs {
		if err != nil {
			t.Errorf("session: %v", err)
		}
	}

	if got := starts.Load(); got != 1 {
		t.Errorf("Start ran %d times, want once", got)
	}
}

// With docker silent for DockerFailures rounds, the supervisor exits with ExitDocker and stops nothing; one answer in
// between starts the count again.
func TestDockerSilentExits(t *testing.T) {
	sb := &fakeSandbox{state: "running", down: true}
	s := newServerFor(t, sb, Config{IdleMinutes: 30})

	for i := 1; i < DockerFailures; i++ {
		if code, done := s.round(time.Now()); done {
			t.Fatalf("round %d: exited with %d, want to carry on", i, code)
		}
	}

	sb.down = false
	s.round(time.Now())
	sb.down = true

	for i := 1; i < DockerFailures; i++ {
		if _, done := s.round(time.Now()); done {
			t.Fatalf("after an answer, round %d exits: the count did not restart", i)
		}
	}

	code, done := s.round(time.Now())
	if !done || code != ExitDocker {
		t.Fatalf("round = %d, %v; want ExitDocker, true", code, done)
	}

	if len(sb.stops) != 0 {
		t.Errorf("stops = %v, want none: docker is silent", sb.stops)
	}
}

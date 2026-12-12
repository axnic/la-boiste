// Package client is the CLI side of the host supervisor: it starts the supervisor detached when no one answers on its
// socket, and calls its API: the status, the stop, the refresh, and the ssh session that relays a connection to the agent-sandbox.
package client

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
	"time"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"golang.org/x/text/message"

	"github.com/axnic/boiste/internal/i18n"
	"github.com/axnic/boiste/internal/rpc"
	"github.com/axnic/boiste/internal/supervisor"
)

// ErrNotRunning means no supervisor answers on its socket.
var ErrNotRunning = errors.New("supervisor stopped")

// startTimeout is how long Ensure waits for the new supervisor to answer on its socket.
const startTimeout = 5 * time.Second

// startPoll is the pause between two checks of the socket.
const startPoll = 100 * time.Millisecond

// aliveTimeout bounds the status call that tells whether a supervisor answers.
const aliveTimeout = time.Second

// EnsureConfig is what Ensure needs. Launch is the only way a supervisor starts: the CLI passes StartDetached, the tests a fake.
type EnsureConfig struct {
	State     string                                     // state root, absolute: the socket and supervisor.log
	Argv      []string                                   // the supervisor command, Argv[0] absolute: boiste supervisor run
	Launch    func(argv, env []string, log string) error // StartDetached
	Timeout   time.Duration                              // how long Ensure waits for the socket after Launch; default 5 s
	Interrupt <-chan os.Signal                           // a signal ends the wait with ErrInterrupted; nil: none
	P         *message.Printer                           // formats the errors of the call; French when nil
}

// ErrInterrupted is returned when Interrupt fires while Ensure waits: the detached supervisor may still start.
var ErrInterrupted = errors.New("wait interrupted")

// NotStartedError is returned when no supervisor answers within Timeout. Log is supervisor.log, where the reason is.
type NotStartedError struct {
	Timeout time.Duration
	Log     string
}

func (e NotStartedError) Error() string {
	return fmt.Sprintf("the supervisor did not start within %s: read %s", e.Timeout, e.Log)
}

// Socket is the API socket of the supervisor in the state root.
func Socket(state string) string {
	return filepath.Join(state, supervisor.SocketName)
}

// Ensure starts the supervisor detached unless one answers on its socket, then waits until it does. Two Ensure calls at once may
// start two supervisors: the second one finds the socket locked and exits, which is harmless.
func Ensure(cfg EnsureConfig) error {
	if !filepath.IsAbs(cfg.State) {
		return fmt.Errorf("absolute state directory required, got %q", cfg.State)
	}

	if len(cfg.Argv) == 0 || !filepath.IsAbs(cfg.Argv[0]) {
		return fmt.Errorf("absolute command required, got %q", cfg.Argv)
	}

	if err := os.MkdirAll(cfg.State, 0o700); err != nil {
		return err
	}

	if _, err := Status(cfg.State); err == nil {
		return nil
	}

	env := append(os.Environ(), "BOISTE_STATE="+cfg.State)
	if err := cfg.Launch(cfg.Argv, env, filepath.Join(cfg.State, "supervisor.log")); err != nil {
		return err
	}

	return await(cfg)
}

// await polls the socket until a supervisor answers, and fails after cfg.Timeout with a NotStartedError.
func await(cfg EnsureConfig) error {
	timeout := cfg.Timeout
	if timeout == 0 {
		timeout = startTimeout
	}

	deadline := time.Now().Add(timeout)
	for {
		if _, err := Status(cfg.State); err == nil {
			return nil
		}

		if time.Now().After(deadline) {
			return NotStartedError{Timeout: timeout, Log: filepath.Join(cfg.State, "supervisor.log")}
		}

		select {
		case <-cfg.Interrupt:
			return ErrInterrupted
		case <-time.After(startPoll):
		}
	}
}

// StartDetached starts argv in a new session without a tty: stdin on /dev/null, stdout and stderr appended to logPath
// (0600), env as given. It does not wait for the child, which outlives the ssh session that started it.
func StartDetached(argv, env []string, logPath string) error {
	cmd, done, err := detachedCmd(argv, env, logPath)
	if err != nil {
		return err
	}
	defer done()

	if err := cmd.Start(); err != nil {
		return fmt.Errorf("start of %s: %w", argv[0], err)
	}

	return cmd.Process.Release()
}

// detachedCmd builds the command of StartDetached without starting it. done closes the files it opened: call it after
// Start. Path is set directly, so nothing is looked up on PATH.
func detachedCmd(argv, env []string, logPath string) (*exec.Cmd, func(), error) {
	null, err := os.Open(os.DevNull)
	if err != nil {
		return nil, nil, err
	}

	log, err := os.OpenFile(logPath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
	if err != nil {
		_ = null.Close()
		return nil, nil, err
	}

	cmd := &exec.Cmd{
		Path:        argv[0],
		Args:        argv,
		Env:         env,
		Stdin:       null,
		Stdout:      log,
		Stderr:      log,
		SysProcAttr: &syscall.SysProcAttr{Setsid: true},
	}

	return cmd, func() {
		_ = null.Close()
		_ = log.Close()
	}, nil
}

// Status returns the checks of the supervisor on its socket, or ErrNotRunning when none answers.
func Status(state string) ([]*rpc.Check, error) {
	conn, err := rpc.DialUnix(Socket(state))
	if err != nil {
		return nil, ErrNotRunning
	}

	defer func() { _ = conn.Close() }()

	ctx, cancel := context.WithTimeout(context.Background(), aliveTimeout)
	defer cancel()

	res, err := rpc.NewSupervisorClient(conn).Status(ctx, &rpc.StatusRequest{})
	if err != nil {
		return nil, ErrNotRunning
	}

	return res.Checks, nil
}

// Stop asks the supervisor to stop the agent-sandbox and end. graceful refuses while a session is open.
func Stop(p *message.Printer, state string, graceful bool) error {
	return call(p, state, func(ctx context.Context, c rpc.SupervisorClient) error {
		_, err := c.Stop(ctx, &rpc.StopRequest{Graceful: graceful})
		return err
	})
}

// Refresh asks the supervisor to apply a change: the vMCP or the registry recreated, or the agent-sandbox brought up (see
// rpc.RefreshRequest).
func Refresh(p *message.Printer, state string, req *rpc.RefreshRequest) error {
	return callWithin(p, state, RefreshTimeout, func(ctx context.Context, c rpc.SupervisorClient) error {
		_, err := c.Refresh(ctx, req)
		return err
	})
}

// RefreshTimeout bounds a Refresh. It brings the agent-sandbox up, and that builds its image when the image changed: minutes,
// not the seconds of a status call. A client that gives up cancels the build on the supervisor's side too.
const RefreshTimeout = 20 * time.Minute

// call runs one unary call on the supervisor's socket, bounded by rpc.CallTimeout.
func call(p *message.Printer, state string, fn func(context.Context, rpc.SupervisorClient) error) error {
	return callWithin(p, state, rpc.CallTimeout, fn)
}

// callWithin runs one unary call on the supervisor's socket, bounded by timeout.
func callWithin(p *message.Printer, state string, timeout time.Duration, fn func(context.Context, rpc.SupervisorClient) error) error {
	conn, err := rpc.DialUnix(Socket(state))
	if err != nil {
		return ErrNotRunning
	}

	defer func() { _ = conn.Close() }()

	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	if err := fn(ctx, rpc.NewSupervisorClient(conn)); err != nil {
		return callError(p, err)
	}

	return nil
}

// callError maps a failed call: a socket nobody listens on is ErrNotRunning, anything else is the supervisor's own error.
func callError(p *message.Printer, err error) error {
	if status.Code(err) == codes.Unavailable {
		return ErrNotRunning
	}

	return i18n.Wrap(p.Sprintf("supervisor: %v", err), err)
}

// Ssh relays the ssh connection of in and out to the agent-sandbox's sshd at addr, while a session is open on the supervisor. The
// session starts the containers when sshd does not answer: step is told each step begun, then "" when the relay can start. The
// session ends with the relay: the supervisor's idle clock starts from there.
func Ssh(p *message.Printer, state, addr string, in io.Reader, out io.Writer, step func(string)) error {
	conn, err := rpc.DialUnix(Socket(state))
	if err != nil {
		return ErrNotRunning
	}

	defer func() { _ = conn.Close() }()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	stream, err := rpc.NewSupervisorClient(conn).Session(ctx, &rpc.SessionRequest{})
	if err != nil {
		return callError(p, err)
	}

	for {
		ev, err := stream.Recv()
		if err != nil {
			return i18n.Wrap(p.Sprintf("supervisor: agent-sandbox not ready: %v", err), err)
		}

		if ev.GetStep() == "" {
			break
		}

		step(ev.GetStep())
	}

	step("")

	return relay(addr, in, out)
}

// relay pipes in to sshd at addr and sshd's answer to out, until sshd closes.
func relay(addr string, in io.Reader, out io.Writer) error {
	d := net.Dialer{Timeout: 2 * time.Second}

	conn, err := d.DialContext(context.Background(), "tcp", addr)
	if err != nil {
		return err
	}

	defer func() { _ = conn.Close() }()

	go func() {
		// A failed copy ends the relay on its own: the other side sees the close.
		_, _ = io.Copy(conn, in)

		if tc, ok := conn.(*net.TCPConn); ok {
			_ = tc.CloseWrite()
		}
	}()

	_, err = io.Copy(out, conn)

	return err
}

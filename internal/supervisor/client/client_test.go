package client

import (
	"context"
	"net"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"google.golang.org/grpc"

	"github.com/axnic/la-boiste/internal/rpc"
)

// shortDir is a state root short enough for a Unix socket (see the supervisor tests).
func shortDir(t *testing.T) string {
	t.Helper()

	dir, err := os.MkdirTemp("", "c")
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() { _ = os.RemoveAll(dir) })

	return dir
}

// fakeAPI answers Status on the socket, as a running supervisor does.
type fakeAPI struct {
	rpc.UnimplementedSupervisorServer
}

func (fakeAPI) Status(context.Context, *rpc.StatusRequest) (*rpc.StatusResponse, error) {
	return &rpc.StatusResponse{Checks: []*rpc.Check{{Name: "superviseur"}}}, nil
}

// serveFake serves fakeAPI on the socket of state until the test ends.
func serveFake(t *testing.T, state string) {
	t.Helper()

	lis, err := net.Listen("unix", Socket(state))
	if err != nil {
		t.Fatal(err)
	}

	stop := make(chan struct{})
	t.Cleanup(func() { close(stop) })

	go func() {
		_ = rpc.ServeUnix(lis, func(r grpc.ServiceRegistrar) { rpc.RegisterSupervisorServer(r, fakeAPI{}) }, stop)
	}()
}

// Ensure starts nothing when a supervisor answers, and starts one when none does, then waits for it.
func TestEnsureStartsOnlyWhenNobodyAnswers(t *testing.T) {
	state := shortDir(t)
	argv := []string{"/bin/la-boiste", "supervisor", "run"}

	launched := 0
	launch := func(argv, env []string, log string) error {
		launched++
		serveFake(t, state)

		return nil
	}

	cfg := EnsureConfig{State: state, Argv: argv, Launch: launch, Timeout: 3 * time.Second}

	if err := Ensure(cfg); err != nil {
		t.Fatalf("Ensure with nobody: %v", err)
	}

	if launched != 1 {
		t.Fatalf("launched %d times, want 1", launched)
	}

	if err := Ensure(cfg); err != nil {
		t.Fatalf("Ensure with a supervisor: %v", err)
	}

	if launched != 1 {
		t.Fatalf("launched again while a supervisor answers: %d", launched)
	}
}

// A launch that never answers ends with NotStartedError, which names the log.
func TestEnsureNotStartedNamesTheLog(t *testing.T) {
	state := shortDir(t)
	cfg := EnsureConfig{
		State:   state,
		Argv:    []string{"/bin/la-boiste", "supervisor", "run"},
		Launch:  func([]string, []string, string) error { return nil },
		Timeout: 300 * time.Millisecond,
	}

	err := Ensure(cfg)
	if _, ok := err.(NotStartedError); !ok {
		t.Fatalf("Ensure = %v, want NotStartedError", err)
	}
}

// The detached supervisor has no tty, reads /dev/null, and writes its journal (0600) in append mode. The command is built, never
// started: the test runs no process.
func TestDetachedHasNoTTYAndLogs(t *testing.T) {
	state := shortDir(t)

	logPath := filepath.Join(state, "supervisor.log")
	if err := os.WriteFile(logPath, []byte("old\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	argv := []string{"/bin/la-boiste", "supervisor", "run"}
	env := []string{"BOISTE_STATE=" + state}

	cmd, done, err := detachedCmd(argv, env, logPath)
	if err != nil {
		t.Fatal(err)
	}
	defer done()

	if cmd.SysProcAttr == nil || !cmd.SysProcAttr.Setsid {
		t.Error("no Setsid: the supervisor would keep the ssh session and its tty")
	}

	if f, ok := cmd.Stdin.(*os.File); !ok || f.Name() != os.DevNull {
		t.Errorf("stdin = %v, want %s", cmd.Stdin, os.DevNull)
	}

	out, ok := cmd.Stdout.(*os.File)
	if !ok || out.Name() != logPath || cmd.Stderr != cmd.Stdout {
		t.Fatalf("stdout and stderr must both be the log %s", logPath)
	}

	if fi, err := os.Stat(logPath); err != nil || fi.Mode().Perm() != 0o600 {
		t.Errorf("log mode = %v, %v; want 0600", fi.Mode().Perm(), err)
	}

	if cmd.Path != argv[0] || !slices.Equal(cmd.Args, argv) || !slices.Equal(cmd.Env, env) {
		t.Errorf("cmd = %s %v env %v; want %s %v env %v", cmd.Path, cmd.Args, cmd.Env, argv[0], argv, env)
	}
}

// Status reports ErrNotRunning when the socket is absent.
func TestStatusNotRunningWithoutSocket(t *testing.T) {
	if _, err := Status(shortDir(t)); err != ErrNotRunning {
		t.Fatalf("Status without a socket: %v, want ErrNotRunning", err)
	}
}

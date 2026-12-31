// Package daemon is the process that keeps the MicroVM of one environment
// running: it holds the lock of the state directory, starts the services,
// creates or takes back the MicroVM every second, sets it up, and runs the
// stop sequence on SIGUSR1.
//
// It owns the process only. The MicroVM itself (creation, commands, stop
// script) is internal/runtime/sandbox; the services (registry proxy, SSH agent
// filter, MCP service) live in their own packages and meet the daemon
// through the Service interface, which they satisfy without
// importing this package. The setup of the sandbox (sandbox.Provisioner) is a
// step, not a service: Run takes it apart. The CLI (internal/cli) starts Run in
// a detached process and talks to it through the files of the state
// directory, and asks the setup and the state of the services on its control
// socket (Ask).
package daemon

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"slices"
	"strconv"
	"syscall"
	"time"

	"la-boiste/internal/config"
	"la-boiste/internal/runtime/sandbox"
	"la-boiste/internal/runtime/state"
)

// StopErrorFile is the file of the state directory that holds why the last
// stop sequence failed (a process remained). The daemon writes it before it
// exits; `stop` reads it.
const StopErrorFile = "stop-error"

// StopReportFile holds the names of the processes that the stop sequence
// killed after the TERM grace. `stop` prints it on stderr and removes it.
const StopReportFile = "stop-report"

// Run is the daemon. It holds the lock, creates or takes back the MicroVM
// every second, and writes "ready" once it runs.
//
// SIGUSR1 runs the stop sequence and exits (la-boiste stop). SIGTERM and
// SIGINT exit and leave the MicroVM running: the next daemon takes it back.
//
// svcs are the services of the environment (registry proxy, SSH agent filter,
// MCP service). Their Host sockets open before the MicroVM is created, and
// they are provisioned, in order, each time it (re)starts. setup then prepares
// the inside of the sandbox (engine, git, volumes); it may be nil.
func Run(d state.Dir, spec *config.Spec, run config.Runner, svcs []Service, setup Setup) error {
	if err := d.Lock(); err != nil {
		return err
	}

	os.Remove(d.Path(state.Ready))      //nolint:errcheck // absent is fine
	os.Remove(d.Path(state.StartError)) //nolint:errcheck // absent is fine

	ctx := context.Background()

	routes, err := startServices(ctx, svcs)
	if err != nil {
		return err
	}
	defer closeServices(svcs)

	h := newHealth(svcs)

	ctl, err := serveControl(ctx, d, h)
	if err != nil {
		return err
	}
	defer closeControl(d, ctl)

	restart := true // true until one provisioning succeeds
	sig := make(chan os.Signal, 1)
	signal.Notify(sig, syscall.SIGTERM, syscall.SIGINT, syscall.SIGUSR1)

	stopRestart := restartOnSignal(svcs)
	defer stopRestart()

	log := slog.Default()
	log.Info("daemon starts", "env", spec.Name)
	logSigningKey(log, spec)

	wait := retryFirst // delay before the next try; grows while the tries fail
	failed := &failures{}

	for {
		g, err := sandbox.Ensure(ctx, d, spec, run, routes)
		if err == nil {
			err = provision(ctx, g, svcs, setup, restart, h)
			restart = restart && err != nil
		}

		publishReady(log, d, err)
		failed.publish(d, err)

		if err == nil {
			if s, signaled := watch(ctx, spec.Name, sig); signaled {
				return exit(ctx, d, spec, s, g)
			}
		}

		release(log, d, g, err)

		if err == nil { // the MicroVM stopped by itself: provision again
			h.reset()

			wait = retryFirst
		}

		select {
		case s := <-sig:
			return exit(ctx, d, spec, s, nil)
		case <-time.After(wait):
		}

		// A failure like a refused Keychain read repeats at each try, and
		// each try asks the user again: back off.
		if err != nil {
			wait = min(wait*2, retryLast)
		}
	}
}

// failuresToTell is the number of tries with the same error after which a CLI
// that waits stops: the daemon still tries, but a person must act.
const failuresToTell = 3

// failures counts the tries in a row that got the same error.
type failures struct {
	message string
	count   int
}

// publish writes the StartError file while the last failuresToTell tries got
// the error err, and removes it else.
func (f *failures) publish(d state.Dir, err error) {
	message := ""
	if err != nil {
		message = err.Error()
	}

	if message != f.message {
		f.message, f.count = message, 0
	}

	f.count++

	if message == "" || f.count < failuresToTell {
		os.Remove(d.Path(state.StartError)) //nolint:errcheck // absent is fine

		return
	}

	os.WriteFile(d.Path(state.StartError), []byte(message+"\n"), 0o600) //nolint:errcheck,gosec // the CLI polls it
}

// The delay between two tries of the daemon loop: it starts at retryFirst and
// doubles after each failure, up to retryLast.
const (
	retryFirst = time.Second
	retryLast  = time.Minute
)

// release closes the handle of a MicroVM that the daemon will not use again.
// When it ran well (err is nil), it stopped by itself: the daemon withdraws
// "ready" and starts it again.
func release(log *slog.Logger, d state.Dir, g *sandbox.Guest, err error) {
	if g != nil {
		g.Close() //nolint:errcheck // release only
	}

	if err == nil {
		log.Warn("sandbox stopped: start it again")
		os.Remove(d.Path(state.Ready)) //nolint:errcheck // absent is fine
	}
}

// startServices starts svcs in order and returns their routes. On error, it
// closes the services that started.
func startServices(ctx context.Context, svcs []Service) ([]sandbox.Route, error) {
	var routes []sandbox.Route

	for i, svc := range svcs {
		r, err := svc.Start(ctx)
		if err != nil {
			closeServices(svcs[:i])

			return nil, fmt.Errorf("service %s: %w", svc.Name(), err)
		}

		routes = append(routes, r...)
	}

	return routes, nil
}

// closeServices closes svcs in reverse order of start.
func closeServices(svcs []Service) {
	for _, svc := range slices.Backward(svcs) {
		svc.Close()
	}
}

// logSigningKey tells if the SSH agent of the declared key is reachable. The
// daemon keeps the environment of the CLI that started it (ssh/connect: the
// caller's).
func logSigningKey(log *slog.Logger, spec *config.Spec) {
	if spec.Sandbox.SSHAgent != nil {
		_, isSet := os.LookupEnv("SSH_AUTH_SOCK")
		log.Info("ssh agent key declared", "SSH_AUTH_SOCK set", isSet)
	}
}

// publishReady writes the ready file once the sandbox is ready (err is nil),
// and removes it when it is not.
func publishReady(log *slog.Logger, d state.Dir, err error) {
	if err != nil {
		log.Warn("sandbox not ready", "err", err)
		os.Remove(d.Path(state.Ready)) //nolint:errcheck // absent is fine

		return
	}

	if !d.Exists(state.Ready) {
		os.WriteFile(d.Path(state.Ready), []byte(strconv.Itoa(os.Getpid())), 0o600) //nolint:errcheck,gosec // the CLI polls it
		log.Info("ready")
	}
}

// watch checks the MicroVM every second while it runs. It returns the signal
// that came first, if any.
func watch(ctx context.Context, name string, sig <-chan os.Signal) (os.Signal, bool) {
	for sandbox.Status(ctx, name) == "running" {
		select {
		case s := <-sig:
			return s, true
		case <-time.After(time.Second):
		}
	}

	return nil, false
}

// provision installs lbguest, provisions each service in order, then runs the
// setup of the sandbox. It records each outcome in h, and stops at the first
// error. restart is true until one provisioning succeeds (see
// Service.Provision).
func provision(ctx context.Context, g *sandbox.Guest, svcs []Service, setup Setup, restart bool, h *health) error {
	if len(svcs) == 0 && setup == nil {
		return nil
	}

	if err := g.InstallBinary(ctx); err != nil {
		h.setUp(err)

		return err
	}

	for _, svc := range svcs {
		err := svc.Provision(ctx, g, restart)
		h.set(svc, err)

		if err != nil {
			return fmt.Errorf("provision %s: %w", svc.Name(), err)
		}
	}

	var err error
	if setup != nil {
		err = setup(ctx, g)
	}

	h.setUp(err)

	if err != nil {
		return fmt.Errorf("set up the sandbox: %w", err)
	}

	return nil
}

// exit ends Run on a signal. On SIGUSR1 it runs the stop sequence and leaves
// its outcome in StopErrorFile and StopReportFile; g, the handle on the
// running MicroVM, may be nil.
func exit(ctx context.Context, d state.Dir, spec *config.Spec, s os.Signal, g *sandbox.Guest) error {
	os.Remove(d.Path(state.Ready)) //nolint:errcheck // absent is fine

	if g != nil {
		g.Close() //nolint:errcheck // release only
	}

	slog.Info("signal", "signal", s)

	if s != syscall.SIGUSR1 {
		return nil
	}
	// The CLI waits for the exit of the daemon: it reads the outcome here.
	os.Remove(d.Path(StopErrorFile))  //nolint:errcheck // absent is fine
	os.Remove(d.Path(StopReportFile)) //nolint:errcheck // absent is fine

	killed, err := sandbox.Stop(ctx, spec.Name, spec.Sandbox.Account())
	if killed != "" {
		slog.Warn("stop: killed after TERM timeout: " + killed)
		os.WriteFile(d.Path(StopReportFile), []byte(killed+"\n"), 0o600) //nolint:errcheck,gosec // best effort
	}

	if err != nil {
		slog.Error("stop failed", "err", err)
		os.WriteFile(d.Path(StopErrorFile), []byte(err.Error()+"\n"), 0o600) //nolint:errcheck,gosec // best effort
	}

	return err
}

// restartOnSignal asks each Restarter to run its dead servers again, on each
// SIGUSR2. The returned function ends it.
func restartOnSignal(svcs []Service) func() {
	sig := make(chan os.Signal, 1)
	end := make(chan struct{})

	signal.Notify(sig, syscall.SIGUSR2)

	go func() {
		for {
			select {
			case <-sig:
				for _, svc := range svcs {
					if r, ok := svc.(Restarter); ok {
						r.RestartDead()
					}
				}
			case <-end:
				return
			}
		}
	}()

	return func() {
		signal.Stop(sig)
		close(end)
	}
}

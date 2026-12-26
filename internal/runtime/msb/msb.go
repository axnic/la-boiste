// Package msb is the only door to the microsandbox SDK: it creates, takes back,
// stops and removes MicroVMs, runs commands in them, and manages the images and
// the volumes that microsandbox stores on the Host. It also drives the msb
// command for SSH, which the SDK does not cover.
//
// It maps the SDK to plain types (Config, Network, Mount, Secret...) so that no
// other package imports the SDK. It knows nothing of the configuration of
// la-boiste: internal/runtime/sandbox, internal/image and internal/toolset/mcp
// translate their configuration into a Config.
//
// Errors of the SDK are returned as they are, without context: the CLI prints
// some of them, and its output must stay the same. IsNotFound tells a missing
// sandbox apart.
package msb

import (
	"context"
	"io"
	"strings"
	"sync"
	"time"

	ms "github.com/superradcompany/microsandbox/sdk/go"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/trace"

	"la-boiste/internal/telemetry"
)

// maxLifetime is the longest life of a MicroVM that msb accepts: the default
// of Config.MaxDuration.
const maxLifetime = 183 * 24 * time.Hour

// IsNotFound reports whether err says that the sandbox does not exist.
func IsNotFound(err error) bool { return ms.IsKind(err, ms.ErrSandboxNotFound) }

// Sandbox is a handle on a MicroVM. Close releases the handle; it never stops
// the MicroVM.
type Sandbox struct {
	sb   *ms.Sandbox
	name string
}

// Get returns the sandbox named name, running or not. IsNotFound(err) is true
// when there is none.
func Get(ctx context.Context, name string) (*Sandbox, error) {
	sb, err := ms.GetSandbox(ctx, name)
	if err != nil {
		return nil, err
	}

	return &Sandbox{sb: sb, name: name}, nil
}

// Create creates and boots the sandbox named name. A half-created sandbox is
// left for the caller to remove.
func Create(ctx context.Context, name string, cfg Config) (*Sandbox, error) {
	ctx, end := vmSpan(ctx, "msb.create", name)
	sb, err := ms.CreateSandbox(ctx, name, cfg.options()...)
	end(err)

	if err != nil {
		if sb != nil {
			sb.Close() //nolint:errcheck // release only
		}

		return nil, err
	}

	return &Sandbox{sb: sb, name: name}, nil
}

// Start boots the stopped sandbox named name, detached from this process.
func Start(ctx context.Context, name string) (*Sandbox, error) {
	ctx, end := vmSpan(ctx, "msb.start", name)
	sb, err := ms.StartSandboxDetached(ctx, name)
	end(err)

	if err != nil {
		return nil, err
	}

	return &Sandbox{sb: sb, name: name}, nil
}

// Remove removes the stopped sandbox named name.
func Remove(ctx context.Context, name string) error { return ms.RemoveSandbox(ctx, name) }

// Status is the state of the MicroVM, in lower case ("running", "stopped"...).
func (s *Sandbox) Status(ctx context.Context) (string, error) {
	st, err := s.sb.Status(ctx)
	if err != nil {
		return "", err
	}

	return strings.ToLower(string(st)), nil
}

// Uptime is how long the MicroVM has run since it booted.
func (s *Sandbox) Uptime(ctx context.Context) (time.Duration, error) {
	m, err := s.sb.Metrics(ctx)
	if err != nil {
		return 0, err
	}

	return m.Uptime, nil
}

// IsRunning reports whether the MicroVM runs. An error reads as not running.
func (s *Sandbox) IsRunning(ctx context.Context) bool {
	st, err := s.Status(ctx)

	return err == nil && st == "running"
}

// Stop stops the MicroVM and waits until it is stopped.
func (s *Sandbox) Stop(ctx context.Context) error {
	ctx, end := vmSpan(ctx, "msb.stop", s.name)
	err := s.stop(ctx)
	end(err)

	return err
}

func (s *Sandbox) stop(ctx context.Context) error {
	if err := s.sb.Stop(ctx); err != nil {
		return err
	}

	_, err := s.sb.WaitUntilStopped(ctx)

	return err
}

// vmSpan starts a span for one action on a MicroVM. The returned function ends
// it with the result of the action. The span holds the name of the MicroVM and
// nothing of its configuration.
func vmSpan(ctx context.Context, action, vm string) (context.Context, func(error)) {
	ctx, span := telemetry.Tracer().Start(ctx, "la_boiste."+action, trace.WithAttributes(attribute.String("vm.name", vm)))

	return ctx, func(err error) {
		if err != nil {
			span.SetStatus(codes.Error, action+" failed")
		}

		span.End()
	}
}

// Kill stops the MicroVM at once, without waiting for its processes.
func (s *Sandbox) Kill(ctx context.Context) error { return s.sb.Kill(ctx) }

// Close releases the handle. The MicroVM keeps its state.
func (s *Sandbox) Close() error { return s.sb.Close() }

// Result is the outcome of a command in the MicroVM.
type Result struct {
	Stdout, Stderr string
	Code           int
}

// Exec runs the program name with args and waits for its end. timeout bounds
// the run inside the MicroVM; 0 leaves the default of msb. A command that fails
// is not an error: read Result.Code.
func (s *Sandbox) Exec(ctx context.Context, name string, args []string, timeout time.Duration) (Result, error) {
	var opts []ms.ExecOption
	if timeout > 0 {
		opts = append(opts, ms.WithExecTimeout(timeout))
	}

	out, err := s.sb.Exec(ctx, name, args, opts...)
	if err != nil {
		return Result{}, err
	}

	return Result{Stdout: out.Stdout(), Stderr: out.Stderr(), Code: out.ExitCode()}, nil
}

// WriteFile writes a file in the MicroVM. Its directory must exist.
func (s *Sandbox) WriteFile(ctx context.Context, path string, data []byte) error {
	return s.sb.FS().Write(ctx, path, data)
}

// Stream starts argv in the MicroVM and returns at once; an empty argv runs
// the command of the image. With hasStdin, Process.Stdin feeds the process;
// without, its stdin is /dev/null.
func (s *Sandbox) Stream(ctx context.Context, argv []string, hasStdin bool) (*Process, error) {
	opt := ms.WithExecStdinNull()
	if hasStdin {
		opt = ms.WithExecStdinPipe()
	}

	var (
		h   *ms.ExecHandle
		err error
	)
	if len(argv) > 0 {
		h, err = s.sb.ExecStream(ctx, argv[0], argv[1:], opt)
	} else {
		h, err = s.sb.ExecDefaultStream(ctx, opt)
	}

	if err != nil {
		return nil, err
	}

	return &Process{h: h}, nil
}

// Process is a process started by Sandbox.Stream.
type Process struct {
	h *ms.ExecHandle

	mu     sync.Mutex
	closed bool
}

// Stdin is the stdin of the process, or nil when it was started without one.
// Only the first call returns it.
func (p *Process) Stdin() io.WriteCloser {
	if sink := p.h.TakeStdin(); sink != nil {
		return sink
	}

	return nil // not a typed nil in the interface
}

// Kill kills the process.
func (p *Process) Kill(ctx context.Context) error {
	p.mu.Lock()
	defer p.mu.Unlock()

	if p.closed {
		return nil
	}

	return p.h.Kill(ctx)
}

// Close releases the handle of the process: call it once Recv is over.
func (p *Process) Close() error {
	p.mu.Lock()
	defer p.mu.Unlock()

	if p.closed {
		return nil
	}

	p.closed = true

	return p.h.Close()
}

// EventKind tells what an Event carries.
type EventKind int

const (
	// EventOther is an event that la-boiste ignores.
	EventOther EventKind = iota
	// EventStarted carries the PID of the process.
	EventStarted
	// EventStdout carries a chunk of stdout.
	EventStdout
	// EventStderr carries a chunk of stderr.
	EventStderr
	// EventEnded is the last event: the process exited (ExitCode), failed or
	// the stream is done.
	EventEnded
)

// Event is one step in the life of a Process.
type Event struct {
	Kind     EventKind
	PID      uint32 // EventStarted
	Data     []byte // EventStdout, EventStderr
	ExitCode int    // EventEnded, when the process exited
}

// Recv waits for the next event of the process.
func (p *Process) Recv(ctx context.Context) (Event, error) {
	ev, err := p.h.Recv(ctx)
	if err != nil {
		return Event{}, err
	}

	out := Event{PID: ev.PID, Data: ev.Data, ExitCode: ev.ExitCode}
	switch ev.Kind {
	case ms.ExecEventStarted:
		out.Kind = EventStarted
	case ms.ExecEventStdout:
		out.Kind = EventStdout
	case ms.ExecEventStderr:
		out.Kind = EventStderr
	case ms.ExecEventExited, ms.ExecEventFailed, ms.ExecEventDone:
		out.Kind = EventEnded
	case ms.ExecEventStdinError:
		// Not the end: the process may still exit normally.
		out.Kind = EventOther
	default:
		out.Kind = EventOther
	}

	return out, nil
}

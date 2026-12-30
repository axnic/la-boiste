package aggregator

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"sync"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	ms "github.com/superradcompany/microsandbox/sdk/go"
)

// newClient makes the MCP client of a backend. onUpdated, if set, gets the
// URI of each resources/updated.
func newClient(onUpdated func(string)) *mcp.Client {
	opts := &mcp.ClientOptions{}
	if onUpdated != nil {
		opts.ResourceUpdatedHandler = func(_ context.Context, r *mcp.ResourceUpdatedNotificationRequest) {
			onUpdated(r.Params.URI)
		}
	}
	return mcp.NewClient(&mcp.Implementation{Name: "lb-aggregator-backend", Version: "0.1.0"}, opts)
}

type proc struct {
	mu        sync.Mutex
	h         *ms.ExecHandle
	pid       uint32
	onUpdated func(string)
}

// SetOnUpdated sets the function that gets the URI of each resources/updated.
func (p *proc) SetOnUpdated(f func(string)) {
	p.mu.Lock()
	p.onUpdated = f
	p.mu.Unlock()
}

func (p *proc) updatedFn() func(string) {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.onUpdated
}

func (p *proc) PID() uint32 {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.pid
}

func (p *proc) Stop() {
	p.mu.Lock()
	h := p.h
	p.mu.Unlock()
	if h != nil {
		h.Kill(context.Background()) //nolint:errcheck // already dead is fine
	}
}

// pump reads the events of an exec: stdout goes to out (if not nil), stderr
// to the log. It returns when the process ends. A process that is killed from
// the outside ends here.
func (p *proc) pump(h *ms.ExecHandle, out io.Writer, log Logf, name string, done chan<- struct{}) {
	defer close(done)
	for {
		ev, err := h.Recv(context.Background())
		if err != nil {
			log("backend %s: recv: %v", name, err)
			return
		}
		switch ev.Kind {
		case ms.ExecEventStarted:
			p.mu.Lock()
			p.pid = ev.PID
			p.mu.Unlock()
		case ms.ExecEventStdout:
			if out != nil {
				out.Write(ev.Data) //nolint:errcheck // reader gone
			}
		case ms.ExecEventStderr:
			log("backend %s: stderr: %.200s", name, ev.Data)
		case ms.ExecEventExited, ms.ExecEventFailed, ms.ExecEventDone:
			log("backend %s: process ended kind=%v code=%d", name, ev.Kind, ev.ExitCode)
			return
		}
	}
}

// Stdio is a stdio MCP server started by ExecStream of the msb SDK: its
// stdin and stdout are the MCP transport. No socat, no shell.
type Stdio struct {
	proc
	name string
	sb   *ms.Sandbox
	cmd  string
	args []string
	log  Logf
}

// NewStdio makes a stdio backend. cmd and args run in the sandbox.
func NewStdio(log Logf, name string, sb *ms.Sandbox, cmd string, args ...string) *Stdio {
	return &Stdio{name: name, sb: sb, cmd: cmd, args: args, log: log}
}

func (b *Stdio) Name() string { return b.name }

// Start launches the process and connects. The session ends with the process.
func (b *Stdio) Start(ctx context.Context) (*mcp.ClientSession, error) {
	return StartStdio(ctx, b.log, b.name, b.sb, &b.proc, b.cmd, b.args...)
}

// StartStdio starts cmd in sb and connects an MCP client over its pipes.
func StartStdio(ctx context.Context, log Logf, name string, sb *ms.Sandbox, p *proc, cmd string, args ...string) (*mcp.ClientSession, error) {
	h, err := sb.ExecStream(ctx, cmd, args, ms.WithExecStdinPipe())
	if err != nil {
		return nil, err
	}
	p.mu.Lock()
	p.h, p.pid = h, 0
	p.mu.Unlock()
	pr, pw := io.Pipe()
	done := make(chan struct{})
	go func() { p.pump(h, pw, log, name, done); pw.Close() }()
	cctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	cs, err := newClient(p.updatedFn()).Connect(cctx, &mcp.IOTransport{Reader: pr, Writer: h.TakeStdin()}, nil)
	if err != nil {
		h.Kill(context.Background()) //nolint:errcheck // cleanup
		return nil, err
	}
	return cs, nil
}

// StdioProc is a stdio process that a test controls: Start and Stop.
type StdioProc struct{ proc }

// Start starts cmd and connects. Stop kills it.
func (s *StdioProc) Start(ctx context.Context, log Logf, sb *ms.Sandbox, cmd string, args ...string) (*mcp.ClientSession, error) {
	return StartStdio(ctx, log, cmd, sb, &s.proc, cmd, args...)
}

// HTTP is an HTTP MCP server that runs in a VM with a published port. The
// aggregator starts the process with ExecStream (stdin null) and connects to
// the port on 127.0.0.1.
type HTTP struct {
	proc
	name string
	sb   *ms.Sandbox
	port int
	cmd  string
	args []string
	log  Logf
}

// NewHTTP makes an HTTP backend. port is the published port on 127.0.0.1.
func NewHTTP(log Logf, name string, sb *ms.Sandbox, port int, cmd string, args ...string) *HTTP {
	return &HTTP{name: name, sb: sb, port: port, cmd: cmd, args: args, log: log}
}

func (b *HTTP) Name() string { return b.name }

// Start launches the process, waits for the port and connects.
func (b *HTTP) Start(ctx context.Context) (*mcp.ClientSession, error) {
	return b.StartTimed(ctx, nil)
}

// StartTimed is Start, and it reports the wait for the port.
func (b *HTTP) StartTimed(ctx context.Context, waited *time.Duration) (*mcp.ClientSession, error) {
	h, err := b.sb.ExecStream(ctx, b.cmd, b.args, ms.WithExecStdinNull())
	if err != nil {
		return nil, err
	}
	b.mu.Lock()
	b.h, b.pid = h, 0
	b.mu.Unlock()
	dead := make(chan struct{})
	go b.pump(h, nil, b.log, b.name, dead)
	start := time.Now()
	ep := fmt.Sprintf("http://127.0.0.1:%d/mcp", b.port)
	for {
		select {
		case <-dead:
			return nil, fmt.Errorf("process ended before the port answered")
		case <-ctx.Done():
			return nil, ctx.Err()
		default:
		}
		if time.Since(start) > 30*time.Second {
			h.Kill(context.Background()) //nolint:errcheck // cleanup
			return nil, fmt.Errorf("port %d does not answer after 30 s", b.port)
		}
		cctx, cancel := context.WithTimeout(ctx, 3*time.Second)
		cs, err := newClient(b.updatedFn()).Connect(cctx, &mcp.StreamableClientTransport{Endpoint: ep, HTTPClient: &http.Client{}}, nil)
		cancel()
		if err == nil {
			if waited != nil {
				*waited = time.Since(start)
			}
			go func() { <-dead; cs.Close() }()
			return cs, nil
		}
		time.Sleep(200 * time.Millisecond)
	}
}

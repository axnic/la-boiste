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

// proc is one process in a VM, started with ExecStream.
type proc struct {
	mu   sync.Mutex
	h    *ms.ExecHandle
	p    uint32
	done chan struct{} // closed when the process ends
}

func (p *proc) pid() uint32 {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.p
}

func (p *proc) kill() {
	p.mu.Lock()
	h := p.h
	p.mu.Unlock()
	if h != nil {
		h.Kill(context.Background()) //nolint:errcheck // already dead is fine
	}
}

// startProc starts cmd in sb. If out is not nil, stdout goes there and stdin is a pipe
// that the caller reads with stdin().
func startProc(ctx context.Context, a *Aggregator, name string, sb *ms.Sandbox, cmd string, args []string, stdin bool, out io.Writer) (*proc, *ms.ExecSink, error) {
	var opts []ms.ExecOption
	if stdin {
		opts = append(opts, ms.WithExecStdinPipe())
	} else {
		opts = append(opts, ms.WithExecStdinNull())
	}
	h, err := sb.ExecStream(ctx, cmd, args, opts...)
	if err != nil {
		return nil, nil, err
	}
	p := &proc{h: h, done: make(chan struct{})}
	var sink *ms.ExecSink
	if stdin {
		sink = h.TakeStdin()
	}
	go func() {
		defer close(p.done)
		if c, ok := out.(io.Closer); ok {
			defer c.Close()
		}
		for {
			ev, err := h.Recv(context.Background())
			if err != nil {
				a.logf("process %s: recv: %v", name, err)
				return
			}
			switch ev.Kind {
			case ms.ExecEventStarted:
				p.mu.Lock()
				p.p = ev.PID
				p.mu.Unlock()
			case ms.ExecEventStdout:
				if out != nil {
					out.Write(ev.Data) //nolint:errcheck // reader gone
				}
			case ms.ExecEventStderr:
				a.logf("process %s: stderr: %.160s", name, ev.Data)
			case ms.ExecEventExited, ms.ExecEventFailed, ms.ExecEventDone:
				a.logf("process %s: ended pid=%d code=%d", name, p.pid(), ev.ExitCode)
				return
			}
		}
	}()
	return p, sink, nil
}

// httpProc is the process of an HTTP server. One process serves all the
// backend sessions of the server.
type httpProc struct {
	a    *Aggregator
	spec *Spec

	mu   sync.Mutex
	st   string
	pr   *proc
	dead chan struct{} // closed at the death of the current process
}

func (p *httpProc) State() string {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.st == "" {
		return "starting"
	}
	return p.st
}

func (p *httpProc) pid() uint32 {
	p.mu.Lock()
	pr := p.pr
	p.mu.Unlock()
	if pr == nil {
		return 0
	}
	return pr.pid()
}

func (p *httpProc) kill() {
	p.mu.Lock()
	pr := p.pr
	p.mu.Unlock()
	if pr != nil {
		pr.kill()
	}
}

// current returns the death channel of the current process, if it is up.
func (p *httpProc) current() (chan struct{}, bool) {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.dead, p.st == "up"
}

func (p *httpProc) endpoint() string { return fmt.Sprintf("http://127.0.0.1:%d/mcp", p.spec.Port) }

func (p *httpProc) run() {
	a := p.a
	defer a.wg.Done()
	delay := time.Second
	for a.ctx.Err() == nil {
		for a.isHeld(p.spec.Name) && a.ctx.Err() == nil {
			time.Sleep(100 * time.Millisecond)
		}
		p.mu.Lock()
		p.st = "starting"
		p.mu.Unlock()
		a.logf("server %s: starting process", p.spec.Name)
		pr, _, err := startProc(a.ctx, a, p.spec.Name, p.spec.SB, p.spec.Cmd, p.spec.Args, false, nil)
		up := time.Time{}
		if err == nil {
			if err = p.waitPort(pr); err == nil {
				dead := make(chan struct{})
				p.mu.Lock()
				p.pr, p.st, p.dead = pr, "up", dead
				p.mu.Unlock()
				up = time.Now()
				a.logf("server %s: up pid=%d", p.spec.Name, pr.pid())
				select {
				case <-pr.done:
				case <-a.ctx.Done():
				}
				close(dead)
			}
		}
		if err != nil {
			a.logf("server %s: start failed: %v", p.spec.Name, err)
		}
		if pr != nil {
			pr.kill()
		}
		p.mu.Lock()
		p.st = "dead"
		p.mu.Unlock()
		a.logf("server %s: dead", p.spec.Name)
		if !up.IsZero() && time.Since(up) > 30*time.Second {
			delay = time.Second
		}
		if !a.sleepOrStop(delay) {
			return
		}
		if delay *= 2; delay > 30*time.Second {
			delay = 30 * time.Second
		}
	}
}

func (p *httpProc) waitPort(pr *proc) error {
	start := time.Now()
	for time.Since(start) < 30*time.Second {
		select {
		case <-pr.done:
			return fmt.Errorf("process ended before the port answered")
		case <-p.a.ctx.Done():
			return p.a.ctx.Err()
		default:
		}
		ctx, cancel := context.WithTimeout(p.a.ctx, 3*time.Second)
		cs, err := mcp.NewClient(&mcp.Implementation{Name: "probe", Version: "0"}, nil).Connect(ctx,
			&mcp.StreamableClientTransport{Endpoint: p.endpoint(), HTTPClient: &http.Client{}, DisableStandaloneSSE: true},
			&mcp.ClientSessionOptions{ProtocolVersion: BackendProtocol})
		cancel()
		if err == nil {
			cs.Close()
			return nil
		}
		time.Sleep(200 * time.Millisecond)
	}
	return fmt.Errorf("port %d does not answer after 30 s", p.spec.Port)
}

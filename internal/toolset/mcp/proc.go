package mcp

import (
	"context"
	"fmt"
	"net/http"
	"sync"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// httpProc is the process of an HTTP server. One process serves all the
// backend sessions of the server.
type httpProc struct {
	a    *Aggregator
	spec *Server

	mu   sync.Mutex
	st   string
	pr   Proc
	dead chan struct{} // closed at the death of the current process
}

// State is "starting", "up" or "dead": the state of the shared process.
func (p *httpProc) State() string {
	p.mu.Lock()
	defer p.mu.Unlock()

	if p.st == "" {
		return "starting"
	}

	return p.st
}

func (p *httpProc) kill() {
	p.mu.Lock()
	pr := p.pr
	p.mu.Unlock()

	if pr != nil {
		pr.Kill()
	}
}

// current returns the death channel of the current process, if it is up.
func (p *httpProc) current() (chan struct{}, bool) {
	p.mu.Lock()
	defer p.mu.Unlock()

	return p.dead, p.st == "up"
}

// run starts the process again each time it dies, with a growing delay. A
// process that stayed up for 30 seconds resets the delay.
func (p *httpProc) run() {
	a := p.a
	defer a.wg.Done()

	delay := a.opt.Backoff[0]
	for a.ctx.Err() == nil {
		for a.isHeld(p.spec.Name) && a.ctx.Err() == nil {
			time.Sleep(50 * time.Millisecond)
		}

		up := p.cycle()
		if !up.IsZero() && time.Since(up) > 30*time.Second {
			delay = a.opt.Backoff[0]
		}

		if !a.sleepOrStop(delay) {
			return
		}

		delay = a.next(delay)
	}
}

// cycle starts the process and waits for its death. It returns the time at
// which the process came up, or the zero time if it never did.
func (p *httpProc) cycle() time.Time {
	a := p.a

	p.setState("starting")
	a.log.Info("server: starting process", "server", p.spec.Name)

	pr, _, err := p.spec.Runner.Start(a.ctx, false, nil)
	up := time.Time{}

	if err == nil {
		if err = p.waitPort(pr); err == nil {
			up = p.serve(pr)
		}
	}

	if err != nil {
		a.log.Info("server: start failed", "server", p.spec.Name, "err", err)
	}

	if pr != nil {
		pr.Kill()
	}

	p.setState("dead")
	a.log.Info("server: dead", "server", p.spec.Name)

	return up
}

// serve publishes pr as the current process until it dies or the aggregator
// stops. It returns the time at which pr came up.
func (p *httpProc) serve(pr Proc) time.Time {
	dead := make(chan struct{})

	p.mu.Lock()
	p.pr, p.st, p.dead = pr, "up", dead
	p.mu.Unlock()

	up := time.Now()

	p.a.log.Info("server: up", "server", p.spec.Name, "pid", pr.PID())

	select {
	case <-pr.Done():
	case <-p.a.ctx.Done():
	}

	close(dead)

	return up
}

func (p *httpProc) setState(st string) {
	p.mu.Lock()
	p.st = st
	p.mu.Unlock()
}

// waitPort waits until the server answers an MCP initialize.
func (p *httpProc) waitPort(pr Proc) error {
	start := time.Now()
	for time.Since(start) < 60*time.Second {
		select {
		case <-pr.Done():
			return fmt.Errorf("process ended before the port answered")
		case <-p.a.ctx.Done():
			return p.a.ctx.Err()
		default:
		}

		ctx, cancel := context.WithTimeout(p.a.ctx, 3*time.Second)
		cs, err := mcp.NewClient(&mcp.Implementation{Name: "probe", Version: "0"}, nil).Connect(ctx,
			&mcp.StreamableClientTransport{Endpoint: p.spec.Endpoint, HTTPClient: &http.Client{}, DisableStandaloneSSE: true},
			&mcp.ClientSessionOptions{ProtocolVersion: BackendProtocol})

		cancel()

		if err == nil {
			_ = cs.Close() // a probe: only the connection mattered

			return nil
		}

		time.Sleep(200 * time.Millisecond)
	}

	return fmt.Errorf("the server does not answer after 60 s")
}

package mcp

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func (b *bsess) run() {
	a := b.a
	defer a.wg.Done()
	delay := a.opt.Backoff[0]
	for !b.isStopped() && a.ctx.Err() == nil {
		for a.isHeld(b.spec.Name) && !b.isStopped() && a.ctx.Err() == nil {
			time.Sleep(100 * time.Millisecond)
		}
		if b.isStopped() {
			return
		}
		b.setState("starting")
		cs, err := b.start()
		var up time.Time
		if err == nil {
			b.mu.Lock()
			b.cs = cs
			b.mu.Unlock()
			b.registerAll()
			b.setState("up")
			up = time.Now()
			a.logf("backend session up: %s pid=%d protocol=%s", b.label(), b.pid(), cs.InitializeResult().ProtocolVersion)
			if b.front != nil {
				b.front.mu.Lock()
				lv := b.front.level
				b.front.mu.Unlock()
				if lv != "" {
					b.applyLevel(lv)
				}
			}
			cs.Wait() //nolint:errcheck // the end of the session is the signal
		} else {
			a.logf("backend session start failed: %s: %v", b.label(), err)
		}
		if b.isStopped() || a.ctx.Err() != nil {
			return
		}
		b.unregisterAll()
		b.setState("dead")
		b.mu.Lock()
		b.cs = nil
		pr := b.pr
		b.mu.Unlock()
		if pr != nil {
			pr.Kill()
		}
		a.logf("backend session dead: %s", b.label())
		if !up.IsZero() && time.Since(up) > 30*time.Second {
			delay = a.opt.Backoff[0]
		}
		if !a.sleepOrStop(delay) {
			return
		}
		delay = a.next(delay)
	}
}

// start opens the process (stdio) or the MCP session (HTTP) and connects.
func (b *bsess) start() (*mcp.ClientSession, error) {
	a := b.a
	client := b.newClient()
	b.mu.Lock()
	b.client = client
	b.mu.Unlock()
	var tr mcp.Transport
	var dead chan struct{}
	if b.spec.Endpoint == "" {
		pr, pw := io.Pipe()
		p, sink, err := b.spec.Runner.Start(a.ctx, true, pw)
		if err != nil {
			return nil, err
		}
		b.mu.Lock()
		b.pr = p
		b.mu.Unlock()
		tr = &mcp.IOTransport{Reader: pr, Writer: sink}
	} else {
		hp := a.procs[b.spec.Name]
		for {
			var ok bool
			if dead, ok = hp.current(); ok {
				break
			}
			if b.isStopped() || a.ctx.Err() != nil {
				return nil, fmt.Errorf("stopped")
			}
			time.Sleep(100 * time.Millisecond)
		}
		tr = &mcp.StreamableClientTransport{Endpoint: b.spec.Endpoint, HTTPClient: &http.Client{}}
	}
	a.logf("backend session open: %s caps=%s protocol=%s", b.label(), b.capsLabel(), BackendProtocol)
	ctx, cancel := context.WithTimeout(a.ctx, 30*time.Second)
	defer cancel()
	cs, err := client.Connect(ctx, tr, &mcp.ClientSessionOptions{ProtocolVersion: BackendProtocol})
	if err != nil {
		b.mu.Lock()
		p := b.pr
		b.mu.Unlock()
		if p != nil {
			p.Kill()
		}
		return nil, err
	}
	if dead != nil {
		go func() {
			select {
			case <-dead:
				cs.Close()
			case <-a.ctx.Done():
			}
		}()
	}
	return cs, nil
}

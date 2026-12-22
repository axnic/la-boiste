package mcp

import (
	"context"
	"errors"
	"io"
	"net/http"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// run keeps the backend session open until shutdown or the end of the
// aggregator: after each end, it starts the session again with a growing
// delay. A session that stayed up 30 s resets the delay.
func (b *bsess) run() {
	a := b.a
	defer a.wg.Done()

	delay := a.opt.Backoff[0]
	for b.isLive() {
		for a.isHeld(b.spec.Name) && b.isLive() {
			time.Sleep(100 * time.Millisecond)
		}

		if b.isStopped() {
			return
		}

		b.setState("starting")

		up, err := b.serve()
		if err != nil {
			b.log.Info("backend session start failed", "err", err)
		}

		if !b.isLive() {
			return
		}

		b.markDead()

		if !up.IsZero() && time.Since(up) > 30*time.Second {
			delay = a.opt.Backoff[0]
		}

		if !a.sleepOrStop(delay) {
			return
		}

		delay = a.next(delay)
	}
}

// isLive reports whether the session must still run: no shutdown, and the
// aggregator still runs.
func (b *bsess) isLive() bool { return !b.isStopped() && b.a.ctx.Err() == nil }

// serve starts the backend session, registers its items on the fronts, and
// waits for the end of the session. up is the time the session came up.
func (b *bsess) serve() (up time.Time, err error) {
	cs, err := b.start()
	if err != nil {
		return time.Time{}, err
	}

	b.mu.Lock()
	b.cs = cs
	b.mu.Unlock()
	b.registerAll()
	b.setState("up")

	up = time.Now()

	b.log.Info("backend session up", "pid", b.pid(), "protocol", cs.InitializeResult().ProtocolVersion)

	if f := b.front; f != nil {
		f.mu.Lock()
		level := f.level
		f.mu.Unlock()

		if level != "" {
			b.applyLevel(level)
		}
	}

	_ = cs.Wait() // the end of the session is the signal, not its error

	return up, nil
}

// markDead removes the items of the ended session from the fronts and kills
// its process.
func (b *bsess) markDead() {
	b.unregisterAll()
	b.setState("dead")
	b.mu.Lock()
	b.cs = nil
	pr := b.pr
	b.mu.Unlock()

	if pr != nil {
		pr.Kill()
	}

	b.log.Info("backend session dead")
}

// start opens the process (stdio) or the MCP session (HTTP) and connects.
func (b *bsess) start() (*mcp.ClientSession, error) {
	a := b.a
	client := b.newClient()
	b.mu.Lock()
	b.client = client
	b.mu.Unlock()

	var (
		tr   mcp.Transport
		dead chan struct{}
	)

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
				return nil, errors.New("stopped")
			}

			time.Sleep(100 * time.Millisecond)
		}

		tr = &mcp.StreamableClientTransport{Endpoint: b.spec.Endpoint, HTTPClient: &http.Client{}}
	}

	b.log.Info("backend session open", "caps", b.capsLabel(), "protocol", BackendProtocol)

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
				_ = cs.Close() // the process is dead: the session ends anyway
			case <-a.ctx.Done():
			}
		}()
	}

	return cs, nil
}

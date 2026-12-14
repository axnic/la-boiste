package server

import (
	"context"
	"sync"
	"time"

	"github.com/axnic/la-boiste/internal/rpc"
)

// Cache keeps the last round of checks of the agent. Run refreshes it in the background, every every, so a call (the
// login banner, la-boiste status) is answered at once with the last round instead of waiting for the probes. Before the
// first round is over, a call waits at most wait for it, then answers with what there is (nothing yet).
type Cache struct {
	probe func(context.Context) []*rpc.Check
	every time.Duration
	wait  time.Duration

	ready chan struct{}
	once  sync.Once

	mu     sync.RWMutex
	checks []*rpc.Check
}

// NewCache returns a cache of the checks made by probe, refreshed every every, and waiting at most wait for the first round.
func NewCache(probe func(context.Context) []*rpc.Check, every, wait time.Duration) *Cache {
	return &Cache{probe: probe, every: every, wait: wait, ready: make(chan struct{})}
}

// Run makes the rounds until ctx ends. The first round starts at once; the rounds do not overlap.
func (c *Cache) Run(ctx context.Context) {
	for {
		fresh := c.probe(ctx)

		c.mu.Lock()
		c.checks = fresh
		c.mu.Unlock()

		c.once.Do(func() { close(c.ready) })

		select {
		case <-ctx.Done():
			return
		case <-time.After(c.every):
		}
	}
}

// Get returns the last round. With fresh, it makes a round now, for the caller that must see a change at once (la-boiste
// status after an mcp add). Otherwise it waits for the first round only while that is under wait, and never past ctx.
func (c *Cache) Get(ctx context.Context, fresh bool) []*rpc.Check {
	if fresh {
		checks := c.probe(ctx)

		c.mu.Lock()
		c.checks = checks
		c.mu.Unlock()

		return checks
	}

	timer := time.NewTimer(c.wait)
	defer timer.Stop()

	select {
	case <-c.ready:
	case <-timer.C:
	case <-ctx.Done():
	}

	c.mu.RLock()
	defer c.mu.RUnlock()

	return c.checks
}

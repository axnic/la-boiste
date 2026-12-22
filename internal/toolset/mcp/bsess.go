package mcp

import (
	"fmt"
	"log/slog"
	"sync"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// regNames are the names that a backend session registered on one front.
type regNames struct{ tools, prompts, resources, templates []string }

// bsess is one backend session: for a perClient server, the session of one
// client; for a shared server, the session of all clients.
type bsess struct {
	a     *Aggregator
	spec  *Server
	front *front // nil if shared
	id    string
	log   *slog.Logger

	mu       sync.Mutex
	st       string
	cs       *mcp.ClientSession
	client   *mcp.Client
	pr       Proc
	fronts   map[*front]bool
	regs     map[*front]*regNames
	inflight map[*front]int
	stopped  bool
}

func newBsess(a *Aggregator, spec *Server, f *front) *bsess {
	a.mu.Lock()
	a.nbs++
	id := fmt.Sprintf("b%d", a.nbs)
	a.mu.Unlock()
	b := &bsess{
		a: a, spec: spec, front: f, id: id, st: "starting", fronts: map[*front]bool{},
		regs: map[*front]*regNames{}, inflight: map[*front]int{},
	}

	b.log = a.log.With("server", spec.Name, "backend", id)
	if f != nil {
		b.log = b.log.With("front", f.id)
		b.fronts[f] = true
	} else {
		b.log = b.log.With("shared", true)

		a.mu.Lock()
		for ff := range a.fronts {
			b.fronts[ff] = true
		}
		a.mu.Unlock()
	}

	return b
}

// State is "starting", "up" or "dead".
func (b *bsess) State() string {
	b.mu.Lock()
	defer b.mu.Unlock()

	return b.st
}

func (b *bsess) setState(s string) {
	b.mu.Lock()
	b.st = s
	b.mu.Unlock()
}

func (b *bsess) session() *mcp.ClientSession {
	b.mu.Lock()
	defer b.mu.Unlock()

	if b.st != "up" {
		return nil
	}

	return b.cs
}

func (b *bsess) pid() uint32 {
	b.mu.Lock()
	p := b.pr
	b.mu.Unlock()

	if p == nil {
		return 0
	}

	return p.PID()
}

func (b *bsess) isStopped() bool {
	b.mu.Lock()
	defer b.mu.Unlock()

	return b.stopped
}

// shutdown ends the backend session and kills its process.
func (b *bsess) shutdown() {
	b.mu.Lock()
	if b.stopped {
		b.mu.Unlock()

		return
	}

	b.stopped = true
	cs, pr := b.cs, b.pr
	b.mu.Unlock()

	if cs != nil {
		_ = cs.Close() // the session is dropped: its close error says nothing
	}

	if pr != nil {
		pr.Kill()
	}

	b.log.Info("backend session end")
}

// tools is the most tools that the session registered on one front.
func (b *bsess) tools() int {
	b.mu.Lock()
	defer b.mu.Unlock()

	n := 0
	for _, r := range b.regs {
		n = max(n, len(r.tools))
	}

	return n
}

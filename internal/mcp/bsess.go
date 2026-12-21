package mcp

import (
	"fmt"
	"sync"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type regNames struct{ tools, prompts, resources, templates []string }

// bsess is one backend session: for a perClient server, the session of one
// client; for a shared server, the session of all clients.
type bsess struct {
	a     *Aggregator
	spec  *Server
	front *front // nil if shared
	id    string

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
	b := &bsess{a: a, spec: spec, front: f, id: id, st: "starting", fronts: map[*front]bool{},
		regs: map[*front]*regNames{}, inflight: map[*front]int{}}
	if f != nil {
		b.fronts[f] = true
	} else {
		a.mu.Lock()
		for ff := range a.fronts {
			b.fronts[ff] = true
		}
		a.mu.Unlock()
	}
	return b
}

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

func (b *bsess) label() string {
	if b.front != nil {
		return fmt.Sprintf("server=%s backend=%s front=%s", b.spec.Name, b.id, b.front.id)
	}
	return fmt.Sprintf("server=%s backend=%s shared", b.spec.Name, b.id)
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
		cs.Close()
	}
	if pr != nil {
		pr.Kill()
	}
	b.a.logf("backend session end: %s", b.label())
}

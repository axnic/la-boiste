// Package mcp is the MCP aggregator and the MicroVMs of the MCP servers.
//
// The agent sees every server through one URL. Each client session gets its
// own front server and, for a "perClient" server, its own backend session (and,
// for stdio, its own process). A "shared" server has one backend session for
// all clients. Ported from experiment 12.
package mcp

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// BackendProtocol is the protocol version of the backend sessions. The stateful
// HTTP handler of the Go SDK cannot serve 2026-07-28 (experiment 12, F19).
const BackendProtocol = "2025-11-25"

// Mode of a server.
type Mode string

// Modes.
const (
	PerClient Mode = "perClient"
	Shared    Mode = "shared"
)

// Proc is the process of a server.
type Proc interface {
	PID() uint32
	Kill()
	Done() <-chan struct{} // closed when the process ends
}

// Runner starts the process of a server, in its MicroVM.
type Runner interface {
	// Start runs the server. For stdio, the MCP stream of the server goes to out
	// (the Runner closes it at the end of the process) and the client writes to
	// the returned writer. For HTTP, out and the writer are nil.
	Start(ctx context.Context, stdio bool, out io.Writer) (Proc, io.WriteCloser, error)
}

// Server describes one server.
type Server struct {
	Name     string
	Mode     Mode
	Runner   Runner
	Endpoint string // URL of the MCP endpoint: the server is HTTP. Empty: stdio
}

// Limits of the aggregator.
type Limits struct {
	Call   time.Duration // time of one call to a server
	Result int           // size of one answer, in bytes (JSON)
}

// Options of the aggregator.
type Options struct {
	Log     *slog.Logger
	Limits  Limits
	Backoff [2]time.Duration // first and longest delay before a restart
}

func (o *Options) defaults() {
	if o.Log == nil {
		o.Log = slog.Default()
	}
	if o.Limits.Call == 0 {
		o.Limits.Call = 2 * time.Minute
	}
	if o.Limits.Result == 0 {
		o.Limits.Result = 1 << 20
	}
	if o.Backoff[0] == 0 {
		o.Backoff = [2]time.Duration{time.Second, 30 * time.Second}
	}
}

// Aggregator is the aggregator.
type Aggregator struct {
	opt     Options
	servers []*Server
	by      map[string]*Server
	ctx     context.Context
	stop    context.CancelFunc
	wg      sync.WaitGroup
	http    *http.Server

	mu     sync.Mutex
	fronts map[*front]struct{}
	shared map[string]*bsess
	procs  map[string]*httpProc
	held   map[string]bool
	ptoks  map[string]ptok
	ptN    int
	subs   map[string]int // shared subscriptions, by prefixed URI
	nbs    int
}

// NewAggregator makes an aggregator.
func NewAggregator(opt Options, servers ...*Server) *Aggregator {
	opt.defaults()
	a := &Aggregator{opt: opt, by: map[string]*Server{}, fronts: map[*front]struct{}{}, shared: map[string]*bsess{},
		procs: map[string]*httpProc{}, held: map[string]bool{}, ptoks: map[string]ptok{}, subs: map[string]int{}}
	a.ctx, a.stop = context.WithCancel(context.Background())
	for _, s := range servers {
		a.servers = append(a.servers, s)
		a.by[s.Name] = s
	}
	return a
}

// logf logs a line. It never gets a secret: callers pass names and states.
func (a *Aggregator) logf(format string, args ...any) {
	a.opt.Log.Info(fmt.Sprintf(format, args...), "service", "mcp")
}

// Serve serves MCP on ln and starts the shared servers and the HTTP processes.
func (a *Aggregator) Serve(ln net.Listener) {
	h := mcp.NewStreamableHTTPHandler(func(*http.Request) *mcp.Server { return a.newFront().srv }, nil)
	a.http = &http.Server{Handler: h, ReadHeaderTimeout: 10 * time.Second}
	go a.http.Serve(ln) //nolint:errcheck // stops on Close
	for _, s := range a.servers {
		if s.Endpoint != "" {
			p := &httpProc{a: a, spec: s}
			a.procs[s.Name] = p
			a.wg.Add(1)
			go p.run()
		}
		if s.Mode == Shared {
			bs := newBsess(a, s, nil)
			a.shared[s.Name] = bs
			a.wg.Add(1)
			go bs.run()
		}
	}
}

// WaitUp waits until the shared servers and the HTTP processes are up.
func (a *Aggregator) WaitUp(timeout time.Duration) error {
	end := time.Now().Add(timeout)
	for {
		bad := ""
		for n, bs := range a.shared {
			if bs.State() != "up" {
				bad = n
			}
		}
		for n, p := range a.procs {
			if p.State() != "up" {
				bad = n
			}
		}
		if bad == "" {
			return nil
		}
		if time.Now().After(end) {
			return fmt.Errorf("server %s is not up after %s", bad, timeout)
		}
		time.Sleep(100 * time.Millisecond)
	}
}

// Hold stops the restarts of a server (all its backend sessions). Test hook.
func (a *Aggregator) Hold(server string) { a.setHeld(server, true) }

// Release lets the aggregator restart the server.
func (a *Aggregator) Release(server string) { a.setHeld(server, false) }

func (a *Aggregator) setHeld(server string, v bool) {
	a.mu.Lock()
	a.held[server] = v
	a.mu.Unlock()
}

func (a *Aggregator) isHeld(server string) bool {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.held[server]
}

// sleepOrStop waits d, or less if the aggregator stops. It reports false on stop.
func (a *Aggregator) sleepOrStop(d time.Duration) bool {
	select {
	case <-time.After(d):
		return true
	case <-a.ctx.Done():
		return false
	}
}

// next doubles a restart delay up to the longest one.
func (a *Aggregator) next(d time.Duration) time.Duration {
	if d *= 2; d > a.opt.Backoff[1] {
		d = a.opt.Backoff[1]
	}
	return d
}

// Close stops everything and kills the processes of the servers.
func (a *Aggregator) Close() {
	a.stop()
	if a.http != nil {
		a.http.Close()
	}
	a.mu.Lock()
	var fs []*front
	for f := range a.fronts {
		fs = append(fs, f)
	}
	sh := make([]*bsess, 0, len(a.shared))
	for _, b := range a.shared {
		sh = append(sh, b)
	}
	a.mu.Unlock()
	for _, f := range fs {
		f.close("aggregator closed")
	}
	for _, b := range sh {
		b.shutdown()
	}
	for _, p := range a.procs {
		p.kill()
	}
	a.wg.Wait()
}

// ServerState is the state of a server for a client session: up, starting or
// dead. frontID "" is for a shared server or an HTTP process. Test hook.
func (a *Aggregator) ServerState(frontID, server string) string {
	a.mu.Lock()
	defer a.mu.Unlock()
	if frontID == "" {
		if b := a.shared[server]; b != nil {
			return b.State()
		}
		if p := a.procs[server]; p != nil {
			return p.State()
		}
		return ""
	}
	for f := range a.fronts {
		if f.id == frontID {
			f.mu.Lock()
			b := f.bs[server]
			f.mu.Unlock()
			if b != nil {
				return b.State()
			}
		}
	}
	return ""
}

// BackendCount is the number of open backend sessions. Test hook.
func (a *Aggregator) BackendCount() int {
	a.mu.Lock()
	defer a.mu.Unlock()
	n := len(a.shared)
	for f := range a.fronts {
		f.mu.Lock()
		n += len(f.bs)
		f.mu.Unlock()
	}
	return n
}

func serverOfTool(name string) string {
	s, _, _ := strings.Cut(name, "_")
	return s
}

// tooBig reports whether an answer is over the size limit.
func (a *Aggregator) tooBig(v any) bool {
	b, err := json.Marshal(v)
	return err == nil && len(b) > a.opt.Limits.Result
}

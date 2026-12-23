// Package mcp is the MCP aggregator and the MicroVMs of the MCP servers.
//
// The agent sees every server through one URL. Each client session gets its
// own front server and, for a "perClient" server, its own backend session (and,
// for stdio, its own process). A "shared" server has one backend session for
// all clients.
//
// MCP protocol 2026-07-28 deprecates roots, sampling and logging. They still
// work and the SDK has no replacement. The aggregator relays them, so the
// functions that use them disable the staticcheck deprecation check.
package mcp

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"maps"
	"net"
	"net/http"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"la-boiste/internal/runtime/state"
)

// BackendProtocol is the protocol version of the backend sessions. The stateful
// HTTP handler of the Go SDK does not serve protocol 2026-07-28, so the
// backend sessions use the older version.
const BackendProtocol = "2025-11-25"

// Version is the version of the aggregator, as the front and the backend
// sessions announce it.
const Version = "0.2.0"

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
	log     *slog.Logger
	servers []*Server
	by      map[string]*Server
	// ctx lives as long as the aggregator: Close cancels it, and it is the
	// parent of every backend session and call.
	ctx  context.Context //nolint:containedctx // the lifetime of the aggregator, see above
	stop context.CancelFunc
	wg   sync.WaitGroup
	http *http.Server

	mu     sync.Mutex
	fronts map[*front]struct{}
	shared map[string]*bsess
	procs  map[string]*httpProc
	held   map[string]bool
	ptoks  map[string]ptok
	ptN    int
	subs   map[string]int // shared subscriptions, by prefixed URI
	nbs    int

	// calls counts the tools/call of each server. The map is never written
	// after NewAggregator: only the counters change.
	calls map[string]*callStats
}

// callStats counts the tools/call requests on one server since the start.
type callStats struct{ calls, errors atomic.Int64 }

// NewAggregator makes an aggregator.
// It rejects a server name with "_": the name of a tool or a prompt is
// "<server>_<name>" and serverOfTool cuts it at the first "_".
func NewAggregator(opt Options, servers ...*Server) (*Aggregator, error) {
	for _, s := range servers {
		if strings.Contains(s.Name, "_") {
			return nil, fmt.Errorf("mcp server name %q: \"_\" is not allowed (it separates the server from the tool name)", s.Name)
		}
	}

	opt.defaults()
	a := &Aggregator{
		opt: opt, log: opt.Log.With("service", "mcp"), by: map[string]*Server{}, fronts: map[*front]struct{}{}, shared: map[string]*bsess{},
		procs: map[string]*httpProc{}, held: map[string]bool{}, ptoks: map[string]ptok{}, subs: map[string]int{}, calls: map[string]*callStats{},
	}

	a.ctx, a.stop = context.WithCancel(context.Background())
	for _, s := range servers {
		a.servers = append(a.servers, s)
		a.by[s.Name] = s
		a.calls[s.Name] = &callStats{}
	}

	return a, nil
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

// isHeld reports whether a test holds the restarts of server (see Hold).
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
		_ = a.http.Close() // closes the listener and the client connections; nothing to report on exit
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

// serverOfTool is the server of a tool or prompt name "<server>_<name>".
func serverOfTool(name string) string {
	s, _, _ := strings.Cut(name, "_")

	return s
}

// tooBig reports whether an answer is over the size limit.
func (a *Aggregator) tooBig(v any) bool {
	b, err := json.Marshal(v)

	return err == nil && len(b) > a.opt.Limits.Result
}

// Health counts the client sessions and gives the state of each server: "up"
// when one of its sessions (or its HTTP process) is up, else "starting", else
// "dead"; "idle" when nothing runs for it yet (a perClient server with no
// client). Tools is the most tools that one session listed.
func (a *Aggregator) Health() (clients int, servers []state.ServerHealth) {
	a.mu.Lock()
	fronts := slices.Collect(maps.Keys(a.fronts))
	shared, procs := maps.Clone(a.shared), maps.Clone(a.procs)
	a.mu.Unlock()

	for _, s := range a.servers {
		var states []string
		if p := procs[s.Name]; p != nil {
			states = append(states, p.State())
		}

		bs := []*bsess{shared[s.Name]}

		for _, f := range fronts {
			f.mu.Lock()
			bs = append(bs, f.bs[s.Name])
			f.mu.Unlock()
		}

		h := state.ServerHealth{Name: s.Name, State: "idle"}
		h.Calls, h.Errors = a.calls[s.Name].calls.Load(), a.calls[s.Name].errors.Load()

		for _, b := range bs {
			if b != nil {
				states = append(states, b.State())
				h.Tools = max(h.Tools, b.tools())
			}
		}

		for _, st := range []string{"up", "starting", "dead"} {
			if slices.Contains(states, st) {
				h.State = st

				break
			}
		}

		servers = append(servers, h)
	}

	return len(fronts), servers
}

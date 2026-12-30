// Package aggregator is the prototype of the full MCP aggregator. Each client
// session gets its own front server and, for a "perClient" server, its own
// backend session (and, for stdio, its own process). A "shared" server has one
// backend session for all clients.
package aggregator

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	ms "github.com/superradcompany/microsandbox/sdk/go"
)

// CallLimit is the time limit of one call to a backend.
const CallLimit = 5 * time.Second

// BackendProtocol is the protocol version of the backend sessions.
const BackendProtocol = "2025-11-25"

// Mode of a server.
type Mode string

// Modes.
const (
	PerClient Mode = "perClient"
	Shared    Mode = "shared"
)

// Spec describes one server.
type Spec struct {
	Name string
	Mode Mode
	SB   *ms.Sandbox
	Cmd  string
	Args []string // "{session}" is replaced by the short ID of the backend session
	Port int      // published port: the server is HTTP. 0: stdio
}

// Logf is the log function.
type Logf func(format string, args ...any)

// Aggregator is the aggregator.
type Aggregator struct {
	log   Logf
	specs []*Spec
	by    map[string]*Spec
	ctx   context.Context
	stop  context.CancelFunc
	wg    sync.WaitGroup
	http  *http.Server

	mu     sync.Mutex
	fronts map[*front]struct{}
	shared map[string]*bsess
	procs  map[string]*httpProc
	held   map[string]bool
	lines  []string
	ptoks  map[string]ptok
	ptN    int
	subs   map[string]int // shared subscriptions, by prefixed URI
	nbs    int
}

// New makes an aggregator.
func New(log Logf, specs ...*Spec) *Aggregator {
	a := &Aggregator{log: log, by: map[string]*Spec{}, fronts: map[*front]struct{}{}, shared: map[string]*bsess{},
		procs: map[string]*httpProc{}, held: map[string]bool{}, ptoks: map[string]ptok{}, subs: map[string]int{}}
	a.ctx, a.stop = context.WithCancel(context.Background())
	for _, s := range specs {
		a.specs = append(a.specs, s)
		a.by[s.Name] = s
	}
	return a
}

func (a *Aggregator) logf(format string, args ...any) {
	line := fmt.Sprintf(format, args...)
	a.mu.Lock()
	a.lines = append(a.lines, line)
	a.mu.Unlock()
	a.log("%s", line)
}

// Logs returns the log lines from index from.
func (a *Aggregator) Logs(from int) []string {
	a.mu.Lock()
	defer a.mu.Unlock()
	if from > len(a.lines) {
		from = len(a.lines)
	}
	return append([]string(nil), a.lines[from:]...)
}

// LogLen is the number of log lines so far.
func (a *Aggregator) LogLen() int {
	a.mu.Lock()
	defer a.mu.Unlock()
	return len(a.lines)
}

// Serve listens on addr, starts the shared servers and the HTTP processes,
// and returns the URL.
func (a *Aggregator) Serve(addr string) (string, error) {
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		return "", err
	}
	h := mcp.NewStreamableHTTPHandler(func(*http.Request) *mcp.Server { return a.newFront().srv }, nil)
	a.http = &http.Server{Handler: h, ReadHeaderTimeout: 10 * time.Second}
	go a.http.Serve(ln) //nolint:errcheck // stops on Close
	for _, s := range a.specs {
		if s.Port != 0 {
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
	return "http://" + ln.Addr().String() + "/mcp", nil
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
		time.Sleep(200 * time.Millisecond)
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

// Close stops everything.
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

// --- Test hooks.

// Fronts returns the IDs of the active client sessions.
func (a *Aggregator) Fronts() []string {
	a.mu.Lock()
	defer a.mu.Unlock()
	var ids []string
	for f := range a.fronts {
		ids = append(ids, f.id)
	}
	return ids
}

// BackendCount is the number of open backend sessions.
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

// PID is the PID of the process of a backend session of a client session
// (stdio only). For a shared server, give the front ID "".
func (a *Aggregator) PID(frontID, server string) uint32 {
	a.mu.Lock()
	defer a.mu.Unlock()
	if frontID == "" {
		if b := a.shared[server]; b != nil {
			return b.pid()
		}
		return 0
	}
	for f := range a.fronts {
		if f.id == frontID {
			f.mu.Lock()
			b := f.bs[server]
			f.mu.Unlock()
			if b != nil {
				return b.pid()
			}
		}
	}
	return 0
}

// ServerState is the state of a server for a client session: up, starting or
// dead. frontID "" is for a shared server or an HTTP process.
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

// HTTPPID is the PID of the process of an HTTP server.
func (a *Aggregator) HTTPPID(server string) uint32 {
	if p := a.procs[server]; p != nil {
		return p.pid()
	}
	return 0
}

func serverOfTool(name string) string {
	s, _, _ := strings.Cut(name, "_")
	return s
}

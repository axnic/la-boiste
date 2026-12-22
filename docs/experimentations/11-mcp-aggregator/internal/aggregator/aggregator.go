// Package aggregator is the prototype of the MCP aggregator: one MCP server
// (streamable HTTP) that shows the tools of several backend servers, each
// with the prefix "<server>_". It removes the tools of a dead backend and
// starts the backend again with a growing delay.
package aggregator

import (
	"context"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// CallLimit is the time limit of one call to a backend.
const CallLimit = 5 * time.Second

// Backend starts one MCP server and connects to it. The returned session
// ends when the server dies.
type Backend interface {
	Name() string
	Start(ctx context.Context) (*mcp.ClientSession, error)
	PID() uint32 // PID of the server process in its VM, 0 if unknown
	Stop()       // kill the process
}

// Logf is the log function of the aggregator.
type Logf func(format string, args ...any)

type state struct {
	b     Backend
	mu    sync.Mutex
	st    string // starting, up, dead
	cs    *mcp.ClientSession
	held  bool
	tools []string
	// resource URIs and templates (prefixed) that this backend put on the front.
	resources []string
	templates []string
}

// Aggregator is one front server and its backends.
type Aggregator struct {
	srv  *mcp.Server
	log  Logf
	by   map[string]*state
	http *http.Server
	ctx  context.Context
	stop context.CancelFunc
	wg   sync.WaitGroup
	// subs counts the front sessions that subscribed to each prefixed URI.
	subMu sync.Mutex
	subs  map[string]int
}

// updatable is a backend that reports resources/updated.
type updatable interface{ SetOnUpdated(func(uri string)) }

// New makes an aggregator. Nothing runs before Serve.
func New(log Logf, backends ...Backend) *Aggregator {
	a := &Aggregator{log: log, by: map[string]*state{}, subs: map[string]int{}}
	a.srv = mcp.NewServer(&mcp.Implementation{Name: "lb-aggregator", Version: "0.1.0"},
		&mcp.ServerOptions{
			Capabilities: &mcp.ServerCapabilities{
				Tools:     &mcp.ToolCapabilities{ListChanged: true},
				Resources: &mcp.ResourceCapabilities{ListChanged: true, Subscribe: true},
			},
			SubscribeHandler:   a.subscribe,
			UnsubscribeHandler: a.unsubscribe,
		})
	a.srv.AddReceivingMiddleware(a.deadServerMiddleware)
	for _, b := range backends {
		a.by[b.Name()] = &state{b: b, st: "starting"}
		if u, ok := b.(updatable); ok {
			name := b.Name()
			u.SetOnUpdated(func(uri string) { a.updated(name, uri) })
		}
	}
	a.ctx, a.stop = context.WithCancel(context.Background())
	return a
}

// Serve listens on addr ("127.0.0.1:0" for a free port), starts the backends
// and returns the URL of the aggregator.
func (a *Aggregator) Serve(addr string) (string, error) {
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		return "", err
	}
	h := mcp.NewStreamableHTTPHandler(func(*http.Request) *mcp.Server { return a.srv }, nil)
	a.http = &http.Server{Handler: h, ReadHeaderTimeout: 10 * time.Second}
	go a.http.Serve(ln) //nolint:errcheck // stops on Close
	for _, s := range a.by {
		a.wg.Add(1)
		go a.supervise(s)
	}
	return "http://" + ln.Addr().String() + "/mcp", nil
}

// State returns starting, up or dead.
func (a *Aggregator) State(name string) string {
	s := a.by[name]
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.st
}

// WaitUp waits until every backend is up.
func (a *Aggregator) WaitUp(timeout time.Duration) error {
	end := time.Now().Add(timeout)
	for name := range a.by {
		for a.State(name) != "up" {
			if time.Now().After(end) {
				return fmt.Errorf("backend %s is %s after %s", name, a.State(name), timeout)
			}
			time.Sleep(200 * time.Millisecond)
		}
	}
	return nil
}

// PID is the PID of the server process of a backend.
func (a *Aggregator) PID(name string) uint32 { return a.by[name].b.PID() }

// Hold stops the restart of a backend. A test hook, not a feature.
func (a *Aggregator) Hold(name string) { a.setHeld(name, true) }

// Release lets the aggregator restart the backend.
func (a *Aggregator) Release(name string) { a.setHeld(name, false) }

func (a *Aggregator) setHeld(name string, v bool) {
	s := a.by[name]
	s.mu.Lock()
	s.held = v
	s.mu.Unlock()
}

func (s *state) isHeld() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.held
}

func (s *state) set(st string, cs *mcp.ClientSession) {
	s.mu.Lock()
	s.st, s.cs = st, cs
	s.mu.Unlock()
}

// Close stops the HTTP front, the supervisors and the backend processes.
func (a *Aggregator) Close() {
	a.stop()
	if a.http != nil {
		a.http.Close()
	}
	for _, s := range a.by {
		s.mu.Lock()
		cs := s.cs
		s.mu.Unlock()
		if cs != nil {
			cs.Close()
		}
		s.b.Stop()
	}
	a.wg.Wait()
}

// supervise runs one backend: start, register, wait for death, unregister,
// wait the delay, start again.
func (a *Aggregator) supervise(s *state) {
	defer a.wg.Done()
	name := s.b.Name()
	delay := time.Second
	for a.ctx.Err() == nil {
		for s.isHeld() && a.ctx.Err() == nil {
			time.Sleep(100 * time.Millisecond)
		}
		s.set("starting", nil)
		a.log("backend %s: starting", name)
		cs, err := s.b.Start(a.ctx)
		var up time.Time
		if err == nil {
			err = a.register(s, cs)
			up = time.Now()
		}
		if err != nil {
			a.log("backend %s: start failed: %v", name, err)
			s.b.Stop()
		} else {
			s.set("up", cs)
			a.log("backend %s: up pid=%d tools=%d protocol=%s", name, s.b.PID(), len(s.tools), cs.InitializeResult().ProtocolVersion)
			cs.Wait() //nolint:errcheck // the end of the session is the signal
		}
		if a.ctx.Err() != nil {
			return
		}
		a.unregister(s)
		s.set("dead", nil)
		a.log("backend %s: dead", name)
		if !up.IsZero() && time.Since(up) > 30*time.Second {
			delay = time.Second
		}
		a.log("backend %s: restart in %s", name, delay)
		select {
		case <-time.After(delay):
		case <-a.ctx.Done():
			return
		}
		if delay *= 2; delay > 30*time.Second {
			delay = 30 * time.Second
		}
	}
}

func (a *Aggregator) register(s *state, cs *mcp.ClientSession) error {
	name := s.b.Name()
	var names []string
	var cursor string
	for {
		ctx, cancel := context.WithTimeout(a.ctx, 20*time.Second)
		res, err := cs.ListTools(ctx, &mcp.ListToolsParams{Cursor: cursor})
		cancel()
		if err != nil {
			return fmt.Errorf("list tools: %w", err)
		}
		for _, t := range res.Tools {
			orig := t.Name
			nt := *t
			nt.Name = name + "_" + orig
			a.srv.AddTool(&nt, a.forward(s, orig))
			names = append(names, nt.Name)
		}
		if cursor = res.NextCursor; cursor == "" {
			break
		}
	}
	s.mu.Lock()
	s.tools = names
	s.mu.Unlock()
	return a.registerResources(s, cs)
}

func (a *Aggregator) unregister(s *state) {
	s.mu.Lock()
	names, res, tpl := s.tools, s.resources, s.templates
	s.tools, s.resources, s.templates = nil, nil, nil
	s.mu.Unlock()
	if len(names) > 0 {
		a.srv.RemoveTools(names...)
	}
	if len(res) > 0 {
		a.srv.RemoveResources(res...)
	}
	if len(tpl) > 0 {
		a.srv.RemoveResourceTemplates(tpl...)
	}
	// The backend subscriptions died with the session: the counts restart.
	a.subMu.Lock()
	for u := range a.subs {
		if serverOf(u) == s.b.Name() {
			delete(a.subs, u)
		}
	}
	a.subMu.Unlock()
}

func toolError(format string, args ...any) *mcp.CallToolResult {
	return &mcp.CallToolResult{IsError: true, Content: []mcp.Content{&mcp.TextContent{Text: fmt.Sprintf(format, args...)}}}
}

// forward is the handler of one tool: it calls the backend with the
// original name, under the time limit.
func (a *Aggregator) forward(s *state, orig string) mcp.ToolHandler {
	return func(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		s.mu.Lock()
		cs := s.cs
		s.mu.Unlock()
		name := s.b.Name()
		if cs == nil {
			return toolError("server %s is not available", name), nil
		}
		ctx, cancel := context.WithTimeout(ctx, CallLimit)
		defer cancel()
		var args any
		if len(req.Params.Arguments) > 0 {
			args = json.RawMessage(req.Params.Arguments)
		}
		res, err := cs.CallTool(ctx, &mcp.CallToolParams{Name: orig, Arguments: args})
		if err != nil {
			return toolError("server %s: %v", name, err), nil
		}
		return res, nil
	}
}

// deadServerMiddleware answers a call to a tool of a dead server: the SDK
// has removed the tool, so it would answer "unknown tool".
func (a *Aggregator) deadServerMiddleware(next mcp.MethodHandler) mcp.MethodHandler {
	return func(ctx context.Context, method string, req mcp.Request) (mcp.Result, error) {
		if method == "tools/call" {
			if cr, ok := req.(*mcp.CallToolRequest); ok {
				server, _, _ := strings.Cut(cr.Params.Name, "_")
				if _, ok := a.by[server]; ok && a.State(server) != "up" {
					return toolError("server %s is not available", server), nil
				}
			}
		}
		if method == "resources/read" {
			if rr, ok := req.(*mcp.ReadResourceRequest); ok {
				server := serverOf(rr.Params.URI)
				if _, ok := a.by[server]; ok && a.State(server) != "up" {
					return nil, fmt.Errorf("server %s is not available", server)
				}
			}
		}
		return next(ctx, method, req)
	}
}

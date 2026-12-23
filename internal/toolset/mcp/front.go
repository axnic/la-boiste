package mcp

import (
	"context"
	"fmt"
	"strings"
	"sync"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// Scheme is the start of every resource URI of the aggregator.
const Scheme = "boiste://"

// prefixOf is the start of every resource URI of server.
func prefixOf(server string) string { return Scheme + server + "/" }

// serverOfURI is the server of an aggregator resource URI, or "".
func serverOfURI(uri string) string {
	rest, ok := strings.CutPrefix(uri, Scheme)
	if !ok {
		return ""
	}

	s, _, _ := strings.Cut(rest, "/")

	return s
}

// front is the front server of one client session.
type front struct {
	a   *Aggregator
	srv *mcp.Server

	mu     sync.Mutex
	ss     *mcp.ServerSession
	id     string
	caps   *mcp.ClientCapabilities
	bs     map[string]*bsess // perClient backend sessions
	level  mcp.LoggingLevel  //nolint:staticcheck // logging still works; the aggregator relays it
	roots  []*mcp.Root       //nolint:staticcheck // roots still work; the aggregator relays them
	closed bool
}

// newFront makes the front server of a new client session.
//
//nolint:staticcheck // roots, sampling and logging still work; the aggregator relays them.
func (a *Aggregator) newFront() *front {
	f := &front{a: a, bs: map[string]*bsess{}}
	f.srv = mcp.NewServer(&mcp.Implementation{Name: "lb-aggregator", Version: Version}, &mcp.ServerOptions{
		Capabilities: &mcp.ServerCapabilities{
			Tools:       &mcp.ToolCapabilities{ListChanged: true},
			Prompts:     &mcp.PromptCapabilities{ListChanged: true},
			Resources:   &mcp.ResourceCapabilities{ListChanged: true, Subscribe: true},
			Logging:     &mcp.LoggingCapabilities{},
			Completions: &mcp.CompletionCapabilities{},
		},
		InitializedHandler:      f.initialized,
		CompletionHandler:       f.complete,
		SubscribeHandler:        f.subscribe,
		UnsubscribeHandler:      f.unsubscribe,
		RootsListChangedHandler: f.rootsChanged,
	})
	f.srv.AddReceivingMiddleware(f.middleware)
	f.srv.AddReceivingMiddleware(f.trace) // outermost: it times the whole request

	return f
}

// capNames lists the capabilities of c that the aggregator relays, for logs.
//
//nolint:staticcheck // roots, sampling and logging still work; the aggregator relays them.
func capNames(c *mcp.ClientCapabilities) string {
	var n []string

	if c == nil {
		return "none"
	}

	if c.Sampling != nil {
		n = append(n, "sampling")
	}

	if c.Roots.ListChanged || c.RootsV2 != nil {
		n = append(n, "roots")
	}

	if c.Elicitation != nil {
		n = append(n, "elicitation")
	}

	if len(n) == 0 {
		return "none"
	}

	return strings.Join(n, ",")
}

// initialized runs when a client session is ready: it opens the backend
// sessions of this client.
//
//nolint:staticcheck // roots still work; the aggregator relays them.
func (f *front) initialized(_ context.Context, req *mcp.InitializedRequest) {
	a := f.a
	f.remember(req.Session)
	a.log.Info("front open", "front", f.id, "protocol", req.Session.InitializeParams().ProtocolVersion, "caps", capNames(f.caps))
	a.mu.Lock()
	a.fronts[f] = struct{}{}

	var shared []*bsess
	for _, b := range a.shared {
		shared = append(shared, b)
	}
	a.mu.Unlock()

	f.readRoots(req.Session)
	f.startOwnBackends()

	for _, b := range shared {
		b.registerFront(f)
	}

	go func() {
		req.Session.Wait() //nolint:errcheck // the end is the signal
		f.close("client session ended")
	}()
}

// remember stores the client session, its id and its capabilities.
//
//nolint:staticcheck // roots still work; the aggregator relays them.
func (f *front) remember(ss *mcp.ServerSession) {
	f.mu.Lock()
	defer f.mu.Unlock()

	f.ss = ss

	f.id = ss.ID()
	if p := ss.InitializeParams(); p != nil {
		f.caps = p.Capabilities
	}

	if f.caps == nil {
		f.caps = &mcp.ClientCapabilities{}
	}
}

// readRoots asks the client for its roots, when it announces them.
//
//nolint:staticcheck // roots still work; the aggregator relays them.
func (f *front) readRoots(ss *mcp.ServerSession) {
	if !f.caps.Roots.ListChanged && f.caps.RootsV2 == nil {
		return
	}

	if r, err := ss.ListRoots(f.a.ctx, nil); err == nil {
		f.mu.Lock()
		f.roots = r.Roots
		f.mu.Unlock()
	}
}

// startOwnBackends opens one backend session for each server in per-client
// mode.
func (f *front) startOwnBackends() {
	a := f.a

	for _, spec := range a.servers {
		if spec.Mode == PerClient {
			b := newBsess(a, spec, f)
			f.mu.Lock()
			f.bs[spec.Name] = b
			f.mu.Unlock()
			a.wg.Add(1)

			go b.run()
		}
	}
}

// close ends the backend sessions of this client.
func (f *front) close(why string) {
	f.mu.Lock()
	if f.closed {
		f.mu.Unlock()

		return
	}

	f.closed = true

	var list []*bsess
	for _, b := range f.bs {
		list = append(list, b)
	}
	f.mu.Unlock()
	f.a.log.Info("front close", "front", f.id, "why", why)

	for _, b := range list {
		b.shutdown()
	}

	f.a.mu.Lock()
	delete(f.a.fronts, f)

	shared := make([]*bsess, 0, len(f.a.shared))
	for _, b := range f.a.shared {
		shared = append(shared, b)
	}
	f.a.mu.Unlock()

	for _, b := range shared {
		b.forgetFront(f)
	}
}

func (f *front) isClosed() bool {
	f.mu.Lock()
	defer f.mu.Unlock()

	return f.closed
}

// session returns the backend session of a server for this client.
func (f *front) session(server string) *bsess {
	f.mu.Lock()
	b := f.bs[server]
	f.mu.Unlock()

	if b != nil {
		return b
	}

	f.a.mu.Lock()
	defer f.a.mu.Unlock()

	return f.a.shared[server]
}

func (f *front) allSessions() []*bsess {
	f.mu.Lock()

	var out []*bsess
	for _, b := range f.bs {
		out = append(out, b)
	}
	f.mu.Unlock()
	f.a.mu.Lock()
	for _, b := range f.a.shared {
		out = append(out, b)
	}
	f.a.mu.Unlock()

	return out
}

func toolError(format string, args ...any) *mcp.CallToolResult {
	return &mcp.CallToolResult{IsError: true, Content: []mcp.Content{&mcp.TextContent{Text: fmt.Sprintf(format, args...)}}}
}

// middleware answers at once a request for a server that is not up, and
// gives a new log level of the client to its backend sessions.
//
//nolint:staticcheck // logging still works; the aggregator relays it.
func (f *front) middleware(next mcp.MethodHandler) mcp.MethodHandler {
	return func(ctx context.Context, method string, req mcp.Request) (mcp.Result, error) {
		if s := serverOf(req); f.a.by[s] != nil {
			if b := f.session(s); b != nil && b.State() != "up" {
				if _, isCall := req.(*mcp.CallToolRequest); isCall {
					return toolError("server %s is not available", s), nil
				}

				return nil, fmt.Errorf("server %s is not available", s)
			}
		}

		res, err := next(ctx, method, req)
		if method == "logging/setLevel" && err == nil {
			if r, ok := req.(*mcp.ServerRequest[*mcp.SetLoggingLevelParams]); ok {
				f.setLevel(r.Params.Level)
			}
		}

		return res, err
	}
}

// serverOf is the server that req names, or "" when req names none.
func serverOf(req mcp.Request) string {
	switch r := req.(type) {
	case *mcp.CallToolRequest:
		return serverOfTool(r.Params.Name)
	case *mcp.GetPromptRequest:
		return serverOfTool(r.Params.Name)
	case *mcp.ReadResourceRequest:
		return serverOfURI(r.Params.URI)
	case *mcp.CompleteRequest:
		switch ref := r.Params.Ref; {
		case ref == nil:
			return ""
		case ref.Type == "ref/prompt":
			return serverOfTool(ref.Name)
		default:
			return serverOfURI(ref.URI)
		}
	}

	return ""
}

// setLevel keeps the log level of the client and applies it to every backend
// session of the client.
//
//nolint:staticcheck // logging still works; the aggregator relays it.
func (f *front) setLevel(level mcp.LoggingLevel) {
	f.mu.Lock()
	f.level = level
	f.mu.Unlock()

	for _, b := range f.allSessions() {
		b.applyLevel(level)
	}
}

// complete routes a completion to the server of the reference.
func (f *front) complete(ctx context.Context, req *mcp.CompleteRequest) (*mcp.CompleteResult, error) {
	ref := req.Params.Ref
	if ref == nil {
		return nil, fmt.Errorf("completion without reference")
	}

	var server string

	nref := *ref
	switch ref.Type {
	case "ref/prompt":
		var orig string

		server, orig, _ = strings.Cut(ref.Name, "_")
		nref.Name = orig
	case "ref/resource":
		server = serverOfURI(ref.URI)
		nref.URI = strings.TrimPrefix(ref.URI, prefixOf(server))
	}

	b := f.session(server)
	if b == nil {
		return nil, fmt.Errorf("no server for reference %q", ref.Name+ref.URI)
	}

	cs := b.session()
	if cs == nil {
		return nil, fmt.Errorf("server %s is not available", server)
	}

	f.a.log.Info("front completion", "front", f.id, "server", server, "ref", nref.Name+nref.URI)

	p := *req.Params
	p.Ref = &nref

	return cs.Complete(ctx, &p)
}

func (f *front) subscribe(ctx context.Context, req *mcp.SubscribeRequest) error {
	uri := req.Params.URI
	server := serverOfURI(uri)

	b := f.session(server)
	if b == nil {
		return fmt.Errorf("no server for %s", uri)
	}

	cs := b.session()
	if cs == nil {
		return fmt.Errorf("server %s is not available", server)
	}

	orig := strings.TrimPrefix(uri, prefixOf(server))

	if b.front == nil { // shared: one backend subscription for all
		f.a.mu.Lock()
		first := f.a.subs[uri] == 0
		f.a.subs[uri]++
		f.a.mu.Unlock()
		f.a.log.Info("resources/subscribe", "front", f.id, "uri", uri, "shared", true)

		if !first {
			return nil
		}
	} else {
		f.a.log.Info("resources/subscribe", "front", f.id, "uri", orig, "backend", b.id)
	}

	if err := cs.Subscribe(ctx, &mcp.SubscribeParams{URI: orig}); err != nil {
		return fmt.Errorf("server %s: %w", server, err)
	}

	return nil
}

func (f *front) unsubscribe(ctx context.Context, req *mcp.UnsubscribeRequest) error {
	uri := req.Params.URI
	server := serverOfURI(uri)

	b := f.session(server)
	if b == nil {
		return nil
	}

	if cs := b.session(); cs != nil {
		return cs.Unsubscribe(ctx, &mcp.UnsubscribeParams{URI: strings.TrimPrefix(uri, prefixOf(server))})
	}

	return nil
}

// rootsChanged lists the roots of the client again and gives them to the
// backend clients of this client.
//
//nolint:staticcheck // roots still work; the aggregator relays them.
func (f *front) rootsChanged(ctx context.Context, _ *mcp.RootsListChangedRequest) {
	f.mu.Lock()
	ss := f.ss
	f.mu.Unlock()

	r, err := ss.ListRoots(ctx, nil)
	if err != nil {
		f.a.log.Info("front roots/list failed", "front", f.id, "err", err)

		return
	}

	f.mu.Lock()
	old := f.roots
	f.roots = r.Roots

	var list []*bsess
	for _, b := range f.bs {
		list = append(list, b)
	}
	f.mu.Unlock()
	f.a.log.Info("front roots changed", "front", f.id, "count", len(r.Roots))

	for _, b := range list {
		b.setRoots(old, r.Roots)
	}
}

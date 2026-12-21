package mcp

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type ptok struct {
	ss  *mcp.ServerSession
	tok any
}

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

func (b *bsess) capsLabel() string {
	if b.front == nil {
		return "sampling,roots,elicitation"
	}
	return capNames(b.front.caps)
}

func (b *bsess) newClient() *mcp.Client {
	opts := &mcp.ClientOptions{
		ToolListChangedHandler:      func(context.Context, *mcp.ToolListChangedRequest) { b.refresh("tools") },
		PromptListChangedHandler:    func(context.Context, *mcp.PromptListChangedRequest) { b.refresh("prompts") },
		ResourceListChangedHandler:  func(context.Context, *mcp.ResourceListChangedRequest) { b.refresh("resources") },
		ResourceUpdatedHandler:      b.onUpdated,
		LoggingMessageHandler:       b.onLog,
		ProgressNotificationHandler: b.onProgress,
	}
	caps := &mcp.ClientCapabilities{}
	if f := b.front; f != nil {
		c := f.caps
		if c.Sampling != nil {
			caps.Sampling = c.Sampling
			opts.CreateMessageHandler = b.onSampling
		}
		if c.Elicitation != nil {
			caps.Elicitation = c.Elicitation
			opts.ElicitationHandler = b.onElicit
		}
		if c.Roots.ListChanged || c.RootsV2 != nil {
			caps.Roots, caps.RootsV2 = c.Roots, c.RootsV2
		}
	} else {
		caps.Sampling = &mcp.SamplingCapabilities{}
		caps.Elicitation = &mcp.ElicitationCapabilities{Form: &mcp.FormElicitationCapabilities{}}
		caps.Roots.ListChanged = true
		caps.RootsV2 = &mcp.RootCapabilities{ListChanged: true}
		opts.CreateMessageHandler = b.onSampling
		opts.ElicitationHandler = b.onElicit
	}
	opts.Capabilities = caps
	c := mcp.NewClient(&mcp.Implementation{Name: "lb-aggregator-backend", Version: "0.2.0"}, opts)
	if f := b.front; f != nil {
		if caps.Roots.ListChanged || caps.RootsV2 != nil {
			f.mu.Lock()
			roots := f.roots
			f.mu.Unlock()
			c.AddRoots(roots...)
		}
	} else {
		c.AddReceivingMiddleware(b.sharedRoots)
	}
	return c
}

// sharedRoots answers roots/list of a shared server from the client of the
// call in progress.
func (b *bsess) sharedRoots(next mcp.MethodHandler) mcp.MethodHandler {
	return func(ctx context.Context, method string, req mcp.Request) (mcp.Result, error) {
		if method != "roots/list" {
			return next(ctx, method, req)
		}
		f, err := b.target("roots")
		if err != nil {
			return nil, err
		}
		b.a.logf("request: server=%s kind=roots to front=%s", b.spec.Name, f.id)
		return f.ss.ListRoots(ctx, nil)
	}
}

func (b *bsess) setRoots(old, now []*mcp.Root) {
	b.mu.Lock()
	c := b.client
	b.mu.Unlock()
	if c == nil {
		return
	}
	var uris []string
	for _, r := range old {
		uris = append(uris, r.URI)
	}
	c.RemoveRoots(uris...)
	c.AddRoots(now...)
}

// target is the client session that gets a request of the server.
func (b *bsess) target(kind string) (*front, error) {
	f := b.front
	if f == nil {
		b.mu.Lock()
		var calling []*front
		for ff, n := range b.inflight {
			if n > 0 {
				calling = append(calling, ff)
			}
		}
		b.mu.Unlock()
		switch len(calling) {
		case 0:
			b.a.logf("refused: server=%s kind=%s reason=no call in progress", b.spec.Name, kind)
			return nil, fmt.Errorf("server %s: no call in progress, no client for the %s request", b.spec.Name, kind)
		case 1:
			f = calling[0]
		default:
			b.a.logf("refused: server=%s kind=%s reason=calls of %d clients in progress", b.spec.Name, kind, len(calling))
			return nil, fmt.Errorf("server %s: calls of more than one client in progress", b.spec.Name)
		}
	}
	c := f.caps
	ok := map[string]bool{"sampling": c.Sampling != nil, "elicitation": c.Elicitation != nil, "roots": c.Roots.ListChanged || c.RootsV2 != nil}[kind]
	if !ok {
		b.a.logf("refused: server=%s kind=%s front=%s reason=missing capability %s", b.spec.Name, kind, f.id, kind)
		return nil, fmt.Errorf("server %s: the client has no %s capability", b.spec.Name, kind)
	}
	return f, nil
}

func (b *bsess) onSampling(ctx context.Context, req *mcp.CreateMessageRequest) (*mcp.CreateMessageResult, error) {
	f, err := b.target("sampling")
	if err != nil {
		return nil, err
	}
	b.a.logf("request: server=%s kind=sampling to front=%s backend=%s", b.spec.Name, f.id, b.id)
	return f.ss.CreateMessage(ctx, req.Params)
}

func (b *bsess) onElicit(ctx context.Context, req *mcp.ElicitRequest) (*mcp.ElicitResult, error) {
	f, err := b.target("elicitation")
	if err != nil {
		return nil, err
	}
	b.a.logf("request: server=%s kind=elicitation to front=%s backend=%s", b.spec.Name, f.id, b.id)
	return f.ss.Elicit(ctx, req.Params)
}

func (b *bsess) targets() []*front {
	if b.front != nil {
		return []*front{b.front}
	}
	b.a.mu.Lock()
	defer b.a.mu.Unlock()
	var out []*front
	for f := range b.a.fronts {
		out = append(out, f)
	}
	return out
}

func (b *bsess) onLog(ctx context.Context, req *mcp.LoggingMessageRequest) {
	logger := b.spec.Name
	if req.Params.Logger != "" {
		logger += "/" + req.Params.Logger
	}
	for _, f := range b.targets() {
		f.mu.Lock()
		ss := f.ss
		f.mu.Unlock()
		if ss == nil {
			continue
		}
		ss.Log(ctx, &mcp.LoggingMessageParams{Level: req.Params.Level, Logger: logger, Data: req.Params.Data}) //nolint:errcheck // client gone
	}
}

func (b *bsess) onProgress(ctx context.Context, req *mcp.ProgressNotificationClientRequest) {
	key := fmt.Sprint(req.Params.ProgressToken)
	b.a.mu.Lock()
	pt, ok := b.a.ptoks[key]
	b.a.mu.Unlock()
	if !ok {
		b.a.logf("late progress: backend token %s", key)
		return
	}
	pt.ss.NotifyProgress(ctx, &mcp.ProgressNotificationParams{ProgressToken: pt.tok, Progress: req.Params.Progress, Total: req.Params.Total, Message: req.Params.Message}) //nolint:errcheck // client gone
}

func (b *bsess) onUpdated(ctx context.Context, req *mcp.ResourceUpdatedNotificationRequest) {
	p := prefixOf(b.spec.Name) + req.Params.URI
	b.a.logf("backend %s: resources/updated %s", b.label(), req.Params.URI)
	for _, f := range b.targets() {
		f.srv.ResourceUpdated(ctx, &mcp.ResourceUpdatedNotificationParams{URI: p}) //nolint:errcheck // client gone
	}
}

func (b *bsess) applyLevel(level mcp.LoggingLevel) {
	cs := b.session()
	if cs == nil || cs.InitializeResult().Capabilities.Logging == nil {
		return // a server without the logging capability answers "Method not found"
	}
	err := cs.SetLoggingLevel(b.a.ctx, &mcp.SetLoggingLevelParams{Level: level})
	b.a.logf("setLevel: %s level=%s err=%v", b.label(), level, err)
}

// --- items on the front servers.

func (b *bsess) registerFront(f *front) {
	b.mu.Lock()
	b.fronts[f] = true
	up := b.st == "up"
	b.mu.Unlock()
	if up {
		b.registerInto(f)
	}
}

func (b *bsess) forgetFront(f *front) {
	b.mu.Lock()
	delete(b.fronts, f)
	delete(b.regs, f)
	delete(b.inflight, f)
	b.mu.Unlock()
}

func (b *bsess) frontList() []*front {
	b.mu.Lock()
	defer b.mu.Unlock()
	var out []*front
	for f := range b.fronts {
		out = append(out, f)
	}
	return out
}

func (b *bsess) registerAll() {
	for _, f := range b.frontList() {
		if !f.isClosed() {
			b.registerInto(f)
		}
	}
}

func (b *bsess) unregisterAll() {
	for _, f := range b.frontList() {
		b.unregisterFrom(f)
	}
}

func (b *bsess) refresh(kind string) {
	b.a.logf("list_changed from %s: %s", b.label(), kind)
	go func() {
		for _, f := range b.frontList() {
			if b.State() != "up" || f.isClosed() {
				return
			}
			b.mu.Lock()
			old := b.regs[f]
			b.mu.Unlock()
			b.registerInto(f) // replaces same names: no window where items are missing
			b.mu.Lock()
			cur := b.regs[f]
			b.mu.Unlock()
			if old != nil && cur != nil {
				f.srv.RemoveTools(missing(old.tools, cur.tools)...)
				f.srv.RemovePrompts(missing(old.prompts, cur.prompts)...)
				f.srv.RemoveResources(missing(old.resources, cur.resources)...)
				f.srv.RemoveResourceTemplates(missing(old.templates, cur.templates)...)
			}
		}
	}()
}

func (b *bsess) unregisterFrom(f *front) {
	b.mu.Lock()
	r := b.regs[f]
	delete(b.regs, f)
	b.mu.Unlock()
	if r == nil {
		return
	}
	if len(r.tools) > 0 {
		f.srv.RemoveTools(r.tools...)
	}
	if len(r.prompts) > 0 {
		f.srv.RemovePrompts(r.prompts...)
	}
	if len(r.resources) > 0 {
		f.srv.RemoveResources(r.resources...)
	}
	if len(r.templates) > 0 {
		f.srv.RemoveResourceTemplates(r.templates...)
	}
}

func (b *bsess) registerInto(f *front) {
	b.mu.Lock()
	cs := b.cs
	b.mu.Unlock()
	if cs == nil {
		return
	}
	ctx := b.a.ctx
	name := b.spec.Name
	init := cs.InitializeResult()
	r := &regNames{}
	if init.Capabilities.Tools != nil {
		for cursor := "-"; cursor != ""; {
			if cursor == "-" {
				cursor = ""
			}
			c, cancel := context.WithTimeout(ctx, 20*time.Second)
			out, err := cs.ListTools(c, &mcp.ListToolsParams{Cursor: cursor})
			cancel()
			if err != nil {
				b.a.logf("list tools %s: %v", b.label(), err)
				break
			}
			for _, t := range out.Tools {
				nt := *t
				nt.Name = name + "_" + t.Name
				f.srv.AddTool(&nt, b.forwardTool(f, t.Name))
				r.tools = append(r.tools, nt.Name)
			}
			cursor = out.NextCursor
		}
	}
	if init.Capabilities.Prompts != nil {
		for cursor := "-"; cursor != ""; {
			if cursor == "-" {
				cursor = ""
			}
			c, cancel := context.WithTimeout(ctx, 20*time.Second)
			out, err := cs.ListPrompts(c, &mcp.ListPromptsParams{Cursor: cursor})
			cancel()
			if err != nil {
				b.a.logf("list prompts %s: %v", b.label(), err)
				break
			}
			for _, p := range out.Prompts {
				np := *p
				np.Name = name + "_" + p.Name
				f.srv.AddPrompt(&np, b.forwardPrompt(p.Name))
				r.prompts = append(r.prompts, np.Name)
			}
			cursor = out.NextCursor
		}
	}
	if init.Capabilities.Resources != nil {
		for cursor := "-"; cursor != ""; {
			if cursor == "-" {
				cursor = ""
			}
			out, err := cs.ListResources(ctx, &mcp.ListResourcesParams{Cursor: cursor})
			if err != nil {
				b.a.logf("list resources %s: %v", b.label(), err)
				break
			}
			for _, x := range out.Resources {
				nr := *x
				nr.URI = prefixOf(name) + x.URI
				f.srv.AddResource(&nr, b.read())
				r.resources = append(r.resources, nr.URI)
			}
			cursor = out.NextCursor
		}
		for cursor := "-"; cursor != ""; {
			if cursor == "-" {
				cursor = ""
			}
			out, err := cs.ListResourceTemplates(ctx, &mcp.ListResourceTemplatesParams{Cursor: cursor})
			if err != nil {
				b.a.logf("list templates %s: %v", b.label(), err)
				break
			}
			for _, x := range out.ResourceTemplates {
				nt := *x
				nt.URITemplate = prefixOf(name) + x.URITemplate
				f.srv.AddResourceTemplate(&nt, b.read())
				r.templates = append(r.templates, nt.URITemplate)
			}
			cursor = out.NextCursor
		}
	}
	b.mu.Lock()
	b.regs[f] = r
	b.mu.Unlock()
	b.a.logf("registered: %s front=%s tools=%d prompts=%d resources=%d templates=%d", b.label(), f.id, len(r.tools), len(r.prompts), len(r.resources), len(r.templates))
}

// enter marks a call of client f in progress. For a shared server, a request of the server goes to this client.
func (b *bsess) enter(f *front) func() {
	b.mu.Lock()
	b.inflight[f]++
	b.mu.Unlock()
	return func() {
		b.mu.Lock()
		b.inflight[f]--
		b.mu.Unlock()
	}
}

func (b *bsess) forwardTool(f *front, orig string) mcp.ToolHandler {
	return func(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		cs := b.session()
		name := b.spec.Name
		if cs == nil {
			return toolError("server %s is not available", name), nil
		}
		defer b.enter(f)()
		params := &mcp.CallToolParams{Name: orig}
		if len(req.Params.Arguments) > 0 {
			params.Arguments = json.RawMessage(req.Params.Arguments)
		}
		if tok := req.Params.GetProgressToken(); tok != nil {
			bt := b.a.newPT(req.Session, tok)
			params.SetProgressToken(bt)
			b.a.logf("progress: front=%s token %v -> backend token %s", f.id, tok, bt)
			defer func() { time.AfterFunc(2*time.Second, func() { b.a.dropPT(bt) }) }() // the last progress can arrive after the result
		}
		ctx, cancel := context.WithTimeout(ctx, b.a.opt.Limits.Call)
		defer cancel()
		res, err := cs.CallTool(ctx, params)
		if err != nil {
			if ctx.Err() == context.Canceled {
				b.a.logf("backend call cancelled: server=%s tool=%s front=%s", name, orig, f.id)
			}
			return toolError("server %s: %v", name, err), nil
		}
		if b.a.tooBig(res) {
			return toolError("server %s: the answer is over the limit of %d bytes", name, b.a.opt.Limits.Result), nil
		}
		return res, nil
	}
}

func (a *Aggregator) newPT(ss *mcp.ServerSession, tok any) string {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.ptN++
	k := fmt.Sprintf("lb-af-pt-%d", a.ptN)
	a.ptoks[k] = ptok{ss: ss, tok: tok}
	return k
}

func (a *Aggregator) dropPT(k string) {
	a.mu.Lock()
	delete(a.ptoks, k)
	a.mu.Unlock()
}

func (b *bsess) forwardPrompt(orig string) mcp.PromptHandler {
	return func(ctx context.Context, req *mcp.GetPromptRequest) (*mcp.GetPromptResult, error) {
		cs := b.session()
		if cs == nil {
			return nil, fmt.Errorf("server %s is not available", b.spec.Name)
		}
		ctx, cancel := context.WithTimeout(ctx, b.a.opt.Limits.Call)
		defer cancel()
		res, err := cs.GetPrompt(ctx, &mcp.GetPromptParams{Name: orig, Arguments: req.Params.Arguments})
		if err != nil {
			return nil, fmt.Errorf("server %s: %w", b.spec.Name, err)
		}
		if b.a.tooBig(res) {
			return nil, fmt.Errorf("server %s: the answer is over the limit of %d bytes", b.spec.Name, b.a.opt.Limits.Result)
		}
		return res, nil
	}
}

func (b *bsess) read() mcp.ResourceHandler {
	return func(ctx context.Context, req *mcp.ReadResourceRequest) (*mcp.ReadResourceResult, error) {
		cs := b.session()
		name := b.spec.Name
		if cs == nil {
			return nil, fmt.Errorf("server %s is not available", name)
		}
		ctx, cancel := context.WithTimeout(ctx, b.a.opt.Limits.Call)
		defer cancel()
		res, err := cs.ReadResource(ctx, &mcp.ReadResourceParams{URI: strings.TrimPrefix(req.Params.URI, prefixOf(name))})
		if err != nil {
			return nil, fmt.Errorf("server %s: %w", name, err)
		}
		if b.a.tooBig(res) {
			return nil, fmt.Errorf("server %s: the answer is over the limit of %d bytes", name, b.a.opt.Limits.Result)
		}
		for _, c := range res.Contents {
			c.URI = prefixOf(name) + c.URI
		}
		return res, nil
	}
}

// missing returns the names of old that are not in cur.
func missing(old, cur []string) []string {
	in := map[string]bool{}
	for _, n := range cur {
		in[n] = true
	}
	var out []string
	for _, n := range old {
		if !in[n] {
			out = append(out, n)
		}
	}
	return out
}

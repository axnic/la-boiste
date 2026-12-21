package mcp

import (
	"context"
	"fmt"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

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

package mcp

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// enter marks a call of client f in progress and returns the function that
// ends it. For a shared server, a request of the server goes to the client
// with a call in progress.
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
			params.Arguments = req.Params.Arguments
		}

		if tok := req.Params.GetProgressToken(); tok != nil {
			bt := b.a.newPT(req.Session, tok)
			params.SetProgressToken(bt)
			b.log.Info("progress", "front", f.id, "token", tok, "backend_token", bt)

			defer func() { time.AfterFunc(2*time.Second, func() { b.a.dropPT(bt) }) }() // the last progress can arrive after the result
		}

		ctx, cancel := context.WithTimeout(ctx, b.a.opt.Limits.Call)
		defer cancel()

		inject(ctx, params)

		res, err := cs.CallTool(ctx, params)
		if err != nil {
			if errors.Is(ctx.Err(), context.Canceled) {
				b.log.Info("backend call cancelled", "tool", orig, "front", f.id)
			}

			return toolError("server %s: %v", name, err), nil
		}

		if b.a.tooBig(res) {
			return toolError("server %s: the answer is over the limit of %d bytes", name, b.a.opt.Limits.Result), nil
		}

		return res, nil
	}
}

func (b *bsess) forwardPrompt(orig string) mcp.PromptHandler {
	return func(ctx context.Context, req *mcp.GetPromptRequest) (*mcp.GetPromptResult, error) {
		cs := b.session()
		if cs == nil {
			return nil, fmt.Errorf("server %s is not available", b.spec.Name)
		}

		ctx, cancel := context.WithTimeout(ctx, b.a.opt.Limits.Call)
		defer cancel()

		params := &mcp.GetPromptParams{Name: orig, Arguments: req.Params.Arguments}
		inject(ctx, params)

		res, err := cs.GetPrompt(ctx, params)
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

		params := &mcp.ReadResourceParams{URI: strings.TrimPrefix(req.Params.URI, prefixOf(name))}
		inject(ctx, params)

		res, err := cs.ReadResource(ctx, params)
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

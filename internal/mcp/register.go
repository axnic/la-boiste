package mcp

import (
	"context"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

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

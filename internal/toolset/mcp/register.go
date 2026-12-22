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
	b.log.Info("list_changed", "kind", kind)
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

// registerInto adds the items of the backend session to front f, with the
// server name in front of each name, and keeps their names.
func (b *bsess) registerInto(f *front) {
	b.mu.Lock()
	cs := b.cs
	b.mu.Unlock()

	if cs == nil {
		return
	}

	caps := cs.InitializeResult().Capabilities

	r := &regNames{}
	if caps.Tools != nil {
		r.tools = b.addTools(cs, f)
	}

	if caps.Prompts != nil {
		r.prompts = b.addPrompts(cs, f)
	}

	if caps.Resources != nil {
		r.resources = b.addResources(cs, f)
		r.templates = b.addTemplates(cs, f)
	}

	b.mu.Lock()
	b.regs[f] = r
	b.mu.Unlock()
	b.log.Info("registered", "front", f.id, "tools", len(r.tools), "prompts", len(r.prompts), "resources", len(r.resources), "templates", len(r.templates))
}

// listTimeout bounds the listing of the tools and of the prompts of a server.
const listTimeout = 20 * time.Second

// addTools adds the tools of cs to f as "<server>_<tool>" and returns their names.
func (b *bsess) addTools(cs *mcp.ClientSession, f *front) []string {
	ctx, cancel := context.WithTimeout(b.a.ctx, listTimeout)
	defer cancel()

	var names []string

	for t, err := range cs.Tools(ctx, nil) {
		if err != nil {
			b.log.Info("list tools", "err", err)

			break
		}

		nt := *t
		nt.Name = b.spec.Name + "_" + t.Name
		f.srv.AddTool(&nt, b.forwardTool(f, t.Name))
		names = append(names, nt.Name)
	}

	return names
}

// addPrompts adds the prompts of cs to f as "<server>_<prompt>" and returns
// their names.
func (b *bsess) addPrompts(cs *mcp.ClientSession, f *front) []string {
	ctx, cancel := context.WithTimeout(b.a.ctx, listTimeout)
	defer cancel()

	var names []string

	for p, err := range cs.Prompts(ctx, nil) {
		if err != nil {
			b.log.Info("list prompts", "err", err)

			break
		}

		np := *p
		np.Name = b.spec.Name + "_" + p.Name
		f.srv.AddPrompt(&np, b.forwardPrompt(p.Name))
		names = append(names, np.Name)
	}

	return names
}

// addResources adds the resources of cs to f under the URI prefix of the
// server and returns their URIs.
func (b *bsess) addResources(cs *mcp.ClientSession, f *front) []string {
	var uris []string

	for x, err := range cs.Resources(b.a.ctx, nil) {
		if err != nil {
			b.log.Info("list resources", "err", err)

			break
		}

		nr := *x
		nr.URI = prefixOf(b.spec.Name) + x.URI
		f.srv.AddResource(&nr, b.read())
		uris = append(uris, nr.URI)
	}

	return uris
}

// addTemplates adds the resource templates of cs to f under the URI prefix of
// the server and returns their URI templates.
func (b *bsess) addTemplates(cs *mcp.ClientSession, f *front) []string {
	var templates []string

	for x, err := range cs.ResourceTemplates(b.a.ctx, nil) {
		if err != nil {
			b.log.Info("list templates", "err", err)

			break
		}

		nt := *x
		nt.URITemplate = prefixOf(b.spec.Name) + x.URITemplate
		f.srv.AddResourceTemplate(&nt, b.read())
		templates = append(templates, nt.URITemplate)
	}

	return templates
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

package aggregator

import (
	"context"
	"fmt"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// Scheme is the start of every resource URI of the aggregator.
const Scheme = "boiste://"

func prefixOf(server string) string { return Scheme + server + "/" }

// serverOf returns the server of a prefixed URI, "" if there is none.
func serverOf(uri string) string {
	rest, ok := strings.CutPrefix(uri, Scheme)
	if !ok {
		return ""
	}
	server, _, _ := strings.Cut(rest, "/")
	return server
}

// strip returns the original URI of a prefixed URI.
func strip(server, uri string) string { return strings.TrimPrefix(uri, prefixOf(server)) }

// registerResources lists the resources and the templates of a backend that
// declares the capability, and adds them to the front with the prefix.
func (a *Aggregator) registerResources(s *state, cs *mcp.ClientSession) error {
	r := cs.InitializeResult()
	if r == nil || r.Capabilities == nil || r.Capabilities.Resources == nil {
		return nil
	}
	name := s.b.Name()
	var res, tpl []string
	var cursor string
	for {
		out, err := cs.ListResources(a.ctx, &mcp.ListResourcesParams{Cursor: cursor})
		if err != nil {
			return fmt.Errorf("list resources: %w", err)
		}
		for _, x := range out.Resources {
			nr := *x
			nr.URI = prefixOf(name) + x.URI
			a.srv.AddResource(&nr, a.read(s))
			res = append(res, nr.URI)
		}
		if cursor = out.NextCursor; cursor == "" {
			break
		}
	}
	for {
		out, err := cs.ListResourceTemplates(a.ctx, &mcp.ListResourceTemplatesParams{Cursor: cursor})
		if err != nil {
			return fmt.Errorf("list resource templates: %w", err)
		}
		for _, x := range out.ResourceTemplates {
			nt := *x
			nt.URITemplate = prefixOf(name) + x.URITemplate
			a.srv.AddResourceTemplate(&nt, a.read(s))
			tpl = append(tpl, nt.URITemplate)
		}
		if cursor = out.NextCursor; cursor == "" {
			break
		}
	}
	s.mu.Lock()
	s.resources, s.templates = res, tpl
	s.mu.Unlock()
	return nil
}

// read is the handler of a resource or a template: it reads the original URI
// on the backend and puts the prefixed URI back in the answer.
func (a *Aggregator) read(s *state) mcp.ResourceHandler {
	return func(ctx context.Context, req *mcp.ReadResourceRequest) (*mcp.ReadResourceResult, error) {
		s.mu.Lock()
		cs := s.cs
		s.mu.Unlock()
		name := s.b.Name()
		if cs == nil {
			return nil, fmt.Errorf("server %s is not available", name)
		}
		ctx, cancel := context.WithTimeout(ctx, CallLimit)
		defer cancel()
		res, err := cs.ReadResource(ctx, &mcp.ReadResourceParams{URI: strip(name, req.Params.URI)})
		if err != nil {
			return nil, fmt.Errorf("server %s: %w", name, err)
		}
		for _, c := range res.Contents {
			c.URI = prefixOf(name) + c.URI
		}
		return res, nil
	}
}

// subscribe forwards the first subscription of a URI to its backend.
func (a *Aggregator) subscribe(ctx context.Context, req *mcp.SubscribeRequest) error {
	uri := req.Params.URI
	server := serverOf(uri)
	s, ok := a.by[server]
	if !ok {
		return fmt.Errorf("no server for %s", uri)
	}
	s.mu.Lock()
	cs := s.cs
	s.mu.Unlock()
	if cs == nil {
		return fmt.Errorf("server %s is not available", server)
	}
	a.subMu.Lock()
	first := a.subs[uri] == 0
	a.subs[uri]++
	n := a.subs[uri]
	a.subMu.Unlock()
	a.log("subscribe %s: %d subscriber(s)", uri, n)
	if first {
		if err := cs.Subscribe(ctx, &mcp.SubscribeParams{URI: strip(server, uri)}); err != nil {
			a.subMu.Lock()
			a.subs[uri]--
			a.subMu.Unlock()
			return fmt.Errorf("server %s: %w", server, err)
		}
		a.log("subscribe %s: backend subscribed to %s", uri, strip(server, uri))
	}
	return nil
}

func (a *Aggregator) unsubscribe(ctx context.Context, req *mcp.UnsubscribeRequest) error {
	uri := req.Params.URI
	server := serverOf(uri)
	s, ok := a.by[server]
	if !ok {
		return fmt.Errorf("no server for %s", uri)
	}
	a.subMu.Lock()
	if a.subs[uri] > 0 {
		a.subs[uri]--
	}
	last := a.subs[uri] == 0
	a.subMu.Unlock()
	s.mu.Lock()
	cs := s.cs
	s.mu.Unlock()
	if last && cs != nil {
		return cs.Unsubscribe(ctx, &mcp.UnsubscribeParams{URI: strip(server, uri)})
	}
	return nil
}

// updated turns an update of a backend into an update of the prefixed URI.
// The SDK sends it to the sessions that subscribed to this URI.
func (a *Aggregator) updated(server, uri string) {
	p := prefixOf(server) + uri
	a.log("backend %s: resources/updated %s", server, uri)
	if err := a.srv.ResourceUpdated(a.ctx, &mcp.ResourceUpdatedNotificationParams{URI: p}); err != nil {
		a.log("resources/updated %s: %v", p, err)
	}
}

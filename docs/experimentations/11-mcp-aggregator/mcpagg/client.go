package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// client stands for the agent: one MCP client with one long session.
type client struct {
	cs *mcp.ClientSession
	mu sync.Mutex
	// changes are the times of the tools list_changed notifications.
	changes []time.Time
	// resChanges are the times of the resources list_changed notifications.
	resChanges []time.Time
	// updates are the resources/updated notifications.
	updates []update
}

type update struct {
	at  time.Time
	uri string
}

func connect(ctx context.Context, t mcp.Transport) (*client, error) {
	c := &client{}
	mc := mcp.NewClient(&mcp.Implementation{Name: "mcpagg-test", Version: "0"}, &mcp.ClientOptions{
		ToolListChangedHandler: func(context.Context, *mcp.ToolListChangedRequest) {
			c.mu.Lock()
			c.changes = append(c.changes, time.Now())
			c.mu.Unlock()
		},
		ResourceListChangedHandler: func(context.Context, *mcp.ResourceListChangedRequest) {
			c.mu.Lock()
			c.resChanges = append(c.resChanges, time.Now())
			c.mu.Unlock()
		},
		ResourceUpdatedHandler: func(_ context.Context, r *mcp.ResourceUpdatedNotificationRequest) {
			c.mu.Lock()
			c.updates = append(c.updates, update{time.Now(), r.Params.URI})
			c.mu.Unlock()
		},
	})
	cs, err := mc.Connect(ctx, t, nil)
	if err != nil {
		return nil, err
	}
	c.cs = cs
	return c, nil
}

func connectURL(ctx context.Context, url string) (*client, error) {
	return connect(ctx, &mcp.StreamableClientTransport{Endpoint: url, HTTPClient: &http.Client{}})
}

// waitChange waits up to d for a notification after t.
func (c *client) waitChange(t time.Time, d time.Duration) (time.Time, bool) {
	end := time.Now().Add(d)
	for {
		if x, ok := c.changeAfter(t); ok {
			return x, true
		}
		if time.Now().After(end) {
			return time.Time{}, false
		}
		time.Sleep(50 * time.Millisecond)
	}
}

// changeAfter returns the first notification after t.
func (c *client) changeAfter(t time.Time) (time.Time, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	for _, x := range c.changes {
		if x.After(t) {
			return x, true
		}
	}
	return time.Time{}, false
}

func (c *client) tools(ctx context.Context) ([]string, error) {
	var names []string
	cursor := ""
	for {
		res, err := c.cs.ListTools(ctx, &mcp.ListToolsParams{Cursor: cursor})
		if err != nil {
			return nil, err
		}
		for _, t := range res.Tools {
			names = append(names, t.Name)
		}
		if cursor = res.NextCursor; cursor == "" {
			slices.Sort(names)
			return names, nil
		}
	}
}

func withPrefix(names []string, p string) []string {
	var out []string
	for _, n := range names {
		if strings.HasPrefix(n, p) {
			out = append(out, n)
		}
	}
	return out
}

// call calls one tool. text is the text of the result, isErr the tool error flag.
// A protocol error is the returned error.
func (c *client) call(ctx context.Context, name string, args map[string]any) (text string, isErr bool, err error) {
	res, err := c.cs.CallTool(ctx, &mcp.CallToolParams{Name: name, Arguments: args})
	if err != nil {
		return "", false, err
	}
	var b strings.Builder
	for _, x := range res.Content {
		if t, ok := x.(*mcp.TextContent); ok {
			b.WriteString(t.Text)
		} else {
			j, _ := json.Marshal(x)
			b.Write(j)
		}
	}
	return b.String(), res.IsError, nil
}

func (c *client) id() string { return c.cs.ID() }

func (c *client) String() string { return fmt.Sprintf("session %s", c.id()) }

// waitResChange waits up to d for a resources list_changed after t.
func (c *client) waitResChange(t time.Time, d time.Duration) (time.Time, bool) {
	end := time.Now().Add(d)
	for {
		c.mu.Lock()
		for _, x := range c.resChanges {
			if x.After(t) {
				c.mu.Unlock()
				return x, true
			}
		}
		c.mu.Unlock()
		if time.Now().After(end) {
			return time.Time{}, false
		}
		time.Sleep(50 * time.Millisecond)
	}
}

// updatesAfter returns the resources/updated received after t.
func (c *client) updatesAfter(t time.Time) []update {
	c.mu.Lock()
	defer c.mu.Unlock()
	var out []update
	for _, u := range c.updates {
		if u.at.After(t) {
			out = append(out, u)
		}
	}
	return out
}

// resources reads all pages of resources/list and resources/templates/list.
func (c *client) resources(ctx context.Context) (res, tpl []string, err error) {
	cursor := ""
	for {
		out, err := c.cs.ListResources(ctx, &mcp.ListResourcesParams{Cursor: cursor})
		if err != nil {
			return nil, nil, err
		}
		for _, r := range out.Resources {
			res = append(res, r.URI)
		}
		if cursor = out.NextCursor; cursor == "" {
			break
		}
	}
	for {
		out, err := c.cs.ListResourceTemplates(ctx, &mcp.ListResourceTemplatesParams{Cursor: cursor})
		if err != nil {
			return nil, nil, err
		}
		for _, r := range out.ResourceTemplates {
			tpl = append(tpl, r.URITemplate)
		}
		if cursor = out.NextCursor; cursor == "" {
			break
		}
	}
	slices.Sort(res)
	slices.Sort(tpl)
	return res, tpl, nil
}

// read reads one resource. text joins the text of the items, uris are their URIs.
func (c *client) read(ctx context.Context, uri string) (text string, uris []string, err error) {
	r, err := c.cs.ReadResource(ctx, &mcp.ReadResourceParams{URI: uri})
	if err != nil {
		return "", nil, err
	}
	var b strings.Builder
	for _, x := range r.Contents {
		b.WriteString(x.Text)
		uris = append(uris, x.URI)
	}
	return b.String(), uris, nil
}

func (c *client) protocol() string { return c.cs.InitializeResult().ProtocolVersion }

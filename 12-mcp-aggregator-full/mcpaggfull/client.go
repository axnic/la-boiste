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

// event is one notification or request that a client got.
type event struct {
	at     time.Time
	kind   string // tools_changed, prompts_changed, resources_changed, updated, log, progress, sampling, elicitation, roots
	a, b   string
	n, tot float64
}

// client stands for one agent. A client with capabilities answers sampling,
// roots and elicitation. A client without declares nothing.
type client struct {
	name string
	cs   *mcp.ClientSession
	mc   *mcp.Client

	mu     sync.Mutex
	events []event
}

const (
	rootA      = "file:///lb-af/root-a"
	rootA2     = "file:///lb-af/root-a2"
	sampleText = "lb-af-sample-"
	nameAnswer = "lb-af-name-"
)

var answerHex = randHex(4)

func (c *client) add(e event) {
	e.at = time.Now()
	c.mu.Lock()
	c.events = append(c.events, e)
	c.mu.Unlock()
}

// connect opens a session. endpoint is a URL. protocol "" lets the SDK choose.
func connect(ctx context.Context, name, endpoint string, withCaps bool, protocol string) (*client, error) {
	c := &client{name: name}
	opts := &mcp.ClientOptions{
		ToolListChangedHandler:     func(context.Context, *mcp.ToolListChangedRequest) { c.add(event{kind: "tools_changed"}) },
		PromptListChangedHandler:   func(context.Context, *mcp.PromptListChangedRequest) { c.add(event{kind: "prompts_changed"}) },
		ResourceListChangedHandler: func(context.Context, *mcp.ResourceListChangedRequest) { c.add(event{kind: "resources_changed"}) },
		ResourceUpdatedHandler: func(_ context.Context, r *mcp.ResourceUpdatedNotificationRequest) {
			c.add(event{kind: "updated", a: r.Params.URI})
		},
		LoggingMessageHandler: func(_ context.Context, r *mcp.LoggingMessageRequest) {
			c.add(event{kind: "log", a: string(r.Params.Level), b: r.Params.Logger + "|" + fmt.Sprint(r.Params.Data)})
		},
		ProgressNotificationHandler: func(_ context.Context, r *mcp.ProgressNotificationClientRequest) {
			c.add(event{kind: "progress", a: fmt.Sprint(r.Params.ProgressToken), n: r.Params.Progress, tot: r.Params.Total})
		},
	}
	if withCaps {
		opts.CreateMessageHandler = func(_ context.Context, r *mcp.CreateMessageRequest) (*mcp.CreateMessageResult, error) {
			text := ""
			if len(r.Params.Messages) > 0 {
				if t, ok := r.Params.Messages[0].Content.(*mcp.TextContent); ok {
					text = t.Text
				}
			}
			c.add(event{kind: "sampling", a: text})
			return &mcp.CreateMessageResult{Role: "assistant", Model: "lb-af-model", Content: &mcp.TextContent{Text: sampleText + answerHex}}, nil
		}
		opts.ElicitationHandler = func(_ context.Context, r *mcp.ElicitRequest) (*mcp.ElicitResult, error) {
			j, _ := json.Marshal(r.Params.RequestedSchema)
			c.add(event{kind: "elicitation", a: string(j)})
			return &mcp.ElicitResult{Action: "accept", Content: map[string]any{"name": nameAnswer + answerHex}}, nil
		}
	} else {
		opts.Capabilities = &mcp.ClientCapabilities{}
	}
	c.mc = mcp.NewClient(&mcp.Implementation{Name: "mcpaggfull-" + name, Version: "0"}, opts)
	if withCaps {
		c.mc.AddRoots(&mcp.Root{URI: rootA, Name: "root-a"})
		c.mc.AddReceivingMiddleware(func(next mcp.MethodHandler) mcp.MethodHandler {
			return func(ctx context.Context, method string, req mcp.Request) (mcp.Result, error) {
				if method == "roots/list" {
					c.add(event{kind: "roots"})
				}
				return next(ctx, method, req)
			}
		})
	}
	cs, err := c.mc.Connect(ctx, &mcp.StreamableClientTransport{Endpoint: endpoint, HTTPClient: &http.Client{}}, &mcp.ClientSessionOptions{ProtocolVersion: protocol})
	if err != nil {
		return nil, err
	}
	c.cs = cs
	return c, nil
}

func (c *client) id() string       { return c.cs.ID() }
func (c *client) protocol() string { return c.cs.InitializeResult().ProtocolVersion }
func (c *client) close()           { c.cs.Close() }

// mark is the number of events so far: use it with since.
func (c *client) mark() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return len(c.events)
}

func (c *client) since(mark int, kind string) []event {
	c.mu.Lock()
	defer c.mu.Unlock()
	var out []event
	for _, e := range c.events[mark:] {
		if e.kind == kind {
			out = append(out, e)
		}
	}
	return out
}

func (c *client) tools(ctx context.Context) ([]string, error) {
	var out []string
	for cur := ""; ; {
		r, err := c.cs.ListTools(ctx, &mcp.ListToolsParams{Cursor: cur})
		if err != nil {
			return nil, err
		}
		for _, t := range r.Tools {
			out = append(out, t.Name)
		}
		if cur = r.NextCursor; cur == "" {
			slices.Sort(out)
			return out, nil
		}
	}
}

func (c *client) prompts(ctx context.Context) ([]*mcp.Prompt, error) {
	var out []*mcp.Prompt
	for cur := ""; ; {
		r, err := c.cs.ListPrompts(ctx, &mcp.ListPromptsParams{Cursor: cur})
		if err != nil {
			return nil, err
		}
		out = append(out, r.Prompts...)
		if cur = r.NextCursor; cur == "" {
			slices.SortFunc(out, func(a, b *mcp.Prompt) int { return strings.Compare(a.Name, b.Name) })
			return out, nil
		}
	}
}

func promptNames(l []*mcp.Prompt) []string {
	var o []string
	for _, p := range l {
		o = append(o, p.Name)
	}
	return o
}

func (c *client) resources(ctx context.Context) (res, tpl []string, err error) {
	for cur := ""; ; {
		r, err := c.cs.ListResources(ctx, &mcp.ListResourcesParams{Cursor: cur})
		if err != nil {
			return nil, nil, err
		}
		for _, x := range r.Resources {
			res = append(res, x.URI)
		}
		if cur = r.NextCursor; cur == "" {
			break
		}
	}
	for cur := ""; ; {
		r, err := c.cs.ListResourceTemplates(ctx, &mcp.ListResourceTemplatesParams{Cursor: cur})
		if err != nil {
			return nil, nil, err
		}
		for _, x := range r.ResourceTemplates {
			tpl = append(tpl, x.URITemplate)
		}
		if cur = r.NextCursor; cur == "" {
			break
		}
	}
	slices.Sort(res)
	slices.Sort(tpl)
	return res, tpl, nil
}

func (c *client) read(ctx context.Context, uri string) (string, []string, error) {
	r, err := c.cs.ReadResource(ctx, &mcp.ReadResourceParams{URI: uri})
	if err != nil {
		return "", nil, err
	}
	var b strings.Builder
	var uris []string
	for _, x := range r.Contents {
		b.WriteString(x.Text)
		uris = append(uris, x.URI)
	}
	return b.String(), uris, nil
}

// call calls a tool. A protocol error is err. A tool error has isErr set.
func (c *client) call(ctx context.Context, name string, args map[string]any) (text string, isErr bool, err error) {
	return c.callP(ctx, &mcp.CallToolParams{Name: name, Arguments: args})
}

func (c *client) callP(ctx context.Context, p *mcp.CallToolParams) (string, bool, error) {
	r, err := c.cs.CallTool(ctx, p)
	if err != nil {
		return "", false, err
	}
	var b strings.Builder
	for _, x := range r.Content {
		if t, ok := x.(*mcp.TextContent); ok {
			b.WriteString(t.Text)
		}
	}
	return b.String(), r.IsError, nil
}

func (c *client) prompt(ctx context.Context, name string, args map[string]string) (string, error) {
	r, err := c.cs.GetPrompt(ctx, &mcp.GetPromptParams{Name: name, Arguments: args})
	if err != nil {
		return "", err
	}
	var b strings.Builder
	for _, m := range r.Messages {
		if t, ok := m.Content.(*mcp.TextContent); ok {
			b.WriteString(t.Text)
		}
	}
	return b.String(), nil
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

func stripPrefix(names []string, p string) []string {
	var out []string
	for _, n := range withPrefix(names, p) {
		out = append(out, strings.TrimPrefix(n, p))
	}
	slices.Sort(out)
	return out
}

// waitFor checks cond every 200 ms until timeout.
func waitFor(timeout time.Duration, cond func() bool) bool {
	end := time.Now().Add(timeout)
	for {
		if cond() {
			return true
		}
		if time.Now().After(end) {
			return false
		}
		time.Sleep(200 * time.Millisecond)
	}
}

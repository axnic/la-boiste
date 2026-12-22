package mcp

import (
	"context"
	"io"
	"log/slog"
	"net"
	"net/http"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"la-boiste/internal/runtime/state"
)

// --- Fake backends: MCP servers in the test process, no VM.

type fakeProc struct {
	cancel context.CancelFunc
	done   chan struct{}
}

func (p *fakeProc) PID() uint32           { return 1 }
func (p *fakeProc) Kill()                 { p.cancel() }
func (p *fakeProc) Done() <-chan struct{} { return p.done }

type fakeRunner struct {
	name string
	addr string // HTTP: where the fake listens

	mu     sync.Mutex
	procs  []*fakeProc
	starts int
}

func (r *fakeRunner) build() *mcp.Server {
	s := mcp.NewServer(&mcp.Implementation{Name: r.name, Version: "0"}, &mcp.ServerOptions{
		Capabilities: &mcp.ServerCapabilities{
			Tools:   &mcp.ToolCapabilities{ListChanged: true},
			Prompts: &mcp.PromptCapabilities{}, Resources: &mcp.ResourceCapabilities{},
		},
	})
	text := func(t string) *mcp.CallToolResult {
		return &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: t}}}
	}
	schema := map[string]any{"type": "object"}
	s.AddTool(&mcp.Tool{Name: "echo", InputSchema: schema}, func(_ context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		return text(r.name + " echo " + string(req.Params.Arguments)), nil
	})
	s.AddTool(&mcp.Tool{Name: "big", InputSchema: schema}, func(context.Context, *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		return text(strings.Repeat("x", 5000)), nil
	})
	s.AddTool(&mcp.Tool{Name: "slow", InputSchema: schema}, func(ctx context.Context, _ *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		select {
		case <-time.After(5 * time.Second):
		case <-ctx.Done():
		}

		return text("late"), nil
	})
	s.AddPrompt(&mcp.Prompt{Name: "hello"}, func(context.Context, *mcp.GetPromptRequest) (*mcp.GetPromptResult, error) {
		return &mcp.GetPromptResult{Messages: []*mcp.PromptMessage{{Role: "user", Content: &mcp.TextContent{Text: "hello from " + r.name}}}}, nil
	})
	s.AddResource(&mcp.Resource{URI: "mem://note", Name: "note"}, func(context.Context, *mcp.ReadResourceRequest) (*mcp.ReadResourceResult, error) {
		return &mcp.ReadResourceResult{Contents: []*mcp.ResourceContents{{URI: "mem://note", Text: "note of " + r.name}}}, nil
	})
	s.AddResourceTemplate(&mcp.ResourceTemplate{URITemplate: "mem://item/{id}", Name: "item"}, func(_ context.Context, req *mcp.ReadResourceRequest) (*mcp.ReadResourceResult, error) {
		return &mcp.ReadResourceResult{Contents: []*mcp.ResourceContents{{URI: req.Params.URI, Text: "item"}}}, nil
	})

	return s
}

func (r *fakeRunner) Start(ctx context.Context, stdio bool, out io.Writer) (Proc, io.WriteCloser, error) {
	r.mu.Lock()
	r.starts++
	r.mu.Unlock()

	ctx, cancel := context.WithCancel(ctx)
	p := &fakeProc{cancel: cancel, done: make(chan struct{})}

	r.mu.Lock()
	r.procs = append(r.procs, p)
	r.mu.Unlock()

	if stdio {
		inR, inW := io.Pipe()

		go func() {
			defer close(p.done)
			defer out.(io.Closer).Close()

			go func() { <-ctx.Done(); inR.Close() }()

			r.build().Run(ctx, &mcp.IOTransport{Reader: inR, Writer: nopCloser{out}}) //nolint:errcheck // ends with the pipe
		}()

		return p, inW, nil
	}

	ln, err := net.Listen("tcp", r.addr)
	if err != nil {
		cancel()

		return nil, nil, err
	}

	srv := &http.Server{Handler: mcp.NewStreamableHTTPHandler(func(*http.Request) *mcp.Server { return r.build() }, nil)}
	go srv.Serve(ln) //nolint:errcheck // closed below
	go func() { <-ctx.Done(); srv.Close(); close(p.done) }()

	return p, nil, nil
}

func (r *fakeRunner) killAll() {
	r.mu.Lock()
	defer r.mu.Unlock()

	for _, p := range r.procs {
		p.Kill()
	}
}

type nopCloser struct{ io.Writer }

func (nopCloser) Close() error { return nil }

// --- Helpers.

func freeAddr(t *testing.T) string {
	t.Helper()

	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()

	return l.Addr().String()
}

type rig struct {
	agg     *Aggregator
	url     string
	clients int // client sessions opened by client()
}

func newRig(t *testing.T, opt Options, servers ...*Server) *rig {
	t.Helper()

	opt.Log = slog.New(slog.NewTextHandler(io.Discard, nil))
	if opt.Backoff[0] == 0 {
		opt.Backoff = [2]time.Duration{100 * time.Millisecond, 400 * time.Millisecond}
	}

	a, err := NewAggregator(opt, servers...)
	if err != nil {
		t.Fatal(err)
	}

	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}

	a.Serve(ln)
	t.Cleanup(a.Close)

	if err := a.WaitUp(0, 10*time.Second); err != nil {
		t.Fatal(err)
	}

	return &rig{agg: a, url: "http://" + ln.Addr().String() + "/mcp"}
}

// client connects an MCP client; changed counts the tools/list_changed.
func (r *rig) client(t *testing.T, changed *chan struct{}) *mcp.ClientSession {
	t.Helper()

	opts := &mcp.ClientOptions{}

	if changed != nil {
		*changed = make(chan struct{}, 64)
		ch := *changed
		opts.ToolListChangedHandler = func(context.Context, *mcp.ToolListChangedRequest) { ch <- struct{}{} }
	}

	cs, err := mcp.NewClient(&mcp.Implementation{Name: "t", Version: "0"}, opts).Connect(context.Background(),
		&mcp.StreamableClientTransport{Endpoint: r.url}, &mcp.ClientSessionOptions{ProtocolVersion: BackendProtocol})
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() { cs.Close() })

	r.clients++
	if err := r.agg.WaitUp(r.clients, 10*time.Second); err != nil {
		t.Fatal(err)
	}

	return cs
}

func toolNames(t *testing.T, cs *mcp.ClientSession) map[string]bool {
	t.Helper()

	out := map[string]bool{}

	for tool, err := range cs.Tools(context.Background(), nil) {
		if err != nil {
			t.Fatal(err)
		}

		out[tool.Name] = true
	}

	return out
}

func waitFor(t *testing.T, what string, ok func() bool) {
	t.Helper()

	for end := time.Now().Add(10 * time.Second); time.Now().Before(end); time.Sleep(50 * time.Millisecond) {
		if ok() {
			return
		}
	}

	t.Fatalf("timeout: %s", what)
}

func callText(t *testing.T, cs *mcp.ClientSession, name string) (string, bool) {
	t.Helper()

	res, err := cs.CallTool(context.Background(), &mcp.CallToolParams{Name: name, Arguments: map[string]any{"a": 1}})
	if err != nil {
		t.Fatal(err)
	}

	return res.Content[0].(*mcp.TextContent).Text, res.IsError
}

// --- Tests.

func TestToolsPromptsResources(t *testing.T) {
	a := &fakeRunner{name: "a"}
	b := &fakeRunner{name: "b", addr: freeAddr(t)}
	r := newRig(t, Options{},
		&Server{Name: "a", Mode: PerClient, Runner: a},
		&Server{Name: "b", Mode: Shared, Runner: b, Endpoint: ""},
	)
	cs := r.client(t, nil)

	names := toolNames(t, cs)
	for _, n := range []string{"a_echo", "b_echo", "a_big"} {
		if !names[n] {
			t.Errorf("tool %s missing: %v", n, names)
		}
	}

	if txt, isErr := callText(t, cs, "a_echo"); isErr || !strings.HasPrefix(txt, "a echo") {
		t.Errorf("call a_echo: %q %v", txt, isErr)
	}

	p, err := cs.GetPrompt(context.Background(), &mcp.GetPromptParams{Name: "b_hello"})
	if err != nil || !strings.Contains(p.Messages[0].Content.(*mcp.TextContent).Text, "from b") {
		t.Errorf("prompt: %v %v", p, err)
	}

	rr, err := cs.ReadResource(context.Background(), &mcp.ReadResourceParams{URI: "boiste://a/mem://note"})
	if err != nil || rr.Contents[0].Text != "note of a" || !strings.HasPrefix(rr.Contents[0].URI, "boiste://a/") {
		t.Errorf("resource: %+v %v", rr, err)
	}

	var tmpl []string

	for x, err := range cs.ResourceTemplates(context.Background(), nil) {
		if err != nil {
			t.Fatal(err)
		}

		tmpl = append(tmpl, x.URITemplate)
	}

	if len(tmpl) != 2 || !strings.HasPrefix(tmpl[0], "boiste://") {
		t.Errorf("templates: %v", tmpl)
	}

	rr, err = cs.ReadResource(context.Background(), &mcp.ReadResourceParams{URI: "boiste://b/mem://item/7"})
	if err != nil || rr.Contents[0].Text != "item" {
		t.Errorf("template read: %+v %v", rr, err)
	}
}

// A dead server: its tools leave, a call names the server, the others work,
// list_changed fires, and the server comes back.
func TestDeadServerComesBack(t *testing.T) {
	a := &fakeRunner{name: "a"}
	h := &fakeRunner{name: "h", addr: freeAddr(t)}
	r := newRig(t, Options{},
		&Server{Name: "a", Mode: PerClient, Runner: a},
		&Server{Name: "h", Mode: Shared, Runner: h, Endpoint: "http://" + h.addr + "/"},
	)

	var changed chan struct{}

	cs := r.client(t, &changed)
	if n := toolNames(t, cs); !n["a_echo"] || !n["h_echo"] {
		t.Fatalf("tools: %v", n)
	}

	drain(changed)

	r.agg.Hold("a")
	a.killAll()
	waitFor(t, "a_echo leaves", func() bool { return !toolNames(t, cs)["a_echo"] })

	select {
	case <-changed:
	case <-time.After(5 * time.Second):
		t.Error("no list_changed after the death")
	}
	// A call to a dead server: a tool error that names it (the SDK keeps the
	// stale tool in the client for a moment, so call by name).
	txt, isErr := callText(t, cs, "a_echo")
	if !isErr || !strings.Contains(txt, "server a") {
		t.Errorf("dead call: %q isErr=%v", txt, isErr)
	}

	if txt, isErr := callText(t, cs, "h_echo"); isErr {
		t.Errorf("other server broken: %q", txt)
	}

	drain(changed)
	r.agg.Release("a")
	waitFor(t, "a_echo comes back", func() bool { return toolNames(t, cs)["a_echo"] })

	select {
	case <-changed:
	case <-time.After(5 * time.Second):
		t.Error("no list_changed after the restart")
	}

	if _, isErr := callText(t, cs, "a_echo"); isErr {
		t.Error("a_echo still fails")
	}

	// The HTTP server dies too.
	r.agg.Hold("h")
	h.killAll()
	waitFor(t, "h_echo leaves", func() bool { return !toolNames(t, cs)["h_echo"] })

	if txt, isErr := callText(t, cs, "h_echo"); !isErr || !strings.Contains(txt, "server h") {
		t.Errorf("dead http call: %q %v", txt, isErr)
	}

	r.agg.Release("h")
	waitFor(t, "h_echo comes back", func() bool { return toolNames(t, cs)["h_echo"] })
}

func drain(c chan struct{}) {
	for {
		select {
		case <-c:
		default:
			return
		}
	}
}

// The restart delay grows: a server that dies at once is started with delays
// of 100 ms, 200 ms, then 400 ms at most.
func TestRestartDelayGrows(t *testing.T) {
	a := &fakeRunner{name: "a"}
	r := newRig(t, Options{}, &Server{Name: "a", Mode: Shared, Runner: a})

	var stamps []time.Time

	for i := 0; i < 4; i++ {
		a.mu.Lock()
		n := a.starts
		a.mu.Unlock()

		stamps = append(stamps, time.Now())

		a.killAll()
		waitFor(t, "restart", func() bool {
			a.mu.Lock()
			defer a.mu.Unlock()

			return a.starts > n
		})
	}

	_ = r

	d1, d3 := stamps[1].Sub(stamps[0]), stamps[3].Sub(stamps[2])
	if d3 < d1+150*time.Millisecond {
		t.Errorf("the delay does not grow: %v then %v", d1, d3)
	}
}

func TestLimits(t *testing.T) {
	a := &fakeRunner{name: "a"}
	r := newRig(t, Options{Limits: Limits{Call: 300 * time.Millisecond, Result: 1000}}, &Server{Name: "a", Mode: PerClient, Runner: a})
	cs := r.client(t, nil)
	waitFor(t, "a_big", func() bool { return toolNames(t, cs)["a_big"] })

	txt, isErr := callText(t, cs, "a_big")
	if !isErr || !strings.Contains(txt, "limit") || !strings.Contains(txt, "server a") {
		t.Errorf("size: %q %v", txt, isErr)
	}

	start := time.Now()

	txt, isErr = callText(t, cs, "a_slow")
	if !isErr || !strings.Contains(txt, "server a") || time.Since(start) > 3*time.Second {
		t.Errorf("time: %q %v after %v", txt, isErr, time.Since(start))
	}

	if _, isErr := callText(t, cs, "a_echo"); isErr {
		t.Error("the server does not answer after a timeout")
	}
}

// perClient: one backend session (one process) for each client session, ended
// with the session.
func TestPerClientSessions(t *testing.T) {
	a := &fakeRunner{name: "a"}
	r := newRig(t, Options{}, &Server{Name: "a", Mode: PerClient, Runner: a})
	c1, c2 := r.client(t, nil), r.client(t, nil)
	toolNames(t, c1)
	toolNames(t, c2)
	waitFor(t, "2 backend sessions", func() bool { return r.agg.BackendCount() == 2 })
	c1.Close()
	waitFor(t, "1 backend session", func() bool { return r.agg.BackendCount() == 1 })
}

// serverOfTool cuts a tool or prompt name at the first "_", so a server name
// with "_" would resolve wrong: NewAggregator rejects it. The configuration
// cannot reach it anyway: #Name in config/schema.cue forbids "_".
func TestNewAggregatorRejectsUnderscore(t *testing.T) {
	if _, err := NewAggregator(Options{}, &Server{Name: "my_srv"}); err == nil || !strings.Contains(err.Error(), "my_srv") {
		t.Errorf("error for a server named my_srv: %v", err)
	}

	if _, err := NewAggregator(Options{Log: slog.New(slog.NewTextHandler(io.Discard, nil))}, &Server{Name: "my-srv"}); err != nil {
		t.Errorf("my-srv: %v", err)
	}
}

// Health: a perClient server is idle until a client comes, a shared server is
// up with its tools, and a dead server shows as dead.
func TestHealth(t *testing.T) {
	a, b := &fakeRunner{name: "a"}, &fakeRunner{name: "b"}
	r := newRig(t, Options{},
		&Server{Name: "a", Mode: PerClient, Runner: a},
		&Server{Name: "b", Mode: Shared, Runner: b},
	)

	health := func() map[string]state.ServerHealth {
		out := map[string]state.ServerHealth{}

		_, servers := r.agg.Health()
		for _, s := range servers {
			out[s.Name] = s
		}

		return out
	}

	if h := health(); h["a"].State != "idle" || h["b"].State != "up" {
		t.Fatalf("no client: %+v", h)
	}

	toolNames(t, r.client(t, nil))

	if clients, _ := r.agg.Health(); clients != 1 {
		t.Errorf("clients = %d, want 1", clients)
	}

	waitFor(t, "a up with its 3 tools", func() bool {
		h := health()["a"]

		return h.State == "up" && h.Tools == 3
	})

	r.agg.Hold("b")
	b.killAll()
	waitFor(t, "b dead", func() bool { return health()["b"].State == "dead" })
}

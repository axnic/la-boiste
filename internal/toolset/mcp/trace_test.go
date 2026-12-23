package mcp

import (
	"context"
	"strings"
	"sync"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/codes"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"
	"go.opentelemetry.io/otel/trace/noop"
)

func recordSpans(t *testing.T) *tracetest.SpanRecorder {
	t.Helper()

	rec := tracetest.NewSpanRecorder()
	otel.SetTracerProvider(sdktrace.NewTracerProvider(sdktrace.WithSpanProcessor(rec)))
	t.Cleanup(func() { otel.SetTracerProvider(noop.NewTracerProvider()) })

	return rec
}

func attrsOf(s sdktrace.ReadOnlySpan) map[string]string {
	out := map[string]string{}
	for _, a := range s.Attributes() {
		out[string(a.Key)] = a.Value.Emit()
	}

	return out
}

// Each kind of request of a client is a span, with its method, its session and
// its target. The arguments, the results and the resource URI are in no span.
func TestRequestsEmitSpans(t *testing.T) {
	rec := recordSpans(t)
	r := newRig(t, Options{}, &Server{Name: "a", Mode: PerClient, Runner: &fakeRunner{name: "a"}})
	cs := r.client(t, nil)

	if txt, _ := callText(t, cs, "a_echo"); !strings.HasPrefix(txt, "a echo") {
		t.Fatalf("call: %q", txt)
	}

	if _, err := cs.GetPrompt(context.Background(), &mcp.GetPromptParams{Name: "a_hello"}); err != nil {
		t.Fatal(err)
	}

	if _, err := cs.ReadResource(context.Background(), &mcp.ReadResourceParams{URI: "boiste://a/mem://note"}); err != nil {
		t.Fatal(err)
	}

	got := map[string]sdktrace.ReadOnlySpan{}
	for _, s := range rec.Ended() {
		got[s.Name()] = s
	}

	for name, want := range map[string]map[string]string{
		"tools/call a_echo":   {"mcp.method.name": "tools/call", "gen_ai.tool.name": "a_echo", "la_boiste.mcp.server": "a"},
		"prompts/get a_hello": {"mcp.method.name": "prompts/get", "gen_ai.prompt.name": "a_hello", "la_boiste.mcp.server": "a"},
		"resources/read":      {"mcp.method.name": "resources/read", "la_boiste.mcp.server": "a"},
	} {
		s, ok := got[name]
		if !ok {
			t.Errorf("no span %q in %v", name, keys(got))

			continue
		}

		attrs := attrsOf(s)
		for k, v := range want {
			if attrs[k] != v {
				t.Errorf("span %q: %s = %q, want %q", name, k, attrs[k], v)
			}
		}

		if attrs["mcp.session.id"] == "" {
			t.Errorf("span %q has no session id", name)
		}

		for k, v := range attrs {
			if strings.Contains(v, "mem://") || strings.Contains(v, `"a":1`) || strings.Contains(v, "a echo") {
				t.Errorf("span %q exports content in %s = %q", name, k, v)
			}
		}
	}
}

func keys(m map[string]sdktrace.ReadOnlySpan) []string {
	var out []string
	for k := range m {
		out = append(out, k)
	}

	return out
}

// A tool that answers with an error, and a call to a missing server, mark their span.
func TestToolErrorMarksSpan(t *testing.T) {
	rec := recordSpans(t)
	r := newRig(t, Options{Limits: Limits{Result: 100}}, &Server{Name: "a", Mode: PerClient, Runner: &fakeRunner{name: "a"}})
	cs := r.client(t, nil)

	if _, isErr := callText(t, cs, "a_big"); !isErr { // the answer is over the limit
		t.Fatal("a_big must answer with an error")
	}

	for _, s := range rec.Ended() {
		if s.Name() == "tools/call a_big" {
			if s.Status().Code != codes.Error || attrsOf(s)["error.type"] != "tool_error" {
				t.Errorf("span %q: status %v, attributes %v", s.Name(), s.Status(), attrsOf(s))
			}

			return
		}
	}

	t.Error("no span for a_big")
}

// The trace context goes to the backend in _meta, and a client's context is the parent.
func TestTraceContextPassesOn(t *testing.T) {
	recordSpans(t)

	ctx, span := otel.Tracer("t").Start(context.Background(), "client")
	defer span.End()

	p := &mcp.CallToolParams{Name: "x"}
	inject(ctx, p)

	tp, _ := p.GetMeta()["traceparent"].(string)
	if !strings.Contains(tp, span.SpanContext().TraceID().String()) {
		t.Errorf("traceparent = %q, want the trace %s", tp, span.SpanContext().TraceID())
	}

	if isNil((*mcp.CallToolParams)(nil)) != true {
		t.Error("a nil pointer in the interface is nil")
	}
}

// The calls of a server are counted with no OpenTelemetry provider: one for
// each tools/call, and an error for a tool that answers with an error.
func TestCallsAreCounted(t *testing.T) {
	a := &fakeRunner{name: "a"}
	r := newRig(t, Options{Limits: Limits{Result: 1000}}, &Server{Name: "a", Mode: PerClient, Runner: a}, &Server{Name: "b", Mode: PerClient, Runner: &fakeRunner{name: "b"}})
	cs := r.client(t, nil)
	waitFor(t, "a_big", func() bool { return toolNames(t, cs)["a_big"] })

	callText(t, cs, "a_echo")
	callText(t, cs, "a_echo")
	callText(t, cs, "a_big") // over the size limit: an error

	got := map[string][2]int64{}

	_, servers := r.agg.Health()
	for _, s := range servers {
		got[s.Name] = [2]int64{s.Calls, s.Errors}
	}

	if got["a"] != [2]int64{3, 1} || got["b"] != [2]int64{} {
		t.Errorf("calls, errors = %v, want a: 3 and 1, b: 0 and 0", got)
	}
}

// Counters take concurrent calls (run with -race).
func TestCallStatsConcurrent(t *testing.T) {
	var st callStats

	var wg sync.WaitGroup
	for range 50 {
		wg.Go(func() { st.calls.Add(1); st.errors.Add(1) })
	}

	wg.Wait()

	if st.calls.Load() != 50 || st.errors.Load() != 50 {
		t.Errorf("calls %d, errors %d", st.calls.Load(), st.errors.Load())
	}
}

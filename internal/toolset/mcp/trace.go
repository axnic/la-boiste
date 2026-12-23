package mcp

// OpenTelemetry for the aggregator: one span for each request of a client, of
// any kind (tools, prompts, resources, completion...), and the trace context
// passed on to the backend server in "_meta" (traceparent, tracestate).
//
// The names follow the OpenTelemetry conventions for MCP (mcp.method.name,
// mcp.session.id, gen_ai.tool.name, gen_ai.prompt.name, error.type). A span
// holds no argument, no result and no resource URI: they can hold secrets.

import (
	"context"
	"fmt"
	"reflect"
	"slices"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/metric"
	"go.opentelemetry.io/otel/propagation"
	"go.opentelemetry.io/otel/trace"

	"la-boiste/internal/telemetry"
)

// metaCarrier reads and writes the trace context in the "_meta" of a request.
// It is not propagation.MapCarrier: "_meta" is a map[string]any, not a map[string]string.
type metaCarrier map[string]any

func (c metaCarrier) Get(k string) string {
	s, _ := c[k].(string)

	return s
}

func (c metaCarrier) Set(k, v string) { c[k] = v }
func (c metaCarrier) Keys() []string {
	out := make([]string, 0, len(c))
	for k := range c {
		out = append(out, k)
	}

	return out
}

var propagator = propagation.TraceContext{}

// isNil reports whether p is nil, or a nil pointer in the interface (a request
// without params holds a typed nil: only reflect sees it).
func isNil(p mcp.Params) bool {
	if p == nil {
		return true
	}

	v := reflect.ValueOf(p)

	return v.Kind() == reflect.Pointer && v.IsNil()
}

// inject puts the trace context of ctx in the "_meta" of the request to a backend.
func inject(ctx context.Context, p mcp.Params) {
	if isNil(p) {
		return
	}

	m := p.GetMeta()
	if m == nil {
		m = map[string]any{}
	}

	propagator.Inject(ctx, metaCarrier(m))

	if len(m) > 0 {
		p.SetMeta(m)
	}
}

// trace is the receiving middleware of a front: it times every request.
func (f *front) trace(next mcp.MethodHandler) mcp.MethodHandler {
	return func(ctx context.Context, method string, req mcp.Request) (mcp.Result, error) {
		// A client that sends a trace context makes the span its child.
		if p := req.GetParams(); !isNil(p) {
			ctx = propagator.Extract(ctx, metaCarrier(p.GetMeta()))
		}

		attrs := []attribute.KeyValue{
			attribute.String("mcp.method.name", method),
		}

		target := ""

		switch r := req.(type) {
		case *mcp.CallToolRequest:
			target = r.Params.Name
			attrs = append(attrs, attribute.String("gen_ai.tool.name", target))
		case *mcp.GetPromptRequest:
			target = r.Params.Name
			attrs = append(attrs, attribute.String("gen_ai.prompt.name", target))
		}

		if s := serverOf(req); s != "" {
			attrs = append(attrs, attribute.String("la_boiste.mcp.server", s))
		}

		name := method
		if target != "" {
			name += " " + target
		}

		ctx, span := telemetry.Tracer().Start(ctx, name, trace.WithSpanKind(trace.SpanKindServer), trace.WithAttributes(append(slices.Clone(attrs), attribute.String("mcp.session.id", f.id))...))
		defer span.End()

		started := time.Now()
		res, err := next(ctx, method, req)

		// A failed call has an error.type; a tool that answers with an error too.
		switch {
		case err != nil:
			errType := fmt.Sprintf("%T", err) // the type, not the text: it can hold a value of the user
			attrs = append(attrs, attribute.String("error.type", errType))
			span.SetAttributes(attribute.String("error.type", errType))
			span.SetStatus(codes.Error, "request failed")
		default:
			if t, ok := res.(*mcp.CallToolResult); ok && t != nil && t.IsError {
				attrs = append(attrs, attribute.String("error.type", "tool_error"))
				span.SetAttributes(attribute.String("error.type", "tool_error"))
				span.SetStatus(codes.Error, "tool answered with an error")
			}
		}

		if r, ok := req.(*mcp.CallToolRequest); ok {
			if st := f.a.calls[serverOfTool(r.Params.Name)]; st != nil { // none: a name that no server owns
				st.calls.Add(1)

				if slices.ContainsFunc(attrs, func(a attribute.KeyValue) bool { return a.Key == "error.type" }) {
					st.errors.Add(1)
				}
			}
		}

		// The session id is on the span only: a label with one value for each
		// session would make unbounded series.
		h, _ := otel.Meter(telemetry.Scope).Float64Histogram("mcp.server.operation.duration", metric.WithUnit("s"), metric.WithDescription("Duration of one MCP request of a client"))
		h.Record(ctx, time.Since(started).Seconds(), metric.WithAttributes(attrs...))

		return res, err
	}
}

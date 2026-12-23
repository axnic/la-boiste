package proxy

// OpenTelemetry for the requests of the VM. The span and the counters hold the
// registry, the repository, the method and the result: never a header, a
// credential or a body.

import (
	"io"
	"net/http"
	"sync/atomic"

	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/metric"
	"go.opentelemetry.io/otel/trace"

	"la-boiste/internal/telemetry"
)

// Traffic counts the requests of the VM since the start of the proxy and the
// bytes in both directions: the body of the requests (a push) and the answers.
// It holds two numbers: no registry, repository or credential.
type Traffic struct{ Requests, Bytes atomic.Int64 }

// traced wraps the API handler: one span and two counters for each request,
// and the same two numbers in t, which "la-boiste status" reads.
func traced(next http.Handler, t *Traffic) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		host, _ := hostFrom(r.Context())
		attrs := []attribute.KeyValue{
			attribute.String("registry.host", host),
			attribute.String("http.request.method", r.Method),
		}

		// A path that the filter refuses has no repository: it is not exported
		// (it comes from the VM and is not checked yet).
		if rt, err := parse(r.Method, r.URL.EscapedPath()); err == nil || rt.repo != "" {
			attrs = append(attrs, attribute.String("registry.repository", rt.repo), attribute.String("registry.kind", rt.kind))
		}

		ctx, span := telemetry.Tracer().Start(r.Context(), "la_boiste.registry.request", trace.WithSpanKind(trace.SpanKindServer), trace.WithAttributes(attrs...))
		defer span.End()

		rec := &statusWriter{ResponseWriter: w, status: http.StatusOK}
		in := &readCounter{ReadCloser: r.Body}
		r.Body = in
		next.ServeHTTP(rec, r.WithContext(ctx))

		span.SetAttributes(attribute.Int("http.response.status_code", rec.status), attribute.Int64("http.response.body.size", rec.n))

		if rec.status >= 400 {
			span.SetStatus(codes.Error, http.StatusText(rec.status))
		}

		t.Requests.Add(1)
		t.Bytes.Add(rec.n + in.n.Load())

		m := telemetry.Meter()
		res := metric.WithAttributes(append(attrs, attribute.Int("http.response.status_code", rec.status))...)

		requests, _ := m.Int64Counter("la_boiste.registry.requests", metric.WithDescription("Requests of the VM to the registry proxy"))
		requests.Add(ctx, 1, res)

		bytes, _ := m.Int64Counter("la_boiste.registry.bytes", metric.WithUnit("By"), metric.WithDescription("Bytes of the requests of the VM (direction request) and of the answers to the VM (direction response)"))
		bytes.Add(ctx, in.n.Load(), metric.WithAttributes(append(attrs, attribute.String("direction", "request"))...))
		bytes.Add(ctx, rec.n, metric.WithAttributes(append(attrs, attribute.String("direction", "response"))...))
	})
}

// readCounter counts the bytes of the body of a request that the handler reads.
// The proxy can read it from another goroutine than the one of the handler.
type readCounter struct {
	io.ReadCloser
	n atomic.Int64
}

func (c *readCounter) Read(p []byte) (int, error) {
	n, err := c.ReadCloser.Read(p)
	c.n.Add(int64(n))

	return n, err
}

// statusWriter keeps the status and the size of the answer.
type statusWriter struct {
	http.ResponseWriter
	status int
	n      int64
}

func (s *statusWriter) WriteHeader(code int) {
	s.status = code
	s.ResponseWriter.WriteHeader(code)
}

func (s *statusWriter) Write(b []byte) (int, error) {
	n, err := s.ResponseWriter.Write(b)
	s.n += int64(n)

	return n, err
}

// Unwrap lets http.ResponseController reach the real writer (flush, hijack).
func (s *statusWriter) Unwrap() http.ResponseWriter { return s.ResponseWriter }

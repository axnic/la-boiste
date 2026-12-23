package proxy

// OpenTelemetry for the requests of the VM. The span and the counters hold the
// registry, the repository, the method and the result: never a header, a
// credential or a body.

import (
	"net/http"
	"sync/atomic"

	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/metric"
	"go.opentelemetry.io/otel/trace"

	"la-boiste/internal/telemetry"
)

// Traffic counts what the proxy answered to the VM since its start. It holds
// two numbers: no registry, repository or credential.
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
		next.ServeHTTP(rec, r.WithContext(ctx))

		span.SetAttributes(attribute.Int("http.response.status_code", rec.status), attribute.Int64("http.response.body.size", rec.n))

		if rec.status >= 400 {
			span.SetStatus(codes.Error, http.StatusText(rec.status))
		}

		t.Requests.Add(1)
		t.Bytes.Add(rec.n)

		m := telemetry.Meter()
		res := metric.WithAttributes(append(attrs, attribute.Int("http.response.status_code", rec.status))...)

		requests, _ := m.Int64Counter("la_boiste.registry.requests", metric.WithDescription("Requests of the VM to the registry proxy"))
		requests.Add(ctx, 1, res)

		bytes, _ := m.Int64Counter("la_boiste.registry.response.bytes", metric.WithUnit("By"), metric.WithDescription("Bytes sent to the VM"))
		bytes.Add(ctx, rec.n, res)
	})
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

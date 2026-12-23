package proxy

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"go.opentelemetry.io/otel"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"
	"go.opentelemetry.io/otel/trace/noop"
)

// A request of the VM is one span: registry, repository, method, status, size.
// The credential of the request is in no attribute.
func TestTracedRequestSpan(t *testing.T) {
	rec := tracetest.NewSpanRecorder()
	otel.SetTracerProvider(sdktrace.NewTracerProvider(sdktrace.WithSpanProcessor(rec)))

	t.Cleanup(func() { otel.SetTracerProvider(noop.NewTracerProvider()) })

	h := traced(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusForbidden)
		_, _ = w.Write([]byte("denied"))
	}), new(Traffic))

	r := httptest.NewRequest(http.MethodGet, "/v2/team/app/manifests/latest", nil)
	r.Header.Set("Authorization", "Bearer SECRET-TOKEN")
	r = r.WithContext(withHost(r.Context(), "ghcr.io"))

	h.ServeHTTP(httptest.NewRecorder(), r)

	spans := rec.Ended()
	if len(spans) != 1 || spans[0].Name() != "la_boiste.registry.request" {
		t.Fatalf("spans = %v, want one la_boiste.registry.request", spans)
	}

	got := map[string]string{}
	for _, a := range spans[0].Attributes() {
		got[string(a.Key)] = a.Value.Emit()
		if strings.Contains(a.Value.Emit(), "SECRET-TOKEN") {
			t.Errorf("attribute %s exports the credential", a.Key)
		}
	}

	for k, want := range map[string]string{
		"registry.host": "ghcr.io", "registry.repository": "team/app", "registry.kind": "manifests",
		"http.request.method": "GET", "http.response.status_code": "403", "http.response.body.size": "6",
	} {
		if got[k] != want {
			t.Errorf("attribute %s = %q, want %q", k, got[k], want)
		}
	}
}

// Traffic counts the requests and the bytes of the answers, with no
// OpenTelemetry provider, and takes concurrent requests (run with -race).
func TestTrafficCounts(t *testing.T) {
	tr := new(Traffic)
	h := traced(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte("12345")) }), tr)

	var wg sync.WaitGroup
	for range 20 {
		wg.Go(func() {
			r := httptest.NewRequest(http.MethodGet, "/v2/team/app/manifests/latest", nil)
			h.ServeHTTP(httptest.NewRecorder(), r.WithContext(withHost(r.Context(), "ghcr.io")))
		})
	}

	wg.Wait()

	if tr.Requests.Load() != 20 || tr.Bytes.Load() != 100 {
		t.Errorf("requests %d, bytes %d, want 20 and 100", tr.Requests.Load(), tr.Bytes.Load())
	}
}

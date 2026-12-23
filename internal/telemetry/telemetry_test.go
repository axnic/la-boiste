package telemetry

import (
	"context"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"
)

// Without an endpoint, Init does nothing and the tracer works.
func TestInitNoopWithoutEndpoint(t *testing.T) {
	t.Setenv("OTEL_EXPORTER_OTLP_ENDPOINT", "")
	t.Setenv("OTEL_EXPORTER_OTLP_TRACES_ENDPOINT", "")
	t.Setenv("OTEL_EXPORTER_OTLP_METRICS_ENDPOINT", "")

	shutdown, err := Init(context.Background(), "test")
	if err != nil || shutdown == nil {
		t.Fatalf("Init: shutdown nil = %v, err = %v", shutdown == nil, err)
	}

	_, span := Tracer().Start(context.Background(), "x")
	span.End()

	if span.SpanContext().IsValid() {
		t.Error("a span of the no-op tracer must not be valid")
	}

	if err := shutdown(context.Background()); err != nil {
		t.Error(err)
	}
}

// With an endpoint, a span reaches the collector at shutdown.
func TestInitExportsWithEndpoint(t *testing.T) {
	var traces atomic.Int32

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/v1/traces" {
			traces.Add(1)
		}
	}))
	defer srv.Close()

	t.Setenv("OTEL_EXPORTER_OTLP_ENDPOINT", srv.URL)

	shutdown, err := Init(context.Background(), "test")
	if err != nil {
		t.Fatal(err)
	}

	_, span := Tracer().Start(context.Background(), "la_boiste.test")
	span.End()

	if err := shutdown(context.Background()); err != nil {
		t.Fatal(err)
	}

	if traces.Load() == 0 {
		t.Error("the collector received no trace")
	}
}

// A collector that does not answer must not block the end of the process.
func TestInitUnreachableEndpointDoesNotBlock(t *testing.T) {
	t.Setenv("OTEL_EXPORTER_OTLP_ENDPOINT", "http://127.0.0.1:1")

	shutdown, err := Init(context.Background(), "test")
	if err != nil {
		t.Fatal(err)
	}

	_, span := Tracer().Start(context.Background(), "x")
	span.End()

	start := time.Now()
	_ = shutdown(context.Background()) // the error is not the point: the delay is

	if d := time.Since(start); d > ShutdownTimeout+2*time.Second {
		t.Errorf("shutdown took %v, more than %v", d, ShutdownTimeout)
	}
}

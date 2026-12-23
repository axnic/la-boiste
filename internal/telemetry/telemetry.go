// Package telemetry sets up OpenTelemetry for the CLI and the daemon.
//
// Export is off until an OTLP endpoint is set in the standard variables
// (OTEL_EXPORTER_OTLP_ENDPOINT, or the _TRACES_ and _METRICS_ variants). Then
// the traces and the metrics go to it over OTLP/HTTP. Headers, timeout, resource
// attributes and the sampler also come from the standard variables. Without an
// endpoint, Tracer and Meter are the no-op ones of the OpenTelemetry API: the
// code that calls them needs no condition.
//
// The export leaves the Host process only. It never carries a secret, an
// argument of an MCP tool or a result: the callers set the attributes, and they
// leave these out.
package telemetry

import (
	"context"
	"errors"
	"fmt"
	"os"
	"sync"
	"time"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/exporters/otlp/otlpmetric/otlpmetrichttp"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracehttp"
	"go.opentelemetry.io/otel/metric"
	sdkmetric "go.opentelemetry.io/otel/sdk/metric"
	"go.opentelemetry.io/otel/sdk/resource"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/trace"
)

// Scope is the name of the instrumentation scope of la boiste.
const Scope = "la-boiste"

// ShutdownTimeout bounds the flush at the end of a process, also when the
// endpoint does not answer.
const ShutdownTimeout = 5 * time.Second

// Tracer returns the tracer of la boiste.
func Tracer() trace.Tracer { return otel.Tracer(Scope) }

// Meter returns the meter of la boiste.
func Meter() metric.Meter { return otel.Meter(Scope) }

// enabled reports whether an OTLP endpoint is set and the SDK is not disabled.
func enabled() bool {
	if os.Getenv("OTEL_SDK_DISABLED") == "true" {
		return false
	}

	for _, k := range []string{"OTEL_EXPORTER_OTLP_ENDPOINT", "OTEL_EXPORTER_OTLP_TRACES_ENDPOINT", "OTEL_EXPORTER_OTLP_METRICS_ENDPOINT"} {
		if os.Getenv(k) != "" {
			return true
		}
	}

	return false
}

// Init sets the global tracer and meter providers when an endpoint is set. It
// returns the function that flushes and stops them: call it before the process
// ends. It is never nil.
func Init(ctx context.Context, version string) (shutdown func(context.Context) error, err error) {
	noop := func(context.Context) error { return nil }
	if !enabled() {
		return noop, nil
	}

	res, err := resource.New(ctx,
		resource.WithAttributes(attribute.String("service.name", Scope), attribute.String("service.version", version)),
		resource.WithFromEnv(), // OTEL_SERVICE_NAME and OTEL_RESOURCE_ATTRIBUTES win
	)
	if err != nil {
		return noop, fmt.Errorf("telemetry resource: %w", err)
	}

	traceExp, err := otlptracehttp.New(ctx)
	if err != nil {
		return noop, fmt.Errorf("telemetry traces: %w", err)
	}

	metricExp, err := otlpmetrichttp.New(ctx)
	if err != nil {
		return noop, fmt.Errorf("telemetry metrics: %w", err)
	}

	tp := sdktrace.NewTracerProvider(sdktrace.WithBatcher(traceExp), sdktrace.WithResource(res))
	mp := sdkmetric.NewMeterProvider(sdkmetric.WithReader(sdkmetric.NewPeriodicReader(metricExp)), sdkmetric.WithResource(res))

	otel.SetTracerProvider(tp)
	otel.SetMeterProvider(mp)
	otel.SetErrorHandler(onceHandler())

	return func(ctx context.Context) error {
		ctx, cancel := context.WithTimeout(ctx, ShutdownTimeout)
		defer cancel()

		return errors.Join(tp.Shutdown(ctx), mp.Shutdown(ctx))
	}, nil
}

// onceHandler reports the first export failure on stderr and drops the next
// ones: an endpoint that is down must not fill the terminal.
func onceHandler() otel.ErrorHandlerFunc {
	var once sync.Once

	return func(err error) {
		once.Do(func() {
			fmt.Fprintf(os.Stderr, "la-boiste: telemetry export failed (next failures are not shown): %v\n", err)
		})
	}
}

// BuildDuration is the histogram of the duration of the build of one image, in
// seconds. The attribute "failed" tells the result.
func BuildDuration() metric.Float64Histogram {
	// An instrument that cannot be created is a no-op one: no check needed.
	h, _ := Meter().Float64Histogram("la_boiste.build.duration", metric.WithUnit("s"), metric.WithDescription("Duration of the build of one image"))

	return h
}

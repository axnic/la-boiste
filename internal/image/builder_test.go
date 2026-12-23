package image

import (
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/moby/buildkit/client"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/codes"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"
	"go.opentelemetry.io/otel/trace/noop"
)

// A failed build writes the output of its steps to the log, and its error
// ends with the tail of that output.
func TestStatusFail(t *testing.T) {
	var st status

	var logged strings.Builder

	logf := func(f string, a ...any) { fmt.Fprintf(&logged, f+"\n", a...) }

	st.add(&client.SolveStatus{Logs: []*client.VertexLog{{Data: []byte("BOOM-MARKER\n")}}}, logf)
	st.add(&client.SolveStatus{Vertexes: []*client.Vertex{{Name: "[2/2] RUN exit 3", Error: "exit code: 3"}}}, logf)

	cause := errors.New("failed to solve")
	err := st.fail(cause, logf)

	want := "BOOM-MARKER\nERROR [2/2] RUN exit 3: exit code: 3\n"
	if logged.String() != want {
		t.Errorf("log = %q; want %q", logged.String(), want)
	}

	if !errors.Is(err, cause) || !strings.Contains(err.Error(), "BOOM-MARKER") {
		t.Errorf("err = %v; want the cause and the output", err)
	}
}

// A finished step is a span with its kind and its cache state, and no argument:
// the command of a RUN step can hold a value of the user.
func TestStatusStepSpans(t *testing.T) {
	rec := tracetest.NewSpanRecorder()
	otel.SetTracerProvider(sdktrace.NewTracerProvider(sdktrace.WithSpanProcessor(rec)))

	t.Cleanup(func() { otel.SetTracerProvider(noop.NewTracerProvider()) })

	t0 := time.Now()
	t1 := t0.Add(2 * time.Second)

	st := status{}
	st.add(&client.SolveStatus{Vertexes: []*client.Vertex{
		{Digest: "sha256:a", Name: "[1/3] FROM docker.io/library/alpine:3.21", Started: &t0, Completed: &t1},
		{Digest: "sha256:b", Name: "[2/3] RUN echo SECRET-ARG", Started: &t0, Completed: &t1, Cached: true},
		{Digest: "sha256:c", Name: "[3/3] RUN false", Started: &t0, Completed: &t1, Error: "exit code: 1"},
		{Digest: "sha256:d", Name: "[internal] load build definition", Started: &t0},
	}}, func(string, ...any) {})

	spans := rec.Ended()
	if len(spans) != 3 {
		t.Fatalf("%d spans, want 3 (the step that did not end has none)", len(spans))
	}

	want := []struct {
		kind   string
		cached bool
		failed bool
	}{{"FROM", false, false}, {"RUN", true, false}, {"RUN", false, true}}

	for i, w := range want {
		attrs := map[string]any{}
		for _, a := range spans[i].Attributes() {
			attrs[string(a.Key)] = a.Value.AsInterface()
			if strings.Contains(a.Value.Emit(), "SECRET-ARG") {
				t.Errorf("span %d exports the arguments of the step: %v", i, a)
			}
		}

		if attrs["buildkit.step.kind"] != w.kind || attrs["buildkit.step.cached"] != w.cached {
			t.Errorf("span %d attributes %v, want kind %s cached %v", i, attrs, w.kind, w.cached)
		}

		if failed := spans[i].Status().Code == codes.Error; failed != w.failed {
			t.Errorf("span %d failed = %v, want %v", i, failed, w.failed)
		}

		if d := spans[i].EndTime().Sub(spans[i].StartTime()); d != 2*time.Second {
			t.Errorf("span %d lasts %v, want the real duration of the step (2s)", i, d)
		}
	}
}

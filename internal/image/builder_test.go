package image

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/moby/buildkit/client"
	"github.com/opencontainers/go-digest"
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

// The log names the step in progress, not the last one that ended. With steps in
// parallel, it goes back to the one that still runs.
func TestStatusNamesRunningStep(t *testing.T) {
	var logged []string

	logf := func(f string, a ...any) {
		if l := fmt.Sprintf(f, a...); strings.HasPrefix(l, "build: ") {
			logged = append(logged, strings.TrimPrefix(l, "build: "))
		}
	}

	now := time.Now()
	start := func(n string) *client.Vertex {
		return &client.Vertex{Digest: digest.FromString(n), Name: n, Started: &now}
	}
	end := func(n string) *client.Vertex {
		v := start(n)
		v.Completed = &now

		return v
	}

	var st status
	for _, v := range []*client.Vertex{
		start("[internal] load build definition"),
		start("[1/2] FROM base"), start("[mise 1/1] ADD mise"), end("[mise 1/1] ADD mise"), end("[1/2] FROM base"),
		start("[2/2] RUN slow"), start("[2/2] RUN slow"), end("[2/2] RUN slow"),
		start("exporting to image"),
	} {
		st.add(&client.SolveStatus{Vertexes: []*client.Vertex{v}}, logf)
	}

	want := []string{"[1/2] FROM base", "[mise 1/1] ADD mise", "[1/2] FROM base", "[2/2] RUN slow", "exporting to image"}
	if !slices.Equal(logged, want) {
		t.Errorf("steps = %q, want %q", logged, want)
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

package image

import (
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/moby/buildkit/client"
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

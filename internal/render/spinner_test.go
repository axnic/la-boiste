package render

import (
	"io"
	"testing"
)

// A build step with tabs (a here-document in a RUN) must not reach the
// spinner line as is: a tab is wider than one column, so the line would wrap.
func TestSpinnerStepHasNoTab(t *testing.T) {
	t.Parallel()

	s := &Spinner{w: io.Discard}

	if _, err := s.Write([]byte("build: [11/14] RUN printf '[user]'\t'\n\tname = \"x\"\r\n")); err != nil {
		t.Fatal(err)
	}

	if want := `[11/14] RUN printf '[user]' '`; s.step != want {
		t.Fatalf("step = %q, want %q", s.step, want)
	}
}

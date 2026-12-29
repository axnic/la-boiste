package render

import (
	"io"
	"strings"
	"testing"
	"time"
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

// The spinner and each mark of a start are in the same column, with the columns
// of the step after it.
func TestStartColumns(t *testing.T) {
	t.Parallel()

	var out strings.Builder

	u := &Terminal{Out: &out, tty: true}
	for _, sym := range []Symbol{Done, Warn, Failed, Skip} {
		u.StartStep(Step{Sym: sym, Kind: "Image", Name: "sandbox", Verb: "Building"})
	}

	marks := []string{"✔", "!", "✗", "–"}
	for i, line := range strings.Split(strings.TrimRight(out.String(), "\n"), "\n") {
		if want := "  " + marks[i] + " Image    sandbox        Building"; line != want {
			t.Errorf("got %q, want %q", line, want)
		}
	}

	out.Reset()
	u.spin("Image", "sandbox", "Building", time.Now(), func() string { return "" })()

	if want := "  ⠋ Image    sandbox        Building"; !strings.Contains(out.String(), want) {
		t.Errorf("got %q, want %q", out.String(), want)
	}
}

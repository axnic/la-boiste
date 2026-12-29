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

// The spinner of a start is in the columns of the lines above it.
func TestSpinnerListColumns(t *testing.T) {
	t.Parallel()

	var out strings.Builder

	u := &Terminal{Out: &out, tty: true}
	u.spin("Image", "sandbox", "Building", true, time.Now(), func() string { return "" })()

	want := Pen(false).columns(Step{Sym: Done, Kind: "Image", Name: "sandbox", Verb: "Building"}, 14)
	if head := "⠋" + want[1:]; !strings.Contains(out.String(), head) {
		t.Errorf("got %q, want the columns of %q", out.String(), want)
	}
}

package cli

import (
	"strings"
	"testing"
)

// A name would not narrow a prune: it is refused. Only the validation of the
// arguments runs here, nothing is removed.
func TestPruneTakesNoName(t *testing.T) {
	a := newApp(strings.NewReader(""), &strings.Builder{}, &strings.Builder{})

	for _, parent := range []string{"volume", "image"} {
		cmd := newVolumeCmd(a)
		if parent == "image" {
			cmd = newImageCmd(a)
		}

		prune, _, err := cmd.Find([]string{"prune"})
		if err != nil {
			t.Fatal(err)
		}

		if prune.Args(prune, []string{"daily"}) == nil {
			t.Errorf("%s prune accepts a name", parent)
		}
	}
}

package stack

import (
	"slices"
	"testing"
)

// TestComposeBuildArgv: the image rebuild is compose build, with --pull when asked.
func TestComposeBuildArgv(t *testing.T) {
	c := fixture(t, &rec{})

	if got, want := c.Compose.BuildArgv(true), []string{"compose", "-f", c.Compose.File, "build", "--pull"}; !slices.Equal(got, want) {
		t.Errorf("BuildArgv(true) = %q, want %q", got, want)
	}

	if got, want := c.Compose.BuildArgv(false), []string{"compose", "-f", c.Compose.File, "build"}; !slices.Equal(got, want) {
		t.Errorf("BuildArgv(false) = %q, want %q", got, want)
	}
}

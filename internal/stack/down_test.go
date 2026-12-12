package stack

import (
	"slices"
	"strings"
	"testing"
)

func TestStopContainersStopsAllWithVMCP(t *testing.T) {
	r := &rec{}
	c := fixture(t, r)

	c.VMCP = true
	if err := c.StopContainers(); err != nil {
		t.Fatal(err)
	}

	want := []string{dockerBin + " compose -f " + c.Compose.File + " stop agent-sandbox vmcp mcp-boiste guard registry buildkit docker docker-guard"}
	if !slices.Equal(r.calls, want) {
		t.Errorf("calls = %q, want %q", r.calls, want)
	}
}

func TestStopContainersStopsEveryServiceWithoutVMCP(t *testing.T) {
	r := &rec{}

	c := fixture(t, r)
	if err := c.StopContainers(); err != nil {
		t.Fatal(err)
	}

	want := []string{dockerBin + " compose -f " + c.Compose.File + " stop agent-sandbox guard registry buildkit docker docker-guard"}
	if !slices.Equal(r.calls, want) {
		t.Errorf("calls = %q, want %q", r.calls, want)
	}
}

// A failed stop is returned as an error, and nothing else is run after it.
func TestStopContainersReturnsFailure(t *testing.T) {
	r := &rec{failOn: "stop"}

	c := fixture(t, r)
	if err := c.StopContainers(); err == nil {
		t.Fatal("StopContainers succeeded when stop failed")
	}

	if len(r.calls) != 1 || !strings.Contains(r.calls[0], " stop ") {
		t.Errorf("calls = %q, want only the stop", r.calls)
	}
}

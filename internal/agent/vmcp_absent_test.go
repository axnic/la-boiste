package agent

import (
	"context"
	"testing"

	"github.com/axnic/la-boiste/internal/rpc"
)

// A vMCP that is not deployed has no DNS name: its probe is a skip, not a fault.
func TestVMCPAbsentIsSkipped(t *testing.T) {
	c, tools := vmcp(context.Background(), "http://vmcp-absent.invalid:4483/mcp")
	if c.Verdict != rpc.Verdict_VERDICT_SKIP {
		t.Fatalf("verdict %v with detail %q, want SKIP", c.Verdict, c.Detail)
	}

	if tools != nil {
		t.Fatalf("tools %v, want none", tools)
	}
}

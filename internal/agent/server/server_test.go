package server

import (
	"context"
	"testing"

	"github.com/axnic/la-boiste/internal/rpc"
)

func TestStatusGetReturnsTheChecks(t *testing.T) {
	s := Status{Checks: func(context.Context) []*rpc.Check {
		return []*rpc.Check{{Name: "vMCP", Verdict: rpc.Verdict_VERDICT_OK}}
	}}

	res, err := s.Get(context.Background(), &rpc.StatusRequest{})
	if err != nil {
		t.Fatal(err)
	}

	if len(res.Checks) != 1 || res.Checks[0].Name != "vMCP" {
		t.Fatalf("checks = %v, want the probe's result", res.Checks)
	}
}

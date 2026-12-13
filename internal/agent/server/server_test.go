package server

import (
	"context"
	"testing"
	"time"

	"github.com/axnic/la-boiste/internal/rpc"
)

func TestStatusGetReturnsTheChecks(t *testing.T) {
	probe := func(context.Context) []*rpc.Check {
		return []*rpc.Check{{Name: "vMCP", Verdict: rpc.Verdict_VERDICT_OK}}
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	cache := NewCache(probe, time.Hour, time.Second)
	go cache.Run(ctx)

	s := Status{Cache: cache}

	res, err := s.Get(ctx, &rpc.StatusRequest{})
	if err != nil {
		t.Fatal(err)
	}

	if len(res.Checks) != 1 || res.Checks[0].Name != "vMCP" {
		t.Fatalf("checks = %v, want the probe's result", res.Checks)
	}
}

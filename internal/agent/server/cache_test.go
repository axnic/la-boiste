package server

import (
	"context"
	"testing"
	"time"

	"github.com/axnic/la-boiste/internal/rpc"
)

// A call gets the last round of the background refresh, without a probe of its own.
func TestCacheServesTheLastRound(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	probe := func(context.Context) []*rpc.Check { return []*rpc.Check{{Name: "registry"}} }

	cache := NewCache(probe, time.Hour, time.Second)
	go cache.Run(ctx)

	got := cache.Get(ctx, false)
	if len(got) != 1 || got[0].Name != "registry" {
		t.Fatalf("checks = %v, want the round of the probe", got)
	}
}

// A slow first round does not hold a call past its wait: the call answers with nothing yet.
func TestCacheDoesNotWaitPastItsBudget(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	probe := func(ctx context.Context) []*rpc.Check {
		<-ctx.Done()
		return nil
	}

	cache := NewCache(probe, time.Hour, 50*time.Millisecond)
	go cache.Run(ctx)

	start := time.Now()
	if got := cache.Get(ctx, false); got != nil {
		t.Fatalf("checks = %v, want none before the first round", got)
	}

	if d := time.Since(start); d > 500*time.Millisecond {
		t.Fatalf("Get took %v, want at most its wait", d)
	}
}

// A fresh call makes its own round, and keeps it for the next calls: a change is seen at once.
func TestCacheFreshRoundIsKept(t *testing.T) {
	n := 0
	probe := func(context.Context) []*rpc.Check {
		n++
		return []*rpc.Check{{Name: "vmcp", Detail: string(rune('0' + n))}}
	}

	cache := NewCache(probe, time.Hour, time.Second)

	got := cache.Get(context.Background(), true)
	if len(got) != 1 || got[0].Detail != "1" {
		t.Fatalf("fresh checks = %v, want the round made now", got)
	}

	if again := cache.Get(context.Background(), false); len(again) != 1 || again[0].Detail != "1" {
		t.Fatalf("cached checks = %v, want the fresh round kept", again)
	}
}

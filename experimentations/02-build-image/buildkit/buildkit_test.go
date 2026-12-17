package main

import (
	"testing"
	"time"

	"github.com/moby/buildkit/client"
)

func TestStatusCountsCachedSteps(t *testing.T) {
	now := time.Now()
	var s status
	s.add(&client.SolveStatus{Vertexes: []*client.Vertex{
		{Digest: "sha256:0", Name: "[internal] load build definition", Completed: &now, Cached: true},
		{Digest: "sha256:1", Name: "[1/3] FROM alpine", Completed: &now, Cached: true},
		{Digest: "sha256:2", Name: "[2/3] COPY a /a", Completed: &now},
		{Digest: "sha256:3", Name: "[3/3] RUN x", Completed: &now, Cached: true},
		{Digest: "sha256:3", Name: "[3/3] RUN x", Completed: &now, Cached: true}, // repeated update of one vertex
		{Digest: "sha256:4", Name: "[4/4] RUN pending"},                          // not completed
	}})
	if got := s.cached(); got != 2 {
		t.Fatalf("cached = %d, want 2", got)
	}
}

func TestNetworkPolicyDeniesByDefault(t *testing.T) {
	p := networkPolicy([]string{"a.example"})
	if p.TLS == nil || len(p.Rules) != 1+1+len(extraHosts) {
		t.Fatalf("unexpected policy: %+v", p)
	}
}

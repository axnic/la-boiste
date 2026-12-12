package rpc

import (
	"context"
	"testing"
	"time"

	"google.golang.org/grpc"
)

func TestDialWithoutTLSFails(t *testing.T) {
	if _, err := Dial("localhost:1", nil); err != ErrNoTLS {
		t.Fatalf("Dial without TLS: got %v, want ErrNoTLS", err)
	}
}

func TestServeWithoutTLSFails(t *testing.T) {
	if err := Serve(nil, nil, func(grpc.ServiceRegistrar) {}); err != ErrNoTLS {
		t.Fatalf("Serve without TLS: got %v, want ErrNoTLS", err)
	}
}

// The server must accept the client's pings: its minimum interval may not exceed the client's ping period.
func TestKeepaliveAcceptedByServer(t *testing.T) {
	if serverMinPing > clientPing {
		t.Fatalf("server MinTime %v exceeds client ping %v: the server would send GOAWAY", serverMinPing, clientPing)
	}
}

func TestDefaultDeadlineAppliedWithoutDeadline(t *testing.T) {
	var got time.Duration
	invoker := func(ctx context.Context, _ string, _, _ any, _ *grpc.ClientConn, _ ...grpc.CallOption) error {
		d, ok := ctx.Deadline()
		if !ok {
			t.Fatal("no deadline on the call")
		}
		got = time.Until(d)
		return nil
	}
	if err := defaultDeadline(context.Background(), "/m", nil, nil, nil, invoker); err != nil {
		t.Fatal(err)
	}
	if got <= 0 || got > CallTimeout {
		t.Fatalf("deadline in %v, want at most %v", got, CallTimeout)
	}
}

func TestDefaultDeadlineKeepsCallerDeadline(t *testing.T) {
	want, cancel := context.WithTimeout(context.Background(), time.Hour)
	defer cancel()
	wantDeadline, _ := want.Deadline()
	invoker := func(ctx context.Context, _ string, _, _ any, _ *grpc.ClientConn, _ ...grpc.CallOption) error {
		if d, _ := ctx.Deadline(); !d.Equal(wantDeadline) {
			t.Fatalf("caller deadline replaced: got %v, want %v", d, wantDeadline)
		}
		return nil
	}
	if err := defaultDeadline(want, "/m", nil, nil, nil, invoker); err != nil {
		t.Fatal(err)
	}
}

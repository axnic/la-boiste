package server

import (
	"context"
	"crypto/tls"
	"net"
	"testing"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/axnic/la-boiste/internal/pki"
	"github.com/axnic/la-boiste/internal/pki/pkitest"
	"github.com/axnic/la-boiste/internal/rpc"
)

// startServer serves the agent's services over mTLS on loopback, with the interceptor of the agent, and returns the address.
func startServer(t *testing.T, ca *pki.CA) string {
	t.Helper()

	id, err := pki.NewIdentity(ca, pki.CNAgent, []string{pki.CNAgent}, []net.IP{net.IPv4(127, 0, 0, 1)})
	if err != nil {
		t.Fatal(err)
	}

	lis, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}

	// The probes of the real agent run commands in the container: the test serves a fixed status.
	register := func(s grpc.ServiceRegistrar) {
		rpc.RegisterStatusServer(s, Status{Cache: NewCache(func(context.Context) []*rpc.Check { return nil }, time.Hour, 0)})
	}

	go func() {
		_ = rpc.Serve(lis, pki.ServerTLS(id.Certificate, ca), register, grpc.UnaryInterceptor(Authorize))
	}()
	t.Cleanup(func() { _ = lis.Close() })

	return lis.Addr().String()
}

// dial connects to addr with the identity of a peer, the server's name checked against the agent's.
func dial(t *testing.T, addr string, ca *pki.CA, id *pki.Identity) *grpc.ClientConn {
	t.Helper()

	conn, err := rpc.Dial(addr, pki.ClientTLS(id.Certificate, ca, pki.CNAgent))
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() { _ = conn.Close() })

	return conn
}

// The supervisor and the CLI reach Status; a peer without a certificate of the CA never reaches the services at all.
func TestCallersAreLimitedPerMethod(t *testing.T) {
	ca := pkitest.WriteCA(t, t.TempDir())
	addr := startServer(t, ca)

	sup, err := pki.NewIdentity(ca, pki.CNSupervisor, nil, nil)
	if err != nil {
		t.Fatal(err)
	}

	cli, err := pki.NewIdentity(ca, pki.CNAgentCLI, nil, nil)
	if err != nil {
		t.Fatal(err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	supConn := dial(t, addr, ca, sup)
	if _, err := rpc.NewStatusClient(supConn).Get(ctx, &rpc.StatusRequest{}); err != nil {
		t.Errorf("supervisor Status: %v", err)
	}

	cliConn := dial(t, addr, ca, cli)
	if _, err := rpc.NewStatusClient(cliConn).Get(ctx, &rpc.StatusRequest{}); err != nil {
		t.Errorf("CLI Status: %v", err)
	}

	// No certificate: the handshake fails, so no call reaches the server.
	anon, err := rpc.Dial(addr, &tls.Config{MinVersion: tls.VersionTLS13, InsecureSkipVerify: true}) //nolint:gosec // the test checks that the server refuses this peer
	if err != nil {
		t.Fatal(err)
	}

	defer func() { _ = anon.Close() }()

	if _, err := rpc.NewStatusClient(anon).Get(ctx, &rpc.StatusRequest{}); err == nil {
		t.Error("a peer without a certificate reached Status")
	}
}

// Authorize denies by default: a method that is not in the list, and a call that did not come over mTLS.
func TestAuthorizeDeniesByDefault(t *testing.T) {
	handler := func(context.Context, any) (any, error) { return "served", nil }

	if _, err := Authorize(context.Background(), nil, &grpc.UnaryServerInfo{FullMethod: "/boiste.rpc.v1.Supervisor/Stop"}, func(ctx context.Context, req any) (any, error) {
		return handler(ctx, req)
	}); status.Code(err) != codes.PermissionDenied {
		t.Errorf("unlisted method = %v, want PermissionDenied", err)
	}

	if _, err := Authorize(context.Background(), nil, &grpc.UnaryServerInfo{FullMethod: rpc.Status_Get_FullMethodName}, func(ctx context.Context, req any) (any, error) {
		return handler(ctx, req)
	}); status.Code(err) != codes.Unauthenticated {
		t.Errorf("call without mTLS = %v, want Unauthenticated", err)
	}
}

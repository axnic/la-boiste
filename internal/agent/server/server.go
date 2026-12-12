// Package server is the gRPC server of boiste-agent: it answers the agent's status with the probes of package agent.
package server

import (
	"context"
	"errors"
	"slices"

	"golang.org/x/text/message"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials"
	"google.golang.org/grpc/peer"
	"google.golang.org/grpc/status"

	"github.com/axnic/boiste/internal/agent"
	"github.com/axnic/boiste/internal/pki"
	"github.com/axnic/boiste/internal/rpc"
)

// allowed is the list of the peers that may call each method, by the common name of their certificate. A method that is
// not listed is refused: the default is no access.
var allowed = map[string][]string{
	rpc.Status_Get_FullMethodName: {pki.CNSupervisor, pki.CNAgentCLI},
}

// Authorize is the interceptor that refuses a call whose peer is not allowed for its method. The transport already
// refuses a peer without a certificate of the CA (mTLS): this checks which of them may call what.
func Authorize(ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (any, error) {
	names, ok := allowed[info.FullMethod]
	if !ok {
		return nil, status.Errorf(codes.PermissionDenied, "method not allowed: %s", info.FullMethod)
	}

	cn, err := peerName(ctx)
	if err != nil {
		return nil, status.Errorf(codes.Unauthenticated, "%v", err)
	}

	if !slices.Contains(names, cn) {
		return nil, status.Errorf(codes.PermissionDenied, "caller %q not allowed for %s", cn, info.FullMethod)
	}

	return handler(ctx, req)
}

// peerName returns the common name of the certificate the peer presented.
func peerName(ctx context.Context) (string, error) {
	p, ok := peer.FromContext(ctx)
	if !ok {
		return "", errNoPeer
	}

	info, ok := p.AuthInfo.(credentials.TLSInfo)
	if !ok {
		return "", errNoPeer
	}

	state := info.State
	if len(state.PeerCertificates) == 0 {
		return "", errNoPeer
	}

	return state.PeerCertificates[0].Subject.CommonName, nil
}

// errNoPeer means the call did not come over mTLS.
var errNoPeer = errors.New("caller without an mTLS certificate")

// Status serves rpc.Status. Checks runs the probes; Register wires agent.Checks.
type Status struct {
	rpc.UnimplementedStatusServer

	Checks func(ctx context.Context) []*rpc.Check
}

// Get returns the checks of the agent, run from inside the agent-sandbox.
func (s Status) Get(ctx context.Context, _ *rpc.StatusRequest) (*rpc.StatusResponse, error) {
	return &rpc.StatusResponse{Checks: s.Checks(ctx)}, nil
}

// Register registers the agent's services on s. p formats the messages of the checks.
func Register(s grpc.ServiceRegistrar, p *message.Printer) {
	rpc.RegisterStatusServer(s, Status{Checks: func(ctx context.Context) []*rpc.Check { return agent.Checks(ctx, p) }})
}

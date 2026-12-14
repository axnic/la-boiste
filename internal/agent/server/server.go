// Package server is the gRPC server of la-boiste-agent: it answers the agent's status with the probes of package agent.
package server

import (
	"context"
	"errors"
	"slices"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials"
	"google.golang.org/grpc/peer"
	"google.golang.org/grpc/status"

	"github.com/axnic/la-boiste/internal/pki"
	"github.com/axnic/la-boiste/internal/rpc"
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

// Status serves rpc.Status from the cache of the checks, which the caller runs.
type Status struct {
	rpc.UnimplementedStatusServer

	Cache *Cache
}

// Get returns the last checks of the agent, run from inside the agent-sandbox.
func (s Status) Get(ctx context.Context, req *rpc.StatusRequest) (*rpc.StatusResponse, error) {
	return &rpc.StatusResponse{Checks: s.Cache.Get(ctx, req.GetFresh())}, nil
}

// Register registers the agent's services on s, served from cache.
func Register(s grpc.ServiceRegistrar, cache *Cache) {
	rpc.RegisterStatusServer(s, Status{Cache: cache})
}

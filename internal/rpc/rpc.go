// Package rpc holds the gRPC contract between the host supervisor and the agent, and the connection defaults
// every caller shares.
//
//go:generate protoc --go_out=. --go_opt=paths=source_relative --go-grpc_out=. --go-grpc_opt=paths=source_relative rpc.proto
package rpc

import (
	"context"
	"crypto/tls"
	"errors"
	"net"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/keepalive"
)

// CallTimeout bounds a unary call whose context has no deadline. Streams are not bounded: they run as long as
// their caller keeps them open.
const CallTimeout = 10 * time.Second

// Keepalive settings. The server accepts client pings at least every serverMinPing, so a client pinging every
// clientPing never gets a GOAWAY for too many pings.
const (
	clientPing    = 30 * time.Second
	clientPingAck = 10 * time.Second
	serverMinPing = 10 * time.Second
	serverPing    = 30 * time.Second
	serverPingAck = 10 * time.Second
)

// ErrNoTLS refuses a connection given no TLS configuration: the gRPC link between the supervisor and the agent is always mTLS.
var ErrNoTLS = errors.New("rpc: TLS configuration missing")

// Dial returns a client connection to target, with mTLS from tlsConf, the default keepalive, and CallTimeout
// applied to unary calls that have no deadline.
func Dial(target string, tlsConf *tls.Config) (*grpc.ClientConn, error) {
	if tlsConf == nil {
		return nil, ErrNoTLS
	}
	return grpc.NewClient(target,
		grpc.WithTransportCredentials(credentials.NewTLS(tlsConf)),
		grpc.WithKeepaliveParams(keepalive.ClientParameters{
			Time:    clientPing,
			Timeout: clientPingAck,
		}),
		grpc.WithUnaryInterceptor(defaultDeadline),
	)
}

// DialUnix returns a client connection to the supervisor's Unix socket at path, with the default keepalive and CallTimeout.
// The socket sits in the state root, readable by its owner only: it carries no TLS, the file mode is the access control.
func DialUnix(path string) (*grpc.ClientConn, error) {
	return grpc.NewClient("unix://"+path,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithKeepaliveParams(keepalive.ClientParameters{
			Time:    clientPing,
			Timeout: clientPingAck,
		}),
		grpc.WithUnaryInterceptor(defaultDeadline),
	)
}

// Serve registers the services with register and serves them on lis with mTLS from tlsConf, until the listener
// closes. opts go to the server, after its defaults: the interceptors of the services.
func Serve(lis net.Listener, tlsConf *tls.Config, register func(grpc.ServiceRegistrar), opts ...grpc.ServerOption) error {
	if tlsConf == nil {
		return ErrNoTLS
	}

	return serve(lis, register, grpc.Creds(credentials.NewTLS(tlsConf)), nil, opts...)
}

// ServeUnix serves register on lis, a Unix socket listener, without TLS. The file mode is the first guard, and the connections
// of another user are refused on accept (ownerOnly). It returns once stop is closed and the calls in flight have ended
// (or after serveStopGrace, when they do not end).
func ServeUnix(lis net.Listener, register func(grpc.ServiceRegistrar), stop <-chan struct{}) error {
	return serve(ownerOnly{lis}, register, grpc.Creds(insecure.NewCredentials()), stop)
}

// serveStopGrace bounds the wait for the calls in flight when a server stops: a stream that never ends must not hold it.
const serveStopGrace = 2 * time.Second

// serve runs the server with the keepalive policy every caller shares, and the credentials given. A nil stop never stops it.
func serve(lis net.Listener, register func(grpc.ServiceRegistrar), creds grpc.ServerOption, stop <-chan struct{}, opts ...grpc.ServerOption) error {
	all := append([]grpc.ServerOption{
		creds,
		grpc.KeepaliveEnforcementPolicy(keepalive.EnforcementPolicy{MinTime: serverMinPing}),
		grpc.KeepaliveParams(keepalive.ServerParameters{
			Time:    serverPing,
			Timeout: serverPingAck,
		}),
	}, opts...)

	srv := grpc.NewServer(all...)
	register(srv)

	if stop != nil {
		go func() {
			<-stop

			done := make(chan struct{})
			go func() {
				srv.GracefulStop()
				close(done)
			}()

			select {
			case <-done:
			case <-time.After(serveStopGrace):
				srv.Stop()
			}
		}()
	}

	return srv.Serve(lis)
}

// defaultDeadline gives a unary call CallTimeout when its context carries no deadline of its own.
func defaultDeadline(ctx context.Context, method string, req, reply any, cc *grpc.ClientConn, invoker grpc.UnaryInvoker, opts ...grpc.CallOption) error {
	if _, ok := ctx.Deadline(); !ok {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, CallTimeout)
		defer cancel()
	}
	return invoker(ctx, method, req, reply, cc, opts...)
}

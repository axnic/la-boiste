package sandbox

import (
	"context"
	"errors"
	"net"
	"os"
)

// Route links a Unix socket of the Host to a vsock port of the MicroVM. A
// relay in the MicroVM (Guest.RelayTCP or Guest.RelayUnix) links the vsock
// port to a local address.
type Route struct {
	HostSocket string
	Port       uint32
}

// errNotTCP says that a TCP listener has no TCP address.
var errNotTCP = errors.New("listener without a tcp address")

// FreePort returns a TCP port free on 127.0.0.1 at the time of the call.
// A listen on the loopback does not block, so it takes no context.
func FreePort() (int, error) {
	l, err := new(net.ListenConfig).Listen(context.Background(), "tcp", "127.0.0.1:0")
	if err != nil {
		return 0, err
	}
	defer func() { _ = l.Close() }() // only the port number was needed

	addr, ok := l.Addr().(*net.TCPAddr)
	if !ok {
		return 0, errNotTCP
	}

	return addr.Port, nil
}

// ListenUnix opens a Unix socket (mode 0600), for a Route. The caller removes
// the socket file on close.
func ListenUnix(ctx context.Context, path string) (net.Listener, error) {
	os.Remove(path) //nolint:errcheck // a stale socket of a dead daemon, or none

	ln, err := new(net.ListenConfig).Listen(ctx, "unix", path)
	if err != nil {
		return nil, err
	}

	return ln, os.Chmod(path, 0o600)
}

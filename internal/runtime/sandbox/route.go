package sandbox

import (
	"context"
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

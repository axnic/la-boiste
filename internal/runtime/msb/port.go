package msb

import (
	"context"
	"errors"
	"net"
)

// errNotTCP says that a TCP listener has no TCP address.
var errNotTCP = errors.New("listener without a tcp address")

// FreePort returns a TCP port free on 127.0.0.1 at the time of the call, to
// publish a guest port on the Host (Config.Ports, Config.LoopbackPorts).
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

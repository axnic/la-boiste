// Package guestproto names the commands of lbguest, the guest program.
//
// The Host (internal/runtime/sandbox) writes these names on the command line
// of lbguest. The guest (cmd/lbguest) reads them. One copy keeps the two sides
// the same. The full contract is in the documentation of cmd/lbguest. This
// package holds only names. It has no logic.
package guestproto

// Commands of lbguest. Each one takes the same two arguments: a local address,
// then a vsock port of the Host.
const (
	// RelayTCP listens on a TCP address (host:port) of the MicroVM.
	RelayTCP = "relay-tcp"
	// RelayUnix listens on a Unix socket path of the MicroVM, with mode 0600.
	RelayUnix = "relay-unix"
)

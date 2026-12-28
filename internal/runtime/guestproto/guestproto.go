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

// Ports writes the TCP ports that "localhost" reaches: `lbguest ports`.
const Ports = "ports"

// The "mcp" command of lbguest and its subcommands.
const (
	// MCP is the command: `lbguest mcp <subcommand>`.
	MCP = "mcp"
	// MCPList writes the servers and how to reach them.
	MCPListCmd = "list"
	// MCPConnect links the standard input and output to a stdio server.
	MCPConnect = "connect"
	// MCPRelay listens on a TCP port of the MicroVM for an HTTP server.
	MCPRelay = "relay"
)

const (
	// MCPPort is the vsock port of the MCP service of the Host. A connection
	// starts with the name of the server and a newline.
	MCPPort uint32 = 7010
	// MCPList is the file that `lbguest mcp list` writes.
	MCPList = "/etc/la-boiste/mcp.txt"
)

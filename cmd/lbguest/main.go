// Command lbguest is the guest program of la-boiste. It runs in the MicroVM.
// It relays the connections to a local address of the MicroVM to a vsock port
// of the Host. It is a static binary because the MicroVM has no route to
// install a relay tool such as socat. It does not serve a protocol: it copies
// bytes.
//
// # Contract with the Host
//
// The Host side is internal/runtime/sandbox. The command names are in
// internal/runtime/guestproto, for the two sides.
//
// Install: Guest.InstallBinary copies the binary to /opt/lb/lbguest. It copies
// the binary again when the size of the file changes.
//
// Commands: each command listens on ADDRESS. For each connection, lbguest
// opens a new connection to vsock PORT of the Host (CID 2). It copies the
// bytes in the two directions. When one side closes its write half, lbguest
// closes the write half of the other side.
//
//	lbguest relay-tcp ADDRESS PORT    ADDRESS is host:port, for example 127.0.0.1:5000
//	lbguest relay-unix ADDRESS PORT   ADDRESS is a socket path (mode 0600)
//
// The agent and the daemon use the "mcp" command for the MCP servers. Each
// connection goes to vsock port 7010 and starts with the server name and a
// newline:
//
//	lbguest ports                     writes the ports that localhost reaches
//	lbguest mcp list                  writes the servers and how to reach them
//	lbguest mcp connect NAME          links stdin and stdout to a stdio server
//	lbguest mcp relay PORT NAME       listens on 127.0.0.1:PORT for an HTTP server
//
// The PID of each "mcp relay" goes to /run/lb/mcp-PORT.pid, its output to
// /var/log/lb-mcp-PORT.log.
//
// relay-unix removes a socket file that a dead relay left at ADDRESS. It
// removes its own socket file when it stops.
//
// Start and stop: Guest.RelayTCP and Guest.RelayUnix start one lbguest
// process in the background for each vsock port. The PID goes to
// /run/lb/relay-PORT.pid. The output goes to /var/log/lb-relay-PORT.log. The
// Host finds a running relay by its exact command line, so the format of the
// arguments must not change. A new daemon sends SIGTERM to the relay of the
// old daemon before it starts a new relay.
//
// Users of the commands:
//
//	mcp          internal/toolset/mcp         MCP servers
//	relay-tcp    internal/toolset/registry    registry proxy of the container engine
//	relay-unix   internal/runtime/sshagent    filtered SSH agent
//
// Errors and exit status:
//
//   - A failed vsock dial closes only its connection. lbguest logs the error
//     and continues.
//   - Bad arguments, or an address that lbguest cannot listen on: exit
//     status 1, with the error on stderr.
//   - SIGTERM or SIGINT: lbguest stops and exits with status 0. On exit, the
//     kernel closes all the relayed connections. The Host needs this: msb does
//     not tell the guest that the Host side of a connection died.
package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log"
	"net"
	"os"
	"os/signal"
	"slices"
	"strconv"
	"syscall"

	"la-boiste/internal/runtime/guestproto"
)

// errUsage says that the command line is not a valid lbguest command.
var errUsage = errors.New("usage: lbguest " + guestproto.RelayTCP + "|" + guestproto.RelayUnix + " ADDRESS PORT")

// dialFunc opens a connection to a vsock port of the Host.
type dialFunc func(port uint32) (io.ReadWriteCloser, error)

func main() {
	// The package log, not log/slog: slog makes this binary 1 MB larger, and
	// the Host copies it into each MicroVM.
	log.SetFlags(0)
	log.SetPrefix("lbguest: ")

	// "mcp connect" keeps the default action of the signals: it ends on SIGTERM
	// and Ctrl-C as a server that runs locally does.
	ctx, stop := context.Background(), func() {}
	if !slices.Equal(os.Args[1:min(3, len(os.Args))], []string{guestproto.MCP, guestproto.MCPConnect}) {
		ctx, stop = signal.NotifyContext(ctx, syscall.SIGTERM, os.Interrupt)
	}

	var err error

	switch args := os.Args[1:]; {
	case len(args) > 0 && args[0] == guestproto.MCP:
		err = runMCP(ctx, args[1:], dialHost, os.Stdin, os.Stdout)
	case len(args) == 1 && args[0] == guestproto.Ports:
		err = runPorts(os.Stdout, "/proc")
	default:
		err = run(ctx, args, dialHost)
	}

	stop()

	if err != nil {
		log.Fatal(err)
	}
}

// run parses args (command, address, vsock port), listens on the address,
// and relays to the Host through dial until ctx ends.
func run(ctx context.Context, args []string, dial dialFunc) error {
	if len(args) != 3 {
		return errUsage
	}

	command, address := args[0], args[1]

	port, err := parsePort(args[2])
	if err != nil {
		return err
	}

	var ln net.Listener

	switch command {
	case guestproto.RelayTCP:
		ln, err = listenTCP(ctx, address)
	case guestproto.RelayUnix:
		ln, err = listenUnix(ctx, address)
	default:
		return fmt.Errorf("unknown command %q: %w", command, errUsage)
	}

	if err != nil {
		return err
	}

	return serve(ctx, ln, func() (io.ReadWriteCloser, error) { return dial(port) })
}

// parsePort reads a vsock port: a decimal number that fits in 32 bits.
func parsePort(s string) (uint32, error) {
	n, err := strconv.ParseUint(s, 10, 32)
	if err != nil {
		return 0, fmt.Errorf("parse vsock port %q: %w", s, err)
	}

	return uint32(n), nil
}

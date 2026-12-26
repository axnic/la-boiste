package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"

	"la-boiste/internal/runtime/guestproto"
)

const mcpHelp = `usage: lbguest mcp <command>

  list             the MCP servers, and how to declare each one in an agent
  connect NAME     talk to a stdio server: an agent declares this command
  relay PORT NAME  serve an HTTP server on 127.0.0.1:PORT (run by la boiste)

connect starts one new process of the server, as when the agent runs it
itself: two agent sessions have two processes. The process runs on the Host, or
in the MicroVM of the server. When the connection closes, its input ends; it is
killed if it still runs 5 seconds later.

An HTTP server has one process, started with the environment. Declare its URL:
connect is not for it.
`

// listPath is the file of the servers. The daemon writes it. A test changes it.
var listPath = guestproto.MCPList

// runMCP runs `lbguest mcp`.
func runMCP(ctx context.Context, args []string, dial dialFunc, in io.Reader, out io.Writer) error {
	command := ""
	if len(args) > 0 {
		command = args[0]
	}

	switch {
	case command == guestproto.MCPListCmd && len(args) == 1:
		return writeList(out)
	case command == guestproto.MCPConnect && len(args) == 2:
		return connect(func() (io.ReadWriteCloser, error) { return dialServer(dial, args[1]) }, in, out)
	case command == guestproto.MCPRelay && len(args) == 3:
		ln, err := listenTCP(ctx, "127.0.0.1:"+args[1])
		if err != nil {
			return err
		}

		return serve(ctx, ln, func() (io.ReadWriteCloser, error) { return dialServer(dial, args[2]) })
	case command == "" || command == "help" || command == "-h" || command == "--help":
		_, err := io.WriteString(out, mcpHelp)

		return err
	}

	return fmt.Errorf("unknown command: %w", errUsage)
}

func writeList(out io.Writer) error {
	b, err := os.ReadFile(listPath)
	if err != nil {
		return fmt.Errorf("no MCP server is known: %w", err)
	}

	_, err = out.Write(b)

	return err
}

// dialServer opens a connection to the server name of the Host.
func dialServer(dial dialFunc, name string) (io.ReadWriteCloser, error) {
	c, err := dial(guestproto.MCPPort)
	if err != nil {
		return nil, err
	}

	if _, err := io.WriteString(c, name+"\n"); err != nil {
		return nil, errors.Join(err, c.Close())
	}

	return c, nil
}

// connect links in and out to the server, until the server side ends. The end
// of in closes the write half: the server then reads the end of its input.
func connect(dial func() (io.ReadWriteCloser, error), in io.Reader, out io.Writer) error {
	remote, err := dial()
	if err != nil {
		return err
	}

	defer func() { _ = remote.Close() }()

	go func() {
		_, _ = io.Copy(remote, in) // a reset connection only ends the copy
		if hc, ok := remote.(halfCloser); ok {
			_ = hc.CloseWrite()
		}
	}()

	_, err = io.Copy(out, remote)

	return err
}

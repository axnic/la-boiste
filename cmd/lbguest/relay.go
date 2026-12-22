package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"log"
	"net"
	"os"
)

// listenTCP listens on a TCP address (host:port).
func listenTCP(ctx context.Context, address string) (net.Listener, error) {
	ln, err := new(net.ListenConfig).Listen(ctx, "tcp", address)
	if err != nil {
		return nil, fmt.Errorf("listen on tcp %s: %w", address, err)
	}

	return ln, nil
}

// listenUnix listens on a Unix socket with mode 0600: only the user of the
// relay can connect. The Host can give the socket to another user later. It
// removes the socket file of a relay that died without clean up. Close removes
// the socket file.
func listenUnix(ctx context.Context, path string) (net.Listener, error) {
	if err := os.Remove(path); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return nil, fmt.Errorf("remove stale socket: %w", err)
	}

	ln, err := new(net.ListenConfig).Listen(ctx, "unix", path)
	if err != nil {
		return nil, fmt.Errorf("listen on unix %s: %w", path, err)
	}

	if err := os.Chmod(path, 0o600); err != nil {
		return nil, errors.Join(fmt.Errorf("set mode of %s: %w", path, err), ln.Close())
	}

	return ln, nil
}

// serve accepts connections on ln until ctx ends, then closes ln. It relays
// each connection to a new connection from dial. A failed dial closes only
// its connection. serve returns nil when ctx ends.
func serve(ctx context.Context, ln net.Listener, dial func() (io.ReadWriteCloser, error)) error {
	// Closing ln is the only way to stop a blocked Accept.
	stop := context.AfterFunc(ctx, func() { ln.Close() }) //nolint:errcheck // the error of Accept reports a problem
	defer stop()

	for {
		local, err := ln.Accept()
		if err != nil {
			if ctx.Err() != nil {
				return nil
			}

			return errors.Join(fmt.Errorf("accept on %s: %w", ln.Addr(), err), ln.Close())
		}

		go relay(local, dial)
	}
}

// relay connects local to a new connection from dial, and copies until the
// two directions end.
func relay(local net.Conn, dial func() (io.ReadWriteCloser, error)) {
	defer func() { _ = local.Close() }() // the relay of this connection is over

	remote, err := dial()
	if err != nil {
		log.Printf("dial the host, connection closed: %v", err)

		return
	}

	defer func() { _ = remote.Close() }() // the relay of this connection is over

	pipe(local, remote)
}

// halfCloser is a connection that can close its write half and still read.
type halfCloser interface {
	CloseWrite() error
}

// pipe copies a to b and b to a, and returns when the two copies end. At the
// end of each copy, it closes the write half of the destination. Then the
// peer reads EOF and can still send its answer.
func pipe(a, b io.ReadWriter) {
	done := make(chan struct{}, 2)

	copyThenCloseWrite := func(dst, src io.ReadWriter) {
		defer func() { done <- struct{}{} }()

		io.Copy(dst, src) //nolint:errcheck // a reset connection only ends the copy

		if hc, ok := dst.(halfCloser); ok {
			hc.CloseWrite() //nolint:errcheck // the peer closed first: nothing to do
		}
	}
	go copyThenCloseWrite(a, b)
	go copyThenCloseWrite(b, a)

	<-done
	<-done
}

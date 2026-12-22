package main

import (
	"context"
	"errors"
	"io"
	"net"
	"sync/atomic"
	"testing"
	"time"
)

// TestServe_RelaysBothWays sends a request, closes the write half, and reads
// the full answer: the half close must reach the Host, and the answer must
// come back after it.
func TestServe_RelaysBothWays(t *testing.T) {
	t.Parallel()
	address := startServe(t, func() (io.ReadWriteCloser, error) { return net.Dial("tcp", echoServer(t)) })

	conn := dialWhenReady(t, "tcp", address)
	if got := roundTrip(t, conn, "hello through the relay"); got != "hello through the relay" {
		t.Fatalf("echo = %q", got)
	}
}

// TestServe_DialFailureClosesOnlyItsConnection checks that a failed dial
// closes the client connection, and that the relay accepts the next one.
func TestServe_DialFailureClosesOnlyItsConnection(t *testing.T) {
	t.Parallel()
	host := echoServer(t)

	var attempts atomic.Int32

	dial := func() (io.ReadWriteCloser, error) {
		if attempts.Add(1) == 1 {
			return nil, errors.New("host down")
		}

		return net.Dial("tcp", host)
	}
	address := startServe(t, dial)

	first := dialWhenReady(t, "tcp", address)
	if err := first.SetReadDeadline(time.Now().Add(5 * time.Second)); err != nil {
		t.Fatal(err)
	}

	if n, err := first.Read(make([]byte, 1)); err != io.EOF {
		t.Fatalf("read after failed dial = %d, %v, want EOF", n, err)
	}

	second := dialWhenReady(t, "tcp", address)
	if got := roundTrip(t, second, "again"); got != "again" {
		t.Fatalf("echo = %q", got)
	}
}

// startServe runs serve on a free TCP port until the test ends, and returns
// the address.
func startServe(t *testing.T, dial func() (io.ReadWriteCloser, error)) string {
	t.Helper()

	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}

	ctx, cancel := context.WithCancel(context.Background())

	stopped := make(chan error, 1)
	go func() { stopped <- serve(ctx, ln, dial) }()

	t.Cleanup(func() {
		cancel()

		if err := <-stopped; err != nil {
			t.Errorf("serve = %v, want nil", err)
		}
	})

	return ln.Addr().String()
}

// echoServer is a fake Host. It sends back all it reads, then closes its
// write half. It returns its TCP address.
func echoServer(t *testing.T) string {
	t.Helper()

	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() { ln.Close() })

	go func() {
		for {
			conn, err := ln.Accept()
			if err != nil {
				return
			}

			go func() {
				defer conn.Close()

				io.Copy(conn, conn)              //nolint:errcheck // test peer
				conn.(*net.TCPConn).CloseWrite() //nolint:errcheck // test peer
			}()
		}
	}()

	return ln.Addr().String()
}

// roundTrip writes msg, closes the write half of conn, and returns all that
// comes back.
func roundTrip(t *testing.T, conn net.Conn, msg string) string {
	t.Helper()

	if err := conn.SetDeadline(time.Now().Add(5 * time.Second)); err != nil {
		t.Fatal(err)
	}

	if _, err := io.WriteString(conn, msg); err != nil {
		t.Fatal(err)
	}

	if err := conn.(interface{ CloseWrite() error }).CloseWrite(); err != nil {
		t.Fatal(err)
	}

	got, err := io.ReadAll(conn)
	if err != nil {
		t.Fatal(err)
	}

	return string(got)
}

package main

import (
	"context"
	"errors"
	"io"
	"net"
	"os"
	"path/filepath"
	"strconv"
	"sync/atomic"
	"testing"
	"time"
)

func TestRun_BadArguments(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		args     []string
		expected error
	}{
		{name: "no argument", args: nil, expected: errUsage},
		{name: "missing port", args: []string{"relay-tcp", "127.0.0.1:0"}, expected: errUsage},
		{name: "extra argument", args: []string{"relay-tcp", "127.0.0.1:0", "1", "2"}, expected: errUsage},
		{name: "unknown command", args: []string{"stdio", "x", "1"}, expected: errUsage},
		{name: "port not a number", args: []string{"relay-tcp", "127.0.0.1:0", "abc"}, expected: strconv.ErrSyntax},
		{name: "port above 32 bits", args: []string{"relay-tcp", "127.0.0.1:0", "4294967296"}, expected: strconv.ErrRange},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			err := run(context.Background(), tt.args, failDial)
			if !errors.Is(err, tt.expected) {
				t.Fatalf("run(%q) = %v, want %v", tt.args, err, tt.expected)
			}
		})
	}
}

// TestRun_RelayTCPStops checks that a relay stops with no error when its
// context ends.
func TestRun_RelayTCPStops(t *testing.T) {
	t.Parallel()

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	if err := run(ctx, []string{"relay-tcp", "127.0.0.1:0", "1"}, failDial); err != nil {
		t.Fatalf("run after cancel = %v, want nil", err)
	}
}

// TestRun_RelayUnix relays one connection through a socket that replaces a
// stale file, then stops and removes the socket.
func TestRun_RelayUnix(t *testing.T) {
	t.Parallel()
	dir := shortTempDir(t)

	sock := filepath.Join(dir, "relay.sock")
	if err := os.WriteFile(sock, nil, 0o600); err != nil {
		t.Fatal(err)
	}

	host := echoServer(t)

	var dialedPort atomic.Uint32

	dial := func(port uint32) (io.ReadWriteCloser, error) {
		dialedPort.Store(port)

		return net.Dial("tcp", host)
	}

	ctx, cancel := context.WithCancel(context.Background())

	stopped := make(chan error, 1)
	go func() { stopped <- run(ctx, []string{"relay-unix", sock, "6000"}, dial) }()

	conn := dialWhenReady(t, "unix", sock)

	info, err := os.Stat(sock)
	if err != nil {
		t.Fatal(err)
	}

	if mode := info.Mode().Perm(); mode != 0o600 {
		t.Errorf("socket mode = %o, want 600", mode)
	}

	if got := roundTrip(t, conn, "ping"); got != "ping" {
		t.Errorf("echo = %q, want %q", got, "ping")
	}

	if got := dialedPort.Load(); got != 6000 {
		t.Errorf("dialed port = %d, want 6000", got)
	}

	cancel()

	if err := <-stopped; err != nil {
		t.Fatalf("run = %v, want nil", err)
	}

	if _, err := os.Stat(sock); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("socket after stop: %v, want not exist", err)
	}
}

// failDial is a dialFunc that never reaches the Host.
func failDial(uint32) (io.ReadWriteCloser, error) { return nil, errors.New("no host") }

// shortTempDir returns a temporary directory with a short path: a Unix socket
// path has a limit of about 100 bytes, and t.TempDir can be longer on macOS.
func shortTempDir(t *testing.T) string {
	t.Helper()

	dir, err := os.MkdirTemp("", "lbguest")
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() { os.RemoveAll(dir) })

	return dir
}

// dialWhenReady dials address until the listener exists, for 5 seconds at most.
func dialWhenReady(t *testing.T, network, address string) net.Conn {
	t.Helper()

	deadline := time.Now().Add(5 * time.Second)

	for {
		conn, err := net.Dial(network, address)
		if err == nil {
			t.Cleanup(func() { conn.Close() })

			return conn
		}

		if time.Now().After(deadline) {
			t.Fatalf("dial %s %s: %v", network, address, err)
		}

		time.Sleep(10 * time.Millisecond)
	}
}

//go:build linux

// Command lbguest runs in the MicroVM: the guest side of the vsock relays. It
// is a static binary (the MicroVM has no route to install socat).
//
//	lbguest relay-tcp 127.0.0.1:5000 5000      TCP listener -> vsock port 5000
//	lbguest relay-unix /run/lb/agent.sock 6000 Unix listener (0600) -> vsock 6000
//	lbguest stdio 7002                         stdin/stdout <-> vsock 7002
package main

import (
	"fmt"
	"io"
	"net"
	"os"
	"strconv"

	"golang.org/x/sys/unix"
)

const hostCID = 2

func main() {
	if len(os.Args) < 2 {
		fail("usage: lbguest MODE ARGS")
	}
	a := os.Args[2:]
	var err error
	switch os.Args[1] {
	case "relay-tcp":
		err = relay("tcp", arg(a, 0), port(arg(a, 1)))
	case "relay-unix":
		os.Remove(arg(a, 0))
		err = relay("unix", arg(a, 0), port(arg(a, 1)))
	case "stdio":
		err = stdio(port(arg(a, 0)))
	default:
		fail("unknown mode " + os.Args[1])
	}
	if err != nil {
		fail(err.Error())
	}
}

func arg(a []string, i int) string {
	if i >= len(a) {
		fail("missing argument")
	}
	return a[i]
}

func port(s string) uint32 {
	n, err := strconv.ParseUint(s, 10, 32)
	if err != nil {
		fail("bad port " + s)
	}
	return uint32(n)
}

func fail(msg string) {
	fmt.Fprintln(os.Stderr, "lbguest:", msg)
	os.Exit(1)
}

// dialVsock connects to a vsock port of the host (CID 2). net.FileConn does
// not know AF_VSOCK, so the fd is wrapped by hand (non-blocking: deadlines work).
func dialVsock(p uint32) (net.Conn, error) {
	fd, err := unix.Socket(unix.AF_VSOCK, unix.SOCK_STREAM|unix.SOCK_CLOEXEC, 0)
	if err != nil {
		return nil, fmt.Errorf("vsock socket: %w", err)
	}
	if err := unix.Connect(fd, &unix.SockaddrVM{CID: hostCID, Port: p}); err != nil {
		unix.Close(fd)
		return nil, fmt.Errorf("vsock connect port %d: %w", p, err)
	}
	if err := unix.SetNonblock(fd, true); err != nil {
		unix.Close(fd)
		return nil, err
	}
	return &vconn{File: os.NewFile(uintptr(fd), "vsock"), fd: fd}, nil
}

// vconn is a vsock connection as a net.Conn.
type vconn struct {
	*os.File
	fd int
}

type vaddr struct{}

func (vaddr) Network() string { return "vsock" }
func (vaddr) String() string  { return "vsock" }

func (c *vconn) LocalAddr() net.Addr  { return vaddr{} }
func (c *vconn) RemoteAddr() net.Addr { return vaddr{} }
func (c *vconn) CloseWrite() error    { return unix.Shutdown(c.fd, unix.SHUT_WR) }

// relay accepts on a local listener and copies each connection to a new vsock
// connection. One failed vsock dial closes only that connection.
func relay(network, addr string, p uint32) error {
	ln, err := net.Listen(network, addr)
	if err != nil {
		return err
	}
	if network == "unix" {
		if err := os.Chmod(addr, 0o600); err != nil {
			return err
		}
	}
	for {
		c, err := ln.Accept()
		if err != nil {
			return err
		}
		go func() {
			defer c.Close()
			v, err := dialVsock(p)
			if err != nil {
				fmt.Fprintln(os.Stderr, "lbguest:", err)
				return
			}
			defer v.Close()
			pipe(c, v)
		}()
	}
}

// pipe copies both ways and returns when one way ends.
func pipe(a, b net.Conn) {
	done := make(chan struct{}, 2)
	cp := func(dst, src net.Conn) {
		io.Copy(dst, src) //nolint:errcheck // the end of a stream is the end of the relay
		if cw, ok := dst.(interface{ CloseWrite() error }); ok {
			cw.CloseWrite() //nolint:errcheck // half close, best effort
		}
		done <- struct{}{}
	}
	go cp(a, b)
	go cp(b, a)
	<-done
	<-done
}

func stdio(p uint32) error {
	v, err := dialVsock(p)
	if err != nil {
		return err
	}
	defer v.Close()
	go func() {
		io.Copy(v, os.Stdin) //nolint:errcheck // end of stdin
		if cw, ok := v.(interface{ CloseWrite() error }); ok {
			cw.CloseWrite() //nolint:errcheck // half close
		}
	}()
	_, err = io.Copy(os.Stdout, v)
	return err
}

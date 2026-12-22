//go:build linux

package main

import (
	"errors"
	"fmt"
	"io"
	"os"

	"golang.org/x/sys/unix"
)

// dialHost connects to a vsock port of the Host. net.FileConn does not know
// AF_VSOCK, so dialHost wraps the socket in an os.File. The socket is
// non-blocking: the Go poller serves it, and deadlines work.
func dialHost(port uint32) (io.ReadWriteCloser, error) {
	fd, err := unix.Socket(unix.AF_VSOCK, unix.SOCK_STREAM|unix.SOCK_CLOEXEC, 0)
	if err != nil {
		return nil, fmt.Errorf("open vsock socket: %w", err)
	}

	if err := unix.Connect(fd, &unix.SockaddrVM{CID: unix.VMADDR_CID_HOST, Port: port}); err != nil {
		return nil, errors.Join(fmt.Errorf("connect to vsock port %d: %w", port, err), unix.Close(fd))
	}

	if err := unix.SetNonblock(fd, true); err != nil {
		return nil, errors.Join(fmt.Errorf("set vsock socket non-blocking: %w", err), unix.Close(fd))
	}

	return &vsockConn{File: os.NewFile(uintptr(fd), "vsock"), fd: fd}, nil
}

// vsockConn is a vsock connection that can close its write half.
type vsockConn struct {
	*os.File
	fd int
}

// CloseWrite closes the write half: the Host reads EOF.
func (c *vsockConn) CloseWrite() error { return unix.Shutdown(c.fd, unix.SHUT_WR) }

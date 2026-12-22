//go:build !linux

package main

import (
	"errors"
	"io"
)

// errNoVsock says that this build cannot dial the Host. Only the linux build
// runs in the MicroVM. The other builds exist for the unit tests.
var errNoVsock = errors.New("vsock needs linux")

// dialHost always fails outside linux.
func dialHost(uint32) (io.ReadWriteCloser, error) { return nil, errNoVsock }

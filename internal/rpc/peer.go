package rpc

import (
	"net"
	"os"
)

// ownerOnly is a Unix socket listener that refuses the connections of another user: a connection whose peer is not the
// user of this process is closed on accept, and the server never sees it.
type ownerOnly struct {
	net.Listener
}

// Accept returns the next connection of this user. The others are closed and the wait goes on.
func (l ownerOnly) Accept() (net.Conn, error) {
	for {
		c, err := l.Listener.Accept()
		if err != nil {
			return nil, err
		}

		uc, ok := c.(*net.UnixConn)
		if ok {
			if uid, err := peerUID(uc); err == nil && int(uid) == os.Getuid() {
				return c, nil
			}
		}

		_ = c.Close()
	}
}

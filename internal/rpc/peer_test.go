package rpc

import (
	"net"
	"os"
	"path/filepath"
	"testing"
)

// peerUID reads the user of the process at the other end: here, this same test process.
func TestPeerUIDIsThisUser(t *testing.T) {
	dir, err := os.MkdirTemp("/tmp", "orq")
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() { _ = os.RemoveAll(dir) })

	sock := filepath.Join(dir, "s")

	lis, err := net.Listen("unix", sock)
	if err != nil {
		t.Fatal(err)
	}

	defer func() { _ = lis.Close() }()

	go func() {
		c, err := net.Dial("unix", sock)
		if err == nil {
			_ = c.Close()
		}
	}()

	c, err := lis.Accept()
	if err != nil {
		t.Fatal(err)
	}

	defer func() { _ = c.Close() }()

	uid, err := peerUID(c.(*net.UnixConn))
	if err != nil {
		t.Fatal(err)
	}

	if int(uid) != os.Getuid() {
		t.Errorf("peer uid = %d, want %d", uid, os.Getuid())
	}
}

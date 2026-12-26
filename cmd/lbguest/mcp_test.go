package main

import (
	"bytes"
	"context"
	"io"
	"net"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"la-boiste/internal/runtime/guestproto"
)

func TestMCP_HelpAndList(t *testing.T) {
	old := listPath
	listPath = filepath.Join(t.TempDir(), "mcp.txt")

	t.Cleanup(func() { listPath = old })

	if err := os.WriteFile(listPath, []byte("a\tstdio\tcmd\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	for args, want := range map[string]string{"list": "a\tstdio\tcmd\n", "--help": mcpHelp, "": mcpHelp} {
		var out bytes.Buffer
		if err := runMCP(context.Background(), strings.Fields(args), failDial, nil, &out); err != nil || out.String() != want {
			t.Errorf("mcp %s = %q, %v", args, out.String(), err)
		}
	}

	if err := runMCP(context.Background(), []string{"connect"}, failDial, nil, io.Discard); err == nil {
		t.Error("connect with no name: accepted")
	}
}

// connect sends the name, then the input, and closes the write half: the server
// answers after the end of its input.
func TestMCP_Connect(t *testing.T) {
	sock := filepath.Join(shortTempDir(t), "s")

	ln, err := net.Listen("unix", sock)
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()

	go func() {
		c, err := ln.Accept()
		if err != nil {
			return
		}
		defer c.Close()

		b, _ := io.ReadAll(c)
		_, _ = c.Write(append([]byte("got "), b...))
	}()

	dial := func(port uint32) (io.ReadWriteCloser, error) {
		if port != guestproto.MCPPort {
			t.Errorf("port = %d", port)
		}

		return net.Dial("unix", sock)
	}

	var out bytes.Buffer
	if err := runMCP(context.Background(), []string{"connect", "srv"}, dial, strings.NewReader("ping"), &out); err != nil {
		t.Fatal(err)
	}

	if out.String() != "got srv\nping" {
		t.Errorf("out = %q", out.String())
	}
}

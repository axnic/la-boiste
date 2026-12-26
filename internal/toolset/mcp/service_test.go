package mcp

import (
	"context"
	"io"
	"net"
	"os"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	"la-boiste/internal/config"
	"la-boiste/internal/runtime/state"
)

// startHost starts a service with Host servers only, and approves every command
// but "forbidden".
func startHost(t *testing.T, servers map[string]config.MCPServer) (*Service, string) {
	t.Helper()

	dir, err := os.MkdirTemp("/tmp", "lbm") // a socket path is short
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() { _ = os.RemoveAll(dir) })

	spec := &config.Spec{Name: "t"}
	spec.Toolset.MCP.Servers = servers

	s := NewService(state.Dir(dir), spec, nil, func(c string) (bool, error) { return c != "forbidden", nil })

	routes, err := s.Start(context.Background())
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(s.Close)

	return s, routes[0].HostSocket
}

// dial opens a connection as lbguest does, sends in, closes the write half and
// reads to the end.
func dial(t *testing.T, sock, name, in string) string {
	t.Helper()

	c, err := net.Dial("unix", sock)
	if err != nil {
		t.Fatal(err)
	}

	defer func() { _ = c.Close() }()

	_ = c.SetDeadline(time.Now().Add(10 * time.Second))

	if _, err := io.WriteString(c, name+"\n"+in); err != nil {
		t.Fatal(err)
	}

	_ = c.(*net.UnixConn).CloseWrite()

	out, err := io.ReadAll(c)
	if err != nil {
		t.Fatal(err)
	}

	return string(out)
}

func TestStdioHost(t *testing.T) {
	_, sock := startHost(t, map[string]config.MCPServer{
		"echo": {Command: "cat", Dir: "/"},
		"env": {Command: `echo "$A $PWD"`, Dir: "/usr", Workload: config.Workload{
			Env: map[string]config.Value{"A": {Literal: "from-env"}},
		}},
		"no": {Command: "forbidden", Dir: "/"},
	})

	in := "{\"raw\": true}\nnot json\x00\n" // the bytes pass as they are
	if out := dial(t, sock, "echo", in); out != in {
		t.Errorf("echo = %q", out)
	}

	if out := dial(t, sock, "env", ""); out != "from-env /usr\n" {
		t.Errorf("env = %q", out)
	}

	for _, name := range []string{"no", "unknown"} {
		if out := dial(t, sock, name, ""); out != "" {
			t.Errorf("%s = %q", name, out)
		}
	}
}

// A process that ignores the end of its input is killed, with its children.
func TestStdioKilled(t *testing.T) {
	old := grace
	grace = 100 * time.Millisecond

	t.Cleanup(func() { grace = old })

	_, sock := startHost(t, map[string]config.MCPServer{"stay": {Command: "sleep 60 & echo $!; wait", Dir: "/"}})

	pid, err := strconv.Atoi(strings.TrimSpace(dial(t, sock, "stay", "")))
	if err != nil {
		t.Fatal(err)
	}

	for range 100 {
		if syscall.Kill(pid, 0) != nil {
			return
		}

		time.Sleep(20 * time.Millisecond)
	}

	t.Errorf("the child %d still runs", pid)
}

func TestHTTPHost(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0") // stands for the port of the server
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

	port := ln.Addr().(*net.TCPAddr).Port
	s, sock := startHost(t, map[string]config.MCPServer{"web": {Command: "exec sleep 60", Dir: "/", Port: port}})

	if out := dial(t, sock, "web", "GET"); out != "got GET" {
		t.Errorf("web = %q", out)
	}

	for range 100 {
		if h := s.Report(); h.Servers[0].State == stateUp {
			return
		}

		time.Sleep(20 * time.Millisecond)
	}

	t.Errorf("state = %+v", s.Report().Servers)
}

func TestClientFiles(t *testing.T) {
	conf, list := clientFiles(map[string]config.MCPServer{
		"b": {Port: 80, Path: "/mcp"},
		"a": {Command: "x"},
	})

	want := "a\tstdio\t/usr/local/bin/lbguest mcp connect a\nb\tstreamable-http\thttp://127.0.0.1:80/mcp\n"
	if string(list) != want {
		t.Errorf("list = %q", list)
	}

	for _, part := range []string{`"command": "/usr/local/bin/lbguest"`, `"url": "http://127.0.0.1:80/mcp"`} {
		if !strings.Contains(string(conf), part) {
			t.Errorf("mcp.json misses %s:\n%s", part, conf)
		}
	}
}

package mcp

import (
	"context"
	"errors"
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

	// The Daemon can close a connection with input that it did not read: Linux
	// then reports a reset, not an end.
	out, err := io.ReadAll(c)
	if err != nil && !errors.Is(err, syscall.ECONNRESET) {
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

// freePort gives a port of the Host that nothing uses.
func freePort(t *testing.T) int {
	t.Helper()

	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}

	defer func() { _ = ln.Close() }()

	return ln.Addr().(*net.TCPAddr).Port
}

// answer stands for an HTTP server on address: it answers "got " and the input
// to each connection that sends something.
func answer(t *testing.T, address string) net.Listener {
	t.Helper()

	ln, err := net.Listen("tcp", address)
	if err != nil {
		t.Skipf("listen on %s: %v", address, err)
	}

	t.Cleanup(func() { _ = ln.Close() })

	go func() {
		for {
			c, err := ln.Accept()
			if err != nil {
				return
			}

			go func() {
				defer func() { _ = c.Close() }()

				if b, _ := io.ReadAll(c); len(b) > 0 {
					_, _ = c.Write(append([]byte("got "), b...))
				}
			}()
		}
	}()

	return ln
}

func waitState(t *testing.T, s *Service, want string) {
	t.Helper()

	for range 200 {
		if s.Report().Servers[0].State == want {
			return
		}

		time.Sleep(20 * time.Millisecond)
	}

	t.Fatalf("state = %+v, want %s", s.Report().Servers, want)
}

// The port of the server is on ::1 only, as some servers do with "localhost".
func TestHTTPHost(t *testing.T) {
	for _, host := range []string{"127.0.0.1", "[::1]"} {
		port := freePort(t)
		s, sock := startHost(t, map[string]config.MCPServer{"web": {Command: "exec sleep 60", Dir: "/", Port: port}})
		waitState(t, s, state.ServerUp)
		answer(t, host+":"+strconv.Itoa(port))

		if out := dial(t, sock, "web", "GET"); out != "got GET" {
			t.Errorf("%s: web = %q", host, out)
		}
	}
}

// The sandbox never reaches a port whose server does not run: it can belong to
// another program of the Host.
func TestHTTPHostNotRunning(t *testing.T) {
	for name, command := range map[string]string{"not approved": "forbidden", "ended": "true"} {
		port := freePort(t)
		s, sock := startHost(t, map[string]config.MCPServer{"web": {Command: command, Dir: "/", Port: port}})
		waitState(t, s, state.ServerDead)
		answer(t, "127.0.0.1:"+strconv.Itoa(port))

		if out := dial(t, sock, "web", "GET"); out != "" {
			t.Errorf("%s: the port was reached: %q", name, out)
		}
	}

	// A port that another program uses before the start.
	ln := answer(t, "127.0.0.1:0")
	s, sock := startHost(t, map[string]config.MCPServer{"web": {Command: "exec sleep 60", Dir: "/", Port: ln.Addr().(*net.TCPAddr).Port}})
	waitState(t, s, state.ServerDead)

	if out := dial(t, sock, "web", "GET"); out != "" {
		t.Errorf("busy port: the port was reached: %q", out)
	}
}

func TestRestartDead(t *testing.T) {
	flag := t.TempDir() + "/ran"
	// The first run ends at once, the next one stays.
	command := "test -e " + flag + " && exec sleep 60; touch " + flag
	s, _ := startHost(t, map[string]config.MCPServer{"web": {Command: command, Dir: "/", Port: freePort(t)}})
	waitState(t, s, state.ServerDead)
	s.RestartDead()
	waitState(t, s, state.ServerUp)
}

// Close ends a stream that the server keeps open.
func TestCloseWithOpenStream(t *testing.T) {
	port := freePort(t)
	s, sock := startHost(t, map[string]config.MCPServer{"web": {Command: "exec sleep 60", Dir: "/", Port: port}})
	waitState(t, s, state.ServerUp)

	ln, err := net.Listen("tcp", "127.0.0.1:"+strconv.Itoa(port))
	if err != nil {
		t.Fatal(err)
	}

	defer func() { _ = ln.Close() }()

	accepted := make(chan net.Conn, 1)

	go func() {
		c, err := ln.Accept()
		if err == nil {
			accepted <- c // and never answer
		}
	}()

	c, err := net.Dial("unix", sock)
	if err != nil {
		t.Fatal(err)
	}

	defer func() { _ = c.Close() }()

	_, _ = io.WriteString(c, "web\n")

	up := <-accepted
	defer func() { _ = up.Close() }()

	began := time.Now()

	s.Close()

	if d := time.Since(began); d > 2*time.Second {
		t.Errorf("Close took %s", d)
	}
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

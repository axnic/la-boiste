//go:build linux

// Command lbguest runs in the agent VM. It has the guest relays (TCP or Unix
// socket to a vsock port of the host) and the probes of the tests. It is a
// static binary: the VM has no route to install socat.
//
//	lbguest relay-tcp 127.0.0.1:5000 5000     TCP listener -> vsock port 5000
//	lbguest relay-unix /run/lb/agent.sock 6000 Unix listener (0600) -> vsock 6000
//	lbguest stdio 7002                         stdin/stdout <-> vsock 7002
//	lbguest dial HOST PORT                     TCP probe: open, refused or timeout
//	lbguest udp HOST PORT HEX                  UDP probe: send HEX, reply or no reply
//	lbguest vsock-probe PORT                   vsock probe: connect, write, read
//	lbguest hold PORT N SECONDS                open N vsock connections, hold them
//	lbguest agent-sign SOCK PUBFILE            raw sign request to an agent, any key
//	lbguest mcp-http URL                       MCP over HTTP: initialize, list, call
//	lbguest mcp-stdio PORT                     MCP over stdio through vsock
package main

import (
	"bufio"
	"bytes"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"golang.org/x/crypto/ssh"
	"golang.org/x/crypto/ssh/agent"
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
	case "dial":
		dial(arg(a, 0), arg(a, 1))
	case "udp":
		udpProbe(arg(a, 0), arg(a, 1), arg(a, 2))
	case "vsock-probe":
		vsockProbe(port(arg(a, 0)))
	case "hold":
		hold(port(arg(a, 0)), arg(a, 1), arg(a, 2))
	case "agent-sign":
		err = agentSign(arg(a, 0), arg(a, 1))
	case "mcp-http":
		err = mcpHTTP(arg(a, 0))
	case "mcp-stdio":
		err = mcpStdio(port(arg(a, 0)))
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

// dial prints the result of one TCP connect: refused, timeout, error, or
// open followed by what a short HTTP request gets: data (a real peer answered),
// eof or silent. The network layer of microsandbox completes the handshake of
// some ports (80) for every address before its policy decides, so "open"
// alone does not prove a route.
func dial(host, p string) {
	c, err := net.DialTimeout("tcp", net.JoinHostPort(host, p), 3*time.Second)
	switch {
	case err == nil:
		defer c.Close()
		c.SetDeadline(time.Now().Add(3 * time.Second)) //nolint:errcheck // tcp conn
		_, werr := fmt.Fprintf(c, "GET / HTTP/1.0\r\nHost: %s\r\n\r\n", host)
		b := make([]byte, 32)
		n, rerr := c.Read(b)
		switch {
		case n > 0:
			fmt.Printf("open data %q\n", strings.SplitN(string(b[:n]), "\n", 2)[0])
		case isTimeout(rerr):
			fmt.Printf("open silent write_err=%v\n", werr)
		default:
			fmt.Printf("open eof err=%v write_err=%v\n", rerr, werr)
		}
	case errors.Is(err, unix.ECONNREFUSED):
		fmt.Println("refused")
	case isTimeout(err):
		fmt.Println("timeout")
	default:
		fmt.Println("error", err)
	}
}

// udpProbe sends one datagram and waits 3 s for one back. It prints
// "reply N bytes", "no reply" (timeout), "refused" (ICMP) or "error".
func udpProbe(host, p, payload string) {
	b, err := hex.DecodeString(payload)
	if err != nil {
		fail("bad hex payload")
	}
	c, err := net.Dial("udp", net.JoinHostPort(host, p))
	if err != nil {
		fmt.Println("error", err)
		return
	}
	defer c.Close()
	c.SetDeadline(time.Now().Add(3 * time.Second)) //nolint:errcheck // udp conn
	if _, err := c.Write(b); err != nil {
		fmt.Println("error", err)
		return
	}
	buf := make([]byte, 1500)
	n, err := c.Read(buf)
	switch {
	case n > 0:
		fmt.Printf("reply %d bytes\n", n)
	case isTimeout(err):
		fmt.Println("no reply")
	case errors.Is(err, unix.ECONNREFUSED):
		fmt.Println("refused")
	default:
		fmt.Println("error", err)
	}
}

func isTimeout(err error) bool {
	var ne net.Error
	return errors.As(err, &ne) && ne.Timeout()
}

// vsockProbe connects, writes a line and waits 3 s for a byte. It prints what
// the guest sees: connect error, eof, data, or timeout.
func vsockProbe(p uint32) {
	start := time.Now()
	type res struct {
		c   net.Conn
		err error
	}
	ch := make(chan res, 1)
	go func() { c, err := dialVsock(p); ch <- res{c, err} }()
	var r res
	select {
	case r = <-ch:
	case <-time.After(5 * time.Second):
		fmt.Printf("connect=hang after_ms=%d\n", time.Since(start).Milliseconds())
		return
	}
	if r.err != nil {
		fmt.Printf("connect=error err=%q after_ms=%d\n", r.err, time.Since(start).Milliseconds())
		return
	}
	defer r.c.Close()
	fmt.Printf("connect=ok after_ms=%d\n", time.Since(start).Milliseconds())
	_, werr := r.c.Write([]byte("GET / HTTP/1.0\r\n\r\n"))
	r.c.SetReadDeadline(time.Now().Add(3 * time.Second)) //nolint:errcheck // a file conn supports deadlines
	b := make([]byte, 64)
	n, rerr := r.c.Read(b)
	switch {
	case n > 0:
		fmt.Printf("read=data first=%q write_err=%v\n", strings.SplitN(string(b[:n]), "\r\n", 2)[0], werr)
	case isTimeout(rerr):
		fmt.Printf("read=timeout write_err=%v\n", werr)
	default:
		fmt.Printf("read=eof err=%v write_err=%v\n", rerr, werr)
	}
}

// MCP requests of the probe: initialize, initialized, tools/list, tools/call echo.
var mcpMsgs = []string{
	`{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-06-18","capabilities":{},"clientInfo":{"name":"lbguest","version":"1"}}}`,
	`{"jsonrpc":"2.0","method":"notifications/initialized"}`,
	`{"jsonrpc":"2.0","id":2,"method":"tools/list"}`,
	`{"jsonrpc":"2.0","id":3,"method":"tools/call","params":{"name":"echo","arguments":{"message":"lb-echo-42"}}}`,
}

// report prints one line per answer: id, server name, tool count, echo text.
func report(id int, raw []byte) {
	var m struct {
		Result struct {
			ServerInfo struct{ Name string } `json:"serverInfo"`
			Tools      []struct{ Name string }
			Content    []struct{ Text string }
		}
		Error *struct{ Message string }
	}
	if err := json.Unmarshal(raw, &m); err != nil {
		fmt.Printf("id=%d bad_json=%q\n", id, string(raw))
		return
	}
	if m.Error != nil {
		fmt.Printf("id=%d error=%q\n", id, m.Error.Message)
		return
	}
	switch id {
	case 1:
		fmt.Printf("initialize server=%q\n", m.Result.ServerInfo.Name)
	case 2:
		fmt.Printf("tools/list count=%d\n", len(m.Result.Tools))
	case 3:
		t := ""
		if len(m.Result.Content) > 0 {
			t = m.Result.Content[0].Text
		}
		fmt.Printf("tools/call echo=%q\n", t)
	}
}

func mcpHTTP(url string) error {
	session := ""
	for i, msg := range mcpMsgs {
		req, _ := http.NewRequest("POST", url, strings.NewReader(msg))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Accept", "application/json, text/event-stream")
		if session != "" {
			req.Header.Set("Mcp-Session-Id", session)
		}
		c := http.Client{Timeout: 20 * time.Second}
		res, err := c.Do(req)
		if err != nil {
			return err
		}
		body, _ := io.ReadAll(res.Body)
		res.Body.Close()
		if s := res.Header.Get("Mcp-Session-Id"); s != "" {
			session = s
		}
		if i == 1 { // notification: no answer
			continue
		}
		if res.StatusCode != 200 {
			return fmt.Errorf("%s: status %d: %s", msg[:40], res.StatusCode, body)
		}
		id := map[int]int{0: 1, 2: 2, 3: 3}[i]
		report(id, sseData(body))
	}
	return nil
}

// sseData returns the JSON of an answer, plain or as an SSE "data:" line.
func sseData(b []byte) []byte {
	if !bytes.Contains(b, []byte("data:")) {
		return b
	}
	for _, l := range strings.Split(string(b), "\n") {
		if d, ok := strings.CutPrefix(l, "data:"); ok {
			return []byte(strings.TrimSpace(d))
		}
	}
	return b
}

func mcpStdio(p uint32) error {
	v, err := dialVsock(p)
	if err != nil {
		return err
	}
	defer v.Close()
	r := bufio.NewReader(v)
	v.SetDeadline(time.Now().Add(60 * time.Second)) //nolint:errcheck // a file conn supports deadlines
	for i, msg := range mcpMsgs {
		if _, err := io.WriteString(v, msg+"\n"); err != nil {
			return err
		}
		if i == 1 {
			continue
		}
		want := map[int]int{0: 1, 2: 2, 3: 3}[i]
		for { // skip notifications and logs of the server
			line, err := r.ReadBytes('\n')
			if err != nil {
				return fmt.Errorf("read answer %d: %w", want, err)
			}
			var m struct{ ID *int }
			if json.Unmarshal(line, &m) == nil && m.ID != nil && *m.ID == want {
				report(want, line)
				break
			}
		}
	}
	return nil
}

// hold opens n connections to a vsock port, one after the other, and keeps
// the open ones for secs seconds. It prints how many opened and the first error.
func hold(p uint32, ns, secs string) {
	n, _ := strconv.Atoi(ns)
	d, _ := strconv.Atoi(secs)
	var conns []net.Conn
	var first error
	failed := 0
	for i := 0; i < n; i++ {
		c, err := dialVsock(p)
		if err != nil {
			failed++
			if first == nil {
				first = fmt.Errorf("connection %d: %w", i+1, err)
			}
			continue
		}
		conns = append(conns, c)
	}
	fmt.Printf("opened=%d failed=%d first_error=%q\n", len(conns), failed, fmt.Sprint(first))
	time.Sleep(time.Duration(d) * time.Second)
	alive := 0
	for _, c := range conns {
		c.SetReadDeadline(time.Now().Add(10 * time.Millisecond)) //nolint:errcheck // probe
		if _, err := c.Read(make([]byte, 1)); isTimeout(err) {
			alive++
		}
		c.Close()
	}
	fmt.Printf("alive_after_hold=%d\n", alive)
}

// agentSign sends a sign request for the key of pubfile, even when the agent
// does not list it (ssh-keygen does not send such a request).
func agentSign(sock, pubfile string) error {
	b, err := os.ReadFile(pubfile)
	if err != nil {
		return err
	}
	k, _, _, _, err := ssh.ParseAuthorizedKey(b)
	if err != nil {
		return err
	}
	c, err := net.Dial("unix", sock)
	if err != nil {
		return err
	}
	defer c.Close()
	sig, err := agent.NewClient(c).Sign(k, []byte("lb-data"))
	if err != nil {
		return fmt.Errorf("sign refused: %w", err)
	}
	if err := k.Verify([]byte("lb-data"), sig); err != nil {
		return err
	}
	fmt.Println("signed")
	return nil
}

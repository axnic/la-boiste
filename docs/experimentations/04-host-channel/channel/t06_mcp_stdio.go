package main

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"la-boiste/experimentations/hostchannel/internal/vm"
	experiment "la-boiste/experimentations/sdk"
)

// MCPStdio is T6: the test MCP over stdio, raw end to end.
type MCPStdio struct{ base }

var _ = experiment.Register(&MCPStdio{base{Info: experiment.Info{
	ID: "T6", Name: "mcp-stdio", Domain: "mcp",
	Description: "The agent VM runs the MCP command `lbguest stdio 7002` (stdio <-> vsock). The daemon relays to the MCP VM, where socat starts one stdio server per connection. initialize, tools/list and tools/call echo work; two connections give two server processes.",
}}})

func (x *MCPStdio) Run(e *experiment.E) {
	var v, mv *vm.VM
	var stdioPort int
	if e.Step("start-mcp-vm", func() (err error) { mv, _, stdioPort, err = x.mcpVM(e, "t6"); return }) != nil {
		return
	}
	if e.Step("start-daemon-and-vm", func() (err error) {
		h, err := x.newHost(e, "t6", Config{TCP: []TCPConf{{Name: "mcp-stdio", Port: portMCPStdio,
			Target: fmt.Sprintf("127.0.0.1:%d", stdioPort)}}})
		if err != nil {
			return err
		}
		v, err = h.up(e)
		return err
	}) != nil {
		return
	}
	var out string
	if e.Step("mcp-session", func() (err error) {
		out, err = x.vmOK(e, v, fmt.Sprintf("%s mcp-stdio %d", guestBin, portMCPStdio))
		return
	}) != nil {
		return
	}
	checkMCP(e, out)
	e.Step("one-process-per-connection", func() error {
		count := func() (int, error) {
			r, err := mv.Exec(bg, "pgrep -f 'mcp-server-everything stdio' | wc -l", 30*time.Second)
			if err != nil {
				return 0, err
			}
			// pgrep -f also lists socat and the shell of this exec (their
			// command lines hold the pattern): compare before and during.
			return strconv.Atoi(strings.TrimSpace(r.Stdout))
		}
		before, err := count()
		if err != nil {
			return err
		}
		// Two idle stdio connections, held 15 s, each in its own exec (run
		// from goroutines: an exec waits for its command).
		for i := 0; i < 2; i++ {
			go v.Exec(bg, fmt.Sprintf("sleep 15 | %s stdio %d > /dev/null 2>&1", guestBin, portMCPStdio), time.Minute) //nolint:errcheck // counted below
		}
		var during int
		_, err = waitUntil(10*time.Second, 500*time.Millisecond, func() error {
			if during, err = count(); err != nil {
				return err
			}
			if during < before+2 {
				return fmt.Errorf("%d processes", during)
			}
			return nil
		})
		e.Log("stdio server processes (with socat): before=%d during two connections=%d", before, during)
		return err
	})
}

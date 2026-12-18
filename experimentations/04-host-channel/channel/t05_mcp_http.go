package main

import (
	"fmt"
	"strings"
	"time"

	"la-boiste/experimentations/hostchannel/internal/vm"
	experiment "la-boiste/experimentations/sdk"
)

// MCPHTTP is T5: the test MCP over HTTP, served by the MCP VM.
type MCPHTTP struct{ base }

var _ = experiment.Register(&MCPHTTP{base{Info: experiment.Info{
	ID: "T5", Name: "mcp-http", Domain: "mcp",
	Description: "The agent VM calls the reference MCP server (HTTP mode, in the MCP VM) at http://127.0.0.1:7001/mcp: guest relay -> vsock -> daemon -> port published by the MCP VM. initialize, tools/list and tools/call echo work; the agent VM has no direct route to the MCP VM.",
}}})

func (x *MCPHTTP) Run(e *experiment.E) {
	var v *vm.VM
	var httpPort int
	if e.Step("start-mcp-vm", func() (err error) { _, httpPort, _, err = x.mcpVM(e, "t5"); return }) != nil {
		return
	}
	if e.Step("start-daemon-and-vm", func() (err error) {
		h, err := x.newHost(e, "t5", Config{TCP: []TCPConf{{Name: "mcp-http", Port: portMCPHTTP,
			Target: fmt.Sprintf("127.0.0.1:%d", httpPort), GuestListen: fmt.Sprintf("127.0.0.1:%d", portMCPHTTP)}}})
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
		out, err = x.vmOK(e, v, fmt.Sprintf("%s mcp-http http://127.0.0.1:%d/mcp", guestBin, portMCPHTTP))
		return
	}) != nil {
		return
	}
	checkMCP(e, out)
	e.Step("no-direct-route-to-mcp-vm", func() error {
		gw, err := v.Gateway(bg)
		if err != nil {
			return err
		}
		r, _ := v.Exec(bg, fmt.Sprintf("%s dial %s %d", guestBin, gw, httpPort), 30*time.Second)
		res := strings.TrimSpace(r.Stdout)
		e.Log("dial MCP VM port %s:%d -> %s", gw, httpPort, res)
		if reached(res) {
			return fmt.Errorf("the agent VM reaches the MCP VM port directly")
		}
		return nil
	})
}

// checkMCP checks the output of `lbguest mcp-http` or `lbguest mcp-stdio`.
func checkMCP(e *experiment.E, out string) {
	has := func(s string) error {
		if !strings.Contains(out, s) {
			return fmt.Errorf("no %q in %q", s, out)
		}
		return nil
	}
	e.Step("initialize", func() error { return has(`initialize server="mcp-servers/everything"`) })
	e.Step("tools-list", func() error {
		var n int
		for _, l := range strings.Split(out, "\n") {
			if _, err := fmt.Sscanf(l, "tools/list count=%d", &n); err == nil {
				break
			}
		}
		if n == 0 {
			return fmt.Errorf("no tool listed: %q", out)
		}
		e.Log("tools listed: %d", n)
		return nil
	})
	e.Step("tool-call-echo", func() error { return has("lb-echo-42") })
}

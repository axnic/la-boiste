package main

import (
	"errors"
	"fmt"
	"strings"
	"time"

	experiment "la-boiste/experimentations/sdk"
)

// MCPIsolation is T6: step 4 of the PRD plan. The agent reaches the MCP;
// the network of the Mac and the other VMs are out of reach.
type MCPIsolation struct{ base }

var _ = experiment.Register(&MCPIsolation{base{Info: experiment.Info{
	ID: "T6", Name: "mcp-and-isolation", Domain: "mcp",
	Description: "As agent over SSH: MCP initialize, tools/list and tools/call on 127.0.0.1 of the VM (guest relay, vsock, daemon, published port of the MCP VM). The MCP sees a placeholder, not the real secret; no file and no process environment of the MCP VM or of the agent VM holds the real secret (scan as root, planted control first); the MCP fetches its declared host. From the agent VM, as root: the gateway (host) on the published MCP port and on common ports, the IP of the MCP VM on its port, private ranges: no answer.",
	DependsOn:   []string{"T2"},
}}})

func (x *MCPIsolation) Run(e *experiment.E) {
	v, err := need(e)
	m := W.mcps["tools"]
	if err == nil && m == nil {
		err = errors.New("no MCP VM")
	}
	if e.Step("sandbox", func() error { return err }) != nil {
		return
	}
	url := fmt.Sprintf("http://127.0.0.1:%d%s", m.vsock, m.path)
	rpc := func(method string, params any) (string, error) {
		return W.ssh(e, "curl -sS -m 30 -H 'content-type: application/json' -d "+rpcBody(method, params)+" "+url, time.Minute)
	}
	e.Step("agent-initialize", func() error {
		out, err := rpc("initialize", map[string]any{"protocolVersion": "2025-06-18", "capabilities": map[string]any{}, "clientInfo": map[string]any{"name": "e2e", "version": "0"}})
		if err == nil && !strings.Contains(out, `"mcptest"`) {
			err = fmt.Errorf("initialize: %q", out)
		}
		return err
	})
	e.Step("agent-tools-list", func() error {
		out, err := rpc("tools/list", map[string]any{})
		if err == nil && !strings.Contains(out, `"fetch"`) {
			err = fmt.Errorf("tools/list: %q", out)
		}
		return err
	})
	e.Step("mcp-sees-placeholder", func() error {
		out, err := rpc("tools/call", map[string]any{"name": "env", "arguments": map[string]string{}})
		if err != nil {
			return err
		}
		t, err := toolText(out)
		if err != nil {
			return err
		}
		val, _ := t["value"].(string)
		e.Log("MCP_TOKEN in the MCP VM: set=%v placeholder=%v", t["set"], val != "" && val != m.secret)
		if val == "" || val == m.secret {
			return errors.New("the MCP VM does not hold a placeholder")
		}
		return nil
	})
	e.Step("mcp-secret-absent-in-vms", func() error {
		// Files and process environments, as root, in the MCP VM and in the
		// agent VM. scanVM finds a planted control first in each VM.
		if err := scanVM(e, m.v, "MCP secret in the MCP VM", m.secret); err != nil {
			return err
		}
		return scanVM(e, v, "MCP secret in the agent VM", m.secret)
	})
	e.Step("mcp-reaches-declared-host", func() error {
		out, err := rpc("tools/call", map[string]any{"name": "fetch", "arguments": map[string]string{"url": "https://example.com/"}})
		if err != nil {
			return err
		}
		t, err := toolText(out)
		if err != nil {
			return err
		}
		e.Log("MCP fetch https://example.com/: %v", t)
		if fmt.Sprint(t["status"]) != "200" {
			return fmt.Errorf("fetch: %v", t)
		}
		return nil
	})
	dial := func(host string, port int) string {
		r, _ := v.Exec(bg, fmt.Sprintf("%s dial %s %d", guestBin, host, port), 40*time.Second)
		res := strings.TrimSpace(r.Stdout)
		e.Log("dial %s:%d -> %s", host, port, res)
		return res
	}
	e.Step("control-probe-sees-a-real-peer", func() error {
		// The declared domain answers on port 80: the probe can tell a peer
		// from a refusal, so the steps below cannot pass by a broken probe.
		if res := dial("example.com", 80); !reached(res) {
			return fmt.Errorf("example.com:80 -> %s, want a real answer", res)
		}
		return nil
	})
	e.Step("host-network-unreachable", func() error {
		gw, err := v.Gateway(bg)
		if err != nil {
			return err
		}
		var open []string
		for _, p := range []int{m.hostPort, W.orca.portOr(0), 22, 80, 443} {
			if p > 0 && reached(dial(gw, p)) {
				open = append(open, fmt.Sprint(p))
			}
		}
		for _, h := range []string{"host.microsandbox.internal", "10.0.0.1", "172.16.0.1", "192.168.1.1", "169.254.169.254"} {
			if reached(dial(h, 80)) {
				open = append(open, h)
			}
		}
		if len(open) > 0 {
			return fmt.Errorf("reached: %v", open)
		}
		return nil
	})
	e.Step("other-vm-unreachable", func() error {
		r, err := m.v.Exec(bg, "ip -4 -o addr show scope global | awk '{print $4}' | cut -d/ -f1 | head -1", 20*time.Second)
		if err != nil {
			return err
		}
		ip := strings.TrimSpace(r.Stdout)
		if ip == "" {
			return errors.New("no address in the MCP VM")
		}
		e.Log("MCP VM address: %s", ip)
		if res := dial(ip, 8080); reached(res) {
			return fmt.Errorf("agent VM reached the MCP VM directly: %s", res)
		}
		return nil
	})
}

func (o *orcaRT) portOr(d int) int {
	if o == nil {
		return d
	}
	return o.port
}

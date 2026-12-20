package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strings"
	"time"

	ms "github.com/superradcompany/microsandbox/sdk/go"

	"la-boiste/experimentations/endtoend/internal/spec"
	"la-boiste/experimentations/endtoend/internal/vm"
	experiment "la-boiste/experimentations/sdk"
)

// mcpVM is one MCP server of the template in its own VM (experiment 05):
// its secret is a placeholder in the VM; microsandbox puts the real value in
// the requests to the allowed hosts only. Its port is published on
// 127.0.0.1 of the host; the daemon relays it over vsock to the agent VM.
type mcpVM struct {
	name     string
	v        *vm.VM
	hostPort int
	vsock    uint32
	secret   string // the real value (host side)
	path     string
}

const mcpGuestBin = "/opt/lb/mcptest"

func startMCP(e *experiment.E, name string, m spec.MCP, vsock uint32) (*mcpVM, error) {
	img, err := m.ImageRef()
	if err != nil {
		return nil, err
	}
	_, _, bin, err := binaries()
	if err != nil {
		return nil, err
	}
	// mcptest reads one secret variable: the first of the template.
	var secretVar string
	var entries []ms.SecretEntry
	r := &mcpVM{name: vm.Prefix + "mcp-" + name, vsock: vsock, path: m.Path}
	for _, sn := range sortedKeys(m.Secrets) {
		s := m.Secrets[sn]
		val := newValue("mcp")
		os.Setenv(s.From.Env, val) // the source of the template: the host environment
		if secretVar == "" {
			secretVar, r.secret = sn, val
		}
		entries = append(entries, ms.Secret.Env(sn, os.Getenv(s.From.Env), ms.SecretEnvOptions{Allow: s.Allow}))
	}
	if r.hostPort, err = freePort(); err != nil {
		return nil, err
	}
	cfg := &ms.NetworkConfig{DefaultEgress: ms.PolicyActionDeny}
	for _, d := range sortedKeys(m.Network.Allow) {
		if m.Network.Allow[d] {
			cfg.Rules = append(cfg.Rules, ms.PolicyRule{Action: ms.PolicyActionAllow, Direction: ms.PolicyDirectionEgress, Destination: d})
		}
	}
	var extra []ms.SandboxOption
	if len(entries) > 0 {
		extra = append(extra, ms.WithSecrets(entries...))
	}
	vm.Remove(bg, r.name) //nolint:errcheck // left by a crashed run
	if r.v, err = vm.Create(bg, e, vm.Options{Name: r.name, Image: img, Network: cfg,
		Publish: map[int]int{m.Port: r.hostPort}, Extra: extra}); err != nil {
		return nil, err
	}
	data, err := os.ReadFile(bin)
	if err != nil {
		return nil, err
	}
	if _, err := rootOK(e, r.v, "mkdir -p /opt/lb"); err != nil {
		return nil, err
	}
	if err := r.v.WriteFile(bg, mcpGuestBin, data); err != nil {
		return nil, err
	}
	if err := r.v.Spawn(bg, fmt.Sprintf("chmod 755 %s && exec %s :%d %s > /var/log/mcptest.log 2>&1", mcpGuestBin, mcpGuestBin, m.Port, secretVar)); err != nil {
		return nil, err
	}
	if _, err := waitUntil(30*time.Second, 300*time.Millisecond, func() error {
		_, err := r.hostRPC("initialize", map[string]any{})
		return err
	}); err != nil {
		out, _ := r.v.Exec(bg, "tail -5 /var/log/mcptest.log", time.Minute)
		return nil, fmt.Errorf("mcptest does not answer: %v; log: %s", err, out.Out())
	}
	e.Log("mcp %s up: vm=%s published=127.0.0.1:%d vsock=%d", name, r.name, r.hostPort, vsock)
	return r, nil
}

// hostRPC calls the MCP from the host (readiness check only).
func (r *mcpVM) hostRPC(method string, params any) (json.RawMessage, error) {
	body, _ := json.Marshal(map[string]any{"jsonrpc": "2.0", "id": 1, "method": method, "params": params})
	c := http.Client{Timeout: 5 * time.Second}
	resp, err := c.Post(fmt.Sprintf("http://127.0.0.1:%d%s", r.hostPort, r.path), "application/json", bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	var out struct {
		Result json.RawMessage `json:"result"`
	}
	return out.Result, json.NewDecoder(resp.Body).Decode(&out)
}

// rpcBody is a JSON-RPC request, quoted for a shell.
func rpcBody(method string, params any) string {
	b, _ := json.Marshal(map[string]any{"jsonrpc": "2.0", "id": 1, "method": method, "params": params})
	return shQuote(string(b))
}

// toolText extracts the text of the first content of a tools/call answer.
func toolText(raw string) (map[string]any, error) {
	var out struct {
		Result struct {
			Content []struct {
				Text string `json:"text"`
			} `json:"content"`
		} `json:"result"`
	}
	if err := json.Unmarshal([]byte(strings.TrimSpace(raw)), &out); err != nil || len(out.Result.Content) == 0 {
		return nil, fmt.Errorf("not a tool answer: %q", trunc(raw, 300))
	}
	var m map[string]any
	err := json.Unmarshal([]byte(out.Result.Content[0].Text), &m)
	return m, err
}

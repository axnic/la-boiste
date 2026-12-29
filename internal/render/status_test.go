package render

import (
	"bytes"
	"testing"

	"la-boiste/internal/config"
	"la-boiste/internal/environment"
)

// Servers that share their state and their sandbox: the box says it once and
// lists the names. The registries are a box too.
func TestStatusToolsets(t *testing.T) {
	s := environment.Status{
		Name: "demo", Ready: true, Sandbox: "running", Setup: environment.SetupDone,
		Services: []environment.Service{{Name: "registry", State: environment.ServiceRunning, Detail: "proxy", Requests: 41, Bytes: 5 << 20}},
		MCP: []environment.MCPServer{
			{Name: "grafana", State: "idle", Unsandboxed: true},
			{Name: "kubernetes", State: "idle", Unsandboxed: true},
		},
		Registries: []environment.Registry{
			{Host: "ghcr.io", Username: "me", Push: []string{"ghcr.io/acme/*"}, Password: config.Source{Env: "GHCR_TOKEN"}},
			{Host: "registry.example.com", Username: "ci", Password: config.Source{Command: "pass show ci"}},
		},
		Stale: []environment.StaleItem{},
	}
	s.Daemon.Running, s.Daemon.PID = true, 7

	var out bytes.Buffer
	Status(New(&out, &out, "never"), s)

	expected := `demo  running, up less than a second, up to date

┌ Daemon · 1 service running  pid 7
│   registry  running  proxy, 5.0 MiB transferred, 41 requests
└─
┌ MCP servers · 2 on the Host · all idle, all unsandboxed
│   grafana
│   kubernetes
└─ idle: one process starts for each connection. ⚠ la-boiste plan shows how to sandbox them.
┌ Registries · 2 through the proxy
│   ghcr.io               user me
│   └─ push  ghcr.io/acme/*
│   registry.example.com  user ci  no push
└─ 5.0 MiB transferred, 41 requests since the daemon started (all registries)
`
	if got := out.String(); got != expected {
		t.Errorf("got:\n%s\nwant:\n%s", got, expected)
	}
}

// No daemon: the toolsets come from the file, and the box says that nothing
// started.
func TestStatusToolsetsStopped(t *testing.T) {
	s := environment.Status{
		Name: "demo", Sandbox: "absent", Services: []environment.Service{},
		MCP:        []environment.MCPServer{{Name: "a", Unsandboxed: true}, {Name: "b", Unsandboxed: true}},
		Registries: []environment.Registry{{Host: "ghcr.io", Username: "me"}},
	}

	var out bytes.Buffer
	Status(New(&out, &out, "never"), s)

	expected := `demo  stopped

– Sandbox  absent
┌ Daemon · not running
└─
┌ MCP servers · 2 declared on the Host, unsandboxed · not started
│   a
│   b
└─
┌ Registries · 1 declared · not started
│   ghcr.io  user me  no push
└─

  la-boiste start demo
`
	if got := out.String(); got != expected {
		t.Errorf("got:\n%s\nwant:\n%s", got, expected)
	}
}

// Servers that differ: one line each, and a footer about the Host ones.
func TestStatusMCPMixed(t *testing.T) {
	s := environment.Status{Ready: true, Sandbox: "running"}
	s.Daemon.Running = true
	s.MCP = []environment.MCPServer{
		{Name: "github", MicroVM: "running", HTTP: true, State: "up"},
		{Name: "kubernetes", State: "up", Processes: 2, Unsandboxed: true},
		{Name: "grafana", State: "idle", Unsandboxed: true},
		{Name: "elastic", State: "dead", Unsandboxed: true},
	}

	var out bytes.Buffer
	WriteGrouped(&out, Pen(false), mcpGrouped(Pen(false), s))

	expected := `┌ MCP servers · 4 · 1 down
│   github      running      MicroVM running  HTTP, one process
│   kubernetes  running      Host             2 processes
│   grafana     idle         Host
│ ✗ elastic     down         Host             see la-boiste logs
└─ ⚠ 3 servers on the Host run unsandboxed
`
	if got := out.String(); got != expected {
		t.Errorf("got:\n%s\nwant:\n%s", got, expected)
	}
}

// The image of a server is in the box, and only when it needs a look.
func TestStatusMCPImages(t *testing.T) {
	s := environment.Status{
		Name: "demo", Sandbox: "absent",
		MCP: []environment.MCPServer{
			{Name: "context7", MicroVM: "absent"},
			{Name: "memex", Unsandboxed: true},
			{Name: "old", MicroVM: "absent"},
			{Name: "ready", MicroVM: "absent"},
			{Name: "web", MicroVM: "absent"},
		},
		Images: map[string]environment.ImageState{
			"sandbox": environment.ImageMissing, "mcp-context7": environment.ImageMissing, "mcp-old": environment.ImageStale,
			"mcp-ready": environment.ImageCurrent, "mcp-web": environment.ImageReference,
		},
		ImageRefs: map[string]environment.ImageRef{"mcp-web": {Ref: "web:1"}},
	}

	var out bytes.Buffer
	Status(New(&out, &out, "never"), s)

	expected := `demo  stopped

– Sandbox  absent
┌ Daemon · not running
└─
┌ Images · 5
│   sandbox       not built   start builds it
│   mcp-context7  not built   start builds it
│ ! mcp-old       stale       its inputs changed
│   mcp-ready     up to date
│   mcp-web       not pulled  web:1
└─
┌ MCP servers · 5
│   context7  not built    start builds it
│   memex     not running  Host
│ ! old       not running  MicroVM absent   image stale
│   ready     not running  MicroVM absent
│   web       not pulled   web:1: msb pulls it at the first start
└─ ⚠ 1 server on the Host runs unsandboxed

  la-boiste start demo
`
	if got := out.String(); got != expected {
		t.Errorf("got:\n%s\nwant:\n%s", got, expected)
	}
}

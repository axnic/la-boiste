// Private network: an MCP server that reads a cluster on your local network.

package lb

import (
	"list"
	"la-boiste.dev/boiste"
)

name: "homelab"

// --- Volumes -----------------------------------------------------------------

volumes: {
	work:   {kind: "dir"}
	claude: {kind: "dir"}
}

// --- Sandbox -----------------------------------------------------------------

// The sandbox has no access to the cluster. Only the MCP server has it.
sandbox: {
	// Sign-in and history of Claude Code survive a rebuild.
	(boiste.#ClaudeCode & {#volume: volumes.claude}).out

	image: from: mise: {
		harness: ["claude"]
	}

	mounts: {
		"/home/agent/work": volumes.work
	}

	allowOutbound: list.Concat([boiste.outbounds.Anthropic, [
		"github.com",
	]])
}

// --- Toolset: MCP servers ----------------------------------------------------

toolset: mcp: servers: kubernetes: {
	transport: "stdio"
	image: from: "example/mcp-kubernetes:<version>"
	resources: {cpus: 1, memory: "512M"}
	env: KUBECONFIG: "/etc/mcp/kubeconfig"

	// A private address opens your local network. "plan" must warn you.
	allowOutbound: ["192.168.1.20:6443"]

	// One file of the Host, "ro" by default. A credential, not code.
	mounts: "/etc/mcp/kubeconfig": {kind: "file", path: "~/.kube/mcp-readonly"}
}

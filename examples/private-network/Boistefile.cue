// Private network: an MCP server that reads a cluster on your local network.

package lb

import (
	"la-boiste.dev/boiste/agentic"
	"la-boiste.dev/boiste/mise"
)

name: "homelab"

// --- Volumes -----------------------------------------------------------------

volumes: {
	work: kind:   "dir"
	claude: kind: "dir"
}

// --- Sandbox -----------------------------------------------------------------

// The sandbox has no access to the cluster. Only the MCP server has it.
sandbox: {
	// Claude Code in the managed image. Its sign-in and history survive a rebuild.
	_claude: agentic.claude.#use & {#state: volumes.claude}
	_claude.out
	(mise.#Image & _claude.#mise).out

	mounts: "/home/agent/work": volumes.work

	allowOutbound:
		agentic.claude.outbounds &
			{
				"github.com": true
			}
}

// --- Toolset: MCP servers ----------------------------------------------------

toolset: mcp: servers: kubernetes: {
	transport: "stdio"
	image: from: "example/mcp-kubernetes:1.0.0"
	resources: {cpus: 1, memory: "512M"}
	env: KUBECONFIG: "/etc/mcp/kubeconfig"

	// A private address opens your local network. "plan" must warn you.
	allowOutbound: {"192.168.1.20:6443": true}

	// One file of the Host, "ro" by default. A credential, not code.
	mounts: "/etc/mcp/kubeconfig": {kind: "file", path: "~/.kube/mcp-readonly"}
}

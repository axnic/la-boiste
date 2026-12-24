// Audit of an untrusted third-party repository.
// Claude Code in the sandbox, one service API key held by an MCP server
// (the sandbox never holds it), minimal network: Claude Code hosts only.

package lb

import (
	"list"
	"la-boiste.dev/boiste"
)

name: "audit-untrusted"

// --- Volumes -----------------------------------------------------------------

volumes: {
	// The repository under audit. A disk volume is an image file on the Host,
	// not a folder that a Host tool can walk.
	work: {kind: "disk", size: "4G"}
	// Claude Code sign-in and settings. Readable by the agent (see security model).
	claude: {kind: "dir"}
}

// --- Sandbox -----------------------------------------------------------------

sandbox: {
	(boiste.claude.#use & {#state: volumes.claude}).out

	mounts: "/home/agent/work": volumes.work

	// Closed build: no repository code runs at build time.
	image: build: allowOutbound: list.Concat([
		boiste.mise.base,
		boiste.mise.npm,
	])

	// The agent reaches only the Claude Code hosts.
	// No domain rule on another port, so strict mode stays on.
	allowOutbound: boiste.claude.outbounds
}

// --- Toolset: one MCP server that holds the service key ----------------------

toolset: mcp: servers: {
	svc: {
		transport: "stdio"
		// Third-party image: it is untrusted too.
		image: from: "ghcr.io/example/svc-mcp:1.0.0"
		// The key lives only in this MicroVM. The sandbox gets no placeholder.
		secrets: SERVICE_API_KEY: {
			from: file: "~/.config/audit/service-key"
			sendTo: ["api.service.example"]
		}
		// Only the service host, on port 443 (strict mode stays on).
		allowOutbound: (boiste.#OnPort & {#port: 443, #hosts: ["api.service.example"]}).out
	}
}

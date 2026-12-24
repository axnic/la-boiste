// Audit of an untrusted third-party repository: Claude Code, one service API key
// the agent never reads, one MCP server, minimal network. No forge, no signing key.
package lb

import (
	"list"
	"la-boiste.dev/boiste"
)

name: "audit-untrusted"

// Sandbox state (Claude sign-in, history) and the work folder with the untrusted code.
volumes: {
	claude: {kind: "dir"}
	work:   {kind: "dir"}
}

// Only the build hosts that a managed image with Claude Code needs.
// No build list would reach the public Internet (see boiste-library.md).
allowOutbound: []

sandbox: {
	(boiste.claude.#use & {#state: volumes.claude}).out

	image: build: allowOutbound: list.Concat([boiste.mise.base, boiste.mise.npm])

	mounts: "/home/agent/work": volumes.work

	// The service key: the sandbox gets a placeholder, msb sends the real value to sendTo only.
	secrets: SERVICE_API_KEY: {
		from: file: "~/.config/la-boiste/audit/service-key"
		sendTo: ["api.service.example.com"]
	}

	// Claude Code hosts from the helper, and the one service host. No forge.
	allowOutbound: list.Concat([boiste.claude.outbounds, ["api.service.example.com:443"]])
}

toolset: mcp: servers: notes: {
	transport: "stdio"
	image: from: "ghcr.io/example/notes-mcp:1.0.0"
	sessions: "shared"
	// No network: this server gets no allowOutbound rule.
}

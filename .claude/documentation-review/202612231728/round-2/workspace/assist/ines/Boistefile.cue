// Audit of an untrusted repository: Claude Code, one service key that the
// agent never reads, one MCP server with no network, minimal allow list.

package lb

import (
	"list"
	"la-boiste.dev/boiste"
)

name: "audit"

// Only this volume holds the untrusted repository. It is never a folder of the Host.
volumes: {
	repo:   {kind: "dir"} // the untrusted repository, fetched with git, not mounted
	claude: {kind: "dir"} // sign-in and history of Claude Code
}

sandbox: {
	// Claude Code in the managed image.
	(boiste.claude.#use & {#state: volumes.claude}).out
	mounts: "/home/agent/work": volumes.repo

	// The service key: the sandbox holds a placeholder, the agent never reads
	// the real value. It is sent only to this host, in HTTP headers.
	secrets: SERVICE_API_KEY: {
		from: file: "~/.config/la-boiste/service-key"
		sendTo: ["api.service.example"]
	}

	// Claude Code needs its three hosts. Nothing else: no forge, no registry.
	allowOutbound: list.Concat([boiste.claude.outbounds, ["api.service.example:443"]])

	// The build reaches only the managed-image hosts.
	image: build: allowOutbound: list.Concat([boiste.mise.base, boiste.mise.npm])
}

toolset: mcp: servers: notes: {
	// A stdio server with no network: no allowOutbound, no secrets.
	transport: "stdio"
	image: from: "ghcr.io/example/notes-mcp:1.0.0"
	sessions: "shared"
}

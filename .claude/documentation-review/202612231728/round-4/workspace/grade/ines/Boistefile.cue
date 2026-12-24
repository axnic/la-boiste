// Closed environment for an untrusted third-party repository.
// Agent: Claude Code. One service API key (placeholder in the sandbox).
// One MCP server with no network. No forge host. Strict mode on.

package lb

import (
	"list"
	"la-boiste.dev/boiste"
)

name: "audit-untrusted"

// Disk volumes: no folder of the Host to browse or run tools in.
volumes: {
	work:   {kind: "disk", size: "4G"}
	claude: {kind: "disk", size: "2G"}
}

// Root allowOutbound stays empty: it would also reach the MCP server.

sandbox: {
	// Claude Code. Its sign-in token stays readable in the volume "claude".
	(boiste.claude.#use & {#state: volumes.claude}).out

	mounts: "/home/agent/work": volumes.work

	strict: true

	// Only the agent's hosts (class A: they accept data for any account).
	// Plus the API host of the service. No forge.
	allowOutbound: list.Concat([
		boiste.claude.outbounds,
		(boiste.#OnPort & {#port: 443, #hosts: ["api.service.example"]}).out,
	])

	// The real key stays on the Host (env source, read at start).
	// The sandbox holds a placeholder LB_PH_SERVICE_API_KEY, sent only to api.service.example.
	secrets: SERVICE_API_KEY: {
		from: env: "SERVICE_API_KEY"
		sendTo: ["api.service.example"]
	}

	// Build only: the image needs these. The build is not the sandbox.
	image: build: allowOutbound: list.Concat([boiste.mise.base, boiste.mise.npm])
}

toolset: mcp: servers: {
	// Placeholder image: replace with the MCP server of the repository you audit.
	// No allowOutbound: the server reaches nothing. Its tools still answer the agent.
	audit: {
		transport: "stdio"
		image: from: "ghcr.io/example/untrusted-mcp:1.0.0"
		strict: true
	}
}

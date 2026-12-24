// Audit of an untrusted third-party repository.
// One sandbox: Claude Code, one API key the agent never reads, one local MCP
// server with no network. Everything not listed here is denied.

package lb

import (
	"la-boiste.dev/boiste/mise/agentic"
	"la-boiste.dev/boiste/mise"
)

name: "audit-untrusted"

volumes: {
	// The untrusted repository, brought in with no forge (see the how-to).
	work: kind: "dir"
	// Sign-in and history of Claude Code. Kept across rebuilds: a hook left here persists.
	claude: kind: "dir"
}

// No root allowOutbound: the root rules reach every MicroVM, the MCP server included.

sandbox: mise.#Sandbox &

	// Claude Code. Its #use opens api.anthropic.com, claude.ai and platform.claude.com.
	// Sign-in hosts are closed below.
	(agentic.claude & {#state: volumes.claude}).#use &
{
	// Only a domain rule on port 443: strict mode stays on.
	strict: true

	allowOutbound: {
		// Sign-in and console hosts of Claude Code: closed.
		"claude.ai:443":           false
		"platform.claude.com:443": false
		// The one service the sandbox may reach. Replace with the real host of the key.
		"api.example.com:443": true
	}

	mounts: "/home/agent/work": volumes.work

	// The agent sends requests with the placeholder LB_PH_SERVICE_API_KEY.
	// msb puts the real value in the headers of requests to api.example.com only.
	// The value is read from the environment of the Host at start; it is never in the file.
	secrets: SERVICE_API_KEY: {
		from: env: "SERVICE_API_KEY"
		sendTo: {"api.example.com": true}
	}
}

toolset: mcp: servers: notes: {
	// A local stdio server: no port, no network, no secret.
	transport: "stdio"
	strict:    true
	// Stub image in ./mcp: replace it with the MCP server to audit.
	image: {
		from: dockerfile: {path: "./mcp/Dockerfile", context: "./mcp"}
		// A closed build list: the build reaches no host of its own. The builder still adds the Alpine mirrors.
		build: allowOutbound: {}
	}
	// No allowOutbound: this server reaches nothing.
	// Shared: one process for all sessions, no state to keep apart.
	sessions: "shared"
}

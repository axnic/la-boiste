// Audit of an untrusted third-party repository.
// The code in the sandbox is treated as hostile (docs/sandbox/how-to-work-on-an-untrusted-repository.md).
// Claude Code is the agent. Its API key is a placeholder in the sandbox. One MCP server, no network, no secret.

package lb

import (
	"la-boiste.dev/boiste/mise/agentic"
	"la-boiste.dev/boiste/mise"
)

name: "untrusted-audit"

// Disk volumes: no folder of the Host that the agent can write into.
// "work" holds the untrusted repo (moved in with git, see the how-to). Both volumes: remove them after the audit.
volumes: {
	work:   {kind: "disk", size: "4G"}
	claude: {kind: "disk", size: "2G"}
}

// --- Sandbox -----------------------------------------------------------------

sandbox: mise.#Sandbox &
	// Claude Code. Its product opens api.anthropic.com, claude.ai and platform.claude.com.
	// The last two are closed below: with an API key, the sign-in path is not needed (not verified).
	(agentic.claude & {#state: volumes.claude}).#use & {

	// Filter on the TLS name, not only on DNS. A denied connection is reset.
	strict: true

	mounts: "/home/agent/work": volumes.work

	// Only api.anthropic.com stays open (from the product). The sign-in hosts are closed.
	allowOutbound: {
		"claude.ai:443":           false
		"platform.claude.com:443": false
	}

	// The API key of the agent. The sandbox holds only a placeholder, LB_PH_ANTHROPIC_API_KEY.
	// The real value goes only in the headers of requests to api.anthropic.com.
	// The Daemon reads it from the Host environment at its first start.
	secrets: ANTHROPIC_API_KEY: {
		from: env: "LB_ANTHROPIC_API_KEY"
		sendTo: "api.anthropic.com": true
	}
}

// --- Toolset: one MCP server, no network -------------------------------------

toolset: mcp: servers: {
	// Memory server from examples/mcp-servers/memory, built from ./memory/Dockerfile.
	// No allowOutbound and no secrets: it reaches no host at run time.
	// The build list is the hosts that the image build needs (npm, and the Docker Hub pull of node:24-alpine).
	memory: {
		transport: "stdio"
		image: {
			from: dockerfile: {path: "./memory/Dockerfile", context: "./memory"}
			build: allowOutbound: {
				"registry.npmjs.org:443":              true
				"registry-1.docker.io:443":            true
				"auth.docker.io:443":                  true
				"production.cloudfront.docker.com:443": true
			}
		}
		sessions: "shared"
		strict:   true
	}
}

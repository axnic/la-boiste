// Audit of an untrusted third-party repository.
// The code in the sandbox is treated as hostile (docs/sandbox/how-to-work-on-an-untrusted-repository.md).
// Claude Code is the agent. Its API key is a placeholder in the sandbox. One MCP server.
// No root-level allowOutbound: each machine opens only what it names.

package lb

import (
	"la-boiste.dev/boiste/mise/agentic"
	"la-boiste.dev/boiste/mise"
	"la-boiste.dev/boiste"
)

name: "untrusted-audit"

// Only the declared volumes survive a rebuild. "work" holds the clone of the untrusted repo.
// "claude" holds the Claude Code state. Remove both after the audit.
volumes: {
	work:   kind: "dir"
	claude: kind: "dir"
}

// --- Sandbox -----------------------------------------------------------------

sandbox: mise.#Sandbox &
	// Claude Code. Its product opens api.anthropic.com, claude.ai and platform.claude.com.
	// The last two are closed below: with an API key, the sign-in path is not needed.
	(agentic.claude & {#state: volumes.claude}).#use & {

	// Filter on the TLS name, not only on DNS. Denied connections are reset.
	strict: true

	mounts: "/home/agent/work": volumes.work

	// Only api.anthropic.com stays open (from the product). The sign-in hosts are closed.
	allowOutbound: {
		"claude.ai:443":           false
		"platform.claude.com:443": false
	}

	// The API key of the agent. The sandbox holds only a placeholder, LB_PH_ANTHROPIC_API_KEY.
	// The real value goes only in the headers of requests to api.anthropic.com.
	// The Daemon reads it from the Host environment at its first start, not from this file.
	// After a Host reboot the variable may be missing: see docs/cli/troubleshooting.md.
	secrets: ANTHROPIC_API_KEY: {
		from: env: "LB_ANTHROPIC_API_KEY"
		sendTo: "api.anthropic.com": true
	}
}

// --- Toolset: one MCP server -------------------------------------------------

toolset: mcp: servers: {
	github: {
		transport: "stdio"
		image: from: "ghcr.io/github/github-mcp-server:v0.20.1"
		// One process, no state.
		sessions: "shared"
		// Strict mode on for this machine too.
		strict: true
		// The only host this server reaches.
		allowOutbound: (boiste.#OnPort & {#port: 443, #hosts: ["api.github.com"]}).out
		// A read-only token for the repos that the audit needs. The sandbox gets a placeholder only.
		secrets: GITHUB_PERSONAL_ACCESS_TOKEN: {
			from: env: "LB_GITHUB_MCP_TOKEN"
			sendTo: "api.github.com": true
		}
	}
}

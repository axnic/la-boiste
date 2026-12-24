package lb

import (
	"la-boiste.dev/boiste/mise/agentic"
	"la-boiste.dev/boiste/mise"
)

name: "audit-apikey"

volumes: {
	work:   {kind: "dir"}
	claude: {kind: "dir"}
}

// No forge, no registry, no container engine, no signing key.
sandbox: mise.#Sandbox & (agentic.claude & {#state: volumes.claude}).#use & {
	strict: true
	mounts: "/home/agent/work": volumes.work

	allowOutbound: {"api.example.com:443": true, "claude.ai:443": false, "platform.claude.com:443": false}
	secrets: ANTHROPIC_API_KEY: {from: file: "./api-key", sendTo: "api.anthropic.com": true}
	secrets: API_KEY: {
		from: file: "./api-key"
		sendTo: "api.example.com": true
	}
}

toolset: mcp: servers: github: {
	transport: "stdio"
	image: from: "ghcr.io/github/github-mcp-server:v0.20.1"
	strict: true
	allowOutbound: "api.github.com:443": true
	secrets: GITHUB_PERSONAL_ACCESS_TOKEN: {
		from: command: "fnox get GITHUB_MCP_TOKEN"
		sendTo: "api.github.com": true
	}
}

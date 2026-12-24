// Audit of an untrusted third-party repository.
// The code in the sandbox is treated as hostile. Network: closed except the
// Claude API. No forge, no SSH, no container engine, no registry proxy.

package lb

import (
	"la-boiste.dev/boiste/mise/agentic"
	"la-boiste.dev/boiste/mise"
)

name: "audit-untrusted"

// disk volumes: the repository and the agent state are not Host folders that a
// Host tool could open (see security-model.md#volumes-and-host-files).
volumes: {
	work:   {kind: "disk", size: "4G"}
	claude: {kind: "disk", size: "2G"}
	memory: {kind: "disk", size: "1G"}
}

sandbox: mise.#Sandbox &
	// Claude Code. Its #use opens api.anthropic.com, claude.ai and
	// platform.claude.com; the last two are closed below.
	(agentic.claude & {#state: volumes.claude}).#use &
{
	strict: true

	// Close the sign-in hosts: the API key is used, not the OAuth sign-in.
	allowOutbound: {
		"claude.ai:443":           false
		"platform.claude.com:443": false
	}

	mounts: "/home/agent/work": volumes.work

	// The sandbox gets a placeholder. The real key stays on the Host and is sent
	// only to api.anthropic.com in HTTP headers.
	secrets: ANTHROPIC_API_KEY: {
		from: env: "ANTHROPIC_API_KEY"
		sendTo: {"api.anthropic.com": true}
	}
}

// One MCP server, stdio, no network, state in one file on a disk volume.
toolset: mcp: servers: memory: {
	transport: "stdio"
	image: {
		from: dockerfile: {path: "./mcp-memory/Dockerfile", context: "./mcp-memory"}
		// Closed build list: the image is built with Docker Hub and npm only.
		build: allowOutbound: {
			"registry-1.docker.io:443":             true
			"auth.docker.io:443":                   true
			"production.cloudfront.docker.com:443": true
			"registry.npmjs.org:443":               true
		}
	}
	sessions: "shared"
	env: MEMORY_FILE_PATH: "/data/memory.json"
	mounts: "/data": volumes.memory
}

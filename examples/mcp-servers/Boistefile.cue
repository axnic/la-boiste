// MCP servers: three servers, each in its own MicroVM.

package lb

import (
	"la-boiste.dev/boiste"
	"la-boiste.dev/boiste/mise/agentic"
	"la-boiste.dev/boiste/mise"
)

name: "ops"

// --- Network common to everything --------------------------------------------

// Added to the sandbox and to every MCP server. Port 443 keeps strict mode on. A
// collector on another port, for example 4318, turns strict mode off for all of
// them (docs/sandbox/network-reference.md#strict-mode).
allowOutbound: {"otel.example.com:443": true}

// --- Volumes -----------------------------------------------------------------

volumes: {
	work: {kind: "dir"}
	claude: {kind: "dir"}
	memory: {kind: "disk", size: "2G"}
}

// --- Sandbox -----------------------------------------------------------------

// Claude Code in the managed image. Its sign-in and history survive a rebuild.
// The build network is the hosts that the image needs, plus Docker Hub: the
// pull of node:24-alpine for the memory server. The memory server also runs
// npm install: registry.npmjs.org is in the list.
sandbox: mise.#Sandbox & (agentic.claude & {#state: volumes.claude}).#use & {
	image: build: allowOutbound: {
		"registry-1.docker.io:443":             true
		"auth.docker.io:443":                   true
		"production.cloudfront.docker.com:443": true
	}

	mounts: "/home/agent/work": volumes.work

	allowOutbound: "github.com": true
}

// --- Toolset: MCP servers ----------------------------------------------------

toolset: mcp: {
	// Common to all MCP servers.
	allowOutbound: {"sentry.example.com:443": true}

	servers: {
		// --- GitHub: stdio, token from a command -----------------------------

		github: {
			transport: "stdio"
			image: from: "ghcr.io/github/github-mcp-server:v0.20.1" // runs its own command
			// No state: one process for all the client sessions.
			sessions:      "shared"
			allowOutbound: (boiste.#OnPort & {#port: 443, #hosts: ["api.github.com"]}).out
			secrets: GITHUB_PERSONAL_ACCESS_TOKEN: {
				// A fine-grained token, read-only, for the repositories of the agent.
				from: command:            "fnox get GITHUB_MCP_TOKEN"
				sendTo: "api.github.com": true
			}
		}

		// --- Grafana: HTTP, token from a variable of the Host ----------------

		grafana: {
			transport: "streamable-http"
			image: from: "grafana/mcp-grafana:2.10.0"
			port: 8000
			// Replaces the command of the image, to serve HTTP. The server must listen
			// on all interfaces: the Daemon reaches the MicroVM, not its loopback.
			command: "/app/mcp-grafana -t streamable-http -address 0.0.0.0:8000"
			env: GRAFANA_URL:                         "https://grafana.example.com"
			allowOutbound: "grafana.example.com:443": true
			secrets: GRAFANA_SERVICE_ACCOUNT_TOKEN: {
				from: env:                     "GRAFANA_TOKEN"
				sendTo: "grafana.example.com": true
			}
		}

		// --- Memory: stdio, state in a volume --------------------------------

		memory: {
			transport: "stdio"
			image: {
				from: dockerfile:     {path: "./memory/Dockerfile", context: "./memory"}
				// The sandbox and the memory server build with one list: a different list
				// recreates the builder and loses its layer cache.
				build: allowOutbound: sandbox.image.build.allowOutbound
			}
			// The state is one file: two processes must not write it. Shared.
			sessions: "shared"
			env: MEMORY_FILE_PATH: "/data/memory.json"
			mounts: "/data":       volumes.memory
		}
	}
}

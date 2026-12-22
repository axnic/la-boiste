// MCP servers: three servers, each in its own MicroVM.

package lb

import (
	"list"
	"la-boiste.dev/boiste"
)

name: "ops"

// --- Network common to everything --------------------------------------------

// Added to the sandbox and to every MCP server.
allowOutbound: ["otel.example.com:4318"]

// --- Volumes -----------------------------------------------------------------

volumes: {
	work:   {kind: "dir"}
	claude: {kind: "dir"}
	memory: {kind: "disk", size: "2G"}
}

// --- Sandbox -----------------------------------------------------------------

sandbox: {
	// Sign-in and history of Claude Code survive a rebuild.
	(boiste.#ClaudeCode & {#volume: volumes.claude}).out

	image: from: mise: {
		harness: ["claude"]
	}

	mounts: {
		"/home/agent/work": volumes.work
	}

	allowOutbound: list.Concat([boiste.outbounds.Anthropic, ["github.com"]])
}

// --- Toolset: MCP servers ----------------------------------------------------

toolset: mcp: {
	// Common to all MCP servers.
	allowOutbound: ["sentry.example.com:443"]

	servers: {
		// --- GitHub: stdio, token from a command -----------------------------

		github: {
			transport: "stdio"
			image: from: "ghcr.io/github/github-mcp-server:<version>" // runs its own command
			// No state: one process for all the client sessions.
			sessions:      "shared"
			allowOutbound: (boiste.#OnPort & {#port: 443, #hosts: ["api.github.com"]}).out
			secrets: GITHUB_PERSONAL_ACCESS_TOKEN: {
				// A fine-grained token, read-only, for the repositories of the agent.
				from: command: "fnox get GITHUB_MCP_TOKEN"
				sendTo: ["api.github.com"]
			}
		}

		// --- Grafana: HTTP, token from a variable of the Host ----------------

		grafana: {
			transport: "streamable-http"
			image: from: "grafana/mcp-grafana:<version>"
			port: 8000
			// Replaces the command of the image, to serve HTTP. The server must listen
			// on all interfaces: the Daemon reaches the MicroVM, not its loopback.
			command: "/app/mcp-grafana -t streamable-http -address 0.0.0.0:8000"
			env: GRAFANA_URL: "https://grafana.example.com"
			allowOutbound: ["grafana.example.com:443"]
			secrets: GRAFANA_SERVICE_ACCOUNT_TOKEN: {
				from: env: "GRAFANA_TOKEN"
				sendTo: ["grafana.example.com"]
			}
		}

		// --- Memory: stdio, state in a volume --------------------------------

		memory: {
			transport: "stdio"
			image: from: dockerfile: {path: "./memory/Dockerfile", context: "./memory"}
			// The state is one file: two processes must not write it. Shared.
			sessions: "shared"
			env: MEMORY_FILE_PATH: "/data/memory.json"
			mounts: "/data":       volumes.memory
		}
	}
}

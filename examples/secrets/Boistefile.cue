// Secrets: the four ways to give a value to an environment.
//
//	env      the value enters the MicroVM, the agent can read it
//	secrets  the MicroVM holds a placeholder, only "sendTo" servers get the value
//	registry the value stays in the Daemon, on the Host
//	mount    one file of the Host
//
// A value comes from "env" (variable of the Host), "command" (run on the
// Host, the value is its output) or "file" (content of a file of the Host).
// It is never written in this file.

package lb

import (
	"list"
	"la-boiste.dev/boiste"
)

name: "secrets"

// --- Volumes -----------------------------------------------------------------

volumes: {
	work:   {kind: "dir"}
	claude: {kind: "dir"}
}

// --- Sandbox -----------------------------------------------------------------

sandbox: {
	// Sign-in and history of Claude Code survive a rebuild.
	(boiste.claude.#use & {#state: volumes.claude}).out

	image: from: mise: {
		harness: {claude: true}
		tools: gh: "2"
	}

	// --- Variables: visible to the agent -------------------------------------

	env: {
		NPM_TOKEN: from: env:      "NPM_TOKEN" // from a variable of the Host
		REGION: from: file:        "~/.config/myapp/region"
		SENTRY_DSN: from: command: "fnox get SENTRY_DSN"
	}

	// --- msb secrets: the agent never sees the value -------------------------

	secrets: {
		// A fine-grained token, limited to the repositories of the agent.
		GH_TOKEN: {
			from: command: "fnox get GITHUB_AGENT_TOKEN"
			sendTo: ["api.github.com"]
		}
		OPENAI_API_KEY: {
			from: file: "~/.config/openai/key" // the file stays on the Host
			sendTo: ["api.openai.com"]
		}
		STRIPE_API_KEY: {
			from: command: "fnox get STRIPE_TEST_KEY"
			sendTo: ["api.stripe.com"]
		}
	}

	mounts: {
		"/home/agent/work": volumes.work
	}

	// A server in "sendTo" must also be allowed here.
	allowOutbound: list.Concat([boiste.claude.outbounds, [
		"github.com",
		"api.github.com",
		"api.stripe.com",
		"api.openai.com",
		"registry.npmjs.org",
	]])
}

// --- Registries: the value stays on the Host ---------------------------------

toolset: {
	registries: "ghcr.io": {
		username: "me"
		password: from: command: "fnox get GHCR_TOKEN"
	}

	// --- MCP server: same "env" and "secrets" as the sandbox -----------------

	mcp: servers: postgres: {
		transport: "stdio"
		image: from: "example/mcp-postgres:<version>"
		env: {PGHOST: "db.example.com", PGPASSFILE: "/etc/mcp/pgpass"}

		// Not a msb secret: PostgreSQL does not use HTTP headers.
		mounts: "/etc/mcp/pgpass": {kind: "file", path: "~/.config/mcp/pgpass"}

		allowOutbound: ["db.example.com:5432"]
	}
}

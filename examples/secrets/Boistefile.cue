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
	// Claude Code in the managed image. Its sign-in and history survive a rebuild.
	(boiste.claude.#use & {#state: volumes.claude}).out

	image: from: mise: {
		tools: gh: "2"
	}

	// --- Variables: visible to the agent -------------------------------------

	env: {
		NPM_TOKEN: from: env:      "NPM_TOKEN" // from a variable of the Host
		REGION: from: file:        "~/.config/myapp/region"
		SENTRY_DSN: from: command: "fnox get SENTRY_DSN"
	}

	// --- msb secrets: the MicroVM holds a placeholder ------------------------
	// The agent cannot read the value, unless a host in "sendTo" sends the
	// header back (docs/sandbox/secrets.md#limits).

	secrets: {
		// A fine-grained token, limited to the repositories of the agent.
		// "api.github.com" serves gh. git over HTTPS needs "github.com" in sendTo
		// and the credential helper (docs/sandbox/how-to-work-on-a-project.md).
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

	// A closed build: base and npm for the harness, tools for gh.
	image: build: allowOutbound: list.Concat([
		boiste.mise.base,
		boiste.mise.tools,
		boiste.mise.npm,
	])

	// A server in "sendTo" must also be allowed here. Port 443 only (for a
	// rule with no port, see docs/sandbox/network-reference.md#rules).
	allowOutbound: list.Concat([boiste.claude.outbounds, (boiste.#OnPort & {#port: 443, #hosts: [
		"github.com",
		"api.github.com",
		"api.stripe.com",
		"api.openai.com",
		"registry.npmjs.org",
	]}).out])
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
		image: from: "example/mcp-postgres:1.0.0"
		env: {PGHOST: "db.example.com", PGPASSFILE: "/etc/mcp/pgpass"}

		// Not a msb secret: PostgreSQL does not use HTTP headers.
		mounts: "/etc/mcp/pgpass": {kind: "file", path: "~/.config/mcp/pgpass"}

		// A domain rule on a port other than 443 turns strict mode off for this
		// server, and `check` warns (docs/sandbox/network-reference.md#strict-mode).
		// The rule opens the port. A full PostgreSQL login is not tested.
		allowOutbound: ["db.example.com:5432"]
	}
}

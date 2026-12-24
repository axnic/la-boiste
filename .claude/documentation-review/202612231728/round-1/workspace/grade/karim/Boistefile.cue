// Python project with uv, Claude Code, a private GitHub repository over HTTPS,
// PyPI, and PostgreSQL for the tests.

package lb

import (
	"list"
	"la-boiste.dev/boiste"
)

name: "python-db"

// --- Volumes -----------------------------------------------------------------

volumes: {
	work:   {kind: "dir"}
	claude: {kind: "dir"}
}

// --- Sandbox -----------------------------------------------------------------

sandbox: {
	// Claude Code in the managed image. Its sign-in and history stay in a volume.
	(boiste.claude.#use & {#state: volumes.claude}).out

	image: from: mise: {
		// Exact versions are not pinned here: "latest" for uv. Pin both for a repeatable image.
		tools: {python: "3.13", uv: "latest"}

		// Commit identity. Replace the placeholders before start.
		git: {name: "Your Name", email: "you@example.com"}
	}

	// Closed build: only the hosts that the image build needs.
	image: build: allowOutbound: list.Concat([
		boiste.mise.base,
		boiste.mise.tools,
		boiste.mise.npm,
	])

	mounts: {
		"/home/agent/work": volumes.work
	}

	// --- Values --------------------------------------------------------------

	// Not a secret: host and port of the database.
	env: {
		PGHOST: "db.example.com"
		PGPORT: "5432"
		// Lands in the MicroVM as a plain variable: the agent can read it.
		PGPASSWORD: from: file: "./secrets/pg-password"
	}

	// The GitHub token stays on the Host. The sandbox holds only a placeholder,
	// and msb sends the real token to github.com in the HTTP headers.
	secrets: {
		GH_TOKEN: {
			from: file: "./secrets/github-token"
			sendTo: ["github.com"]
		}
	}

	// --- Network -------------------------------------------------------------

	allowOutbound: list.Concat([
		boiste.claude.outbounds,
		// GitHub, PyPI and uv's Python download, all on 443.
		(boiste.#OnPort & {#port: 443, #hosts: [
			"github.com",
			"pypi.org",
			"files.pythonhosted.org",
			"release-assets.githubusercontent.com",
		]}).out,
		// PostgreSQL. A domain rule on 5432 turns strict mode off for this sandbox.
		["db.example.com:5432"],
	])
}

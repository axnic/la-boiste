// Sandbox for a Python project (uv): Claude Code, a private GitHub repository
// over HTTPS, PyPI, and a remote PostgreSQL database for the tests.
//
// Secrets: the GitHub token stays on the Host (file), the sandbox gets a
// placeholder only. The database password cannot be a placeholder (see the
// notes in the answer), so it is read from a file of the Host into the
// environment of the sandbox.

package lb

import (
	"list"
	"la-boiste.dev/boiste"
)

name: "pydb-uv"

// --- Volumes -----------------------------------------------------------------

volumes: {
	work:   {kind: "dir"}  // the project, cloned with git
	claude: {kind: "dir"}  // Claude Code sign-in and history
}

// --- Sandbox -----------------------------------------------------------------

sandbox: {
	// Claude Code, its state in its own volume.
	(boiste.claude.#use & {#state: volumes.claude}).out

	mounts: "/home/agent/work": volumes.work

	image: from: mise: {
		// Not pinned: "3.13" and "latest" follow the newest match. Replace with
		// exact versions for a repeatable image (agent guide, Traps).
		tools: {python: "3.13", uv: "latest"}

		// Commit identity. Replace the placeholders before start.
		git: {name: "Your Name", email: "you@example.com"}
	}

	// --- Variables: readable in the sandbox ----------------------------------
	// Not a secret for the sandbox. Root and the agent can read them.
	env: {
		PGHOST:     "db.example.com"
		PGPORT:     "5432"
		PGDATABASE: "test"
		PGUSER:     "your_test_user" // replace with the test role
		PGSSLMODE:  "verify-full"    // TLS with the real certificate of the server (not intercepted on 5432)

		// A placeholder cannot work for PostgreSQL (not HTTP): the value is
		// read from a file of the Host and stays in the sandbox.
		PGPASSWORD: from: file: "~/.config/la-boiste/pg-test-password"
	}

	// --- Secrets: the sandbox holds a placeholder, the Host the value ---------
	secrets: {
		// Fine-grained token, Contents read and write, on this repository only.
		// msb puts the real value in the HTTP headers sent to these hosts.
		GH_TOKEN: {
			from: file: "~/.config/la-boiste/github-token"
			sendTo: ["github.com", "api.github.com"]
		}
	}

	// --- Network: each MicroVM reaches only these rules ----------------------
	allowOutbound: list.Concat([
		// Claude Code: API, sign-in, settings.
		boiste.claude.outbounds,

		// GitHub over HTTPS (git and API), PyPI, and the uv Python downloads.
		// Port 443 only: keeps strict mode of the network filter on for these.
		(boiste.#OnPort & {
			#port: 443
			#hosts: [
				"github.com",
				"api.github.com",
				"pypi.org",
				"files.pythonhosted.org",
				"release-assets.githubusercontent.com",
			]
		}).out,

		// The test database. A domain rule on port 5432 turns strict mode of the
		// network filter off for the whole machine (check warns).
		["db.example.com:5432"],
	])

	// Build of the image: Wolfi base, mise tools (Python, uv), npm for Claude Code.
	image: build: allowOutbound: list.Concat([
		boiste.mise.base,
		boiste.mise.tools,
		boiste.mise.npm,
	])
}

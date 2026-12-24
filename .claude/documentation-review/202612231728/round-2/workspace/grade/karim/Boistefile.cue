// Python project (uv) with Claude Code: tests against db.example.com:5432.
// Private GitHub repository over HTTPS, the token stays on the Host.

package lb

import (
	"list"
	"la-boiste.dev/boiste"
)

name: "python-project"

volumes: {
	work:   {kind: "dir"} // your clones
	claude: {kind: "dir"} // sign-in and history of Claude Code
}

sandbox: {
	// Claude Code in the managed image. Its sign-in and history stay in the volume.
	(boiste.claude.#use & {#state: volumes.claude}).out
	mounts: "/home/agent/work": volumes.work

	image: {
		// Python and uv: exact versions, verified on 2026-12-23 (uv 0.14.0, Python 3.13.18).
		from: mise: {
			tools: {python: "3.13.18", uv: "0.14.0"}
			git: {name: "Your Name", email: "you@example.com"} // use your GitHub noreply address
		}

		// Closed build. The Python build is not verified with these lists (see docs/verification.md).
		build: allowOutbound: list.Concat([
			boiste.mise.base,
			boiste.mise.tools,
			boiste.mise.npm,
		])
	}

	// The token of the private repository. The sandbox gets only a placeholder;
	// msb puts the real token in the HTTP headers to github.com.
	// Create the file first: see how-to-work-on-a-project.md. Do not commit it.
	secrets: GH_TOKEN: {
		from: file: "~/.config/la-boiste/github-token"
		sendTo: ["github.com"]
	}

	allowOutbound: list.Concat([
		boiste.claude.outbounds,
		// Git over HTTPS (clone, push). No port 22: boiste.github.outbounds would turn strict mode off.
		["github.com:443"],
		// PyPI for pip and uv (both hosts are needed).
		["pypi.org:443", "files.pythonhosted.org:443"],
		// uv python install: github.com redirects to release-assets.
		["release-assets.githubusercontent.com:443"],
		// The PostgreSQL test database. A domain rule on port 5432 turns strict mode off
		// for the sandbox: check warns about it. A full SQL login is not verified.
		["db.example.com:5432"],
	])

	// Strict mode off, set on purpose: the database rule needs it (see network-reference.md#strict-mode).
	strict: false

	// The database password cannot be a secret placeholder (PostgreSQL does not send HTTP headers).
	// The test database user and its password go here, in clear text, and the agent can read them.
	// Use a test-only account. Replace the value before you run the tests.
	env: {
		PGHOST:     "db.example.com"
		PGPORT:     "5432"
		PGDATABASE: "test"
		PGUSER:     "test_user"
		PGPASSWORD: "change-me-test-only"
	}

	resources: {cpus: 4, memory: "8G"}
}

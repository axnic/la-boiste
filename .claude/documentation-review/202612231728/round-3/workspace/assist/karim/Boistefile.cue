package lb

import (
	"list"
	"la-boiste.dev/boiste"
)

name: "python-uv-db"

volumes: {
	work:   {kind: "dir"}
	claude: {kind: "dir"}
}

sandbox: {
	// Claude Code: its sign-in and settings stay in the volume "claude".
	(boiste.claude.#use & {#state: volumes.claude}).out

	// The project is cloned here. The volume survives a rebuild.
	mounts: "/home/agent/work": volumes.work

	image: from: mise: {
		// Exact versions pin the tools. "3.13" and "latest" do not: replace them
		// with exact versions once the project chooses them.
		tools: {python: "3.13", uv: "latest"}

		// Commit identity. Replace the placeholders before `start`.
		git: {name: "Your Name", email: "you@example.com"}
	}

	// Build hosts: the base image, mise (tools, Python and uv from GitHub) and npm (Claude Code).
	image: build: allowOutbound: list.Concat([
		boiste.mise.base,
		boiste.mise.tools,
		boiste.mise.npm,
	])

	// Runtime hosts.
	allowOutbound: list.Concat([
		boiste.claude.outbounds,

		// PyPI: pip and uv need both hosts.
		// GitHub: git over HTTPS for the private repository, and uv's Python downloads.
		(boiste.#OnPort & {
			#port: 443
			#hosts: [
				"pypi.org",
				"files.pythonhosted.org",
				"github.com",
				"release-assets.githubusercontent.com",
			]
		}).out,

		// PostgreSQL for the tests. A domain rule on a port other than 443 turns
		// strict mode off for the whole sandbox (see the notes in the answer).
		["db.example.com:5432"],
	])

	// The GitHub token. The sandbox gets the placeholder LB_PH_GH_TOKEN; msb puts
	// the real token in the HTTP headers sent to github.com only.
	secrets: GH_TOKEN: {
		from: file: "~/.config/la-boiste/github-token"
		sendTo: ["github.com"]
	}

	// PostgreSQL connection. Not a secret placeholder: a placeholder works in
	// HTTP headers only, so the password is in the sandbox as a plain variable.
	env: {
		PGHOST:    "db.example.com"
		PGPORT:    "5432"
		PGDATABASE: "your_database" // replace
		PGUSER:    "your_user"      // replace
		PGSSLMODE: "require"
		PGPASSWORD: from: file: "~/.config/la-boiste/pg-password"
	}
}

package lb

import (
	"list"
	"la-boiste.dev/boiste"
)

name: "pyapi-ip"

volumes: {
	work:   {kind: "dir"} // the clone: a named volume, survives a rebuild
	claude: {kind: "dir"} // sign-in and history of Claude Code
}

sandbox: {
	(boiste.claude.#use & {#state: volumes.claude}).out
	mounts: "/home/agent/work": volumes.work
	image: from: mise: tools: {python: "3.13.18", uv: "0.14.0"}
	allowOutbound: list.Concat([
		boiste.claude.outbounds,
		(boiste.#OnPort & {#port: 443, #hosts: ["pypi.org", "files.pythonhosted.org", "github.com", "release-assets.githubusercontent.com"]}).out,
		["203.0.113.10:5432"],
	])
	image: from: mise: git: {name: "Karim", email: "karim@example.com"}

	// Placeholder in the VM; msb adds the real token in HTTP headers to github.com only.
	secrets: GH_TOKEN: {
		from: file: "./gh-token"
		sendTo: ["github.com"]
	}

	// PostgreSQL does not use HTTP headers: a placeholder cannot work. The agent can read this value.
	env: {
		PGHOST:     "db.example.com"
		PGPORT:     "5432"
		PGPASSWORD: from: file: "./pg-password"
	}

	image: build: allowOutbound: list.Concat([boiste.mise.base, boiste.mise.tools, boiste.mise.npm])
}

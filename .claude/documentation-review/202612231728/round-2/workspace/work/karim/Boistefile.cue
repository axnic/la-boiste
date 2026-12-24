package lb

import (
	"list"
	"la-boiste.dev/boiste"
)

name: "karim-api"

volumes: {
	work:   {kind: "dir"} // the clone, survives a rebuild
	claude: {kind: "dir"} // sign-in and history of Claude Code
}

sandbox: {
	(boiste.claude.#use & {#state: volumes.claude}).out
	mounts: "/home/agent/work": volumes.work
	image: from: mise: {
		tools: {python: "3.13", uv: "latest"}
		git: {name: "Karim", email: "karim@example.com"}
	}
	allowOutbound: list.Concat([
		boiste.claude.outbounds,
		(boiste.#OnPort & {#port: 443, #hosts: ["github.com", "pypi.org", "files.pythonhosted.org", "release-assets.githubusercontent.com"]}).out,
		["db.example.com:5432"],
	])
	image: build: allowOutbound: list.Concat([boiste.mise.base, boiste.mise.tools, boiste.mise.npm])

	secrets: GH_TOKEN: {
		from: file: "./gh-token"
		sendTo: ["github.com"]
	}
	env: PGPASSWORD: {from: file: "./pg-password"}
}

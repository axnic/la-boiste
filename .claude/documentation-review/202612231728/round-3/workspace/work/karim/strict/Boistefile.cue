package lb

import (
	"list"
	"la-boiste.dev/boiste"
)

name: "karim-api"

volumes: {
	work:   {kind: "dir"}
	claude: {kind: "dir"}
}

sandbox: {
	strict: true
	(boiste.claude.#use & {#state: volumes.claude}).out
	mounts: "/home/agent/work": volumes.work
	image: from: mise: {
		tools: {python: "3.13", uv: "latest"}
		git: {name: "Karim", email: "karim@example.com"}
	}
	image: build: allowOutbound: list.Concat([boiste.mise.base, boiste.mise.tools, boiste.mise.npm])
	allowOutbound: list.Concat([
		boiste.claude.outbounds,
		["github.com:443", "pypi.org:443", "files.pythonhosted.org:443"],
		["db.example.com:5432"], // turns strict mode off
	])
	// readable by the agent: a placeholder works in HTTP headers only
	env: DATABASE_URL: from: file: "./database-url"
	secrets: GH_TOKEN: {
		from: file: "./github-token"
		sendTo: ["github.com"]
	}
}

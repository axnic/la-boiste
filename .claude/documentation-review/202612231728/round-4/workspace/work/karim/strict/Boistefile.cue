package lb

import (
	"list"
	"la-boiste.dev/boiste"
)

name: "karim-api"

volumes: {
	work:   {kind: "dir"} // the clone, survives a rebuild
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

	// python comes from the image: no uv python install, so no release-assets host
	allowOutbound: list.Concat([
		boiste.claude.outbounds,
		(boiste.#OnPort & {#port: 443, #hosts: ["github.com", "pypi.org", "files.pythonhosted.org"]}).out,
		["db.example.com:5432"],
	])

	secrets: GH_TOKEN: {
		from: file: "./gh-token"
		sendTo: ["github.com"]
	}
}

package lb

import (
	"list"
	"la-boiste.dev/boiste"
)

name: "globex"

volumes: {
	work:   {kind: "dir"} // clones of the client
	claude: {kind: "dir"} // sign-in and history of Claude Code
	codex:  {kind: "dir"} // sign-in and history of Codex
}

sandbox: {
	(boiste.claude.#use & {#state: volumes.claude}).out
	(boiste.codex.#use & {#state: volumes.codex}).out
	mounts: "/home/agent/work": volumes.work

	allowOutbound: list.Concat([
		boiste.claude.outbounds,
		boiste.codex.outbounds,
		["github.com:443"],       // private repository, HTTPS only, no gh
		boiste.mise.npm,          // public npm registry
		["api.globex-example.com:443"],
	])
	image: build: allowOutbound: list.Concat([boiste.mise.base, boiste.mise.npm])

	image: from: mise: git: {name: "Lea", email: "lea@example.com"}

	secrets: {
		GH_TOKEN: {
			from: file: "./gh-token"
			sendTo: ["github.com"]
		}
		GLOBEX_API_KEY: {
			from: file: "./api-key"
			sendTo: ["api.globex-example.com"]
		}
	}
}

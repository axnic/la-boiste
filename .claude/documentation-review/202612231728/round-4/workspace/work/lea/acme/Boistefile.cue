package lb

import (
	"list"
	"la-boiste.dev/boiste"
)

name: "acme"

volumes: {
	work:   {kind: "dir"}
	claude: {kind: "dir"}
	codex:  {kind: "dir"}
}

sandbox: {
	(boiste.claude.#use & {#state: volumes.claude}).out
	(boiste.codex.#use & {#state: volumes.codex}).out

	mounts: "/home/agent/work": volumes.work

	image: from: mise: git: {name: "Lea", email: "lea@example.com"}
	image: build: allowOutbound: list.Concat([boiste.mise.base, boiste.mise.npm])

	// HTTPS only: no boiste.github.outbounds (it adds port 22)
	allowOutbound: list.Concat([
		boiste.claude.outbounds,
		boiste.codex.outbounds,
		boiste.mise.npm,
		["github.com:443", "api.client-example.com:443"],
	])

	secrets: {
		GH_TOKEN: {
			from: file: "./gh-token"
			sendTo: ["github.com"]
		}
		CLIENT_API_KEY: {
			from: file: "./api-key"
			sendTo: ["api.client-example.com"]
		}
	}
}

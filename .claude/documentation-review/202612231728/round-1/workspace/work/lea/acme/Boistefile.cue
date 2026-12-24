package lb

import (
	"list"
	"la-boiste.dev/boiste"
)

name: "acme"

volumes: {
	work:   {kind: "dir"} // clones of the Acme repositories
	claude: {kind: "dir"} // sign-in and history of Claude Code
	codex:  {kind: "dir"} // sign-in and history of Codex
}

sandbox: {
	(boiste.claude.#use & {#state: volumes.claude}).out
	(boiste.codex.#use & {#state: volumes.codex}).out
	mounts: "/home/agent/work": volumes.work

	// Narrowest list: the two agents, npm, GitHub over HTTPS only (no gh, no port 22), the API of Acme.
	allowOutbound: list.Concat([
		boiste.claude.outbounds,
		boiste.codex.outbounds,
		boiste.mise.npm,
		["github.com:443", "api.client-example.com:443"],
	])
	image: build: allowOutbound: list.Concat([boiste.mise.base, boiste.mise.npm])
	image: from: mise: git: {name: "Lea", email: "lea@example.com"}

	secrets: {
		// Fine-grained token for the Acme repository only.
		GH_TOKEN: {
			from: file: "./github-token"
			sendTo: ["github.com"]
		}
		// API key of Acme: a placeholder in the sandbox, the real value goes to the API of Acme only.
		ACME_API_KEY: {
			from: file: "./acme-api-key"
			sendTo: ["api.client-example.com"]
		}
	}
}

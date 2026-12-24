package lb

import (
	"list"
	"la-boiste.dev/boiste"
)

name: "globex"

volumes: {
	work:   {kind: "dir"} // clones of the Globex repositories
	claude: {kind: "dir"} // sign-in and history of Claude Code
	codex:  {kind: "dir"} // sign-in and history of Codex
}

sandbox: {
	(boiste.claude.#use & {#state: volumes.claude}).out
	(boiste.codex.#use & {#state: volumes.codex}).out
	mounts: "/home/agent/work": volumes.work

	// Narrowest list: the two agents, npm, GitHub over HTTPS only (no gh, no port 22), the API of Globex.
	allowOutbound: list.Concat([
		boiste.claude.outbounds,
		boiste.codex.outbounds,
		boiste.mise.npm,
		["github.com:443", "api.globex-example.com:443"],
	])
	image: build: allowOutbound: list.Concat([boiste.mise.base, boiste.mise.npm])
	image: from: mise: git: {name: "Lea", email: "lea@example.com"}

	secrets: {
		// Fine-grained token for the Globex repository only.
		GH_TOKEN: {
			from: file: "./github-token"
			sendTo: ["github.com"]
		}
		// API key of Globex: a placeholder in the sandbox, the real value goes to the API of Globex only.
		GLOBEX_API_KEY: {
			from: file: "./api-key"
			sendTo: ["api.globex-example.com"]
		}
	}
}

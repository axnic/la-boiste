package lb

import (
	"list"
	"la-boiste.dev/boiste"
)

// One environment for one client. A second client: another folder, another name.
name: "globex"

volumes: {
	work:   {kind: "dir"} // the clone of the Globex repository
	claude: {kind: "dir"} // sign-in and history of Claude Code
	codex:  {kind: "dir"} // sign-in and history of Codex
}

sandbox: {
	(boiste.claude.#use & {#state: volumes.claude}).out
	(boiste.codex.#use & {#state: volumes.codex}).out

	mounts: "/home/agent/work": volumes.work

	// Node 24 and npm come with the harnesses.
	image: from: mise: git: {name: "Lea", email: "lea@example.com"}
	image: build: allowOutbound: list.Concat([boiste.mise.base, boiste.mise.npm])

	// Each host here is a place where the agent can send data.
	allowOutbound: list.Concat([
		boiste.claude.outbounds,
		boiste.codex.outbounds,
		boiste.mise.npm,
		["github.com:443", "api.globex-example.com:443"],
	])

	secrets: {
		// Fine-grained token, for the Globex repository only.
		GH_TOKEN: {
			from: file: "./gh-token"
			sendTo: ["github.com"]
		}
		GLOBEX_API_KEY: {
			from: file: "./globex-api-key"
			sendTo: ["api.globex-example.com"]
		}
	}
}

// Client project: Claude Code and Codex in a sandbox, with Node and npm, a
// private GitHub repository over HTTPS, and one client API key.

package lb

import (
	"list"
	"la-boiste.dev/boiste"
)

name: "client"

volumes: {
	work:   {kind: "dir"} // the clone of the project
	claude: {kind: "dir"} // sign-in and history of Claude Code
	codex:  {kind: "dir"} // sign-in and history of Codex
}

sandbox: {
	// One volume for each harness: do not share a state volume.
	(boiste.claude.#use & {#state: volumes.claude}).out
	(boiste.codex.#use & {#state: volumes.codex}).out

	mounts: "/home/agent/work": volumes.work

	image: from: mise: {
		// Node and npm. Give an exact version: "22" is a prefix, not a pin.
		tools: node: "22.12.0"
		git: {name: "Your Name", email: "you@example.com"} // replace with your identity
	}

	// Agent API endpoints, GitHub over HTTPS only, the client API, and the npm
	// registry for npm install. No port 22: strict mode stays on.
	allowOutbound: list.Concat([
		boiste.claude.outbounds,
		boiste.codex.outbounds,
		(boiste.#OnPort & {#port: 443, #hosts: ["github.com", "api.client-example.com"]}).out,
		boiste.mise.npm,
	])

	// The GitHub token: sent in HTTP headers to github.com only.
	// The client key: sent in HTTP headers to api.client-example.com only.
	secrets: {
		GH_TOKEN: {
			from: file: "~/.config/la-boiste/github-token"
			sendTo: ["github.com"]
		}
		CLIENT_API_KEY: {
			from: file: "~/.config/la-boiste/client-api-key"
			sendTo: ["api.client-example.com"]
		}
	}

	// Build: Wolfi base, the mise release, Node from nodejs.org, the npm
	// harnesses. Nothing else.
	image: build: allowOutbound: list.Concat([boiste.mise.base, boiste.mise.tools, boiste.mise.npm])
}

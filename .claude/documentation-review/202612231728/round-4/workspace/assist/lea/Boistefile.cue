// Sandbox for one client project: Claude Code and Codex, Node and npm,
// one private GitHub repository, and one client API key.
//
// Narrowest reach: 7 hosts on port 443, no other port, no Host folder except
// the work volume. The GitHub token and the client API key enter the sandbox
// as placeholders (LB_PH_<NAME>): the real value goes only into HTTP headers
// of requests to its own host.

package lb

import (
	"list"
	"la-boiste.dev/boiste"
)

name: "client-project"

// --- Volumes: each one is a folder of the Host -------------------------------

volumes: {
	work:   {kind: "dir"} // the clone of the client repository
	claude: {kind: "dir"} // Claude Code sign-in and history, only for Claude
	codex:  {kind: "dir"} // Codex sign-in and history, only for Codex
}

// --- Sandbox -----------------------------------------------------------------

sandbox: {
	// Harnesses: each installs from npm, and brings Node 24 and npm with it.
	(boiste.claude.#use & {#state: volumes.claude}).out
	(boiste.codex.#use & {#state: volumes.codex}).out

	mounts: "/home/agent/work": volumes.work

	image: from: mise: {
		// Commit identity. Use the noreply address that GitHub gives you.
		git: {name: "Your Name", email: "you@users.noreply.github.com"}
	}

	// --- Secrets: the sandbox gets a placeholder, msb sends the value to its host only

	secrets: {
		// Fine-grained token, one repository, contents read/write only.
		// git over HTTPS to github.com. No gh, so no api.github.com.
		GH_TOKEN: {
			from: file: "~/.config/la-boiste/github-token"
			sendTo: ["github.com"]
		}

		// The client API key. Sent only to api.client-example.com, in a header.
		CLIENT_API_KEY: {
			from: file: "~/.config/la-boiste/client-api-key"
			sendTo: ["api.client-example.com"]
		}
	}

	// --- Network: deny by default, port 443 only -------------------------------
	// No boiste.github.outbounds: its github.com:22 rule turns strict mode off.

	allowOutbound: list.Concat([
		boiste.claude.outbounds, // Claude Code: sign-in and API
		boiste.codex.outbounds,  // Codex: sign-in and API
		boiste.mise.npm,         // registry.npmjs.org:443, for npm install
		(boiste.#OnPort & {#port: 443, #hosts: [
			"github.com",           // every host of a sendTo rule is also open here
			"api.client-example.com",
		]}).out,
	])

	// The image build: the base image and the npm harnesses, nothing else.
	image: build: allowOutbound: list.Concat([boiste.mise.base, boiste.mise.npm])
}

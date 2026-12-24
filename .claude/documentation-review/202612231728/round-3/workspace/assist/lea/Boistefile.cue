// Client project: Claude Code and Codex, Node and npm, one private GitHub
// repository over HTTPS, one API key for api.client-example.com.
//
// Narrowest set: every host below is needed for one stated purpose. Domain
// rules are on port 443 only, so strict mode of the network filter stays on.
// Nothing is in "env": the API key is a placeholder in the sandbox.

package lb

import (
	"list"
	"la-boiste.dev/boiste"
)

name: "client-example"

// --- Volumes: kept across rebuilds -------------------------------------------

volumes: {
	work:   {kind: "dir"}
	claude: {kind: "dir"} // Claude Code sign-in and history only
	codex:  {kind: "dir"} // Codex sign-in and history only
}

sandbox: {
	// --- Agent CLIs: one volume each ---------------------------------------
	(boiste.claude.#use & {#state: volumes.claude}).out
	(boiste.codex.#use & {#state: volumes.codex}).out

	mounts: "/home/agent/work": volumes.work

	// --- Managed image: Node and the Git identity --------------------------
	image: from: mise: {
		// "24" is not pinned: give an exact version (see the answer).
		tools: node: "24"
		// Placeholders: replace before start.
		git: {name: "Your Name", email: "you@example.com"}
	}

	// --- Egress: the sandbox reaches only these ----------------------------
	allowOutbound: list.Concat([
		// Claude Code: API and sign-in (documented set of the helper).
		boiste.claude.outbounds,
		// Codex: API and sign-in (documented set of the helper).
		boiste.codex.outbounds,
		// npm install. Any npm account can publish with a token: see the answer.
		["registry.npmjs.org:443"],
		// Private repository over HTTPS. Not the helper: it adds github.com:22
		// (SSH), which turns strict mode off, and api.github.com (not needed by git).
		["github.com:443"],
		// The client API. The key is sent to this host only.
		["api.client-example.com:443"],
	])

	// --- Secrets: placeholder in the sandbox, real value sent to one host --
	secrets: {
		// Token of the GitHub repository (fine-grained, one repository, read/write).
		GH_TOKEN: {
			from: file: "~/.config/la-boiste/github-token"
			sendTo: ["github.com"]
		}
		// Client API key: the agent gets LB_PH_CLIENT_EXAMPLE_API_KEY, not the value.
		CLIENT_EXAMPLE_API_KEY: {
			from: file: "~/.config/la-boiste/client-example-api-key"
			sendTo: ["api.client-example.com"]
		}
	}

	// --- Build: only what the image install needs --------------------------
	image: build: allowOutbound: list.Concat([
		boiste.mise.base,  // Wolfi base, packages, mise release
		boiste.mise.tools, // Node from nodejs.org, version lists
		boiste.mise.npm,   // Claude Code and Codex are npm packages
	])
}

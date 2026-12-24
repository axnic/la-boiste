// Client TypeScript project: Claude Code and Codex, Node and npm, one private
// GitHub repository over HTTPS, one client API key.

package lb

import (
	"list"
	"la-boiste.dev/boiste"
)

name: "client-ts"

// Only the declared volumes survive a rebuild. Each harness has its own volume.
volumes: {
	work:   {kind: "dir"} // clones of the project
	claude: {kind: "dir"} // Claude Code sign-in and history
	codex:  {kind: "dir"} // Codex sign-in and history
}

sandbox: {
	// Claude Code and Codex in the managed image. Node.js 24 and npm come with
	// the harnesses (npm based); no "node" tool is needed.
	(boiste.claude.#use & {#state: volumes.claude}).out
	(boiste.codex.#use & {#state: volumes.codex}).out

	mounts: "/home/agent/work": volumes.work

	// Only these hosts. GitHub on HTTPS only: boiste.github.outbounds adds port 22,
	// which turns strict mode off. registry.npmjs.org is for npm install in the sandbox.
	allowOutbound: [
		"api.client-example.com:443",
		"github.com:443",
		"registry.npmjs.org:443",
	]

	// The agent sees only placeholders. msb sends each real value to its host only,
	// in HTTP headers.
	secrets: {
		CLIENT_API_KEY: {
			from: file: "~/.config/la-boiste/client-api-key"
			sendTo: ["api.client-example.com"]
		}
		GH_TOKEN: {
			from: file: "~/.config/la-boiste/github-token"
			sendTo: ["github.com"]
		}
	}

	image: {
		// Identity of the commits. Replace with your own values.
		from: mise: git: {name: "Your Name", email: "you@example.com"}
		// The image build reaches only the base and npm hosts.
		build: allowOutbound: list.Concat([boiste.mise.base, boiste.mise.npm])
	}
}

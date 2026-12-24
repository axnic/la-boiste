// Boistefile for a private TypeScript monorepo, from a VS Code dev container.
// The image is the Dockerfile of the dev container, plus the stage "agent"
// (see agent-stage.Dockerfile). Copy your Dockerfile to devcontainer/ first.

package lb

import (
	"la-boiste.dev/boiste/mise/agentic"
	"la-boiste.dev/boiste/mise/scm"
)

name: "monorepo"

volumes: {
	work:   {kind: "dir"} // clones of the private repository
	claude: {kind: "dir"} // sign-in and history of Claude Code
}

// No mise.#Sandbox: the image is your Dockerfile, not the managed image.
// "#install: false": the Dockerfile installs Claude Code itself.
// Its hosts (api.anthropic.com, claude.ai, platform.claude.com) stay open.
// scm.github.#use opens github.com:443 and api.github.com:443 (HTTPS only).
sandbox: (agentic.claude & {#state: volumes.claude, #install: false}).#use &
	scm.github.#use &
{
	image: {
		from: dockerfile: {
			path:    "./devcontainer/Dockerfile"
			context: "./devcontainer"
			target:  "agent"
		}

		// Closed build network: this is the whole list. It covers the base
		// image on Docker Hub, the apt of the dev container and the npm
		// install of pnpm and Claude Code.
		build: allowOutbound: {
			"registry-1.docker.io":             true // base image node:22-bookworm
			"auth.docker.io":                   true // Docker Hub token
			"production.cloudfront.docker.com": true // Docker Hub layers
			"deb.debian.org":                   true // apt (Debian bookworm, HTTP and HTTPS)
			"registry.npmjs.org":               true // npm install at build time
		}
	}

	// Default is 2 CPUs and 2G. A TypeScript monorepo with pnpm needs more.
	// This is an assumption: change it to match your machine.
	resources: {cpus: 4, memory: "8G"}

	mounts: "/home/agent/work": volumes.work

	// Run time: pnpm install in the sandbox.
	allowOutbound: "registry.npmjs.org:443": true

	// Fine-grained token, one repository, Contents read and write.
	// The sandbox gets a placeholder; the real token stays on the Host and
	// goes only to github.com in HTTP headers.
	secrets: GH_TOKEN: {
		from: file: "~/.config/la-boiste/github-token"
		sendTo: {"github.com": true}
	}
}

// Boistefile for a private TypeScript monorepo.
// The image is the dev container's Dockerfile plus one stage ("agent") that
// makes the user "agent" (uid 1000) and installs Claude Code. See agent-stage.Dockerfile.
// Path below: a placeholder. Relative paths start at the folder of this file.

package lb

import (
	"la-boiste.dev/boiste/mise/agentic"
	"la-boiste.dev/boiste/mise/scm"
)

name: "monorepo"

// --- Volumes -----------------------------------------------------------------

volumes: {
	work:   kind: "dir" // clones of the monorepo, kept across rebuilds
	claude: kind: "dir" // Claude Code sign-in and history
}

// --- Sandbox -----------------------------------------------------------------

sandbox: (agentic.claude & {#state: volumes.claude, #install: false}).#use &
	// GitHub over HTTPS only (github.com:443, api.github.com:443): strict mode stays on.
	scm.github.#use &
{
	// --- Image: your dev container, plus the "agent" stage ---------------------

	image: {
		from: dockerfile: {
			// Your dev container's Dockerfile, with the stage of agent-stage.Dockerfile appended.
			path: "./.devcontainer/Dockerfile"
			// Keep the context small. A context of the repo root would send node_modules and any .env to the builder.
			context: "./.devcontainer"
			target:  "agent"
		}

		// Closed build network: the whole list. Hosts of Docker Hub (base image pull),
		// apt (the agent stage), and npm (Claude Code).
		build: allowOutbound: {
			"registry-1.docker.io:443":             true // base image pull
			"auth.docker.io:443":                   true // base image pull
			"production.cloudfront.docker.com:443": true // base image layers
			"deb.debian.org:80":                    true // apt sources of Debian (http)
			"deb.debian.org:443":                   true // apt, if the sources use https
			"registry.npmjs.org:443":               true // npm install -g @anthropic-ai/claude-code
		}
	}

	// --- Network (runtime) -----------------------------------------------------

	// npm and pnpm inside the sandbox. Claude Code's own hosts come from agentic.claude.
	allowOutbound: "registry.npmjs.org:443": true

	// --- Secrets ---------------------------------------------------------------

	// A fine-grained token, limited to the monorepo (Contents: read and write).
	// The sandbox gets only the placeholder LB_PH_GH_TOKEN; msb puts the real value
	// in the headers sent to github.com.
	secrets: GH_TOKEN: {
		from: file: "~/.config/la-boiste/github-token"
		sendTo: {"github.com": true}
	}

	// --- Resources and mounts --------------------------------------------------

	resources: {cpus: 4, memory: "8G"}

	mounts: "/home/agent/work": volumes.work
}

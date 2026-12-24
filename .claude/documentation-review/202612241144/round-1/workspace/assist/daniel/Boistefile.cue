package lb

// Put this file at the root of the monorepo, next to .devcontainer/.
// Claude Code, the private GitHub repository and npm. Your Dockerfile is reused, not copied.

import (
	"la-boiste.dev/boiste/mise/agentic"
	"la-boiste.dev/boiste/mise/scm"
)

name: "monorepo"

volumes: {
	work:   {kind: "dir"} // clone of the repository, under /home/agent/work
	claude: {kind: "dir"} // sign-in and history of Claude Code
}

sandbox: {
	image: {
		from: dockerfile: {
			path: "./.devcontainer/Dockerfile" // your Dockerfile, unchanged except the block of Dockerfile.append
			// No context: the folder of the Dockerfile (.devcontainer). Set context: "." only if the
			// Dockerfile COPYs repository files, and then add a .dockerignore (node_modules, .env*, .git).
		}
		// The build network is closed when this set exists. Add the apt mirrors only if the Dockerfile uses apt.
		build: allowOutbound: {
			"registry-1.docker.io:443":             true // pull of node:22-bookworm
			"auth.docker.io:443":                   true
			"production.cloudfront.docker.com:443": true
			"registry.npmjs.org:443":               true // only if the Dockerfile runs npm install -g
		}
	}

	// A monorepo build needs more than the default 2 CPUs and 2G.
	resources: {cpus: 4, memory: "8G"}

	mounts: "/home/agent/work": volumes.work

	// npm: the public registry. For a private npm scope, add its host here and a token (see the notes).
	allowOutbound: {"registry.npmjs.org:443": true}

	// Token of ONE repository, fine-grained, Contents read/write. Create the file on the Host; never commit it.
	secrets: GH_TOKEN: {
		from: file: "~/.config/la-boiste/github-token"
		sendTo: {"github.com": true}
	}

	// Git identity of the commits. Replace the placeholders before start.
	files: "/etc/gitconfig": content: "[user]\n\tname = Your Name\n\temail = you@example.com\n"
} & (agentic.claude & {#state: volumes.claude, #install: false}).#use & scm.github.#use

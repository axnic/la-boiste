package lb

import (
	"la-boiste.dev/boiste/mise/agentic"
	"la-boiste.dev/boiste/mise/scm"
)

name: "monorepo"

volumes: {
	work:   {kind: "dir"} // the clone of the repository
	claude: {kind: "dir"} // sign-in and history of Claude Code
}

sandbox: {
	image: {
		from: dockerfile: {
			path: "./.devcontainer/Dockerfile"
		}
		// Closed build network: the Docker Hub hosts for the pull of node:22-bookworm.
		build: allowOutbound: {
			"registry-1.docker.io:443":              true
			"auth.docker.io:443":                    true
			"production.cloudfront.docker.com:443":  true
		}
	}
	resources: {cpus: 4, memory: "8G"}
	mounts: "/home/agent/work": volumes.work
	allowOutbound: {"registry.npmjs.org:443": true}
	secrets: GH_TOKEN: {
		from: file: "./gh-token" // real setup: "~/.config/la-boiste/github-token"
		sendTo: {"github.com": true}
	}
	files: "/etc/gitconfig": content: "[user]\n\tname = Your Name\n\temail = you@example.com\n"
} & (agentic.claude & {#state: volumes.claude, #install: false}).#use & scm.github.#use

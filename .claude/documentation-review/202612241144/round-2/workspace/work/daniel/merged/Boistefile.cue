package lb

import (
	"la-boiste.dev/boiste/mise/agentic"
	"la-boiste.dev/boiste/mise/scm"
	"la-boiste.dev/boiste/mise"
)

name: "monorepo"

volumes: {
	work: kind:   "dir"
	claude: kind: "dir"
}

sandbox: mise.#Sandbox & (agentic.claude & {#state: volumes.claude, #install: false}).#use &
	scm.github.#use &
{
	#mise: git: {name: "Daniel Okafor", email: "daniel@example.com"}

	image: {
		from: dockerfile: {
			path:    "./image/Dockerfile"
			context: "./image"
			target:  "agent"
		}
		build: allowOutbound: {
			"registry-1.docker.io":             true
			"auth.docker.io":                   true
			"production.cloudfront.docker.com": true
			"deb.debian.org":                   true
			"registry.npmjs.org":               true
		}
	}

	resources: {cpus: 4, memory: "8G"}

	mounts: "/home/agent/work": volumes.work

	allowOutbound: "registry.npmjs.org:443": true

	secrets: GH_TOKEN: {
		from: file: "./gh-token"
		sendTo: {"github.com": true}
	}
}

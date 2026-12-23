// Containers and registries: an app and a database with Docker Compose.

package lb

import (
	"la-boiste.dev/boiste/mise/agentic"
	"la-boiste.dev/boiste/mise"
	"la-boiste.dev/boiste/mise/scm"
)

name: "shop"

// --- Volumes -----------------------------------------------------------------

volumes: {
	work: kind:   "dir"
	claude: kind: "dir"
	docker: {kind: "disk", size: "20G"} // a "dir" volume cannot hold images
}

// --- Sandbox -----------------------------------------------------------------

// Claude Code in the managed image, with Docker. Its sign-in and history
// survive a rebuild. The library declares the engine too: the CLI starts it
// behind the registry proxy.
sandbox: mise.#Sandbox &
	(agentic.claude & {#state: volumes.claude}).#use &
	scm.github.#use &
{
	#mise: containerEngine: "docker"

	resources: {cpus: 6, memory: "12G"}

	mounts: {
		"/home/agent/work": volumes.work
		"/var/lib/docker":  volumes.docker
	}

	// Image pulls go through the registry proxy: they need no rule here.
	// The GitHub product opens the API too: "false" closes it (git over HTTPS only).
	allowOutbound: "api.github.com:443": false
}

// --- Toolset: registries -----------------------------------------------------

toolset: registries: {
	// Sign in to Docker Hub to get a higher pull limit. No "push": pull only.
	"registry-1.docker.io": {
		username: "me"
		password: from: env: "DOCKERHUB_TOKEN"
	}
	"ghcr.io": {
		// A token with the packages scope only.
		username: "me"
		password: from: command: "fnox get GHCR_TOKEN"
		push: "me/shop-*": true
	}
}

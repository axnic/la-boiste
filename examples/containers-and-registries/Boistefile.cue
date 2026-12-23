// Containers and registries: an app and a database with Docker Compose.

package lb

import (
	"la-boiste.dev/boiste/agentic"
	"la-boiste.dev/boiste/mise"
)

name: "shop"

// --- Volumes -----------------------------------------------------------------

volumes: {
	work: kind:   "dir"
	claude: kind: "dir"
	docker: {kind: "disk", size: "20G"} // a "dir" volume cannot hold images
}

// --- Sandbox -----------------------------------------------------------------

sandbox: {
	// Claude Code in the managed image. Its sign-in and history survive a rebuild.
	_claude: agentic.claude.#use & {#state: volumes.claude}
	_claude.out

	// The managed image with Docker. The library also declares the engine: the CLI
	// starts it behind the registry proxy.
	(mise.#Image & _claude.#mise & {containerEngine: "docker"}).out

	resources: {cpus: 6, memory: "12G"}

	mounts: {
		"/home/agent/work": volumes.work
		"/var/lib/docker":  volumes.docker
	}

	// Image pulls go through the registry proxy: they need no rule here.
	allowOutbound:
		agentic.claude.outbounds &
			{
				"github.com": true
			}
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

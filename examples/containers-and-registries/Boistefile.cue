// Containers and registries: an app and a database with Docker Compose.

package lb

import (
	"list"
	"la-boiste.dev/boiste"
)

name: "shop"

// --- Volumes -----------------------------------------------------------------

volumes: {
	work:   {kind: "dir"}
	claude: {kind: "dir"}
	docker: {kind: "disk", size: "20G"} // a "dir" volume cannot hold images
}

// --- Sandbox -----------------------------------------------------------------

sandbox: {
	// Sign-in and history of Claude Code survive a rebuild.
	(boiste.#ClaudeCode & {#volume: volumes.claude}).out

	image: from: mise: {
		harness: ["claude"]
		containerEngine: docker: {}
	}

	resources: {cpus: 6, memory: "12G"}

	mounts: {
		"/home/agent/work": volumes.work
		"/var/lib/docker":  volumes.docker
	}

	// Image pulls go through the registry proxy: they need no rule here.
	allowOutbound: list.Concat([boiste.outbounds.Anthropic, [
		"github.com",
	]])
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
		push: ["me/shop-*"]
	}
}

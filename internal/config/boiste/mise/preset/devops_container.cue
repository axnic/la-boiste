// Category: Containers.

package preset

devops: {
	// Docker: the engine, the CLI, Compose ("docker-compose") and lazydocker.
	// The agent uses the engine through the group "docker": that is root in the
	// MicroVM. https://docs.docker.com
	docker: _docker

	// Podman and buildah, rootless, as the agent. Not with Docker: one engine.
	// https://podman.io
	podman: #Preset & {
		#engine:    "podman"
		#statePath: "/home/agent/.local/share/containers"
	}
}

// "kind" and "minikube" require it: a hidden field, because a reference to
// "devops.docker" from inside "devops" is a cycle.
_docker: #Preset & {
	#engine:    "docker"
	#statePath: "/var/lib/docker"
	buildOutbounds: {"download.docker.com:443": true}
	#tools: {
		"docker-cli":     *"latest" | string
		"docker-compose": *"latest" | string
		lazydocker:       *"latest" | string
	}
}

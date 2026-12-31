package preset

// The container engines. Use one only: two engines are a CUE error.
container: {
	// Docker: the engine, the CLI, Compose ("docker-compose") and lazydocker.
	// The agent uses the engine through the group "docker": that is root in the
	// MicroVM. https://docs.docker.com
	docker: #Preset & {
		#engine:    "docker"
		#statePath: "/var/lib/docker"
		buildOutbounds: {"download.docker.com:443": true}
		#tools: {
			"docker-cli":     *"latest" | string
			"docker-compose": *"latest" | string
			lazydocker:       *"latest" | string
		}
	}

	// Podman and buildah, rootless, as the agent. https://podman.io
	podman: #Preset & {
		#engine:    "podman"
		#statePath: "/home/agent/.local/share/containers"
	}
}

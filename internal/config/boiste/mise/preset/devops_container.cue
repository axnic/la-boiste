// Category: Containers.

package preset

devops: {
	// Docker CLI, Compose ("docker-compose") and lazydocker, without an engine
	// ("#mise: containerEngine" installs one). https://docs.docker.com
	docker: #Preset & {
		buildOutbounds: {"download.docker.com:443": true}
		#tools: {
			"docker-cli":     *"latest" | string
			"docker-compose": *"latest" | string
			lazydocker:       *"latest" | string
		}
	}
}

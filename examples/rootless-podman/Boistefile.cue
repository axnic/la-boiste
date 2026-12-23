// Podman: a managed image with Podman as the container engine. Podman runs rootless, as the agent user.
// No registry is declared: the pulls go through the registry proxy, and a push has nowhere to go.

package lb

import "la-boiste.dev/boiste/mise"

name: "rl-podman"

volumes: containers: {kind: "disk", size: "4G"} // a "dir" volume cannot hold images

sandbox: mise.#Sandbox & {
	#mise: containerEngine: "podman"
	resources: {cpus: 2, memory: "4G"}
	mounts: "/home/agent/.local/share/containers": volumes.containers
}

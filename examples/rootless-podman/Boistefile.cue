// Rootless Podman: a managed image with Podman as the container engine, run as the agent user.
// No registry is declared: the pulls go through the registry proxy, and a push has nowhere to go.

package lb

name: "rl-podman"

volumes: containers: {kind: "disk", size: "4G"} // a "dir" volume cannot hold images

sandbox: {
	image: from: mise: {
		containerEngine: podman: rootless: true
	}
	resources: {cpus: 2, memory: "4G"}
	mounts: "/home/agent/.local/share/containers": volumes.containers
}


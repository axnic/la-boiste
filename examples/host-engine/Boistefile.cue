// Host services test: a plain Docker-in-Docker image behind the registry proxy.
// The registry below is a stand-in: it only turns the proxy on. Run ./acceptance.sh.

package lb

name: "host-eng"

volumes: docker: {kind: "disk", size: "4G"}

sandbox: {
	image: from: "docker:27-dind"
	resources: {cpus: 2, memory: "2G"}
	mounts: "/var/lib/docker": volumes.docker
}

toolset: registries: "registry.example.invalid": {
	username: "ci"
	password: from: env: "HOST_FAKE_PW"
	push: "team/*": true
}

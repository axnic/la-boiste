// Host services test: a plain Docker-in-Docker image behind the registry proxy.
// The registry below is a stand-in: it only turns the proxy on. Run ./acceptance.sh.

package lb

name: "host-eng"

volumes: docker: {kind: "disk", size: "4G"}

sandbox: {
	image: from: "docker:27-dind"
	resources: {cpus: 2, memory: "2G"}
	mounts: "/var/lib/docker": volumes.docker
	// This image does not use the library "mise", which starts dockerd.
	containerEngine: "docker"
	provision: docker: run: """
		docker info >/dev/null 2>&1 && exit 0
		rm -f /var/run/docker.pid /var/run/docker/containerd/containerd.pid
		(dockerd > /var/log/dockerd.log 2>&1 &)
		for _ in $(seq 60); do docker info >/dev/null 2>&1 && exit 0; sleep 0.5; done
		tail -n 5 /var/log/dockerd.log; exit 1
		"""
}

toolset: registries: "registry.example.invalid": {
	username: "ci"
	password: from: env: "HOST_FAKE_PW"
	push: "team/*": true
}

// Smoke test of the first CLI: a plain image, one volume, one open domain.

package lb

name: "mvp"
volumes: work: {kind: "dir"}
sandbox: {
	image: from: "alpine:3.21"
	resources: {cpus: 1, memory: "512M"}
	mounts: "/work":              volumes.work
	allowOutbound: "example.com": true
}

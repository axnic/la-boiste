// Audit of an untrusted third-party repository. One environment for it only.
package lb

import (
	"list"
	"la-boiste.dev/boiste"
)

name: "audit"

_build: list.Concat([boiste.mise.base, boiste.mise.npm, [
	"registry-1.docker.io:443", "auth.docker.io:443",
	"production.cloudfront.docker.com:443",
]])

volumes: {
	work:   {kind: "dir"}
	claude: {kind: "dir"}
	memory: {kind: "disk", size: "2G"}
}

sandbox: {
	(boiste.claude.#use & {#state: volumes.claude}).out
	image: build: allowOutbound: _build
	mounts: "/home/agent/work": volumes.work

	// No forge and no package registry: the code comes in with git over SSH.
	allowOutbound: list.Concat([boiste.claude.outbounds, ["api.example.com:443"]])
	strict: true

	secrets: AUDIT_API_KEY: {
		from: file: "./audit-api-key"
		sendTo: ["api.example.com"]
	}
}

toolset: mcp: servers: memory: {
	transport: "stdio"
	image: {
		from: dockerfile: {path: "./memory/Dockerfile", context: "./memory"}
		build: allowOutbound: _build
	}
	sessions: "shared"
	strict:   true
	env: MEMORY_FILE_PATH: "/data/memory.json"
	mounts: "/data":       volumes.memory
}

package lb

import (
	"list"
	"la-boiste.dev/boiste"
)

name: "audit"

// One build list for both images (from examples/mcp-servers).
_build: list.Concat([boiste.mise.base, boiste.mise.npm, [
	"registry-1.docker.io:443", "auth.docker.io:443",
	"production.cloudfront.docker.com:443",
]])

volumes: {
	work:   {kind: "dir"}
	claude: {kind: "dir"}
	memory: {kind: "disk", size: "1G"}
}

sandbox: {
	(boiste.claude.#use & {#state: volumes.claude}).out
	image: build: allowOutbound: _build
	mounts: "/home/agent/work": volumes.work

	strict: true
	// No forge, no npm. Claude and the one service of the key.
	allowOutbound: list.Concat([boiste.claude.outbounds, ["api.example.com:443"]])

	secrets: SERVICE_API_KEY: {
		from: file: "$TMPDIR/lb-documentation-review/202612231728/round-4/work/ines/fake-api-key"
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
	mounts: "/data": volumes.memory
}

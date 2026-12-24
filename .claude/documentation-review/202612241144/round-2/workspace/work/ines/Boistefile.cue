package lb

import (
	"la-boiste.dev/boiste/mise/agentic"
	"la-boiste.dev/boiste/mise"
)

name: "audit-thirdparty"

volumes: {
	work:   {kind: "dir"}
	claude: {kind: "dir"}
}

sandbox: mise.#Sandbox & (agentic.claude & {#state: volumes.claude}).#use & {
	strict: true
	mounts: "/home/agent/work": volumes.work

	// Pull of node:24-alpine for the MCP server (build only).
	image: build: allowOutbound: {
		"registry-1.docker.io:443":             true
		"auth.docker.io:443":                   true
		"production.cloudfront.docker.com:443": true
	}

	allowOutbound: "api.example.com:443": true
	secrets: API_KEY: {
		from: file: "./api-key"
		sendTo: {"api.example.com": true}
	}
}

toolset: mcp: servers: memory: {
	transport: "stdio"
	strict:    true
	image: {
		from: dockerfile: {path: "./memory/Dockerfile", context: "./memory"}
		build: allowOutbound: sandbox.image.build.allowOutbound
	}
	// No allowOutbound: this server needs no network.
}

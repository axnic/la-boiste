// Audit of an untrusted third-party repository.
// One environment for this repository only (security-model.md, Known limits).

package lb

import (
	"list"
	"la-boiste.dev/boiste"
)

name: "audit-thirdparty"

// One closed build list for the sandbox and the MCP server (same list: one builder).
_build: list.Concat([boiste.mise.base, boiste.mise.npm, [
	"registry-1.docker.io:443", "auth.docker.io:443",
	"production.cloudfront.docker.com:443",
]])

volumes: {
	work:   {kind: "dir"} // the clone of the audited repository
	claude: {kind: "dir"} // sign-in and history of Claude Code
}

sandbox: {
	(boiste.claude.#use & {#state: volumes.claude}).out
	image: build: allowOutbound: _build
	mounts: {"/home/agent/work": volumes.work, "/home/agent/host": {kind: "file", path: "./hostdir"}}

	// No forge: the code comes in with git push from the Host (no-forge flow).
	allowOutbound: list.Concat([boiste.claude.outbounds, ["api.snyk.io:443"]])
	// A later rule that needs strict mode off must not work.
	strict: true

	// The agent uses the key, the MicroVM holds a placeholder only.
	secrets: SNYK_TOKEN: {
		from: env: "AUDIT_SNYK_TOKEN"
		sendTo: ["api.snyk.io"]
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
	// No allowOutbound: the server reaches no host.
}

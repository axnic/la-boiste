// Audit of an untrusted third-party Python repository.
// Code in and out with no forge (git push from the Host), so no forge host in the sandbox.

package lb

import (
	"list"
	"la-boiste.dev/boiste"
)

name: "audit"

volumes: {
	work:   {kind: "dir"} // the clone of the audited repository
	claude: {kind: "dir"} // sign-in and history of Claude Code
}

sandbox: {
	(boiste.claude.#use & {#state: volumes.claude}).out
	mounts: "/home/agent/work": volumes.work

	image: {
		from: mise: tools: {python: "3.13", uv: "latest"}
		build: allowOutbound: list.Concat([boiste.mise.base, boiste.mise.npm, boiste.mise.tools])
	}

	// Claude hosts and PyPI only. All on 443: strict mode stays on.
	allowOutbound: list.Concat([
		boiste.claude.outbounds,
		(boiste.#OnPort & {#port: 443, #hosts: ["pypi.org", "files.pythonhosted.org"]}).out,
	])
	strict: true
}

toolset: mcp: servers: github: {
	transport: "stdio"
	image: from: "ghcr.io/github/github-mcp-server:v0.20.1"
	env: GITHUB_READ_ONLY: "1"
	allowOutbound: ["api.github.com:443"]
	strict: true
	// The agent uses the token only through the tools of the server.
	// The sandbox holds no placeholder of it.
	secrets: GITHUB_PERSONAL_ACCESS_TOKEN: {
		from: env: "GITHUB_MCP_TOKEN"
		sendTo: ["api.github.com"]
	}
}

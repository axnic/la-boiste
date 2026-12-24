// Daily driver: fish, my dotfiles (mise config), Claude Code + Codex, memory MCP.
package lb

import (
	"list"
	"la-boiste.dev/boiste"
)

name: "yann-daily"

// One list for the sandbox and the memory server: another list recreates the builder.
_build: list.Concat([boiste.mise.base, boiste.mise.tools, boiste.mise.npm, [
	"registry-1.docker.io:443", "auth.docker.io:443",
	"production.cloudfront.docker.com:443",
]])

volumes: {
	work:   {kind: "dir"}
	claude: {kind: "dir"}
	codex:  {kind: "dir"}
	orca:   {kind: "dir"}
	orcad:  {kind: "dir"}
	memory: {kind: "disk", size: "2G"}
}

sandbox: {
	(boiste.claude.#use & {#state: volumes.claude}).out
	(boiste.codex.#use & {#state: volumes.codex}).out

	image: from: mise: {
		shell: "fish"
		// node, ripgrep, gh and uv are in [tools] of the dotfiles repository.
		dotfiles: {repository: "https://github.com/yann/dotfiles-mise", ref: "v1.0.0"}
		tools: {node: "24.1.0", ripgrep: "14.1.1", gh: "2.80.0", uv: "0.9.0"}
		git: {name: "Yann", email: "yann@example.org"}
	}
	image: build: allowOutbound: _build

	resources: {cpus: 4, memory: "4G"}

	secrets: GH_TOKEN: {
		from: file: "./gh-token"
		sendTo: ["github.com", "api.github.com"]
	}

	mounts: {
		"/home/agent/work":   volumes.work
		"/home/agent/orca":   volumes.orca
		"/home/agent/.orcad": volumes.orcad
	}

	allowOutbound: list.Concat([
		boiste.claude.outbounds,
		boiste.codex.outbounds,
		["github.com:443", "api.github.com:443", "registry.npmjs.org:443"],
	])
}

toolset: mcp: servers: memory: {
	transport: "stdio"
	image: {
		from: dockerfile: {path: "./memory/Dockerfile", context: "./memory"}
		build: allowOutbound: _build
	}
	sessions: "shared"
	env: MEMORY_FILE_PATH: "/data/memory.json"
	mounts: "/data": volumes.memory
}

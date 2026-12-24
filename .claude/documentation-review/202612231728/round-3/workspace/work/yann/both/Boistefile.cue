// Yann's daily driver.
package lb

import (
	"list"
	"la-boiste.dev/boiste"
)

name: "yann"

// One closed build list for the sandbox and the memory server (a different
// list recreates the builder).
_build: list.Concat([
	boiste.mise.base,  // Wolfi, apk, mise, public https dotfiles
	boiste.mise.tools, // tools of the dotfiles: node, ripgrep, gh, uv
	boiste.mise.npm,   // claude, codex, server-memory
	["registry-1.docker.io:443", "auth.docker.io:443", "production.cloudfront.docker.com:443"],
])

volumes: {
	work:   {kind: "dir"}
	claude: {kind: "dir"}
	codex:  {kind: "dir"}
	memory: {kind: "disk", size: "2G"}
}

sandbox: {
	(boiste.claude.#use & {#state: volumes.claude}).out
	(boiste.codex.#use & {#state: volumes.codex}).out

	image: from: mise: {
		shell: "fish"
		// node, ripgrep, gh, uv: in [tools] of mise.toml in this repository.
		dotfiles: {repository: "https://github.com/yann/mise-dotfiles", ref: "v1.0.0"}
		tools: {node: "24", ripgrep: "15", gh: "2", uv: "latest"}
		git: {name: "Yann", email: "yann@example.org"}
	}
	image: build: allowOutbound: _build

	resources: {cpus: 4, memory: "4G"}

	mounts: "/home/agent/work": volumes.work

	secrets: GH_TOKEN: {
		from: file: "./gh-token"
		sendTo: ["github.com", "api.github.com"]
	}

	allowOutbound: list.Concat([
		boiste.claude.outbounds,
		boiste.codex.outbounds,
		boiste.mise.npm,
		["github.com:443", "api.github.com:443"],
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
	mounts: "/data":       volumes.memory
}

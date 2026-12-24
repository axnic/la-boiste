// Yann's daily driver: fish, mise tools from dotfiles, Claude Code + Codex,
// one MCP server (memory), a GitHub token, SSH from the editor.

package lb

import (
	"list"
	"la-boiste.dev/boiste"
)

name: "yann"

// One closed build list for the sandbox and the memory server: a different
// list recreates the builder (docs/sandbox/reference.md#builder).
_build: list.Concat([boiste.mise.base, boiste.mise.tools, boiste.mise.npm, [
	"registry-1.docker.io:443", "auth.docker.io:443",
	"production.cloudfront.docker.com:443",
]])

volumes: {
	work:   {kind: "dir"} // clones
	claude: {kind: "dir"} // Claude Code state
	codex:  {kind: "dir"} // Codex state
	orca:   {kind: "dir"} // Orca server data and worktrees
	memory: {kind: "disk", size: "2G"}
}

sandbox: {
	(boiste.claude.#use & {#state: volumes.claude}).out
	(boiste.codex.#use & {#state: volumes.codex}).out

	image: from: mise: {
		shell:    "fish"
		packages: ["jq"]
		// mise.toml at the root brings node, ripgrep, gh, uv and the aliases.
		dotfiles: {repository: "https://github.com/yann/dotfiles", ref: "v2026.12.1"}
	}
	image: build: allowOutbound: _build

	resources: {cpus: 4, memory: "8G"}

	mounts: {
		"/home/agent/work": volumes.work
		"/home/agent/orca": volumes.orca
	}

	secrets: GH_TOKEN: {
		from: file: "./github-token" // review copy; real use: ~/.config/la-boiste/github-token
		sendTo: ["github.com", "api.github.com"]
	}

	allowOutbound: list.Concat([
		boiste.claude.outbounds,
		boiste.codex.outbounds,
		(boiste.#OnPort & {#port: 443, #hosts: ["github.com", "api.github.com", "registry.npmjs.org"]}).out,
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

// Daily driver of Yann: fish, tools from the mise configuration of the dotfiles,
// Claude Code and Codex, the memory MCP server, a GitHub token, an editor over SSH.

package lb

import (
	"list"
	"la-boiste.dev/boiste"
)

name: "yann"

// One build list for the sandbox and the memory server: a different list
// creates the builder again and loses its cache (sandbox/reference.md#builder).
// base + tools: mise, gh, uv, ripgrep, node. npm: the harnesses and the memory
// server. Docker Hub: the pull of node:24-alpine.
_build: list.Concat([boiste.mise.base, boiste.mise.tools, boiste.mise.npm, [
	"registry-1.docker.io:443", "auth.docker.io:443",
	"production.cloudfront.docker.com:443",
]])

volumes: {
	work:   {kind: "dir"} // my clones
	claude: {kind: "dir"} // state of Claude Code
	codex:  {kind: "dir"} // state of Codex (one volume for each harness)
	orca:   {kind: "dir"} // Orca server and worktrees
	memory: {kind: "disk", size: "1G"}
}

sandbox: {
	(boiste.claude.#use & {#state: volumes.claude}).out
	(boiste.codex.#use & {#state: volumes.codex}).out

	image: from: mise: {
		shell: "fish"
		// The tools (node, ripgrep, gh, uv) and the aliases are in mise.toml of
		// this repository. Pinned to a commit for a repeatable image.
		tools: {node: "24.11.1"}
		dotfiles: {repository: "https://github.com/yann/dotfiles", ref: "3f2a9c1d5e7b8a6f4c2d1e0b9a8f7e6d5c4b3a21"}
	}
	image: build: allowOutbound: _build

	// 3G or more for the Orca server.
	resources: {cpus: 4, memory: "4G"}

	mounts: {
		"/home/agent/work": volumes.work
		"/home/agent/orca": volumes.orca
	}

	secrets: GH_TOKEN: {
		from: command: "gh auth token"
		sendTo: ["github.com", "api.github.com"]
	}

	// Port 443 only: strict mode stays on.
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
	// The state is one file: two processes must not write it.
	sessions: "shared"
	env: MEMORY_FILE_PATH: "/data/memory.json"
	mounts: "/data": volumes.memory
}

// Daily driver: fish shell, mise tools, dotfiles, Claude Code and Codex, an MCP memory server.

package lb

import (
	"list"
	"la-boiste.dev/boiste"
)

name: "daily"

// --- Volumes -----------------------------------------------------------------

volumes: {
	work:   {kind: "dir"}
	claude: {kind: "dir"}
	codex:  {kind: "dir"}
	memory: {kind: "dir"}
}

// One closed build list for the sandbox and the memory server, so that the
// builder keeps its layer cache. base: the managed image. npm: the harnesses.
// Docker Hub: the pull of node:24-alpine for the memory server.
_build: list.Concat([boiste.mise.base, boiste.mise.tools, boiste.mise.npm, [
	"registry-1.docker.io:443", "auth.docker.io:443",
	"production.cloudfront.docker.com:443",
]])

// --- Sandbox -----------------------------------------------------------------

sandbox: {
	(boiste.claude.#use & {#state: volumes.claude}).out
	(boiste.codex.#use & {#state: volumes.codex}).out

	image: {
		from: mise: {
			shell: "fish"

			// Tools from the mise configuration of the dotfiles: "tools" is an
			// error with "dotfiles". node, ripgrep, gh and uv go in [tools] of
			// that repository's config.toml.
			dotfiles: {repository: "https://github.com/OWNER/dotfiles", ref: "main"}
		}
		build: allowOutbound: _build
	}

	mounts: {
		"/home/agent/work": volumes.work
	}

	// GitHub token: the sandbox holds a placeholder, and msb sends the real
	// value only to the hosts in sendTo.
	secrets: GH_TOKEN: {
		from: file: "~/.config/la-boiste/github-token"
		sendTo: ["github.com", "api.github.com"]
	}

	allowOutbound: list.Concat([
		boiste.claude.outbounds,
		boiste.codex.outbounds,
		(boiste.#OnPort & {#port: 443, #hosts: ["github.com", "api.github.com"]}).out,
	])
}

// --- Toolset: MCP memory server ----------------------------------------------

toolset: mcp: servers: {
	// Its state is one file: two processes must not write it, so one session.
	memory: {
		transport: "stdio"
		image: {
			from: dockerfile: {path: "./memory/Dockerfile", context: "./memory"}
			build: allowOutbound: _build
		}
		sessions: "shared"
		env: MEMORY_FILE_PATH: "/data/memory.json"
		mounts: "/data": volumes.memory
	}
}

// Daily driver: fish, tools from the dotfiles, Claude Code and Codex, a memory
// MCP server, a GitHub token and SSH access for the editor.

package lb

import (
	"list"
	"la-boiste.dev/boiste"
)

name: "daily-driver"

// --- Volumes -----------------------------------------------------------------

volumes: {
	work:  {kind: "dir"} // the code of the projects
	agent: {kind: "dir"} // the sign-in and history of Claude Code and Codex
}

// --- Sandbox -----------------------------------------------------------------

sandbox: {
	// Claude Code and Codex in the managed image, both on one volume.
	(boiste.claude.#use & {#state: volumes.agent}).out
	(boiste.codex.#use & {#state: volumes.agent}).out

	image: {
		from: mise: {
			shell:    "fish"
			packages: ["openssh-keygen"] // the commit signing needs it
			// The tools (node, ripgrep, gh, uv) go in the [tools] of the mise
			// configuration of this repository, not here: "tools" is an error with
			// "dotfiles".
			dotfiles: {repository: "https://github.com/me/dotfiles", ref: "main"}
			git: {
				name:  "Me"
				email: "me@example.org"
				sign: from: file: "~/.ssh/lb_signing.pub"
			}
		}
		build: allowOutbound: list.Concat([
			boiste.mise.base,
			boiste.mise.tools,
			boiste.mise.npm,
		])
	}

	mounts: {
		"/home/agent/work": volumes.work
	}

	// GitHub: the token goes to github.com and api.github.com only (git and gh).
	secrets: GH_TOKEN: {
		from: file: "~/.config/la-boiste/github-token"
		sendTo: ["github.com", "api.github.com"]
	}

	allowOutbound: list.Concat([
		boiste.claude.outbounds,
		boiste.codex.outbounds,
		(boiste.#OnPort & {#port: 443, #hosts: ["github.com", "api.github.com", "registry.npmjs.org"]}).out,
	])
}

// --- Toolset: MCP servers ----------------------------------------------------

toolset: mcp: servers: {
	memory: {
		transport: "stdio"
		image: {
			from: dockerfile: {path: "./memory/Dockerfile", context: "./memory"}
			build: allowOutbound: list.Concat([
				boiste.mise.base,
				boiste.mise.npm,
				["registry-1.docker.io:443", "auth.docker.io:443", "production.cloudfront.docker.com:443"],
			])
		}
		// One file for all sessions: shared, not perClient.
		sessions: "shared"
		env: MEMORY_FILE_PATH: "/data/memory.json"
		// No volume: the memory file is lost when the server's MicroVM is recreated.
	}
}

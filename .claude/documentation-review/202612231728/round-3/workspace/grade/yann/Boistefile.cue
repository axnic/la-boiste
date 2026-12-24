// Daily driver: fish, tools and aliases from your dotfiles (mise), Claude Code,
// Codex, a memory MCP server, a GitHub token and SSH access for your editor.

package lb

import (
	"list"
	"la-boiste.dev/boiste"
)

name: "daily-driver"

// --- Volumes: two, one per agent CLI ------------------------------------------
// The work folder is not a volume: a clone under ~/work is lost on rebuild.
// Clone again from GitHub after a rebuild.

volumes: {
	claude: {kind: "dir"}
	codex:  {kind: "dir"}
}

// --- Build list: one list for the sandbox and the memory server ---------------
// base: the image. tools: the mise tools of your dotfiles (node, ripgrep, gh,
// uv). npm: the agent CLIs and the memory server. Docker Hub: the pull of
// node:24-alpine for the memory server.

_build: list.Concat([boiste.mise.base, boiste.mise.tools, boiste.mise.npm, [
	"registry-1.docker.io:443", "auth.docker.io:443",
	"production.cloudfront.docker.com:443",
]])

// --- Sandbox ------------------------------------------------------------------

sandbox: {
	(boiste.claude.#use & {#state: volumes.claude}).out
	(boiste.codex.#use & {#state: volumes.codex}).out

	image: from: mise: {
		shell: "fish"

		// Tools (node, ripgrep, gh, uv) and aliases come from this repository:
		// its config.toml or mise.toml holds [tools] and [shell_alias].
		// With "dotfiles", "tools" and "aliases" in this file are a schema error.
		dotfiles: {repository: "https://github.com/me/dotfiles", ref: "main"}

		// Placeholder identity: replace it before start. No signing key.
		git: {name: "Your Name", email: "you@example.com"}
	}

	image: build: allowOutbound: _build

	resources: {cpus: 4, memory: "8G"}

	// The GitHub token. The sandbox sees a placeholder; msb sends the real token
	// in HTTP headers to the two hosts in sendTo only.
	secrets: GH_TOKEN: {
		from: file: "~/.config/la-boiste/github-token"
		sendTo: ["github.com", "api.github.com"]
	}

	// HTTPS on port 443 only: strict mode stays on. boiste.github.outbounds is
	// not used: it adds github.com:22, which turns strict mode off.
	allowOutbound: list.Concat([
		boiste.claude.outbounds,
		boiste.codex.outbounds,
		(boiste.#OnPort & {#port: 443, #hosts: [
			"github.com",
			"api.github.com",
			"registry.npmjs.org",  // npm install
			"pypi.org",            // uv pip, pip
			"files.pythonhosted.org",
			"release-assets.githubusercontent.com", // uv python install
		]}).out,
	])
}

// --- Toolset: memory MCP server ----------------------------------------------
// One MicroVM. Its state lives on its own disk, not in a volume: it is lost
// when the server's MicroVM is recreated (rebuild, remove).

toolset: mcp: servers: memory: {
	transport: "stdio"
	image: {
		from: dockerfile: {path: "./memory/Dockerfile", context: "./memory"}
		build: allowOutbound: _build
	}
	// One state file for all clients: two processes must not write it.
	sessions: "shared"
}

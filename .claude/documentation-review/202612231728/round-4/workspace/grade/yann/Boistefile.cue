// daily-driver: fish, your tools and dotfiles, Claude Code and Codex, a memory MCP server.

package lb

import (
	"list"
	"la-boiste.dev/boiste"
)

name: "daily-driver"

// --- Volumes -----------------------------------------------------------------

// Two volumes, as asked: the work folder and the state of the memory server.
// The sign-in of Claude Code and Codex is not in a volume (see the note in the answer).
volumes: {
	work:   {kind: "dir"}
	memory: {kind: "disk", size: "2G"}
}

// One build list for the sandbox and the memory server: a different list
// recreates the builder and loses its layer cache. base, tools and npm: the
// managed image. Docker Hub: the pull of node:24-alpine for the memory server.
_build: list.Concat([
	boiste.mise.base,
	boiste.mise.tools,
	boiste.mise.npm,
	["registry-1.docker.io:443", "auth.docker.io:443", "production.cloudfront.docker.com:443"],
])

// --- Sandbox -----------------------------------------------------------------

sandbox: {
	image: from: mise: {
		shell: "fish"

		// Claude Code and Codex in the managed image, without a volume for their state.
		harness: {claude: true, codex: true}

		// "tools" and "aliases" cannot be set with "dotfiles" (schema error). The
		// tools (node, ripgrep, gh, uv) and any alias go in the mise configuration
		// (config.toml or mise.toml) at the root of this repository.
		dotfiles: {repository: "https://github.com/me/dotfiles", ref: "main"} // replace the URL; pin "ref" to a tag or a commit

		// Commit identity. Replace the placeholders. No signing key in this file.
		git: {name: "Your Name", email: "you@example.com"}
	}

	image: build: allowOutbound: _build

	resources: {cpus: 4, memory: "8G"}

	mounts: {
		"/home/agent/work": volumes.work
	}

	// GitHub token for git over HTTPS and for gh. The value stays on the Host:
	// the sandbox holds a placeholder that only these two hosts receive.
	secrets: GH_TOKEN: {
		from: file: "~/.config/la-boiste/github-token"
		sendTo: ["api.github.com", "github.com"]
	}

	// Port 443 only, so strict mode stays on. Clone and push over HTTPS.
	allowOutbound: list.Concat([
		boiste.claude.outbounds,
		boiste.codex.outbounds,
		(boiste.#OnPort & {#port: 443, #hosts: [
			"github.com",
			"api.github.com",
			"registry.npmjs.org",
			"pypi.org",
			"files.pythonhosted.org",
			"release-assets.githubusercontent.com",
		]}).out,
	])
}

// --- Toolset: memory MCP server ----------------------------------------------

toolset: mcp: servers: memory: {
	transport: "stdio"
	image: {
		from: dockerfile: {path: "./memory/Dockerfile", context: "./memory"}
		build: allowOutbound: _build
	}
	// The state is one file: two processes must not write it. Shared.
	sessions: "shared"
	env: MEMORY_FILE_PATH: "/data/memory.json"
	mounts: "/data": volumes.memory
}

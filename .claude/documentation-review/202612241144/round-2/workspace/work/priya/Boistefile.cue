// Priya's daily driver.

package lb

import (
	"la-boiste.dev/boiste/mise/agentic"
	"la-boiste.dev/boiste/mise/lang"
	"la-boiste.dev/boiste/mise"
	"la-boiste.dev/boiste/mise/scm"
)

name: "daily"

volumes: {
	work: kind:   "dir" // clones and worktrees
	claude: kind: "dir" // one volume for each agent: the library says not to share
	codex: kind:  "dir"
	memory: {kind: "disk", size: "2G"}
}

sandbox: mise.#Sandbox &
	(agentic.claude & {#state: volumes.claude}).#use &
	(agentic.codex & {#state: volumes.codex}).#use &
	scm.github.#use &
	(lang.node & {#version: "24"}).#use &
	(lang.go & {#version: "1.26"}).#use &
{
	#mise: {
		shell: "zsh"
		// GUESS: names of the mise registry, installed from GitHub releases.
		tools: {neovim: "0.11.5", ripgrep: "14.1.1", gh: "2.83.2", chezmoi: "2.68.1"}
		// GUESS: tmux from apk (Wolfi), not from mise.
		packages: {tmux: true}
		git: {name: "Priya Raman", email: "priya@example.org"}
	}

	image: build: allowOutbound: {
		"registry-1.docker.io:443":             true
		"auth.docker.io:443":                   true
		"production.cloudfront.docker.com:443": true
	}

	resources: {cpus: 4, memory: "8G"}
	mounts: "/home/agent/work": volumes.work

	secrets: GH_TOKEN: {
		from: file: "~/.config/la-boiste/github-token"
		sendTo: {"github.com": true, "api.github.com": true}
	}

	// Hosted MCP server of the issue tracker, declared in the agent CLIs.
	allowOutbound: "mcp.tracker.example.com:443": true

	// Dotfiles: chezmoi is not what "dotfiles" reads. GUESS: apply at each start.
	provision: "20-dotfiles": {
		run:      "su agent -c 'chezmoi init --apply https://github.com/priya/dotfiles.git'"
		optional: true
	}
}

toolset: mcp: servers: memory: {
	transport: "stdio"
	image: {
		from: dockerfile: {path: "./memory/Dockerfile", context: "./memory"}
		build: allowOutbound: sandbox.image.build.allowOutbound
	}
	sessions: "shared"
	env: MEMORY_FILE_PATH: "/data/memory.json"
	mounts: "/data": volumes.memory
}

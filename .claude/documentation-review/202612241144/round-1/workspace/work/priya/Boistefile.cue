// Priya's daily driver.
package lb

import (
	"la-boiste.dev/boiste/mise"
	"la-boiste.dev/boiste/mise/agentic"
	"la-boiste.dev/boiste/mise/lang"
	"la-boiste.dev/boiste/mise/scm"
)

name: "daily-driver"

volumes: {
	work: kind: "dir" // clones and worktrees
	claude: kind: "dir" // state of Claude Code
	codex: kind: "dir" // state of Codex: the library says one volume for each harness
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
		tools: {neovim: "0.11.5", tmux: "3.6", ripgrep: "14.1.1", gh: "2.83.0", chezmoi: "2.68.0"}
		packages: libatomic: true // Node.js of mise needs it
		git: {name: "Priya Raman", email: "priya@example.org"}
	}
	image: build: allowOutbound: {
		"registry-1.docker.io:443":             true
		"auth.docker.io:443":                   true
		"production.cloudfront.docker.com:443": true
	}
	resources: {cpus: 6, memory: "8G"}
	mounts: "/home/agent/work": volumes.work
	secrets: GH_TOKEN: {
		from: file: "./gh-token"
		sendTo: {"github.com": true, "api.github.com": true}
	}
	// chezmoi is not supported by "dotfiles": apply it at each start (a guess).
	provision: "50-chezmoi": {
		run:      "su agent -c 'cd && mise exec -- chezmoi init --apply https://github.com/priya/dotfiles.git'"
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

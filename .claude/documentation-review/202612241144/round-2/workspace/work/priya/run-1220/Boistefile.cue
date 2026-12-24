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
	work: kind:   "dir"
	claude: kind: "dir" // one volume for each harness (daily-driver/README.md)
	codex: kind:  "dir"
	memory: {kind: "disk", size: "2G"}
}

sandbox: mise.#Sandbox &
	(agentic.claude & {#state: volumes.claude}).#use &
	(agentic.codex & {#state: volumes.codex}).#use &
	(lang.node & {#version: "24.12.0"}).#use &
	(lang.go & {#version: "1.25.5"}).#use &
	scm.github.#use &
{
	#mise: {
		shell: "zsh"
		// "dotfiles" takes a mise repository, not a chezmoi one. chezmoi is a tool here.
		tools: {
			neovim:  "0.11.5"
			tmux:    "3.6"
			ripgrep: "14.1.1"
			gh:      "2.83.1"
			chezmoi: "2.67.0"
		}
		git: {name: "Priya Raman", email: "priya@example.com"}
	}

	image: build: allowOutbound: {
		"registry-1.docker.io:443":             true
		"auth.docker.io:443":                   true
		"production.cloudfront.docker.com:443": true
	}

	resources: {cpus: 6, memory: "8G"}

	mounts: "/home/agent/work": volumes.work

	// Hosted MCP server of the tracker, declared in the agent CLI (status: not known).
	allowOutbound: "mcp.tracker.example.com:443": true

	secrets: GH_TOKEN: {
		from: file: "./gh-token"
		sendTo: {"github.com": true, "api.github.com": true}
	}

	// Git sends the token over HTTPS (guide: a command by hand after each recreate).
	files: "/home/agent/.config/git/config": content: """
		[credential "https://github.com"]
			helper = "!f() { echo username=priya; echo \\"password=$GH_TOKEN\\"; }; f"

		"""

	// My guess: chezmoi at each start, as agent. No page describes it.
	provision: "50-chezmoi": {
		run:      "su agent -c 'cd /home/agent && chezmoi init --apply https://github.com/priya/dotfiles.git'"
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
	mounts: "/data":       volumes.memory
}

// Priya's daily driver.
package lb

import (
	"la-boiste.dev/boiste/mise/agentic"
	"la-boiste.dev/boiste/mise/lang"
	"la-boiste.dev/boiste/mise"
	"la-boiste.dev/boiste/mise/scm"
)

name: "daily-driver"

volumes: {
	work: kind:   "dir" // clones
	claude: kind: "dir" // one volume for each harness (daily-driver README)
	codex: kind:  "dir"
	memory: {kind: "disk", size: "2G"}
}

sandbox: mise.#Sandbox &
	(agentic.claude & {#state: volumes.claude}).#use &
	(agentic.codex & {#state: volumes.codex, #install: false}).#use &
	scm.github.#use &
	(lang.node & {#version: "24.12.0"}).#use &
	(lang.go & {#version: "1.26.0"}).#use &
{
	#mise: {
		shell: "zsh", harness: codex: npm: ["@openai/codex@0.80.0"]
		tools: {
			neovim:  "0.11.5"
			tmux:    "3.6"
			ripgrep: "15.1.0"
			gh:      "2.83.2"
			chezmoi: "2.68.1"
		}
		git: {name: "Priya", email: "priya@example.org"}
	}

	image: build: allowOutbound: {
		"registry-1.docker.io:443":             true
		"auth.docker.io:443":                   true
		"production.cloudfront.docker.com:443": true
	}

	resources: {cpus: 6, memory: "8G"}

	secrets: GH_TOKEN: {
		from: command:            "gh auth token"
		sendTo: {"api.github.com": true, "github.com": true}
	}

	// chezmoi is not supported by "dotfiles": run it at each start, as agent.
	provision: "50-chezmoi": {
		run:      "su agent -c 'HOME=/home/agent /home/agent/.local/share/mise/shims/chezmoi init --apply https://github.com/priya/dotfiles.git'"
		optional: true
	}

	mounts: "/home/agent/work": volumes.work

	// Hosted MCP server of the issue tracker, declared in the agent CLI (not known).
	allowOutbound: {
		"mcp.linear.app:443":                            true
		"update.code.visualstudio.com:443":              true
		"vscode.download.prss.microsoft.com:443":        true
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

// Daily driver: zsh, mise tools, Claude Code and Codex, GitHub over HTTPS,
// the memory MCP server. Replace the values marked TODO before "start".

package lb

import (
	"la-boiste.dev/boiste"
	"la-boiste.dev/boiste/mise"
	"la-boiste.dev/boiste/mise/agentic"
	"la-boiste.dev/boiste/mise/scm"
)

name: "daily-driver"

// --- Volumes -----------------------------------------------------------------

// Each agent CLI needs its own volume for its sign-in and history.
volumes: {
	claude: kind: "dir"
	codex: kind:  "dir"
}

// --- Sandbox -----------------------------------------------------------------

sandbox: mise.#Sandbox &
	(agentic.claude & {#state: volumes.claude}).#use &
	(agentic.codex & {#state: volumes.codex}).#use &
	scm.github.#use & // HTTPS: github.com:443 and api.github.com:443
{
	// The managed image. Tools come from mise, shell and packages from apk.
	#mise: {
		shell: "zsh"

		tools: {
			neovim:  "latest" // TODO: pin an exact version (only an exact version pins)
			node:    "latest"
			go:      "latest"
			ripgrep: "latest"
			gh:      "latest"
			"github:twpayne/chezmoi": "latest" // the chezmoi binary; see the answer
		}

		// tmux is not a mise tool: it comes from apk.
		packages: {tmux: true}

		// TODO: your name and the email of your commits.
		git: {name: "Your Name", email: "you@example.com"}
	}

	// The image build reaches the Docker Hub hosts for the pull of node:24-alpine
	// (the memory server). Same list as the sandbox: one builder, no recreation.
	image: build: allowOutbound: {
		"registry-1.docker.io:443":             true
		"auth.docker.io:443":                   true
		"production.cloudfront.docker.com:443": true
	}

	resources: {cpus: 4, memory: "8G"}

	// The GitHub token. The sandbox holds a placeholder; msb sends the real value
	// to github.com and api.github.com only. TODO: create the file on the Host,
	// with a fine-grained token (read/write on the repositories you use).
	secrets: GH_TOKEN: {
		from: file: "~/.config/la-boiste/github-token"
		sendTo: {"github.com": true, "api.github.com": true}
	}

	// Hosted issue tracker: NOT declared here. toolset.mcp runs local servers
	// only, and OAuth sign-in is out of scope. Declare it in each agent CLI after
	// start (see the steps in the answer). Its host must then be added here:
	// allowOutbound: {"TODO-tracker-host:443": true}
}

// --- MCP servers -------------------------------------------------------------

toolset: mcp: servers: {
	// Memory server: stdio, one process for all sessions (its state is one file).
	// No volume: its state is lost when the sandbox is recreated. See the answer.
	memory: {
		transport: "stdio"
		image: {
			from: dockerfile: {path: "./memory/Dockerfile", context: "./memory"}
			// Same build list as the sandbox: a different list recreates the builder.
			build: allowOutbound: sandbox.image.build.allowOutbound
		}
		sessions: "shared"
		env: MEMORY_FILE_PATH: "/data/memory.json"
	}
}

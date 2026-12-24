// daily-driver: zsh, tools through mise, Claude Code and Codex, the memory MCP
// server, and a GitHub token. Placeholders to replace before "start": the git
// name and email, the chezmoi repository URL, and the token file.

package lb

import (
	"la-boiste.dev/boiste/mise/agentic"
	"la-boiste.dev/boiste/mise"
	"la-boiste.dev/boiste/mise/lang"
	"la-boiste.dev/boiste/mise/scm"
)

name: "daily-driver"

// Two volumes: one sign-in volume per agent CLI (a harness needs its own).
// The code does not persist across a rebuild: clone it from GitHub.
volumes: {
	claude: kind: "dir"
	codex:  kind: "dir"
}

sandbox: mise.#Sandbox &
	(agentic.claude & {#state: volumes.claude}).#use &
	(agentic.codex & {#state: volumes.codex}).#use &
	scm.github.#use & // HTTPS only: github.com and api.github.com on port 443
	// The package registries of node and go at run time. "#install: false": the
	// tools come from "tools" above, so the products add none.
	(lang.node & {#install: false}).#use &
	(lang.go & {#install: false}).#use &
{
	#mise: {
		shell: "zsh"

		// Exact versions pin the tools; "latest" takes the newest at build time.
		tools: {
			neovim:  "latest"
			tmux:    "latest"
			node:    "latest"
			go:      "latest"
			ripgrep: "latest"
			gh:      "latest"
			chezmoi: "latest"
		}
		packages: {libatomic: true} // a "node" in tools needs it
		// The Go archive is on dl.google.com; "#install: false" leaves it out of the build.
		buildOutbound: {"dl.google.com:443": true}

		// Placeholders: replace before "start".
		git: {name: "Your Name", email: "you@example.com"}
	}

	// Docker Hub: the build of the memory server pulls node:24-alpine.
	image: build: allowOutbound: {
		"registry-1.docker.io:443":             true
		"auth.docker.io:443":                   true
		"production.cloudfront.docker.com:443": true
	}

	// The GitHub token. The sandbox holds a placeholder; msb sends the real
	// value only to the two GitHub hosts.
	secrets: GH_TOKEN: {
		from: file: "~/.config/la-boiste/github-token"
		sendTo: {"github.com": true, "api.github.com": true}
	}

	// The dotfiles: chezmoi clones the public repository over HTTPS at each start.
	// Not known: no run did this. Optional, so a failure is a warning.
	// Placeholder URL: replace it.
	provision: dotfiles: {
		run:      "su -l agent -c 'mise exec -- sh -c \"test -d ~/.local/share/chezmoi || chezmoi init --no-tty https://github.com/YOUR-USER/YOUR-DOTFILES.git; chezmoi update --no-tty\"'"
		optional: true
	}

	resources: {cpus: 4, memory: "8G"} // Go and Node builds
}

toolset: mcp: servers: {
	// Stdio: one process for all the client sessions, state in the process only.
	memory: {
		transport: "stdio"
		image: {
			from: dockerfile: {path: "./memory/Dockerfile", context: "./memory"}
			// The sandbox and the memory server build with one list.
			build: allowOutbound: sandbox.image.build.allowOutbound
		}
		sessions: "shared"
	}
}

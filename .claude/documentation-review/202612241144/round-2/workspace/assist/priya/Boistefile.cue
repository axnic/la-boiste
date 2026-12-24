// Daily driver: zsh, tools from mise, chezmoi dotfiles over HTTPS, Claude Code
// and Codex, the memory MCP server, a GitHub token as a secret.

package lb

import (
	"la-boiste.dev/boiste/mise/agentic"
	"la-boiste.dev/boiste/mise/lang"
	"la-boiste.dev/boiste/mise"
	"la-boiste.dev/boiste/mise/scm"
)

name: "daily-driver"

// --- Placeholders: replace before "start" --------------------------------------

// The public chezmoi repository, over HTTPS. Not given yet.
_dotfiles: "https://github.com/REPLACE-ME/dotfiles.git"

// --- Volumes -----------------------------------------------------------------

// work: the code. claude and codex: the sign-in and history of each agent CLI
// (one volume for each harness). memory: the state of the memory MCP server.
volumes: {
	work: kind:   "dir"
	claude: kind: "dir"
	codex: kind:  "dir"
	memory: {kind: "disk", size: "2G"}
}

// --- Sandbox -----------------------------------------------------------------

sandbox: mise.#Sandbox &

	// Claude Code and Codex, with their hosts open.
	(agentic.claude & {#state: volumes.claude}).#use &
	(agentic.codex & {#state: volumes.codex}).#use &

	// GitHub over HTTPS (github.com and api.github.com, port 443).
	scm.github.#use &

	// Node.js and Go with their package registries. Each product adds its tool.
	lang.node.#use &
	lang.go.#use &
{
	#mise: {
		shell: "zsh"

		// Tools from mise. "latest" pins nothing: give an exact version to pin.
		tools: {
			neovim:  "latest"
			ripgrep: "latest"
			gh:      "latest"
			chezmoi: "latest"
		}

		// tmux is not in the mise tools list here: it comes from the system packages.
		packages: {tmux: true}

		// Placeholders: the name and the email of your commits.
		git: {name: "Your Name", email: "you@example.com"}
	}

	// GitHub token for "gh" and git over HTTPS. The sandbox holds a placeholder.
	// The file must exist before "start".
	secrets: GH_TOKEN: {
		from: file: "~/.config/la-boiste/github-token"
		sendTo: {"github.com": true, "api.github.com": true}
	}

	// Dotfiles: the chezmoi repository is applied at each start, as the user
	// "agent". Optional: a failure is a warning, not an error. Not verified on a
	// MicroVM.
	provision: "chezmoi": {
		run:      "install -d -o agent -g agent /home/agent/.local/share && su -l agent -s /bin/sh -c 'mise exec -- chezmoi init --apply --no-tty \(_dotfiles)'"
		optional: true
	}

	// The build of the memory server pulls node:24-alpine from Docker Hub, so the
	// build list of the sandbox includes these hosts.
	image: build: allowOutbound: {
		"registry-1.docker.io:443":             true
		"auth.docker.io:443":                   true
		"production.cloudfront.docker.com:443": true
	}

	mounts: "/home/agent/work": volumes.work

	resources: {cpus: 4, memory: "8G"}
}

// --- Toolset: MCP servers ----------------------------------------------------

toolset: mcp: servers: {
	// Memory server: stdio, its state in a volume. The build list is the one of
	// the sandbox, so the builder is shared. The image is the Dockerfile of this
	// folder.
	memory: {
		transport: "stdio"
		image: {
			from: dockerfile: {path: "./memory/Dockerfile", context: "./memory"}
			build: allowOutbound: sandbox.image.build.allowOutbound
		}
		// One state file for all sessions.
		sessions: "shared"
		env: MEMORY_FILE_PATH: "/data/memory.json"
		mounts: "/data": volumes.memory
	}
}

// --- Hosted MCP server of the issue tracker: NOT ADDED ------------------------
// Missing: the host of its MCP endpoint. A hosted server is not run by
// "toolset.mcp" (local servers only). Its OAuth sign-in is out of scope. The
// rule would be:
//   sandbox: allowOutbound: {"<tracker-mcp-host>:443": true}
// and "claude mcp add --transport http ..." in the sandbox (not verified).

// Daily driver: a Node project with your own tools, dotfiles and signed commits.

package lb

import (
	"list"
	"la-boiste.dev/boiste"
)

name: "daily"

// --- Volumes -----------------------------------------------------------------

volumes: {
	work:   {kind: "dir"}
	claude: {kind: "dir"}
	codex:  {kind: "dir"}
}

// --- Sandbox: image ----------------------------------------------------------

sandbox: {
	// Sign-in and history of Claude Code survive a rebuild.
	(boiste.#ClaudeCode & {#volume: volumes.claude}).out

	image: from: mise: {
		harness:  ["claude", "codex"]
		shell:    "zsh"
		packages: ["openssh-keygen", "jq", "ripgrep"] // openssh-keygen signs commits

		// A public repository of yours. Its mise configuration (config.toml or
		// mise.toml at its root) brings the tools and the aliases: with
		// "dotfiles", "tools" and "aliases" are an error.
		dotfiles: {repository: "https://github.com/me/dotfiles", ref: "main"}

		// The CLI reads the key once and records it in Boistefile.lock.
		knownHosts: "github.com": "auto"

		// The public key that signs the commits. The private key stays on the Host.
		git: {name: "Me", email: "me@example.org", sign: from: file: "~/.ssh/id_ed25519.pub"}
	}

	// A closed build: this list is the whole list. Each helper is a source.
	image: build: allowOutbound: list.Concat([
		boiste.outbounds.mise.base,
		boiste.outbounds.mise.github,
		boiste.outbounds.mise.npm,
	])

	resources: {cpus: 4, memory: "8G"}

	mounts: {
		"/home/agent/work":   volumes.work
		"/home/agent/.codex": volumes.codex
	}

	// --- Sandbox: network ----------------------------------------------------

	allowOutbound: list.Concat([boiste.outbounds.Anthropic, [
		"api.openai.com",
		"github.com", // all ports: clone and push over SSH
		"registry.npmjs.org",
	]])
}

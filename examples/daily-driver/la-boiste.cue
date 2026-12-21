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
	boiste.#ClaudeCode & {#volume: volumes.claude}

	image: from: mise: {
		harness:  ["claude", "codex"]
		shell:    "zsh"
		tools:    {node: "24", pnpm: "10"}
		packages: ["openssh-keygen", "jq", "ripgrep"] // openssh-keygen signs commits
		aliases: gs: "git status"

		// A public repository of yours. It needs a mise.toml file at its root.
		dotfiles: {repository: "https://github.com/me/dotfiles", ref: "main"}

		// The CLI reads the key once and records it in la-boiste.lock.
		knownHosts: "github.com": "auto"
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

	// --- Sandbox: SSH and Git ------------------------------------------------

	// Replace with your public key. The private key stays on the Host.
	ssh: keys: personal: "ssh-ed25519 AAAA..."
	git: {name: "Me", email: "me@example.org", sign: "personal"}
}

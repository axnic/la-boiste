// Daily driver: a Node project with your own tools, dotfiles and signed commits.

package lb

import (
	"la-boiste.dev/boiste"
	"la-boiste.dev/boiste/agentic"
	"la-boiste.dev/boiste/mise"
)

name: "daily"

// --- Volumes -----------------------------------------------------------------

volumes: {
	work: kind:   "dir"
	claude: kind: "dir"
	codex: kind:  "dir"
}

// --- Sandbox: image ----------------------------------------------------------

sandbox: {
	// Claude Code and Codex in the managed image. Their sign-in and history
	// survive a rebuild, each in its own volume.
	_claude: agentic.claude.#use & {#state: volumes.claude}
	_codex: agentic.codex.#use & {#state: volumes.codex}
	_claude.out
	_codex.out

	// The managed image. The build is closed: the library lists the hosts that
	// the content needs (base: every image, tools: the tools of the dotfiles,
	// npm: the harnesses).
	(mise.#Image & _claude.#mise & _codex.#mise & {
		shell:    "zsh"
		packages: {"openssh-keygen": true, jq: true, ripgrep: true} // openssh-keygen signs commits

		// A public repository of yours. Its mise configuration (config.toml or
		// mise.toml at its root) brings the tools and the aliases: with
		// "dotfiles", "tools" and "aliases" are an error.
		// Pin "ref" to a tag or a commit to make the image repeatable.
		dotfiles: {repository: "https://github.com/me/dotfiles", ref: "main"}

		// The public key that signs the commits. The private key stays on the Host.
		git: {name: "Me", email: "me@example.org", sign: from: file: "~/.ssh/id_ed25519.pub"}
	}).out

	resources: {cpus: 4, memory: "8G"}

	mounts: "/home/agent/work": volumes.work

	// --- Sandbox: network ----------------------------------------------------

	// GitHub on port 443 only: clone and push over HTTPS. SSH to github.com
	// has no rule here: scm.github.outbounds adds port 22, which would turn
	// strict mode off.
	allowOutbound:
		agentic.claude.outbounds &
			agentic.codex.outbounds &
			(boiste.#OnPort & {#port: 443, #hosts: ["github.com", "api.github.com", "registry.npmjs.org"]}).out
}

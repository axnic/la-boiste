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
	// Claude Code and Codex in the managed image. Their sign-in and history
	// survive a rebuild, each in its own volume.
	(boiste.claude.#use & {#state: volumes.claude}).out
	(boiste.codex.#use & {#state: volumes.codex}).out

	image: from: mise: {
		shell:    "zsh"
		packages: ["openssh-keygen", "jq", "ripgrep"] // openssh-keygen signs commits

		// A public repository of yours. Its mise configuration (config.toml or
		// mise.toml at its root) brings the tools and the aliases: with
		// "dotfiles", "tools" and "aliases" are an error.
		// Pin "ref" to a tag or a commit to make the image repeatable.
		dotfiles: {repository: "https://github.com/me/dotfiles", ref: "main"}

		// The public key that signs the commits. The private key stays on the Host.
		git: {name: "Me", email: "me@example.org", sign: from: file: "~/.ssh/lb_signing.pub"} // a new key: see how-to-sign-commits.md#push-the-commit
	}

	// A closed build: this list is the whole list. base: every image. tools:
	// the tools of the dotfiles. npm: the harnesses.
	image: build: allowOutbound: list.Concat([
		boiste.mise.base,
		boiste.mise.tools,
		boiste.mise.npm,
	])

	resources: {cpus: 4, memory: "8G"}

	mounts: {
		"/home/agent/work": volumes.work
	}

	// --- Sandbox: network ----------------------------------------------------

	// GitHub on port 443 only: clone and push over HTTPS. SSH to github.com
	// has no rule here: boiste.github.outbounds adds port 22, which would turn
	// strict mode off.
	allowOutbound: list.Concat([
		boiste.claude.outbounds,
		boiste.codex.outbounds,
		(boiste.#OnPort & {#port: 443, #hosts: ["github.com", "api.github.com", "registry.npmjs.org"]}).out,
	])
}

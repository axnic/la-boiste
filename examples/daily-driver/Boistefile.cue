// Daily driver: a Node project with your own tools, dotfiles and signed commits.

package lb

import (
	"la-boiste.dev/boiste/mise/agentic"
	"la-boiste.dev/boiste/mise/lang"
	"la-boiste.dev/boiste/mise"
	"la-boiste.dev/boiste/mise/scm"
)

name: "daily"

// --- Volumes -----------------------------------------------------------------

volumes: {
	work: {kind: "dir"}
	claude: {kind: "dir"}
	codex: {kind: "dir"}
}

// --- Sandbox: image ----------------------------------------------------------

sandbox:
	mise.#Sandbox &

	// Claude Code and Codex in the managed image, with their hosts open. Their
	// sign-in and history survive a rebuild, each in its own volume.
	(agentic.claude & {#state: volumes.claude}).#use &
	(agentic.codex & {#state: volumes.codex}).#use &

	// GitHub on port 443 only: clone and push over HTTPS. SSH to github.com is
	// "#ssh: true", which turns strict mode off.
	scm.github.#use &

	// pnpm: this opens registry.npmjs.org. "#install: false": the dotfiles bring
	// the tools, so the product adds none.
	(lang.node.pnpm & {#install: false}).#use &
{
	// The managed image. The build is closed: the library lists the hosts that
	// the content needs (base: every image, tools: the tools of the dotfiles,
	// npm: the harnesses).
	#mise: {
		shell:    "zsh" // zsh | bash | fish: the login shell of "la-boiste ssh"
		packages: {"openssh-keygen": true, jq: true, ripgrep: true} // openssh-keygen signs commits

		// A public repository of yours. Its mise configuration (config.toml or
		// mise.toml at its root) brings the tools and the aliases: with
		// "dotfiles", "tools" and "aliases" are an error.
		// Pin "ref" to a tag or a commit to pin the dotfiles. The agent CLIs and the
		// system packages stay unpinned.
		dotfiles: {repository: "https://github.com/me/dotfiles", ref: "main"}

		// The public key that signs the commits. The private key stays on the Host.
		git: {name: "Me", email: "me@example.org", sign: from: file: "~/.ssh/lb_signing.pub"} // a new key: see how-to-sign-commits.md#push-the-commit
	}

	resources: {cpus: 4, memory: "8G"}

	mounts: "/home/agent/work": volumes.work
}

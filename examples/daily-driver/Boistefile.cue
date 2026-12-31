// Daily driver: a Node project with your own tools, dotfiles, two agents and
// signed commits.
//
// Before the first start: set the dotfiles repository (or remove the line), your
// name and your email. Make the signing key and give it to the SSH agent of the Host:
//   ssh-keygen -t ed25519 -f ~/.ssh/lb_signing
//   ssh-add ~/.ssh/lb_signing
//
// "la-boiste ssh" opens the login shell. "la-boiste ssh -- <cmd>" has no alias
// and no SSH_AUTH_SOCK: use "la-boiste ssh -- zsh -lic '<command line>'".
// A new commit in the dotfiles repository needs "la-boiste rebuild".
// A credential helper in ~/.gitconfig is not in a volume: set it in "env".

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
	// sign-in and history survive a rebuild. Give each agent its own volume: two
	// agents on one volume write in one folder.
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
		// The image build fetches it into ~/.config/mise and runs "mise dotfiles
		// apply". An https URL gets ".git". "ref" is "main" when not set: set it
		// for a "master" branch, or to a tag or a commit to pin the dotfiles. The
		// agent CLIs and the system packages stay unpinned.
		//
		// A chezmoi or stow repository: no "dotfiles". Install the tool and run it
		// as "agent" at each start:
		//   #mise: tools: chezmoi: "latest"
		//   provision: chezmoi: {run: "su - agent -c 'chezmoi init --apply https://github.com/me/dotfiles'", optional: true}
		dotfiles: {repository: "https://github.com/me/dotfiles", ref: "main"}

		// The public key that signs the commits. The private key stays on the Host.
		git: {name: "Me", email: "me@example.org", sign: from: file: "~/.ssh/lb_signing.pub"} // see docs/tutorials/sign-commits.md
	}

	resources: {cpus: 4, memory: "8G"}

	mounts: "/home/agent/work": volumes.work
}

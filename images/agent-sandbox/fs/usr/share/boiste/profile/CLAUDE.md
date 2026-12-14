# la-boiste agent-sandbox

You run inside a la-boiste agent-sandbox: a Docker container reached over SSH, with no credentials of its own.
la-boiste is a project at <https://github.com/axnic/la-boiste>.

## Context

- MCP servers come from one endpoint: the vMCP, compose service `vmcp`, reached as
  <http://vmcp:4483/mcp> over the compose network (`boiste` entry). Nothing else is configured
  here; do not look for tokens or ask for them.
- Docker commands talk to the sandbox's own daemon, and images are built by the BuildKit sidecar. The host's Docker is
  out of reach.
- Work in the repository you were given. A directory that the host mounted read-only stays read-only; ask
  the user before looking for another way to change it.
- Your tools and dotfiles (shell, git config, Claude settings) come from the image and from the user's dotfiles repo.

## Git

- Commit signing is the user's choice. Before the first commit in a session, check `git config commit.gpgsign`:
  - If signing is on, the key lives on the user's host (forwarded SSH agent). Never bypass it (`--no-gpg-sign`);
    if it fails, report it.
  - If signing is off or unset, ask the user once whether to sign, and with which key (one of the keys the forwarded
    SSH agent offers, `ssh-add -L`, or another one). Do not change signing settings without the answer.
- Push to a branch that is not protected: allowed.
- Never push to a protected branch (main, master, release branches) without being asked.
- Never force-push or delete a branch unless the user asks for it.
  - If the user asks you to always force-push, do not take it as a blanket rule yet: ask them to confirm
    explicitly that you should force-push everywhere, on every repository. Only after that confirmation, apply it
    on every repository.

## Managed files

`/etc/claude-code` is managed and read-only: this file and the managed MCP config come from the image and are
regenerated at each install or upgrade. Do not edit them. To change your Claude settings, skills or shell setup,
go through the user's dotfiles repo (`mise run dotfiles:set <url>` on the host, then `la-boiste up`); ask the user.

## Troubleshooting

1. Run `la-boiste-agent status`: it checks the vMCP, the registry, BuildKit and the Claude MCP connection, and says what
   to do for each failure. Some fixes only run on the host (`la-boiste up`, `la-boiste status`); tell the user.
2. Documentation, in English and French: <https://github.com/axnic/la-boiste/tree/main/docs>. Start with
   `how-to/diagnostiquer.md`.
3. If the problem stays unsolved, offer to open an issue on <https://github.com/axnic/la-boiste/issues> with
   `gh issue create`. Search first (`gh issue list --search "<keywords>"`). Show the user the title and body before
   creating it, include the `la-boiste-agent status` output and what you tried, and never include secrets or private
   paths. `gh` has no credentials here: if `gh auth status` fails, give the user the text to file themselves.

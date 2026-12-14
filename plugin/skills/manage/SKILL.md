---
name: manage
description: Operate an installed la-boiste from Claude: status and troubleshooting, MCP servers, registries, dotfiles, git setup, updates, stop and uninstall, and filing an issue. Use when the user wants to add or remove an MCP server or a registry, change the dotfiles, update, restart, reset or uninstall la-boiste, fix something that is red in its status, or asks anything about its state.
---

# Manage la-boiste

la-boiste is a Docker sandbox where a coding agent works. You operate it from the host, in the clone of the repository
(`.mise.toml` and `compose.yaml` at the root). Not installed yet (no state directory, no `bin/la-boiste`)? Use `la-boiste:install`.

**Tone.** Reply in the user's language, in a warm and clear register, like a colleague who explains well: complete sentences,
no slang, even if the user writes casually. Mirror their `tu` or `vous` (and the equivalent in other languages). Say what you are about to do, and what happened.
Long tasks (`upgrade`, `dotfiles:set`, image builds) can pass the 10-minute limit of a foreground command: run them in the background and read their output when they end.

The host CLI is `bin/la-boiste`; `mise tasks` lists the tasks. The how-to pages are in `docs/fr/how-to/` and `docs/en/how-to/` (file
names are French in both trees), the reference in `reference/`. Read the matching page before an unfamiliar operation: the docs can
lag behind the code (`mettre-a-jour.md` still omits `upgrade:force`), and `.mise/tasks/` is the truth when they disagree.

## Rules that keep the user safe

- Start with `bin/la-boiste status` to know the state, unless the request is plain configuration.
- Ask before anything that cuts sessions or deletes data (`--force`, `upgrade:force`, `runtimes:clean`, `down`, `uninstall`),
  and say what will be lost. A clear acceptance already given in the user's message counts: do not ask twice.
- Claude's shell has no stdin, so a command that prompts (`uninstall` asks for `yes`; `registry token` reads a token) cannot
  run through you, and the `!` prefix does not help either. Give the exact command and ask the user to run it in a terminal of
  their own, then check the result yourself with read-only commands. Never answer a prompt for them.
- Secrets: never ask for one in the chat, never print one, never put one on a command line. Do not echo `.env` values.
- `.env` is mode 600 and holds local settings. Change it only through the tasks below, or with the exact key the docs name.

## Status and troubleshooting

- `bin/la-boiste status`: one line per check, `✗` is KO (exit code 1). Each line is explained in `docs/fr/how-to/diagnostiquer.md`.
- Inside the sandbox, without an interactive session: `ssh la-boiste 'la-boiste-agent status'`, then `cat` the report it leaves in the sandbox's `/tmp`, if any.
- Logs: `~/.local/state/boiste/supervisor.log`, `docker compose logs <service>` (agent-sandbox, vmcp, registry, buildkit, guard, docker).
- `mcp <name> failing backend`: that MCP server does not run on the host. la-boiste never starts it.
- Right after a change, a backend can show KO for a moment, or until the last SSH session closes (see below). Read the status again later.
- Port 2222 taken: set `BOISTE_SSH_PORT`, then `bin/la-boiste up`.

### Unsolved problem

After one real fix attempt, offer to file an issue on `axnic/la-boiste`. Search first (`gh issue list --repo axnic/la-boiste --search "<keywords>"`).
Show the user the title and body before `gh issue create`; include `bin/la-boiste status`, the relevant log lines and what was tried; leave
out tokens, `.env` values and private paths. If `gh auth status` fails, give the user the text to post themselves.

## MCP servers

Servers run on the host (or anywhere reachable); the vMCP links them and the sandbox sees one endpoint. The vMCP has no authentication:
the agent gets every right the MCP server grants. Say it once, plainly, when you link one.

- `bin/la-boiste mcp list`: entries and their state.
- `bin/la-boiste mcp add <name> <url>`: the name is lowercase letters, digits and `-`. The URL is the one the vMCP sees: for a host service
  on `127.0.0.1:<port>`, `http://host.docker.internal:<port>/mcp`. The server must listen on `127.0.0.1`, not `0.0.0.0`
  (`lsof -nP -iTCP:<port> -sTCP:LISTEN` shows which). Details: `docs/fr/how-to/mcp.md`.
- `bin/la-boiste mcp remove <name>`.
- The vMCP is recreated at once without SSH session, otherwise when the last one closes (open MCP connections are cut then).
  Tell the user, and check `bin/la-boiste status` afterwards.

## Registries

- `bin/la-boiste registry list` and `status` (never show a token).
- `bin/la-boiste registry add <spec> [--creds gcr|gh|static]`: `gcr` for GCR and Artifact Registry, `gh` for ghcr.io (uses `gh auth token`),
  `static` for a PAT. Without `--creds` a host is anonymous, except GCR hosts which default to `gcr`: for a private ghcr.io image,
  forgetting `--creds gh` fails silently later. For ghcr.io with `gh auth status` green, take `--creds gh` as the default and say so;
  ask only if the user hints at a narrower scope or a public image. After `add`, run `bin/la-boiste registry refresh <host>` to get the token now.
- A `gh` token carries the rights of the whole GitHub account and is not renewed by itself (`registry refresh` again when it expires);
  mention the narrower alternative, a fine-grained PAT with `--creds static`, which the user types in their own terminal.
- Like the vMCP, the registry and BuildKit services are recreated when the last SSH session closes.
- In the sandbox, images are pulled as `registry:5000/<host>/<path>` (or `FROM <host>/<path>` through BuildKit); nothing can be pushed there.
- `registry remove <spec>`. Details: `docs/fr/how-to/registry.md`.

## Dotfiles of the sandbox

A repo in mise format (`mise.toml` with `[dotfiles]` and `[tools]`), imported into the sandbox image at build time.

- Set or change: `mise run dotfiles:set <url>`; remove: `mise run dotfiles:unset`. Both rebuild the image. Then `bin/la-boiste up` applies it;
  with sessions open it is refused, and `bin/la-boiste up --force` cuts them (ask first).
- Private repo: SSH URL, host in `GIT_KNOWN_HOSTS` (verify the host key fingerprint against the host's official page first), key in the SSH agent.
- To add a file or a tool, edit the dotfiles repo (not this one), commit, push, then run `dotfiles:set` again to re-import.
- Details: `docs/fr/how-to/dotfiles.md`.

## Git and SSH

- la-boiste does not configure git: the user's dotfiles do, or you set it inside the sandbox over SSH, e.g.
  `ssh la-boiste 'git config --global user.name "<name>" && git config --global user.email "<email>"'` (kept in the `git-config` volume).
  Commit signing is the user's choice; configure it only on request.
- `mise run ssh:config` rewrites the `la-boiste` ssh block; `mise run ssh:certificate:renew` renews the certificate (it lasts 365 days).
- Details: `docs/fr/how-to/identite-git.md` and `certificat-ssh.md`.

## Update

1. `git fetch` then `git status -sb`: is the clone behind `origin/main`? `mise run upgrade` never pulls. With a dirty working tree, do not
   stash or reset: use `git pull --ff-only`, and if it refuses, tell the user.
2. `mise run upgrade` rebuilds the binaries and images, restarts the sandbox, and recreates the runtimes volume. With sessions open it
   refuses; `mise run upgrade:force` cuts them (ask unless already accepted). Passing `--force` to `upgrade` does nothing.
3. The recreated runtimes volume drops what the agent installed by hand outside the image: say so.
4. The supervisor keeps the old binary in memory: `bin/la-boiste down`, then `bin/la-boiste up` (or `ssh la-boiste`) so it runs the new one.
5. `bin/la-boiste status` to confirm.

## Stop, reset, uninstall

- `bin/la-boiste down` stops everything and keeps the volumes. `mise run runtimes:clean` only recreates the runtimes volume (cuts sessions).
- Run `bin/la-boiste down` first: `uninstall` does not stop the host supervisor, which would keep running with its state directory gone.
- `mise run uninstall` removes the containers, local images, **all volumes**, `~/.local/state/boiste`, `~/.config/boiste` and the
  ssh block. The volumes hold the user's work: `agent-work` (the agent's repos and worktrees), `claude-home` (Claude login and
  history), `git-config`, the runtimes, the host key and the zot and BuildKit caches. Nothing is backed up.
  The repo, `.env` (so the dotfiles setting), the `Include` line of `~/.ssh/config`, the binaries in `bin/` and
  any custom `BOISTE_*` directories stay.
- "Remove everything" is ambiguous: ask what they mean (full uninstall, or only a light clean with `runtimes:clean`) and whether
  the sandbox holds unpushed work (`ssh la-boiste`, then `git status` in the repos under `~/work`). Then give the command `mise run uninstall`, ask them to run it in their own terminal and type
  `yes` there, and verify afterwards with read-only commands (`docker volume ls --filter name=boiste_`, `docker ps -a --filter name=la-boiste`, `ls` of the two
  directories and of `~/.ssh/config.d/la-boiste`), then say what is left and how to remove it by hand if they want (the repo, `.env`, `bin/`).

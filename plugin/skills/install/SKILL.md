---
name: install
description: Install la-boiste on this machine, step by step: check the prerequisites, ask the few questions it needs (git setup, SSH port, dotfiles, MCP servers, registries), run the install, start the sandbox and verify it. Use when the user asks to install or set up la-boiste, wants to get started with it, or runs /la-boiste:install.
---

# Install la-boiste

la-boiste is a Docker sandbox where a coding agent works, reached over SSH, with no credentials of its own. You are in
a clone of its repository (check: `.mise.toml` and `compose.yaml` at the root; if not, ask where the clone is). Your job
is to take a newcomer from the clone to a first working session, and to leave them knowing what was done.

**Tone.** Reply in the user's language, in a warm and clear register, like a colleague who explains well: complete
sentences, no slang, no jargon left unexplained. Mirror their `tu` or `vous` (and the equivalent in other languages). Say what you are about to do before a long step, and what happened after.

The docs are in `docs/en/` and `docs/fr/` (the file names are French in both trees, and some English pages may still be in French; start with
`tutorial/premier-demarrage.md`). Cite the tree that matches the user's language. The tutorial is written for macOS; Linux is unverified, so say so if you are on Linux.

## 1. Look before you act

Run these read-only checks and report anything missing, with the fix. Install no system software without asking.

- `mise --version`. The tasks below fail if the repo is not trusted: run `mise trust` if they complain.
- `docker info` and `docker compose version`: Docker must answer (OrbStack, Docker Desktop...).
- `ssh-add -L` lists at least one key: the sandbox pushes through the host's SSH agent and holds no private key. With no key,
  explain it and continue only if the user accepts a sandbox that cannot push.
- Already installed? Look at the state directory, `${BOISTE_STATE:-${XDG_STATE_HOME:-$HOME/.local/state}/boiste}`. If it exists,
  stop and use the `la-boiste:manage` skill. Do not use `bin/la-boiste` for this: it may exist from an earlier build, or not at all.
- A `.env` at the repo root on a "fresh" clone: read its keys only (never echo values). the install keeps the lines it does not own, so reusing it is
  safe; mention it, and ask only if it holds `DOTFILES_REPO` or `GIT_KNOWN_HOSTS` you did not expect.

## 2. Ask, in one go

Use AskUserQuestion with at most four questions (the tool's practical limit), defaults taken from the machine:

1. **Git in the sandbox.** la-boiste does not configure git itself: it is set either by the user's dotfiles or directly inside the sandbox over
   SSH, which you can do. Offer: set name and email now over SSH (recommended, defaults from the host's `git config user.name` / `user.email`),
   let the dotfiles handle it, or later.
2. **SSH port** of the sandbox: 2222 on 127.0.0.1 if `lsof -nP -iTCP:2222 -sTCP:LISTEN` shows it free, otherwise propose another.
3. **Dotfiles repo** for the sandbox (optional; mise format, `mise.toml` with `[dotfiles]` and `[tools]`): none, or a URL.
4. **Optional parts**, multi-select: MCP servers, registries. Ask the details (name and URL; host and credential type) only for
   those chosen, in a second round.

Never ask the user to paste a token, a password or a key in the chat: those go through their own terminal (section 4).

## 3. Install

Tell the user first that the install also edits `~/.ssh/config` (it adds an `Include config.d/*` line and writes `~/.ssh/config.d/la-boiste`).

```sh
mise install
[BOISTE_SSH_PORT=<port>] mise run install
```

`mise install` first, because the tasks use the pinned tools (go, step...). The install builds the binaries, creates the state
directories, the gRPC and SSH CAs and the SSH certificate, writes the ssh block, then builds the images. That takes several minutes
and can pass the 10-minute limit of a foreground command: run it in the background, tell the user it will take a while, and read its output when it ends. On failure read the
output, fix the cause once, and retry; if the second try fails too, follow "Unsolved problem" in the `la-boiste:manage` skill.

A non-default port goes in `BOISTE_SSH_PORT` on that same command (`ssh:config` reads it while writing the ssh block), and on every later
`la-boiste` command: see `docs/fr/reference/variables-d-environnement.md` for where each reader looks, and tell the user to keep it in their shell profile.

## 4. Optional parts, before the first start

- Dotfiles: `mise run dotfiles:set <url>` (it rebuilds the image). A private repo needs an SSH URL, the host in `GIT_KNOWN_HOSTS`
  of `.env`, and its key loaded in the SSH agent. For GitHub, take the key from `gh api meta -q '.ssh_keys[]'` and compare its
  fingerprint (`ssh-keygen -lf -`) with the one GitHub publishes before writing `GIT_KNOWN_HOSTS="github.com <key>"`.
- MCP servers: `bin/la-boiste mcp add <name> <url>` for each. Their servers must already run on the host; the URL is the one the vMCP sees
  (`http://host.docker.internal:<port>/mcp` for a host service). The images exist already, `mcp add` validates against them.
- Registries: `bin/la-boiste registry add <spec> [--creds gcr|gh|static]`. For a static PAT the user runs
  `bin/la-boiste registry token <host>` **in a separate terminal of their own** (it reads the token on stdin, which Claude's shell cannot
  provide), so the token never passes through you.

## 5. Start and verify

```sh
bin/la-boiste up
bin/la-boiste status
```

Then git, if the user chose to set it now (the config lives in the sandbox's `git-config` volume and survives recreations):

```sh
ssh la-boiste 'git config --global user.name "<name>" && git config --global user.email "<email>"'
```

Commit signing is the user's choice and not set by la-boiste: configure it (`gpg.format ssh`, `user.signingkey`, `commit.gpgsign`) only if they ask.

A line starting with `✗` is KO: explain it with `docs/fr/how-to/diagnostiquer.md`. Two lines are normal: `– vmcp no MCP linked`
when no server is linked, and an MCP server `failing backend`, which means that server is not running on the host (la-boiste never
starts it). Then check from inside the sandbox, which you can do since it is a plain command over SSH: `ssh la-boiste 'la-boiste-agent status'`, and `cat` the
report the status leaves in the sandbox's `/tmp` if there is one (`ssh la-boiste 'ls -t /tmp'`). Show the user what it says. You cannot hold an
interactive session, so invite them to open one themselves with `ssh la-boiste` afterwards.

## 6. Wrap up

Finish with a short, human summary, not a bare list:

- what was installed and where (binaries, state and config directories, ssh block, images) and the choices made;
- how to use it: `ssh la-boiste` starts the stack when needed, and the sandbox stops by itself after 30 minutes without a session
  (`docs/fr/how-to/delai-d-inactivite.md`);
- a security reminder: while a session is open, the agent can ask the host's SSH agent for signatures, so keep per-signature
  confirmation enabled in that agent;
- that `/la-boiste:manage` handles everything afterwards (MCP servers, registries, dotfiles, updates, troubleshooting).

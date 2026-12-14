# Configure git in the agent-sandbox

This page explains how to set up git (commit author, aliases, etc.) in the agent-sandbox, and where its configuration lives.

la-boiste no longer configures git: it sets no identity, no key and no signing. The agent-sandbox holds no private key. The push goes through the host's SSH agent, forwarded by the SSH connection.

Related pages: [apply a dotfiles repository](dotfiles.md), [the agent-sandbox](../explanation/lieux/agent-sandbox.md), [the compose file](../reference/compose.md).

## Before you start

- An SSH agent runs on the host with your key loaded: `ssh-add -L`.
- For the dotfiles way: a dotfiles repository in mise format, see [Apply a dotfiles repository](dotfiles.md).

## Way 1: through your dotfiles

Put your git config in your dotfiles repository (for example a `.gitconfig`), then record the repository:

```sh
mise run dotfiles:set <url>
bin/la-boiste up
```

The repository is imported when the image is built. Details are in [Apply a dotfiles repository](dotfiles.md).

## Way 2: directly in the agent-sandbox

```sh
ssh la-boiste 'git config --global user.name "Ana" && git config --global user.email "ana@example.org"'
```

## Where the git config lives

The git config of the agent-sandbox lives in the `git-config` volume, mounted on `~/.config/git`. It survives the recreations of the agent-sandbox (`la-boiste up`, updates, `docker compose up --force-recreate`). What you set with `git config --global` stays.

## If the identity is missing

While `user.name` or `user.email` is not set, the last line of the login banner (`▲ git`) says so. Commits made without an identity have no author.

## Check

```sh
ssh la-boiste 'git config --global user.name && git config --global user.email'
```

The check of the loaded key stays on the host: `ssh-add -L` must print at least one key.

## Caution

If your dotfiles deploy `~/.gitconfig`, `git config --global` writes to that file and not to the `git-config` volume: settings made inside the agent-sandbox are then lost when it is recreated. When you use dotfiles, put all your git config in them and do not use way 2.

While an SSH session is open, any process of the agent-sandbox can ask your SSH agent for a signature. Keep the confirmation of each signature enabled in your agent.

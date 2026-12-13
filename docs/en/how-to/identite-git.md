# Set the git identity of the agent-sandbox

This page explains how to set the author of the commits made in the agent-sandbox, and where its git configuration lives.

The agent-sandbox holds no private key. The push goes through the host's SSH agent, forwarded by the SSH connection. boiste configures no signing key.

Related pages: [mise tasks](../reference/taches-mise.md), [the agent-sandbox](../explanation/lieux/agent-sandbox.md), [the compose file](../reference/compose.md).

## Before you start

- An SSH agent runs on the host with your key loaded: `ssh-add -L`.
- You are in the boiste repository.

## Seeds at installation

```sh
mise run git:identity
```

On a terminal, the task asks two questions:

| Question | `.env` variable    | Default                 |
| -------- | ------------------ | ----------------------- |
| Name     | `GIT_USER_NAME`    | `git config user.name`  |
| Email    | `GIT_USER_EMAIL`   | `git config user.email` |

Outside a terminal, the task reads the same variables from the environment. An empty value is not written. A quote in a value is refused.

These values are **seeds**. They are used only at the first start, while the agent-sandbox's git config has no value.

## The git config of the agent-sandbox

The git config lives in the `git-config` volume, mounted on `~/.config/git`. It survives the recreations of the agent-sandbox (`boiste up`, updates, `docker compose up --force-recreate`).

Set your identity in the agent-sandbox:

```sh
git config --global user.name "Ana"
git config --global user.email "ana@example.org"
```

What you set with `git config` stays. The seeds of `.env` never replace a value already set.

## If the identity is missing

While `user.name` or `user.email` is not set, the last line of the login banner (`▲ git`) says so. Commits made without an identity have no author.

## Check

In the agent-sandbox:

```sh
git config --global user.name
git config --global user.email
```

The check of the loaded key stays on the host: `ssh-add -L` must print at least one key.

## Caution

While an SSH session is open, any process of the agent-sandbox can ask your SSH agent for a signature. Keep the confirmation of each signature enabled in your agent.

# Set the git identity of the agent-sandbox

This page explains how to choose the author and the signing key of the commits made in the agent-sandbox.

The agent-sandbox contains no private key. Signing and pushing go through the host SSH agent, forwarded by the SSH connection.

Related pages: [the mise tasks](../reference/taches-mise.md), [the agent-sandbox](../explanation/lieux/agent-sandbox.md), [the compose file](../reference/compose.md).

## Before you start

- An SSH agent runs on the host with your key loaded: `ssh-add -L`.
- You are in the *boiste* repository.

## Write the identity

```sh
mise run git:identity
```

On a terminal, the task asks four questions:

| Question       | `.env` variable   | Default                                    |
| -------------- | ----------------- | ------------------------------------------ |
| Name           | `GIT_USER_NAME`   | `git config user.name`                     |
| Email          | `GIT_USER_EMAIL`  | `git config user.email`                    |
| Signing key    | `GIT_SIGNING_KEY` | public key of `git config user.signingkey` |
| `git push` key | `GIT_PUSH_KEY`    | empty: the keys of the forwarded SSH agent |

Outside a terminal, the task reads the same variables from the environment. An empty value is not written. A quote in a value is refused.

The keys are public keys. The private key stays in the host SSH agent. The task never reads a private key path.

## GPG signing

GPG signing is not supported natively. It is heavy to manage: the private key would have to enter the agent-sandbox. It can be done through the [dotfiles](dotfiles.md).

## Apply

```sh
boiste up
```

At startup, the agent-sandbox entrypoint rewrites `~/.config/git/config` from these variables.

- Without `GIT_SIGNING_KEY`, commits are not signed.
- With `GIT_SIGNING_KEY`, commits and tags are signed in SSH format.
- With a `GIT_PUSH_KEY` different from the signing key, `git push` uses only this key.

## Check

In the agent-sandbox:

```sh
git config user.name
git config user.signingkey
```

The check of the loaded key stays on the host: `ssh-add -L` must print at least one key.

## Warning

As long as an SSH session is open, any process in the agent-sandbox can ask your SSH agent for a signature. Keep the confirmation of each signature enabled in your agent.

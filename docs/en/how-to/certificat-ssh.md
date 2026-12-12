# Renew the SSH certificate

This page explains how to renew the certificate that connects you to the agent-sandbox.

The agent-sandbox accepts no ordinary key. Its sshd trusts a single authority: the host SSH CA. Your certificate is signed by it, for 365 days, with the name `agent`.

Related pages: [the state files](../reference/fichiers-d-etat.md), [the mise tasks](../reference/taches-mise.md), [the agent-sandbox](../explanation/lieux/agent-sandbox.md).

## When to renew

`boiste ssh` checks the certificate on every connection. It never signs it. It refuses the connection in three cases:

| Case                          | Message                                                           |
| ----------------------------- | ----------------------------------------------------------------- |
| Certificate missing           | `SSH certificate missing: run mise run ssh:certificate:renew`      |
| Certificate expired           | `SSH certificate expired on <date>: ...`                           |
| Less than 30 days of validity | `SSH certificate valid until <date>, less than 30 days: ...` |

## Renew

From the repository:

```sh
mise run ssh:certificate:renew
```

The task:

1. creates the SSH CA if it is missing;
2. creates the user key if it is missing;
3. signs a new 365-day certificate, only if it is missing or has less than 30 days left;
4. otherwise, prints `SSH certificate still valid until <date>: nothing to do`.

The certificate allows: a terminal, SSH agent forwarding and port forwarding. Nothing else.

## Where the files are

In `~/.local/state/boiste`:

| File                  | Role                                                 |
| --------------------- | ---------------------------------------------------- |
| `secrets/ssh-ca`      | Private key of the CA. It never leaves the host.     |
| `ssh/ca.pub`          | Public half of the CA. Mounted in the agent-sandbox. |
| `ssh/boiste`          | Your private key.                                    |
| `ssh/boiste-cert.pub` | Your certificate.                                    |

## If you lose the CA

No command regenerates an existing CA. To start from scratch, delete `secrets/ssh-ca`, `ssh/ca.pub`, `ssh/boiste` and `ssh/boiste-cert.pub`, then run `mise run install` and `boiste up`.

# About the agent-sandbox CLI

The agent-sandbox CLI is the `la-boiste-agent` binary, which runs in the agent-sandbox. This page explains what it does and why it is limited. The commands are in the [reference](../../reference/cli-agent-sandbox.md).

## What it is

A binary distinct from `la-boiste`: `la-boiste-agent` (`cmd/la-boiste-agent`). It is built in a stage of `images/agent-sandbox/Dockerfile`, then copied to `/usr/local/bin/la-boiste-agent`.

The repository is not mounted in the agent-sandbox. Four elements come from the host, all read-only: `ca.crt` (gRPC CA certificate), `ca.key` (CA key, readable by root only, then copied for the `la-boiste-agent` user), `ssh/ca.pub` (public half of the SSH CA) and the `share/` folder (contains `status`, which the agent-sandbox does not read).

It contains `status` and `motd`, and the hidden command `_ serve`, which the image starts itself. A host command is unknown there (code 2).

## Two roles

### Telling where things stand

`motd` and `status` ask the `la-boiste-agent` server for the checks it runs from the inside. The call is gRPC over mTLS on `127.0.0.1:4484`.

The checks: the vMCP and the tools exposed per backend, the registry, BuildKit, the Claude login.

- `status` prints one line per check and exits with code 1 if a check is KO.
- `motd` is the login banner. It adds the user name, the disk usage of `~/work`, the number of repositories and the load. It always exits with code 0, even with no reachable server. A banner must never prevent a login.

This view from the inside complements `la-boiste status`, which does not see what the agent-sandbox sees.

### Serving the agent

`la-boiste-agent _ serve` is the agent's gRPC server. The entrypoint starts it next to sshd, under the `la-boiste-agent` system user, never root.

The server:

- issues its certificate (`la-boiste-agent`) and the CLI's (`boiste-agent-cli`) from the gRPC CA;
- renews them every 4 hours;
- writes the CLI certificate to `/run/boiste-cli`, for the `agent` user;
- listens on `:4484` (published by `guard` on the host loopback);
- serves `Status.Get` over mTLS (TLS 1.3 at least).

It only accepts callers whose certificate name is `boiste-supervisor` or `boiste-agent-cli`. A method missing from its list is refused.

The server refuses to start without the CA. It never listens without TLS.

## The managed Claude profile

The Claude profile is not set by a command. It is written in the image, under `/etc/claude-code`, at build time. It is read-only for the agent. It is a policy, not a preference.

- `managed-mcp.json` only declares the vMCP. It is the only MCP server the coding agent sees.
- `CLAUDE.md` gives instructions to the agent.

## What it does not do, and why

- It fixes nothing and neither starts nor stops any service. It has no access to Docker.
- It contains no registry or forge credentials.
- The CLI only holds a read certificate. It signs nothing.
- It has no access to the host. The supervisor calls it. It never calls the supervisor.

These limits make it possible to let a coding agent run `la-boiste-agent status`.

## What it sees

- the agent-sandbox files;
- `/etc/boiste/pki/ca.crt`, the CA certificate, without its key;
- the vMCP, `registry`, `buildkit`.

Only `_ serve`, under its dedicated user, reads the gRPC CA key. It is a copy, made by the entrypoint from `/etc/boiste/private/ca.key`. This folder is 0700 for root: the agent can neither list nor open it. The SSH CA key is never in the agent-sandbox.

## Going further

- [About the two CLIs](cli.md)
- [About the user CLI](cli-utilisateur.md)
- [About the agent-sandbox](agent-sandbox.md)
- [About the supervisor](../composants/superviseur.md): it probes `la-boiste-agent` at every round
- Reference: [agent-sandbox CLI](../../reference/cli-agent-sandbox.md), [status](../../reference/statut.md)
- Guide: [Diagnose](../../how-to/diagnostiquer.md)

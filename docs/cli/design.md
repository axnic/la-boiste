---
titre: About the design of the CLI
statut: draft
date: 2026-12-20
auteur: Alexandre
---

# About the design of the CLI

This document explains why the CLI works as it does. The terms are in the [Glossary](../glossary.md). The commands are in [CLI commands](commands.md). The Host facts are in [CLI and the Host](host-integration.md).

The CLI is the part of la boiste that the user touches. It has one job: it makes the environment match the configuration, and it never reaches outside its own area.

## The CLI writes in one directory

The CLI writes only in the state directory of the environment. It never edits `~/.ssh`. It writes no `launchd` or `systemd` file.

The reason is trust. A tool that edits `~/.ssh/config` can break the SSH access of the user to every other machine. A tool that installs a system service stays on the Host after the user stops using it. With one directory, the user can read everything that the CLI did.

This rule covers the CLI only. msb keeps its own state under `~/.microsandbox`: images, volumes, snapshots and the builder disk. A full cleanup of the Host also needs msb. See [CLI and the Host](host-integration.md#files-of-msb).

The cost: the SSH client does not know the sandbox by default. The user, or the ADE, must use the `ssh_config` of the state directory. If a client uses another configuration, it cannot find the sandbox.

## One path for every SSH client

The `ssh_config` of the state directory sets a `ProxyCommand`. The command is `la-boiste connect`. The ADE, the `la-boiste ssh` command and a plain `ssh` use the same path.

The sandbox has no network route to the Host, and the CLI opens no port. The `ProxyCommand` gives the SSH client a stream through msb. msb binds the SSH port of the sandbox on `127.0.0.1` of the Host. No port is open outside the Host. Any local process can reach the loopback port, and the authentication is by key. The CLI generates one login key for each environment. See [ADE login key](host-integration.md#ade-login-key).

The path has one more use. Before it opens the stream, `connect` checks the Daemon. If the Daemon is dead, `connect` restarts it. A dead Daemon does not stop the ADE for long. The next connection restarts it.

## Start is idempotent and uses locks

`start` can run twice with no harm. The reason is a lock. The Daemon holds a lock on a file in the state directory for as long as it lives. The kernel frees the lock when the process dies.

The CLI reads the lock to know if the Daemon is alive. A process number in a file is less reliable. A system can give the number of a dead process to a new process. A lock cannot have this problem.

The same rule serves `connect`. `connect` runs the same check as `start`. It does not create a second Daemon.

## The Daemon starts detached

`start` runs the Daemon in its own session, with no terminal. If the user closes the terminal, the Daemon stays alive. A signal to the terminal does not reach it.

The Daemon exists only while the environment runs. There is one Daemon for each environment. See [About the components and how they communicate](../architecture.md) for the reasons. For the Daemon itself, see [About the Daemon](../daemon/about.md).

## Check and plan come before start

`check` and `plan` start nothing. They exist because a start is slow and has effects: an image build, a sandbox, a Daemon.

- `check` finds an error in the configuration. The CLI refuses an unknown field. This catches a typing error before it becomes a silent default.
- `plan` shows what `start` will do. It shows each secret by name and by source. It never shows a value.

A plan that shows no secret value is a security property. The user can paste a plan in a ticket or a chat. For this reason a test planted a random value in the environment and checked that the plan did not contain it.

## Secrets have a name, not a value

The configuration holds the name of a secret and its source. It does not hold the value. The value stays on the Host. The registry proxy adds a registry credential on the Host. For an MCP Toolset, the MicroVM holds a placeholder. A test checked placeholders for an MCP Toolset only, not for an agent in the sandbox. See [Secrets reference](../sandbox/secrets.md).

A source of the type command or store lets the registry proxy renew a credential that expires. The environment source cannot do this. A value in the environment is gone after a reboot of the Host. For this reason, the environment source is the weakest source. See [CLI and the Host](host-integration.md#secret-sources).

## Stop is strict

`la-boiste stop` asks the Daemon to stop the sandbox. The Daemon runs a fixed sequence. The sequence is in [Daemon reference](../daemon/reference.md#stop-sequence).

Two facts drive this design:

- A stop without a sync corrupted the cache of the container engine in a test.
- After a rebuild, the lock of an ADE server stayed in a volume when its processes did not stop cleanly.

So `stop` reports a failure, with a non-zero exit code, if a process survives or an engine does not stop cleanly. The Daemon stops the MicroVM anyway. A reported failure is better than a quiet corruption. The Daemon never kills the container engine processes. It only kills the processes of the agent user, after a grace period.

## Rebuild gives a new sandbox identity

A rebuild creates a new sandbox. msb gives a new SSH host key to each new sandbox. The old key in `known_hosts` then makes the SSH client refuse the connection.

The Daemon handles this in the state directory. See [Daemon reference](../daemon/reference.md#state-directory).

This is a choice of the product. It removes a false alarm after each rebuild. The cost is that the first connection to a new sandbox has no host key check.

## The CLI builds the image on its own

The Host needs no `mise`, no container engine and no Dockerfile. The CLI generates the build from the configuration. A builder MicroVM runs BuildKit and does the build. The build itself installs the tools of the image.

The build has its own network, separate from the sandbox network. A build secret exists only in the one step that needs it. It is not in the image. A rebuild runs again only the steps that changed.

## Limits

- The command set is a proposal. See [CLI commands](commands.md).
- The format of the configuration is not defined. See [About the configuration](../configuration.md).
- The product exit codes are not defined.
- The first connection to a new sandbox accepts its host key without a check.
- The tests ran on one Mac with msb 0.8.5. They have no statistics.

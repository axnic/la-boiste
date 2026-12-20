---
titre: CLI commands
statut: draft
date: 2026-12-20
auteur: Alexandre
---

# CLI commands

This document lists the commands of the `la-boiste` CLI. It is a reference.

> [!NOTE]
> The command set is a proposal. The author did not fix it. A name, a behavior or an option can change before the first release. This is the only document that says so.

For the terms, see the [Glossary](../glossary.md). For the way the commands work together, see [About the design of the CLI](design.md).

## Synopsis

```text
la-boiste [--config <path>] <command> [arguments]
```

## Global option

| Option | Meaning |
|---|---|
| `--config <path>` | Selects the configuration of the environment. All commands accept it. |

The default location of the configuration is not defined yet. The format of the configuration is not defined yet. See [About the configuration](../configuration.md).

## Commands for the user

| Command | Purpose |
|---|---|
| `init` | Writes a default configuration. |
| `check` | Checks the configuration. |
| `plan` | Shows what `start` will do. |
| `start` | Starts the environment. |
| `stop` | Stops the environment. |
| `status` | Shows the state of the environment. |
| `list` | Lists the environments of the Host. |
| `ssh` | Opens an SSH session in the sandbox. |
| `rebuild` | Creates a new sandbox from the image. |
| `remove` | Removes the environment. |
| `logs` | Shows the logs of the environment. |
| `snapshot` | Manages the snapshots. |
| `volume` | Manages the volumes. |

### init

Writes a default configuration, and prints the path of the file that it wrote. The user then edits it. The default location is not defined yet.

### check

Reads the configuration and refuses a configuration that is not valid. `check` does not start anything. The CLI refuses an unknown field and a bad value. The error names the field and the reason. It never prints a secret value.

### plan

Shows what `start` will do. The plan names each secret and its source. It never shows a secret value. `plan` does not start anything.

### start

Starts the environment. `start` does these actions:

1. It builds the image, when the image does not exist. A build runs again only the steps that changed.
2. It starts the [Daemon](../glossary.md#daemon) in its own session, with no terminal.
3. It creates the sandbox, or takes back a sandbox that already runs.
4. It generates the login key of the environment, and registers its public key in msb. See [ADE login key](host-integration.md#ade-login-key).
5. It writes the SSH configuration in the [state directory](../glossary.md#state-directory).

`start` is idempotent. If the environment runs, `start` does not start a second Daemon and does not create a second sandbox. The Daemon holds a lock for as long as it lives. `start` reads the lock to know if the Daemon is alive.

`start` returns when the Daemon is ready. The wait has a time limit. If the Daemon is not ready in time, `start` fails.

### stop

Stops the environment. `stop` is the only supported way to stop. If a sandbox stops another way, the Daemon starts it again.

`stop` asks the Daemon to stop the sandbox, and the Daemon runs the whole sequence. If a process survives, `stop` exits with a non-zero code and names the processes. If the Daemon is dead, the CLI starts it first, then the Daemon runs the sequence. For the sequence and the failure case, see [Daemon reference](../daemon/reference.md#stop-sequence).

### status

Shows the state of the environment: the Daemon, the sandbox and the Toolsets. The output format is not defined yet.

### list

Lists the environments of the Host. The output format is not defined yet.

### ssh

Opens an SSH session in the sandbox. The command uses the SSH configuration of the state directory. It is the same path that the ADE uses.

### rebuild

Creates a new sandbox from the image. If the environment runs, `rebuild` first runs the stop sequence of the Daemon (see [Daemon reference](../daemon/reference.md#stop-sequence)). You do not need `stop` before `rebuild`. The root file system is new. Only the declared volumes stay. A rebuild gives the sandbox a new SSH host key. See [How to change an environment](how-to-change-an-environment.md).

### remove

Removes the sandbox, its snapshots and its state directory. It also removes the login key and its registration in msb. `remove` keeps the named volumes. Use `volume list` and `volume prune` to see and remove them. The behavior of `remove` when the environment runs is not decided.

msb keeps its own state on the Host (images, volumes, snapshots, the builder disk). `remove` does not clean all of it. See [CLI and the Host](host-integration.md#files-of-msb).

### logs

Shows the logs of the environment. The logs of the Daemon are the first source. The other sources are not defined yet.

There is no option to list the denied network requests. msb keeps no Host record of them. See [How to allow a domain](../sandbox/how-to-allow-a-domain.md).

### snapshot

| Subcommand | Purpose |
|---|---|
| `snapshot create <name> [--full]` | Makes a snapshot of the sandbox. Without `--full`, it is a disk snapshot. With `--full`, it holds the disk, the memory and the processes. |
| `snapshot list` | Lists the snapshots. |
| `snapshot restore <name>` | Creates a new sandbox from a snapshot. |
| `snapshot export <name>` | Exports a snapshot. |
| `snapshot remove <name>` | Removes a snapshot. |

Stop the sandbox before a disk snapshot, so that the engines stop cleanly. Do not use a snapshot as a safety net yet: nobody knows if it holds the named volumes.

For the behavior, the modes and the limits, see [How to use snapshots](../sandbox/how-to-use-snapshots.md).

### volume

| Subcommand | Purpose |
|---|---|
| `volume list` | Lists the volumes. |
| `volume prune` | Removes the volumes that no configuration declares. |

To remove one declared volume: remove its declaration from the configuration, then run `volume prune`.

## Internal commands

Two commands exist, but the user does not type them.

| Command | Purpose |
|---|---|
| `connect` | The SSH `ProxyCommand`. It restarts the Daemon if the Daemon is dead, then opens the msb SSH stream to the sandbox. |
| `daemon` | The Daemon process. `start` runs it. |

## Exit codes

The exit codes of the product are not defined yet. The prototype of the Host program used 0 for success, 1 for an error and 2 for a usage error. See [CLI and the Host](host-integration.md#exit-codes).

## See also

- [How to change an environment](how-to-change-an-environment.md)
- [How to troubleshoot la boiste](troubleshooting.md)
- [CLI and the Host](host-integration.md)

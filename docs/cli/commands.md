---
titre: CLI commands
statut: draft
date: 2026-12-20
auteur: Alexandre
---

# CLI commands

This document lists the commands of the `la-boiste` CLI. It is a reference.

The command set comes from the [design spec](../specs/2026-12-20-configuration-and-cli-design.md#cli). Items marked "proposal" can change before the first release.

For the terms, see the [Glossary](../glossary.md). For the way the commands work together, see [About the design of the CLI](design.md).

## Synopsis

```text
la-boiste [-c <file>] <command> [arguments]
```

## Global option

| Option | Meaning |
|---|---|
| `-c <file>` | Selects the configuration of the environment. All commands accept it. The default is `./la-boiste.cue`. |

Relative paths in the configuration start at the folder of the file. The format is in [About the configuration](../configuration.md).

## Commands for the user

| Command | Purpose |
|---|---|
| `init` | Writes a small configuration. |
| `check` | Finds errors in the configuration. |
| `plan` | Shows what `start` will do. |
| `start [--trust-commands]` | Starts the environment. |
| `stop` | Stops the environment. |
| `status [--json]` | Shows the state of the environment. |
| `list [--json]` | Lists the environments of the Host. |
| `ssh [-- <cmd>]` | Opens a shell, or runs one command, in the sandbox. |
| `rebuild` | Creates a new sandbox from the image. |
| `remove` | Removes the environment. |
| `logs [-f]` | Shows the logs of the environment. |
| `volume list` | Lists the volumes of the environment. |
| `volume prune [-y]` | Removes the volumes that the file does not declare. |
| `lock [--update]` | Resolves the `"auto"` values of the lock file. |

### init

Writes a small configuration in `./la-boiste.cue`, like the [quickstart example](../../examples/quickstart/la-boiste.cue). `init` never overwrites a file.

### check

Finds errors. `check` starts nothing, runs no command and uses no network. The CLI refuses an unknown field and a bad value. The error names the value and the rule. It never prints a secret value.

`check` also does these checks:

- The Host files, the Dockerfiles and the build contexts exist.
- An HTTP MCP server has a `port`. If the command of a server holds `http` and the server has no `port`, `check` gives a warning (proposal).
- A host in `sendTo` has a rule that opens HTTPS. If not, `check` gives a warning (proposal).

### plan

Shows what `start` will do. `plan` runs no command and shows no secret value. It shows these items:

- The images and their sources.
- The volumes and the Host files, with their modes.
- The effective allow list of each MicroVM and of each build. Each rule that opens the local network has a mark.
- The name and the source of each value.
- Each command, as written.
- The host keys that `la-boiste.lock` records, and the keys that are not resolved yet.

### start

Starts the environment. `start` does these actions:

1. It saves a frozen copy of the resolved configuration, with no secret value, in the [state directory](../glossary.md#state-directory). The Daemon reads this copy only.
2. It compares the commands of the file with the approved commands. It shows each new or changed command and asks the user to approve it. See [Approval of commands](#approval-of-commands).
3. It resolves a missing `"auto"` host key and shows its fingerprint.
4. It builds a missing image. It does not rebuild a stale image. It reports the stale image.
5. It starts the [Daemon](../glossary.md#daemon) in its own session, with no terminal.
6. It creates the sandbox, or takes back a sandbox that already runs.
7. It generates the login key of the environment, and registers its public key in msb. See [ADE login key](host-integration.md#ade-login-key).
8. It writes the SSH configuration in the state directory.

`start` is idempotent. If the environment runs, `start` does nothing more. It does not start a second Daemon and does not create a second sandbox. The Daemon holds a lock for as long as it lives. `start` reads the lock to know if the Daemon is alive.

`start` refuses a second file with the same `name` while the environment runs (proposal).

`start` returns when the Daemon is ready. The wait has a time limit. If the Daemon is not ready in time, `start` fails.

| Option | Meaning |
|---|---|
| `--trust-commands` | Approves each new or changed command with no question. |

### Approval of commands

1. If a command is new or changed, `start` shows it and asks the user to approve it.
2. If all commands are in the approved set, `start` asks nothing. It needs no terminal and no flag.
3. The CLI runs identical command strings once and gives the output to each place that uses it.
4. `--trust-commands` skips the question.
5. With a new or changed command, no terminal and no flag, `start` fails and runs nothing.
6. If the user refuses one command, `start` stops and runs nothing.

The approved set holds the exact command strings. The CLI keeps it in the state directory, never next to the configuration. `stop` does not end the approval.

### stop

Stops the environment. `stop` is the only supported way to stop. If a sandbox stops another way, the Daemon starts it again. `stop` keeps the approval of the commands.

`stop` asks the Daemon to stop the sandbox, and the Daemon runs the whole sequence. If a process survives, `stop` exits with a non-zero code and names the processes. If the Daemon is dead, the CLI starts it first, then the Daemon runs the sequence. For the sequence and the failure case, see [Daemon reference](../daemon/reference.md#stop-sequence).

### status

Shows the Daemon, the sandbox, each MCP server and each stale item. A stale item is an image whose inputs changed, or a sandbox whose network, resources or mounts changed. `--json` gives the same data as JSON. The fields are not defined yet.

### list

Lists the environments of the Host. `--json` gives the same data as JSON.

### ssh

Opens an SSH session in the sandbox. The command uses the SSH configuration of the state directory. It is the same path that the ADE uses.

`ssh -- <cmd>` runs one command in the sandbox. It returns the exit code of the remote command (proposal).

### rebuild

Stops the environment, builds the images, then starts with a new sandbox (proposal). You do not need `stop` before `rebuild`. The root file system is new. Only the declared volumes stay. A rebuild gives the sandbox a new SSH host key. See [How to change an environment](how-to-change-an-environment.md).

`rebuild` applies the network, the resources and the mounts. msb applies these values when it creates the sandbox. `rebuild` accepts `--trust-commands` (proposal).

### remove

Removes the sandbox and the state directory of the environment. It also removes the login key and its registration in msb. `remove` refuses if the environment runs. Run `stop` first.

`remove` keeps the volumes. Use `volume list` and `volume prune` to see and remove them.

msb keeps its own state on the Host (images, volumes, the builder disk). `remove` does not clean all of it. See [CLI and the Host](host-integration.md#files-of-msb).

### logs

Shows the logs of the environment. `-f` follows them. The logs of the Daemon are the first source. The other sources are not defined yet.

There is no option to list the denied network requests. msb keeps no Host record of them. See [How to allow a domain](../sandbox/how-to-allow-a-domain.md).

### volume

| Subcommand | Purpose |
|---|---|
| `volume list` | Lists the volumes of this environment (proposal). |
| `volume prune [-y]` | Removes the volumes of this environment that the file does not declare. It asks first. `-y` does not ask. |

`volume list` and `volume prune` see the volumes of this environment only (proposal). msb gets each volume as `<name>_<volume>` (proposal).

To remove one declared volume: remove its declaration from the configuration, then run `volume prune`.

### lock

Resolves the `"auto"` values of `knownHosts` that `la-boiste.lock` does not record (proposal for the form with no option). With `--update`, it resolves all of them again. Only `lock --update` changes a recorded value.

- The CLI can read the GitHub keys from `https://api.github.com/meta`.
- For another forge, the CLI reads the key from the SSH server (proposal). Check the fingerprint.
- The format of the lock file is JSON (proposal).

## Deferred

`snapshot` is not in the first version. It is not known if a snapshot holds the volumes. See [How to use snapshots](../sandbox/how-to-use-snapshots.md).

## Internal commands

Two commands exist, but the user does not type them.

| Command | Purpose |
|---|---|
| `connect` | The SSH `ProxyCommand`. It restarts a dead Daemon only while the hash of the file equals the hash of the frozen copy of the last `start`. Then it opens the msb SSH stream to the sandbox. If the file differs, the connection fails and the message tells the user to run `start`. |
| `daemon` | The Daemon process. `start` runs it. |

## Exit codes

| Code | Meaning |
|---|---|
| 0 | Success. |
| 1 | The command failed. The error is on `stderr`. |
| 2 | Usage error. |

A warning does not change the exit code (proposal). `ssh -- <cmd>` returns the exit code of the remote command (proposal). See [CLI and the Host](host-integration.md#exit-codes).

## See also

- [How to change an environment](how-to-change-an-environment.md)
- [How to troubleshoot la boiste](troubleshooting.md)
- [CLI and the Host](host-integration.md)

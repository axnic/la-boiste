---
titre: CLI and the Host
statut: draft
date: 2026-12-20
auteur: Alexandre
---

# CLI and the Host

This document lists what the CLI uses on the Host and what it writes there. It is a reference. For the commands, see [CLI commands](commands.md).

## External programs

| Program | Use | Required |
|---|---|---|
| `msb` (microsandbox) 0.8.5 | Makes the MicroVMs. It also opens the SSH stream to the sandbox. The CLI must find `msb` in `PATH`. | Yes |
| SSH client | The ADE and `la-boiste ssh` use it. | Yes |
| Host SSH agent | Holds the private keys. The SSH agent filter asks it for signatures. | If the configuration declares a signing key (`git.sign`) |
| `/bin/sh` and the commands of the configuration, for example `gh` or `fnox` | Give a value. See [Value sources](#value-sources). | If a value uses a `command` source |

The CLI does not need a container engine on the Host. The Host needs no root access and no system service.

Version limits: the experiments used msb 0.8.5 only. They ran on one Mac with Apple Silicon.

## Files that the CLI writes

The CLI writes the state of an environment in its [state directory](../glossary.md#state-directory). The directory is private to the user. Outside it, the CLI writes only these files (it never writes the configuration):

| File | Written by | Role |
|---|---|---|
| `Boistefile.lock`, next to the configuration | `start`, `lock` | The host keys that the CLI resolved for `knownHosts: "auto"`, with their fingerprints. The user commits it. |
| One entry in the `authorized_keys` file of msb | `start` | The login key. See [ADE login key](#ade-login-key). |

The state directory holds these files:

| Content | Role |
|---|---|
| `ssh_config` | The SSH configuration of the sandbox. It sets the `ProxyCommand` to `la-boiste -c <file> connect`, with the absolute path of the configuration file, so it works from any folder. It names the login key. The ADE uses it. |
| Login key | The private key that the SSH client uses to log in to the sandbox. One key for each environment. See [ADE login key](#ade-login-key). |
| `known_hosts` | The host keys of the sandbox. The Daemon manages it. See [Daemon reference](../daemon/reference.md#state-directory). |
| Lock file | `daemon.lock`. Shows that the Daemon is alive. It holds the process number for information only. |
| Ready marker | The Daemon writes it when the sandbox and the services are up. `start` waits for it. |
| Frozen copy | The resolved configuration of the last `start`, with no secret value. The Daemon reads this copy only. `connect` compares its hash with the hash of the file. |
| Approved commands | `approved.json`: the exact command strings that the user approved. Never next to the configuration. |
| `config_file` | The path of the configuration file of the last `start`. `list` reads it. |
| Sockets | The Host sockets that the Daemon serves. They are private to the user. |
| CA and token of the registry proxy | Kept in files that only the user can read. |
| Daemon log | Output of the Daemon. `logs` shows it. |

The names of the files other than `ssh_config` and `known_hosts` are not defined yet.

## Files that the CLI does not write

- The CLI never edits `~/.ssh`. This includes `~/.ssh/config`. To use the sandbox, the user points the SSH client to the `ssh_config` of the state directory. For example, the user gives it with the `-F` option of `ssh`.
- The CLI writes no `launchd` or `systemd` file.

## Files of msb

msb keeps its own state on the Host, in `~/.microsandbox`. This state holds the images, the volumes (sparse files), the snapshots, the builder disk and the sandboxes. The CLI does not write there, but its commands drive msb, which does.

- msb does not write a secret in this state. A test checked it for an MCP secret.
- msb keeps the snapshots, and a builder disk of 16 GiB. The builder disk is a sparse file and does not shrink.
- The SSH access of msb uses the file `~/.microsandbox/ssh/authorized_keys`. The CLI adds one entry for each environment, and removes it with `remove`. See [ADE login key](#ade-login-key).
- msb binds the SSH port of a sandbox on `127.0.0.1` of the Host. Any local process can reach this port. The authentication is by key.
- `la-boiste remove` does not clean this state, except the login key entry. To see and remove the volumes and the images that la-boiste created there, use `la-boiste volume ls|rm|prune` and `la-boiste image ls|rm|prune` (see [CLI commands](commands.md#volume)). A full cleanup of the Host also needs msb. The product defines no purge command yet.

## ADE login key

The ADE needs no key from the user. The CLI manages one login key for each environment.

1. At `start`, the CLI generates a login key in the state directory.
2. The CLI registers the public key in `~/.microsandbox/ssh/authorized_keys`, the file of msb.
3. The `ssh_config` of the state directory names this key. The ADE only needs this `ssh_config`.
4. `la-boiste remove` removes the key and its registration.

The entry in the `authorized_keys` file of msb is the one write of the CLI in the files of msb. The CLI does not touch `~/.ssh`. For the steps for the ADE, see [How to connect an ADE to a sandbox](../sandbox/how-to-connect-an-ade.md).

## Environment variables

The CLI defines no fixed environment variable. The user names a variable in the configuration, with `from: env:`.

Rules:

- The Daemon reads the variable when it starts.
- A Daemon that `la-boiste connect` restarts has the environment of the SSH client. This environment has no secret in general. Thus a restart after a reboot of the Host does not get the variable.
- If a registry password has no value, the Daemon skips that registry and starts. A pull or push to that registry fails. No secret leaks. The Daemon writes a warning in its log.

For a durable value, use a `command` source or a `file` source.

## Value sources

A value from the Host always uses `from`, with one source. The configuration names the source. It never holds the value. The plan shows the name and the source of each value. It never shows a secret value.

| Source | How the CLI reads it | Renewal |
|---|---|---|
| `env` | A variable of the Host, read when the Daemon starts. | None. The value is gone after a reboot of the Host. |
| `command` | The output of a string that `/bin/sh -c` runs on the Mac. The user approves each new or changed command. See [When a command runs](commands.md#when-a-command-runs). | The registry proxy runs the command again after a 401 answer. It runs it at most once each second. |
| `file` | The content of a file of the Host. | Not defined. |

Notes:

- The CLI removes the last newline of a file or of a command output.
- The CLI runs identical command strings once and gives the output to each place that uses it.
- The Daemon runs only the approved commands. See [Validation of changes](commands.md#validation-of-changes).
- A source that gives no value: for a registry, the Daemon skips the registry and writes a warning. For all other values, `start` fails and names the source (proposal).
- The registry proxy never prints the output of a failed command in an error or in the log. It logs the exit code.
- A value of the environment is never read again. Only a 401 answer starts a renewal.
- The image build supports the `env` source only.
- The tests of the command source used test scripts and a fake `fnox`. The real tools `gh`, `gcloud` and `fnox` were not tested.
- The approved commands run once for each process. The CLI and the Daemon are two processes, so each can run the same command once.
- The `command` of an MCP server is a different field. The CLI splits it into arguments, with quotes and no shell. No variable expands.

For the secrets that msb replaces in the sandbox, see [Secrets reference](../sandbox/secrets.md).

## Exit codes

| Code | Meaning |
|---|---|
| 0 | Success. |
| 1 | The command failed. The error is on `stderr`. |
| 2 | Usage error. |
| 3 | Validation needed, and no terminal. The command printed the IDs to validate (`--allow-<id>`) and did nothing. See [CLI commands](commands.md#with-no-terminal). |

- `ssh -- <cmd>` returns the exit code of the remote command.
- A warning does not change the exit code.
- `stop` returns 1 when it reports a failed stop.
- An exit code for each failure type (for example "Daemon not ready") is not in the design.

## What is not tested

See [Platforms](../platforms.md).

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
| Host SSH agent | Holds the private keys. The SSH agent filter asks it for signatures. | If the configuration declares SSH keys |
| A credential command, for example `gh` | Gives a registry credential. See [Secret sources](#secret-sources). | If a secret uses a command source |
| A secret store, for example `fnox` | Gives a registry credential. See [Secret sources](#secret-sources). | If a secret uses a store source |

The CLI does not need a container engine on the Host. The Host needs no root access and no system service.

Version limits: the experiments used msb 0.8.5 only. They ran on one Mac with Apple Silicon.

## Files that the CLI writes

The CLI writes in the [state directory](../glossary.md#state-directory) of the environment. The directory is private to the user. The one exception is the entry of the login key in the file of msb. See [ADE login key](#ade-login-key).

| Content | Role |
|---|---|
| `ssh_config` | The SSH configuration of the sandbox. It sets the `ProxyCommand` to `la-boiste connect`, and it names the login key. The ADE uses it. |
| Login key | The private key that the SSH client uses to log in to the sandbox. One key for each environment. See [ADE login key](#ade-login-key). |
| `known_hosts` | The host keys of the sandbox. The Daemon manages it. See [Daemon reference](../daemon/reference.md#state-directory). |
| Lock files | Show that the Daemon is alive. They hold the process number for information only. |
| Ready marker | The Daemon writes it when the sandbox and the services are up. `start` waits for it. |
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
- `la-boiste remove` does not clean this state, except the login key entry. A full cleanup of the Host also needs msb. The product defines no purge command yet.

## ADE login key

The ADE needs no key from the user. The CLI manages one login key for each environment.

1. At `start`, the CLI generates a login key in the state directory.
2. The CLI registers the public key in `~/.microsandbox/ssh/authorized_keys`, the file of msb.
3. The `ssh_config` of the state directory names this key. The ADE only needs this `ssh_config`.
4. `la-boiste remove` removes the key and its registration.

The entry in the `authorized_keys` file of msb is the one write of the CLI outside the state directory. The CLI does not touch `~/.ssh`. For the steps for the ADE, see [How to connect an ADE to a sandbox](../sandbox/how-to-connect-an-ade.md).

## Environment variables

The CLI defines no fixed environment variable. The user names a variable in the configuration, when a secret reads its value from the environment.

Rules:

- The Daemon reads the variable when it starts.
- A Daemon that `la-boiste connect` restarts has the environment of the SSH client. This environment has no secret in general. Thus a restart after a reboot of the Host does not get the variable.
- If the variable is not set, the Daemon skips that registry and starts. A pull or push to that registry fails. No secret leaks. The Daemon writes a warning in its log.

For a durable secret, use a command source or a store source.

## Secret sources

A secret has a source. The configuration names the source. It never holds the value. The plan shows the name and the source of each secret. It never shows the value.

| Source | How the Host gets the value | Renewal |
|---|---|---|
| Environment | Reads a variable when the Daemon starts. | None. The value is gone after a reboot of the Host. |
| Command | Runs a command on the Host. The command prints the value. | The registry proxy runs the command again after a 401 answer. It runs it at most once each second. |
| Store | Reads the value from a secret store at the time of use. | The registry proxy reads the store again after a 401 answer. |

Notes:

- The registry proxy never prints the output of a failed command in an error or in the log. It logs the exit code.
- A value of the environment is never read again. Only a 401 answer starts a renewal.
- The image build supports the environment source only. The command source and the store source are not supported for build secrets.
- The tests of the command source and the store source used test scripts. The real tools `gh`, `gcloud` and `fnox` were not tested.

For the secrets that msb replaces in the sandbox, see [Secrets reference](../sandbox/secrets.md).

## Exit codes

The product has not defined its exit codes. The table below shows the codes of the prototype of the Host program, and it is not a promise for the product. Only the rule "non-zero means failure" is certain, for example when `stop` reports a failed stop.

The prototype returned these codes:

| Code | Meaning |
|---|---|
| 0 | Success. |
| 1 | The command failed. The error is on `stderr`. |
| 2 | Usage error. |

A product exit code for each failure type (for example "Daemon not ready") is not decided.

## What is not tested

See [Platforms](../platforms.md).

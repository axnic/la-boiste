# Daemon and Host files

## Daemon

Each running sandbox has one [Daemon](../choices.md#daemon), a process on your Host. `la-boiste start` starts it and
[`stop`](lifecycle.md#lifecycle) ends it. It is not a system service.

```mermaid
flowchart LR
  F[frozen.json] --> D[Daemon]
  D --> R[registry proxy]
  D --> A[SSH agent filter]
  D --> M[MCP service]
  D -- creates, restarts, sets up --> S[sandbox]
```

| Service | Runs when your file has |
|---|---|
| [Registry proxy](connections.md#registry-proxy) | `containerEngine` or `toolset.registries` |
| SSH agent filter | `sshAgent` |
| [MCP service](connections.md#mcp) | `toolset.mcp.servers` |

The Daemon reads the frozen copy of your configuration that `start` saved, never the file itself. An edit has no effect
until the next `start`. It runs only the Host commands that you approved.

| If | Then |
|---|---|
| The Daemon dies | The sandbox runs on without services. The next SSH connection or `start` starts a Daemon. |
| The MicroVM dies, or you run `msb stop` | The Daemon starts it again. To stop it, use `la-boiste stop`. |
| Setup of the sandbox fails | The Daemon tries again, with a delay that grows to one minute. |

Read [status and logs](../day-2/observe.md#status-and-logs) or [troubleshooting](../day-2/troubleshooting.md).

> [!WARNING]
> A Daemon that an SSH connection starts has the environment of the SSH client, not of your terminal. Values from
> `env` and `SSH_AUTH_SOCK` can be missing. Run `la-boiste stop`, then `la-boiste start` from your terminal.

## Host files

| Location | Content |
|---|---|
| State directory: `~/.local/state/la-boiste/<name>/` | All that la boiste keeps for one sandbox. Only you can open it. |
| `Boistefile.lock`, next to your file | The host keys of `knownHosts: "auto"`. Commit it. |
| `~/.microsandbox/` | [msb](README.md#msb) data: MicroVMs, images, volumes, and one login key entry per sandbox. |

If `XDG_RUNTIME_DIR` is set, the state directory is `$XDG_RUNTIME_DIR/la-boiste/<name>/`.

| File of the state directory | Content |
|---|---|
| `daemon.log`, `build-<image>.log` | Logs of the Daemon and of the builds. |
| `frozen.json` | The configuration of the last `start`, with no secret value. |
| `ssh_config`, `login_key`, `known_hosts`, `host_key` | [SSH access](connections.md#ssh). |

la boiste never edits `~/.ssh`. To free disk space or remove everything, see [clean up](../day-2/clean-up.md).

> [!WARNING]
> On Linux, the system usually empties `XDG_RUNTIME_DIR` at logout and reboot: the state directory is then lost.
> Run `la-boiste start` again.

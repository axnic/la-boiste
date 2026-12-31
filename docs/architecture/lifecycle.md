# Commands and kept data

## Lifecycle

```mermaid
stateDiagram-v2
  [*] --> Running: start
  Running --> Stopped: stop
  Stopped --> Running: start
  Running --> Running: rebuild
  Stopped --> [*]: remove
```

| Command | Sequence |
|---|---|
| `start` | Checks, asks you to [approve changes](../cli/changes.md#approval), builds what is needed, starts the Daemon. |
| `stop` | Asks agent and Docker processes to exit, waits 30 s, syncs the disks, stops the MicroVM. |
| `rebuild` | Builds every image, stops, replaces the main MicroVM, starts. A failed build changes nothing. |
| `remove` | Removes the MicroVMs, images and state directory. Keeps the volumes. Run `stop` first. |

`stop` kills the agent processes that do not exit in time, and prints their names. It never kills Docker.
All options are in [commands](../cli/README.md#commands). See also [what is kept](#what-is-kept).

### What a change needs

Edit the file, then run `la-boiste start`. A change to a running sandbox ends its sessions.

| You change | `start` does |
|---|---|
| The image: `image`, Dockerfile, mise tools | Builds, then creates a new main MicroVM |
| `resources`, `volumes`, `mounts`, `env`, `secrets`, network rules | Creates a new main MicroVM |
| The image of an MCP server only | Builds, then restarts. The main MicroVM stays. |
| Anything else, for example `toolset`, `files` or `provision` | Restarts. The main MicroVM stays. |

> [!WARNING]
> msb gets the values of `env` and `secrets` when it creates the MicroVM. After you rotate a token on the Host,
> run `la-boiste rebuild`.

## What is kept

| Event | Files outside volumes | Volumes | Processes and sessions |
|---|---|---|---|
| `stop`, then `start` | Kept | Kept | Ended |
| `rebuild`, or a new main MicroVM | Lost | Kept | Ended |
| Crash of the Daemon only | Kept | Kept | Kept, without Daemon services |
| Crash of the MicroVM | Kept, except the last writes | Kept, except the last writes | Ended |
| Reboot of the Host: run `start` | Kept. Without a prior `stop`, the last writes can be lost. | Same | Ended |
| Sleep of the Host | [To validate](../security/to-validate.md) | [To validate](../security/to-validate.md) | [To validate](../security/to-validate.md) |
| `remove` | Lost | Kept | Ended |

Declare a [volume](../configuration/resources-and-storage.md#storage) for each folder that you want to keep.
Container storage without a `disk` volume is in memory: `stop` erases it. The SSH host key survives all events in this
table except `remove`.

After a crash, a tool can find a stale lock file in a volume. See [troubleshooting](../day-2/troubleshooting.md).

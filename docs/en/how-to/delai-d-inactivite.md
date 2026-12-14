# Set the idle timeout

This page explains how to change the time after which the agent-sandbox stops by itself.

Related pages: [the supervisor](../explanation/composants/superviseur.md), [the lifecycle](../explanation/cycle-de-vie.md), [the environment variables](../reference/variables-d-environnement.md), [port forwarding](relais-de-ports.md).

## What counts as activity

The supervisor checks activity every 15 seconds. It stops the whole stack when the following points are true for `BOISTE_IDLE_MINUTES` minutes (30 by default):

- no SSH session is open;
- no command has reached the supervisor: any call (`status`, `wake`, `up`, `mcp`, `registry`, `down`) restarts the clock.

An SSH session is a connection opened by `la-boiste ssh`. A coding agent running without an SSH session does not count. A forwarded port does not count either: it does not keep the agent-sandbox on.

It stops the agent-sandbox, the vMCP, `guard`, the registry and BuildKit. The supervisor also stops, with code 10. The idle timeout keeps nothing on.

## Before you start

The supervisor reads `BOISTE_IDLE_MINUTES` only once, at startup. It receives the environment of the process that starts it: `ssh la-boiste`, `la-boiste wake` or `la-boiste up`.

A supervisor that is already running keeps its value.

## Change the timeout

1. Set the variable in the shell you run `ssh` from:

   ```sh
   export BOISTE_IDLE_MINUTES=60
   ```

2. Stop the supervisor:

   ```sh
   la-boiste down
   ```

3. Start again with `ssh la-boiste` or `la-boiste up`.

The value is an integer greater than or equal to 0. Any other value makes the supervisor fail with this message in `supervisor.log`:

```text
BOISTE_IDLE_MINUTES: positive integer expected, got "<value>"
```

## Never stop by itself

Set `BOISTE_IDLE_MINUTES=0`, then follow the three steps above.

## Keep `ControlPersist` under the timeout

The SSH block written by `mise run install` sets `ControlPersist 10m`. The master connection stays open until `ControlPersist` ends after the last session. It counts as an open session as long as it lives. The idle clock restarts when it closes.

The stop therefore happens `ControlPersist` + `BOISTE_IDLE_MINUTES` after the last session. With the default values, 10 + 30 minutes.

## Check

```sh
la-boiste status
```

The `idle` line gives the state:

| Text                                               | Meaning                               |
| -------------------------------------------------- | ------------------------------------- |
| `<n> session(s) open: no stop`                     | A session keeps the agent-sandbox on. |
| `stop in <duration> without session`               | The countdown is running.             |
| `stop after idle disabled (BOISTE_IDLE_MINUTES=0)` | No automatic stop.                    |

Each call to `la-boiste status` restarts the countdown.

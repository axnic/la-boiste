---
titre: How to start and stop a sandbox
statut: draft
date: 2026-12-20
auteur: Alexandre
---

# How to start and stop a sandbox

This guide shows how to start the sandbox of an environment, check its state, and stop it cleanly.

## Before you start

- You have an environment with a configuration. If not, follow [Your first sandbox with Claude Code](../getting-started.md).
- You run the commands on the Host, in the folder of the environment. For a configuration in another place, add `--config <path>` to each command.

## Start the sandbox

1. Check the configuration.

   ```text
   la-boiste check
   ```

2. Read what the CLI will build and create.

   ```text
   la-boiste plan
   ```

3. If a secret comes from an environment variable of the Host, set the variable in your shell. The Daemon reads it at start only. See the [Secrets reference](secrets.md).

4. Start the environment.

   ```text
   la-boiste start
   ```

The CLI builds the image if it changed, creates the sandbox and starts the Daemon. The first build takes the most time. If the environment runs already, `start` does nothing more.

## Check the state

- To see the state of one environment, run `la-boiste status`.
- To see all the environments of the Host, run `la-boiste list`.
- To read the log of the environment, run `la-boiste logs`.

## Stop the sandbox

1. Close the agent sessions in the ADE, if you can.
2. Stop the environment.

   ```text
   la-boiste stop
   ```

The stop can take up to 30 seconds. The Daemon stops the agent processes and the container engines before it stops the MicroVM. The sequence is in the [Daemon reference](../daemon/reference.md#stop-sequence).

Do not stop the MicroVM with `msb` or another tool. A stop without the sequence can corrupt the cache of the container engine.

## If `stop` fails

`stop` exits with a non-zero code and names the processes that did not stop. The Daemon stops the MicroVM anyway.

1. Read the names of the processes in the output.
2. At the next start, an ADE server can refuse to start because of a stale lock. Follow [How to recover after a crash](how-to-recover-after-a-crash.md).

## Check the result

- After `start`, `la-boiste status` shows the environment as running, and `la-boiste ssh` opens a shell.
- After `stop`, `la-boiste status` shows the environment as stopped.

## Related

- [How to connect an ADE to a sandbox](how-to-connect-an-ade.md)
- [How to remove a sandbox](how-to-remove-a-sandbox.md)
- [How to change an environment](../cli/how-to-change-an-environment.md)
- [CLI commands](../cli/commands.md)

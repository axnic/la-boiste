# How to start and stop a sandbox

This guide shows how to start a sandbox, check its state, and stop it cleanly.

## Before you start

- You have a sandbox with a configuration. If not, follow [Your first sandbox with Claude Code](../getting-started.md).
- You run the commands on the Host, in the folder of the sandbox. The CLI finds the configuration in this folder. For a configuration in another place, add `-c <file>` to each command. See [Global option](../cli/commands.md#global-options).

## Start the sandbox

1. Check the configuration.

   ```text
   la-boiste check
   ```

2. Read what the CLI will build and create, and each command that it will run on the Host.

   ```text
   la-boiste plan
   ```

3. If a value comes from an environment variable of the Host, set the variable in your shell. The Daemon reads it at start only. See the [Secrets reference](secrets.md).

4. Start the sandbox.

   ```text
   la-boiste start
   ```

   `start` asks you to validate what changes: a new or changed `from: command:` value, an image to build and a change of the plan. Read each one before you answer `y`. When the question also offers `s`, this answer, or Enter, starts now with no build (see [Start with no build](../cli/commands.md#start-with-no-build)). Any other answer cancels, and nothing is started. With no terminal, `start` prints one ID for each thing and exits with code 3: run the `la-boiste start --allow-<id> ...` line that it prints. When a command feeds an image, this takes two rounds, and the last run must give the `change` IDs of the first round again (see [the two rounds](../cli/commands.md#two-rounds-when-a-command-feeds-an-image)). There is no flag that validates everything. See [Validation of changes](../cli/commands.md#validation-of-changes).

After your validation, the CLI builds a missing image. It creates the main MicroVM and starts the Daemon. The first build takes the most time. `start` also follows a changed configuration: it rebuilds an image whose inputs changed (while the sandbox runs), and it recreates a main MicroVM whose resources, network, mounts or environment variables changed. The declared volumes stay, and a file outside a volume is lost in a recreated main MicroVM. If the sandbox runs and nothing changed, `start` prints `Running already` and does nothing more. See [CLI commands](../cli/commands.md#change-of-the-configuration).

## Work from another folder

`start`, `stop`, `remove`, `status`, `build`, `rebuild`, `plan`, `logs` and `ssh` take the name of the sandbox, for example `la-boiste stop quickstart`. Run `la-boiste list` to find the names. See [Sandbox name](../cli/commands.md#sandbox-name).

## Check the state

- To see the state of one sandbox, run `la-boiste status`. It shows a verdict line, the Daemon, the sandbox, its image, the MCP servers, each stale item and the next command to run.
- To see all the sandboxes of the Host, run `la-boiste list`.
- To read the log of the sandbox, run `la-boiste logs`.

## Stop the sandbox

1. Close the agent sessions in the ADE, if you can.
2. Stop the sandbox.

   ```text
   la-boiste stop
   ```

The stop can take up to 30 seconds. `stop` keeps the approval of the commands. The next `start` asks nothing for them. The Daemon stops the agent processes and the container engines before it stops the MicroVM. A process that ignores `TERM` is killed after 30 s: `stop` prints its name on `stderr` and still succeeds. The sequence is in the [Daemon reference](../daemon/reference.md#stop-sequence).

Do not stop the MicroVM with `msb` or another tool. A stop without the sequence can corrupt the cache of the container engine.

## If `stop` fails

`stop` exits with a non-zero code and names the processes that did not stop. The Daemon stops the MicroVM anyway.

1. Read the names of the processes in the output.
2. At the next start, an ADE server can refuse to start because of a stale lock. Follow [How to recover after a crash](how-to-recover-after-a-crash.md).

## Check the result

- After `start`, `la-boiste status` shows the sandbox as running, and `la-boiste ssh` opens a shell.
- After `stop`, `la-boiste status` shows the sandbox as stopped.

## Related

- [How to connect an ADE to a sandbox](how-to-connect-an-ade.md)
- [How to remove a sandbox](how-to-remove-a-sandbox.md)
- [How to change a sandbox](../cli/how-to-change-a-sandbox.md)
- [CLI commands](../cli/commands.md)

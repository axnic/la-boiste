# How to check and restart the Daemon

Use this guide to check that the Daemon of a sandbox runs, and to restart it if it is dead. The CLI starts the Daemon. For what the Daemon does, see [About the Daemon](about.md). For its facts, see the [Daemon reference](reference.md). For other problems, see [How to troubleshoot la boiste](../cli/troubleshooting.md).

The commands are in [CLI commands](../cli/commands.md).

## Before you start

- You have a sandbox that you started with `la-boiste start`.
- You run the commands on the Host.

## Check that the Daemon runs

1. Run:

   ```text
   la-boiste status
   ```

   The command shows the state of the sandbox. If the output says that the Daemon runs, each line of the Daemon tree shows `running` and no `Sandbox` line shows above the boxes, the check passes. If the Daemon is not ready, the sandbox has no registry, no SSH agent and no MCP services.

   For an end-to-end check, run `la-boiste ssh`. If you get a shell in the sandbox, the Daemon and the sandbox work.

2. To see all sandboxes, run `la-boiste list`.

## Restart a dead Daemon

You can do nothing and wait for the next SSH connection. The `ProxyCommand` of your ADE or SSH client restarts the Daemon (see [Daemon reference](reference.md#process)). If you edited the file since the last `start`, the sandbox starts as it was: run `la-boiste start` to apply the change.

To restart it at once, run:

```text
la-boiste start
```

The command starts the Daemon if it is not running, and it waits until the Daemon is ready. If the file holds a new or changed command, `start` asks you to approve it. If the sandbox already runs, nothing changes. The Daemon takes the running sandbox back. It does not restart your agents. The Daemon death closed the open connections. Open them again.

## If the Daemon does not become ready

1. Run `la-boiste logs` and read the last error.
2. Wait. The Daemon tries again after a delay that grows. See [Supervision loop](reference.md#supervision-loop).
3. If the problem stays, run `la-boiste stop`, then `la-boiste start`.

For the causes and the actions, see [How to troubleshoot la boiste](../cli/troubleshooting.md).

> [!WARNING]
> Do not stop the MicroVM with `msb stop`, and do not kill the Daemon to stop a sandbox. The Daemon starts the MicroVM again. A stop without the clean sequence can corrupt the cache of the container engine. Use `la-boiste stop`. The one exception is a `stop` that fails because [the Daemon does not stop](../cli/troubleshooting.md#stop-fails-the-daemon-does-not-stop). See [Daemon reference](reference.md#stop-sequence).

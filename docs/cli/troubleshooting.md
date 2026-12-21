---
titre: How to troubleshoot la boiste
statut: draft
date: 2026-12-20
auteur: Alexandre
---

# How to troubleshoot la boiste

This guide helps you find the cause of a problem and fix it. Find your symptom in the list. Each entry gives the cause and the action.

## First checks

1. Check the state.

   ```text
   la-boiste status
   ```

2. Read the logs.

   ```text
   la-boiste logs
   ```

3. Check the configuration.

   ```text
   la-boiste check
   ```

If a crash is the cause, see [How to recover after a crash](../sandbox/how-to-recover-after-a-crash.md).

## `start` fails: the Daemon is not ready

- Cause: the Daemon did not make the sandbox ready before the time limit. The sandbox can be slow to boot, or a step of the set-up failed.
- Action: run `la-boiste logs`. Look for the line "vm not ready". It gives the reason of the last failed step. The Daemon retries the set-up every second while the MicroVM runs. If the log shows the same error again and again, fix that error. If the reason is the container engine, check that the registry credentials are available. The Daemon waits up to 90 seconds for the engine. Then run `la-boiste start` again.

> [!NOTE]
> Which log `la-boiste logs` shows is not defined for the product. The experiments wrote the Daemon log in the state directory.

## `start` says that another process holds the lock

- Cause: another process holds the lock file of the state directory. It can be a second user who runs the same environment, or a process that is not the Daemon.
- Action: find the process that holds the lock file of the state directory (for example with `lsof` on the file). If it is the Daemon of this environment, nothing is wrong: `start` is idempotent and does not start a second Daemon. If it is another process, stop it, then run `la-boiste start` again.

## SSH says that the remote host identification changed

- Cause: the sandbox is new, and the SSH client uses an old `known_hosts` file. This happens after `rebuild` when the client does not use the SSH configuration of the state directory.
- Action: make the client use the `ssh_config` of the state directory. Do not edit `~/.ssh/known_hosts`: the CLI does not write there. For the rule, see [Daemon reference](../daemon/reference.md#state-directory).

## SSH cannot connect and the Daemon is dead

- Cause: the Daemon stopped while the environment runs.
- Action: connect again. The `ProxyCommand` restarts the Daemon while the configuration file equals the frozen copy of the last `start`. If the file changed, the connection fails and the message tells you to run `start`. Run `la-boiste start`. To restart the Daemon at once, see [How to check and restart the Daemon](../daemon/how-to-operate.md). If the connection still fails, run `la-boiste logs`.

## `start` fails with a new or changed command

- Cause: the configuration holds a `from: command:` value that you did not approve, and `start` has no terminal to ask.
- Action: read the command. Run `la-boiste start` in a terminal and approve the command. In a script, add `--trust-commands` only for a file that you trust. See [CLI commands](commands.md#approval-of-commands).

## `status` reports a stale image or a stale sandbox

- Cause: an input of an image changed, or the network, the resources or the mounts changed. The CLI does not rebuild on its own.
- Action: run `la-boiste rebuild`. Until then, the old rules stay. See [How to change an environment](how-to-change-an-environment.md).

## The sandbox restarts after `msb stop`

- Cause: the Daemon starts a stopped MicroVM again.
- Action: use `la-boiste stop`. Do not stop the MicroVM with another tool.

## The sandbox cannot reach a domain

- Cause: the domain is not in the allow list, or the rule does not open its port. msb refuses it outside the sandbox. There is no Host log of the refusals.
- Action: see [How to allow a domain](../sandbox/how-to-allow-a-domain.md). For the signs inside the sandbox, see [Network reference](../sandbox/network-reference.md).

## Image pulls hang for a short time, then fail

- Cause: the Daemon died, or the route of the registry proxy reached its limit of 256 connections.
- Action: run `la-boiste start`. Try again.

## A pull or push to a registry fails with no credential

- Cause: the Daemon skipped the registry. The credential came from an environment variable. The Daemon read the variable at the first start. After a reboot of the Host, `la-boiste connect` restarted the Daemon with the environment of the SSH client, and the variable was not set. The Daemon logs that it skips the registry.
- Action: set the variable in your shell, then run `la-boiste stop` and `la-boiste start`. For a durable fix, use a `command` source or a `file` source. See [CLI and the Host](host-integration.md#value-sources).

## The agent process stops with an out-of-memory error

- Cause: the sandbox has too little memory. The default of la boiste is 3G. In a test, the default memory of msb, 480 MiB, was too small for the ADE server, which uses about 520 MB. A short spike killed it.
- Action: raise `sandbox.resources.memory` in the configuration of the environment. Then run `la-boiste rebuild`. See [How to change an environment](how-to-change-an-environment.md).

## An ADE server does not start after a rebuild

- Cause: the processes of the old sandbox did not stop cleanly. The lock of the old server stayed in a volume. `rebuild` reports this failure, as `stop` does.
- Action: see [How to recover after a crash](../sandbox/how-to-recover-after-a-crash.md).

## `stop` fails

- Cause: a process did not stop, or an engine did not stop cleanly. The Daemon stops the MicroVM anyway. `stop` fails by design, so that you can see the problem.
- Action: read the names of the processes in the output of `stop`. If the Daemon is dead, `stop` starts it first, then runs the same sequence. The next start can find a stale lock in a volume. See [How to recover after a crash](../sandbox/how-to-recover-after-a-crash.md). For the sequence, see [Daemon reference](../daemon/reference.md#stop-sequence).

## A signed commit fails

- Cause: the signing tool is missing in the image. In a test, `git` failed with "cannot run ssh-keygen".
- Action: add the package that holds `ssh-keygen` to the image. Then run `la-boiste rebuild`. See [How to sign commits from the sandbox](../sandbox/how-to-sign-commits.md).

## A volume is corrupt

- Cause: two sandboxes used the same disk volume, or a crash corrupted the engine cache.
- Action: use one disk volume for one sandbox only. For the recovery of an engine volume, see [How to recover after a crash](../sandbox/how-to-recover-after-a-crash.md). For the volumes, see [Sandbox reference](../sandbox/reference.md).

## A file in the sandbox disappeared after a rebuild

- Cause: the file was not in a declared volume. The root file system is new after a rebuild.
- Action: declare a volume for the path. See [Sandbox reference](../sandbox/reference.md).

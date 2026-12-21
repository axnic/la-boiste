---
titre: How to recover after a crash
statut: draft
date: 2026-12-20
auteur: Alexandre
---

# How to recover after a crash

This guide shows how to bring an environment back to a working state. Use it after a crash of the Daemon, of the MicroVM or of the Host, or after a failed `stop`.

## Before you start

Run `la-boiste status`. Find your case below.

## The Daemon is dead and the sandbox runs

Connect again with `la-boiste ssh` or from the ADE. The SSH connection starts the Daemon again, while the configuration file equals the frozen copy of the last `start`. If you edited the file since that `start`, the connection fails. Run `la-boiste start`, then connect again.

The tools that use the Host services, such as the container engine or an MCP client, lose their open connections. They must connect again. To check the Daemon, follow [How to check and restart the Daemon](../daemon/how-to-operate.md).

## The sandbox stopped without the stop sequence

This case occurs after a kill of the MicroVM, a crash of msb or a crash of the Host.

1. Run `la-boiste start`. The `disk` volumes mount again. The kernel repairs the file system from its journal.
2. Expect to lose the last writes. In a test, the writes of the last 3 seconds before the kill were all lost.
3. Check the container engine. Run a container from an image of the cache. If it fails with `exec format error`, the engine cache is corrupt. Follow [The engine cache is corrupt](#the-engine-cache-is-corrupt).

## The engine cache is corrupt

The engine cache is on its `disk` volume. Recreate this volume. All images, containers and engine volumes on it are lost. The engine pulls the images again.

1. Stop the environment.

   ```text
   la-boiste stop
   ```

2. Remove the declaration of the engine storage volume from the configuration of the environment.
3. Remove the volumes of this environment that the file does not declare. `volume prune` asks before it removes a volume.

   ```text
   la-boiste volume list
   la-boiste volume prune
   ```

   It is not known if `volume prune` works while the stopped sandbox still exists.

4. Declare the engine storage volume again in the configuration.
5. Rebuild the sandbox. msb attaches the volumes when it creates the sandbox, so `start` does not attach the new volume.

   ```text
   la-boiste rebuild
   ```

6. Pull the images again, or let the agents pull them.

Do not remove the declaration for good. Without a `disk` volume, the engine storage is in memory and is lost at each stop. See [Sandbox reference](reference.md#engine-storage).

## The ADE server does not start

Some ADE servers keep a lock file in their data folder. After a crash or a failed `stop`, the lock of the old process can stay in the volume. The new server then refuses to start. For example, the Orca server reported `OrcadInstanceLockError`.

La boiste has no tested procedure to remove a stale lock. Read the documentation of the ADE. Make sure that no old server process runs before you remove a lock.

## The Host restarted

1. If a secret comes from an environment variable of the Host, set the variable again. A value that the Daemon read at start is gone after a reboot.
2. Run `la-boiste start`.

The Daemon does not start with the Host. It is not a system service. See [About the Daemon](../daemon/about.md).

## The SSH connection reports a changed host key

Make sure that the ADE uses the `ssh_config` of the state directory, and not an entry in `~/.ssh`. See [How to connect an ADE to a sandbox](how-to-connect-an-ade.md#after-a-rebuild).

## Prevent the next damage

- Always stop with `la-boiste stop`.
- Keep a copy of the data that you cannot get back. The first version has no snapshot command. See [How to use snapshots](how-to-use-snapshots.md).

## Check the result

- `la-boiste status` shows the environment as running.
- A container starts from the engine cache.
- The ADE connects and finds its worktrees.

## Related

- [How to troubleshoot la boiste](../cli/troubleshooting.md)
- [How to start and stop a sandbox](how-to-start-and-stop-a-sandbox.md)
- [Sandbox reference](reference.md)

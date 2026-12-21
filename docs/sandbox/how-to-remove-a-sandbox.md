---
titre: How to remove a sandbox
statut: draft
date: 2026-12-20
auteur: Alexandre
---

# How to remove a sandbox

This guide shows how to remove the sandbox of an environment, and how to remove the volumes that you do not need.

## Before you start

- Know what `remove` does. It removes the sandbox and its state directory, with the approval of the commands. It keeps the named volumes. The behavior is in [CLI commands](../cli/commands.md#remove).
- Copy the files that you need from the sandbox. The files outside the named volumes are lost.
- Stop the environment with `la-boiste stop`. `remove` refuses an environment that runs.

## Remove the sandbox

```text
la-boiste remove
```

A later `la-boiste start` with the same configuration creates a new sandbox and finds the named volumes again.

## Remove the volumes that the file does not declare

`volume list` and `volume prune` see the volumes of this environment only (proposal). The volumes of other environments stay.

1. List the volumes.

   ```text
   la-boiste volume list
   ```

2. Read the list. A volume can hold data that you cannot get back.
3. Remove the volumes that the file does not declare. The command asks first. `-y` does not ask.

   ```text
   la-boiste volume prune
   ```

## Remove one declared volume

1. Remove the declaration of the volume from the configuration of the environment.
2. Run `la-boiste volume prune`.

## Clean the Host fully

The CLI writes the state of an environment only in the state directory. `remove` does not touch the files next to the configuration, `la-boiste.cue` and `la-boiste.lock`. msb keeps its own state under `~/.microsandbox`: images, volumes, snapshots and the builder disk. `remove` does not clean all of it. A full cleanup also needs msb, and the product does not define a purge command yet. See [CLI and the Host](../cli/host-integration.md#files-of-msb).

## Check the result

- `la-boiste list` does not show the environment.
- `la-boiste volume list` shows only the volumes that you keep.

## Related

- [How to start and stop a sandbox](how-to-start-and-stop-a-sandbox.md)
- [Sandbox reference](reference.md#storage)

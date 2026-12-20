---
titre: How to remove a sandbox
statut: draft
date: 2026-12-20
auteur: Alexandre
---

# How to remove a sandbox

This guide shows how to remove the sandbox of an environment, and how to remove the volumes that you do not need.

## Before you start

- Know what `remove` does. It removes the sandbox, its snapshots and its state directory. It keeps the named volumes. The behavior is in [CLI commands](../cli/commands.md#remove).
- Copy the files that you need from the sandbox. The files outside the named volumes are lost.
- Stop the environment with `la-boiste stop`. The behavior of `remove` on an environment that runs is not decided.

## Remove the sandbox

```text
la-boiste remove
```

A later `la-boiste start` with the same configuration creates a new sandbox and finds the named volumes again.

## Remove the volumes that no configuration declares

1. List the volumes.

   ```text
   la-boiste volume list
   ```

2. Read the list. A volume can hold data that you cannot get back.
3. Remove the volumes that no configuration declares.

   ```text
   la-boiste volume prune
   ```

## Remove one declared volume

1. Remove the declaration of the volume from the configuration of the environment.
2. Run `la-boiste volume prune`.

## Clean the Host fully

The CLI writes only in the state directory. msb keeps its own state under `~/.microsandbox`: images, volumes, snapshots and the builder disk. `remove` does not clean all of it. A full cleanup also needs msb, and the product does not define a purge command yet. See [CLI and the Host](../cli/host-integration.md#files-of-msb).

## Check the result

- `la-boiste list` does not show the environment.
- `la-boiste volume list` shows only the volumes that you keep.

## Related

- [How to start and stop a sandbox](how-to-start-and-stop-a-sandbox.md)
- [Sandbox reference](reference.md#storage)

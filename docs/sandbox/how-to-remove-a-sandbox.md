---
titre: How to remove a sandbox
statut: draft
date: 2026-12-20
auteur: Alexandre
---

# How to remove a sandbox

This guide shows how to remove the sandbox of an environment, and how to remove the volumes that you do not need.

## Before you start

- Know what `remove` does. It removes the sandbox, the images that la-boiste built for it and its state directory. It keeps the named volumes. The behavior is in [CLI commands](../cli/commands.md#remove).
- Copy the files that you need from the sandbox. The files outside the named volumes are lost.
- Stop the environment with `la-boiste stop`. `remove` refuses an environment that runs.

## Remove the sandbox

```text
la-boiste remove
```

From another folder, or when the Boistefile is gone, give the name: `la-boiste remove <name>`. `la-boiste list` shows the names. `remove` prints one line for each step (sandbox, images that la-boiste built, state) and a `! Volume ... Kept` line: the volumes are kept. It refuses while the environment runs: run `la-boiste stop <name>` first.

A later `la-boiste start` with the same configuration creates a new sandbox and finds the named volumes again.

## Remove the volumes

`volume` and `image` work on the Host: run them from any folder, with no Boistefile. After a `remove`, the volumes of the environment are `orphan`.

1. List the volumes.

   ```text
   la-boiste volume ls
   ```

2. Read the list. A volume can hold data that you cannot get back.
3. Remove one volume, or every volume that no environment declares (`undeclared` and `orphan`). The commands ask first. `-y` (`--yes`) does not ask.

   ```text
   la-boiste volume rm quickstart_work
   la-boiste volume prune
   ```

   Each removed volume shows the space that it took, and the last line gives the total:

   ```text
   ✓ Volume quickstart_work  Removed  12.4 MiB

   Total reclaimed space: 12.4 MiB
   ```

## Remove the images

`remove` already deletes the images that it built for the environment. To see or remove the others (for example a `replaced` image after a rebuild):

```text
la-boiste image ls
la-boiste image rm <IMAGE|NAME>
la-boiste image prune
```

`image prune` removes every image that is not `current`. No confirmation: an image can be built again. Each removed image shows its size, and the last line gives the total:

```text
✓ Image  lb-quickstart-sandbox:9aab8b856538  Removed  307.8 MiB

Total reclaimed space: 307.8 MiB
```

## Remove one declared volume

1. Remove the declaration of the volume from the configuration, then run `la-boiste start`: the volume becomes `undeclared`.
2. Run `la-boiste volume prune`.

## Clean the Host fully

The CLI writes the state of an environment only in the state directory. `remove` deletes the images built for the environment, but does not touch the files next to the configuration, `Boistefile` and `Boistefile.lock`. msb keeps its own state under `~/.microsandbox`: the pulled images, volumes, snapshots and the builder disk. `remove` does not clean all of it. A full cleanup also needs msb, and the product does not define a purge command yet. See [CLI and the Host](../cli/host-integration.md#files-of-msb).

## Check the result

- `la-boiste list` does not show the environment.
- `la-boiste volume ls` shows only the volumes that you keep.

## Related

- [How to start and stop a sandbox](how-to-start-and-stop-a-sandbox.md)
- [Sandbox reference](reference.md#storage)

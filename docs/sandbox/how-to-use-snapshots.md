---
titre: How to use snapshots
statut: draft
date: 2026-12-20
auteur: Alexandre
---

# How to use snapshots

This guide shows how to save the state of a sandbox in a snapshot, and how to create a sandbox from it later. Use it to keep a state that took a long time to prepare.

> [!WARNING]
> Deferred. The first version of la boiste has no `snapshot` command, so the steps below do not run. It is not known if a snapshot holds the volumes. This guide keeps the design for a later version. Until then, keep a copy of the data in your volumes before a risky change.

msb makes the snapshots. The tests did not cover them. This guide comes from the documentation of msb 0.8.5. See [CLI commands](../cli/commands.md#deferred).

## Before you start

Choose the type of snapshot:

| Type | Command | Holds | Sandbox state at capture |
|---|---|---|---|
| Disk | `snapshot create <name>` | The files of the sandbox and its owned volumes | Stopped |
| Full | `snapshot create <name> --full` | The disk, the memory and the processes | Running or paused |

A snapshot does not hold:

- The Host files that the sandbox mounts.
- The connections to the Host. After a full restore, the processes must connect again.

## Make a disk snapshot

1. Stop the sandbox. The stop sequence stops the engines cleanly and writes the data to the disk.

   ```text
   la-boiste stop
   ```

2. Make the snapshot.

   ```text
   la-boiste snapshot create <name>
   ```

3. Check that the snapshot exists.

   ```text
   la-boiste snapshot list
   ```

## Make a full snapshot

1. Keep the sandbox running.
2. Make the snapshot.

   ```text
   la-boiste snapshot create <name> --full
   ```

3. Run `la-boiste snapshot list` to see it.

## Restore a snapshot

```text
la-boiste snapshot restore <name>
```

The restore creates a new sandbox:

- From a disk snapshot, the new sandbox starts from the saved files.
- From a full snapshot, the new sandbox continues the saved processes. The sandbox must have the same CPU and memory values as at the capture. If the restore fails for this reason, give the environment the same resources.

## Export or remove a snapshot

- To write a snapshot to an archive file, run `la-boiste snapshot export <name>`. The archive holds the files of the sandbox. Keep it in a safe place.
- To remove a snapshot, run `la-boiste snapshot remove <name>`. A snapshot uses Host disk until you remove it.

## Check the result

After a restore:

1. Run `la-boiste status`. The sandbox runs.
2. Run `la-boiste ssh` and check that your files are there, also in the named volumes.
3. Test one allowed domain and one secret before you give work to an agent. msb does not document whether a restore keeps the network policy and the secret placeholders. To test a domain, follow [How to allow a domain](how-to-allow-a-domain.md).

## Related

- [How to start and stop a sandbox](how-to-start-and-stop-a-sandbox.md)
- [Sandbox reference](reference.md#what-survives)
- [CLI commands](../cli/commands.md#deferred)

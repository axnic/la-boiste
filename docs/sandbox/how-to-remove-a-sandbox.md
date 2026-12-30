# How to remove a sandbox

This guide shows how to remove a sandbox, and how to remove the volumes that you do not need.

## Before you start

- Know what `remove` does. It removes the main MicroVM, the images that la-boiste built for the sandbox, and its state directory. It keeps the named volumes. The behavior is in [CLI commands](../cli/commands.md#remove).
- Copy the files that you need from the sandbox. The files outside the named volumes are lost.
- Stop the sandbox with `la-boiste stop`. `remove` refuses a sandbox that runs.

## Remove the sandbox

```text
la-boiste remove
```

From another folder, or when the Boistefile is gone, give the name: `la-boiste remove <name>`. `la-boiste list` shows the names. `remove` prints one line for each step (sandbox, images that la-boiste built, state) and a `! Volume ... Kept` line: the volumes are kept. It refuses while the sandbox runs: run `la-boiste stop <name>` first.

A later `la-boiste start` with the same configuration creates a new main MicroVM and finds the named volumes again.

## Remove the volumes

`volume` and `image` work on the Host: run them from any folder, with no Boistefile. After a `remove`, the volumes of the sandbox are `orphan`.

1. List the volumes.

   ```text
   la-boiste volume ls
   ```

2. Read the list. A volume can hold data that you cannot get back.
3. Remove one volume, or every volume that no sandbox declares (`undeclared` and `orphan`). The commands ask first. `-y` (`--yes`) does not ask.

   ```text
   la-boiste volume rm quickstart@work
   la-boiste volume prune
   ```

   Each removed volume has one line:

   ```text
   ✔ Volume quickstart@work  Removed
   ```

   To see the space that each volume uses, run `la-boiste system df` first. To remove the unused volumes and images together, run `la-boiste system prune --volumes` (see [system](../cli/commands.md#system)).

## Remove the images

`remove` already deletes the images that it built for the sandbox. To see or remove the others (for example a `replaced` image after a rebuild):

```text
la-boiste image ls
la-boiste image rm quickstart@sandbox
la-boiste image prune
```

`image rm quickstart@sandbox` removes every build of this image of `quickstart`. For the other names that it takes, see [image](../cli/commands.md#image).

`image prune` removes every image that is not `current`. No confirmation: an image can be built again. Each removed image shows its size, and the last line gives the total:

```text
✔ Image  quickstart@sandbox:9aab8b856538  Removed  307.8 MiB

Total reclaimed space: 307.8 MiB
```

## Remove one declared volume

1. Remove the declaration of the volume from the configuration, then run `la-boiste start`: the volume becomes `undeclared`.
2. Run `la-boiste volume prune`.

## Remove the keychain items that stay

If you deny a keychain dialog of `msb remove`, the value of the secret stays in the keychain, although the command prints `Removed` ([experiment 14](../experimentations/14-keychain-item/RESULT.md)). The facts are in [Keychain item of msb](secrets.md#keychain-item-of-msb).

1. List the accounts and the creation dates (`cdat`, UTC). This command shows no secret value.

   ```text
   security dump-keychain login.keychain-db | grep -B14 '"svce"<blob>="dev.microsandbox.managed-secret"' | grep -E '"(acct|cdat)"'
   ```

2. Find the items of sandboxes that do not exist. The account does not name the sandbox. The creation date is the time of the `start` that created the main MicroVM.
3. Delete each of these items.

   ```text
   security delete-generic-password -s dev.microsandbox.managed-secret -a <account>
   ```

## Clean the Host fully

The CLI writes the state of a sandbox only in the state directory. `remove` deletes the images built for the sandbox, but does not touch the files next to the configuration, `Boistefile.cue` and `Boistefile.lock`. msb keeps its own state under `~/.microsandbox`: the pulled images, volumes, snapshots, the builder disk and the build cache. `remove` does not clean all of it. A full cleanup also needs msb, and the product does not define a purge command yet. See [CLI and the Host](../cli/host-integration.md#files-of-msb).

These msb commands exist in msb 0.8.5 (`msb --help`). Not known: a full cleanup with them. Each one also acts on the sandboxes, images and volumes of msb that la boiste did not make.

1. Run `la-boiste remove` for each sandbox. `la-boiste list` shows them.
2. Remove the builder and its build cache: `msb remove --force lb-builder`, then `msb volume rm lb-builder-cache`. See [Builder](reference.md#builder).
3. List the volumes that stay with `msb volume ls`, and remove each one with `msb volume rm <name>`. This removes the data.
4. Remove the images that no sandbox uses: `msb image prune`.
5. Check the space that msb still uses: `msb df`.
6. To remove msb itself: `msb self uninstall`.

## Check the result

- `la-boiste list` does not show the sandbox.
- `la-boiste volume ls` shows only the volumes that you keep.

## Related

- [How to start and stop a sandbox](how-to-start-and-stop-a-sandbox.md)
- [Sandbox reference](reference.md#storage)

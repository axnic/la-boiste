# Clean up

See [the data commands](../cli/README.md#data) and [the files on the Host](../architecture/daemon.md#host-files).

## One sandbox

Copy [the files](../cli/README.md#access) that are not in a volume. Then:

```sh
la-boiste stop my-project
la-boiste remove my-project
```

`remove` does not ask. It deletes the main MicroVM, the images and the state of the sandbox, approvals included. It
keeps the volumes, and a later `start` with the same file finds them.

To delete one of its volumes, run `la-boiste volume ls`, then `la-boiste volume rm my-project@work`.

At the end of a project or of a client, do this for each of its sandboxes. Then revoke its tokens, its SSH key and the
session of the agent, and delete the token files of your computer. The build cache is common to all the sandboxes: to
delete what it holds of the project, [remove the builder](#disk-space).

On macOS, msb keeps the secrets of a sandbox in your keychain, under `dev.microsandbox.managed-secret`. An item stays
if you deny the keychain dialog of a removal. Delete it in Keychain Access.

> [!WARNING]
> `volume prune` and `system prune --volumes` delete the data of every volume that no sandbox declares, also the
> volumes of sandboxes that you removed earlier. Read `volume ls` first.

## Disk space

`la-boiste system df` measures. `la-boiste system prune` removes the images that no sandbox uses. The build cache is
not counted. To delete it, remove the builder and its cache: the next build runs every step again.

```sh
msb remove --force lb-builder
msb volume rm lb-builder-cache
```

## Everything

1. Run `la-boiste stop` and `la-boiste remove` for each sandbox of `la-boiste list`.
2. Run `la-boiste volume prune` and `la-boiste image prune`.
3. Remove the builder and its cache, as above.
4. Remove the CLI and its state. Without mise, use `rm ~/.local/bin/la-boiste` for the first line.

```sh
mise unuse -g github:axnic/la-boiste
rm -rf ~/.local/state/la-boiste
```

5. On macOS, look for [keychain items](#one-sandbox) that stay.
6. If nothing else uses msb, remove it with `msb self uninstall`. If not, `msb df` shows what it still holds.

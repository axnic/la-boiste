# How to change an environment

This guide shows how to apply a change of the configuration to an environment that already exists.

## Before you start

- You have an environment that runs. See [Your first sandbox with Claude Code](../getting-started.md).
- You know which part of the configuration to change. See [About the configuration](../configuration.md).
- Files outside the declared volumes are lost when `start` rebuilds an image or recreates the sandbox. Copy anything that you need.

## Steps

1. Edit the configuration of the environment, `Boistefile.cue`.

2. Check the configuration.

   ```text
   la-boiste check
   ```

   If the command fails, read the field and the reason in the error. Fix the configuration. Run `check` again.

3. Read the plan.

   ```text
   la-boiste plan
   ```

   Make sure that the plan shows the change that you want. The plan shows each value by name and source, not by value, and each command as written.

4. Optional. Copy the data of your volumes that you cannot get back. La boiste has no snapshot command.

5. Apply the change with `la-boiste start`. It follows the change, as the table below shows. It stops a running environment first when it must, so you do not need `stop` before it. If the change adds or changes a `from: command:` value, `start` asks you to approve it.

6. Check the state.

   ```text
   la-boiste status
   ```

   `status` shows no stale item when `start` applied the change.

## See a change before start

To see the effect of a change, run `plan`:

```text
la-boiste plan
```

`plan` shows only the changes since the last `start`, in one block for each resource, as `terraform plan` does (`+` add, `~` change, `-` remove), and ends with `Plan: N to add, N to change, N to remove, N to build.` With no change it prints `No changes: <name> is as at the last start.` `plan --all` shows everything. An image that is a Dockerfile (also a managed image) shows as a block with its `hash` (the first 12 hex digits of the hash of its inputs). A new hash shows as `~ hash = "<built>" -> "<new>"   # start rebuilds it`; a missing image as `+ hash = "<new>"   # to build`. When a command gives an input or an input is not resolved yet, the hash is `(known after start)`. An image with an existing reference shows as `image = "ghcr.io/x/y:1.2"`, with no hash. `NO_COLOR` and `--color auto|always|never` set the colours. To see it as a diagram, choose the format. The plan goes to the standard output, so redirect it to keep it:

```text
la-boiste plan --format svg > plan.svg
la-boiste plan --format mermaid > plan.mmd
```

The forms are `human` (default), `mermaid` and `svg`. Use `--dark` or `--light` to match your terminal. Green is added, orange is changed, and red with a dashed line is removed. Check that each new network opening and each new secret destination is expected. The [`plan` reference](commands.md#plan) lists the forms, what they need and what the diagram shows. `svg` needs Node and the npm package `pele`.

To build the new images before the restart, run `la-boiste build`. It starts nothing.

`start` and `rebuild` show the changes of the plan (the same blocks as `plan`) and the images to build, then ask `Validate N change(s) and N build(s)? [y/N]`. Answer `n` to cancel: nothing is built, stopped or started. With no terminal, the command prints one ID for each thing and exits with code 3: run the `la-boiste ... --allow-<id>` line that it prints. There is no `--yes`. See [Validation of changes](commands.md#validation-of-changes).

## Which command applies the change

| What you changed | What `start` does |
|---|---|
| The image: tools, packages, agent CLIs, dotfiles (`#mise` of `mise.#Sandbox`), Dockerfile, build network | Rebuilds the stale images and creates a new sandbox. |
| The size of the memory, the number of CPUs, the allow list, a volume or a mount, an environment variable of the sandbox | Creates a new sandbox. It does not rebuild the images. |
| The kind or the size of a volume that exists on the Host | Refuses and changes nothing. Copy the data, then run `la-boiste stop` and `la-boiste volume rm <env>_<volume>`, then `start`. See [Volume lifetime](../sandbox/reference.md#volume-lifetime). |
| The Git identity, the signing key, `knownHosts`, `files`, `sshAgent` or `provision` (see [Sandbox fields written at each start](../sandbox/reference.md#sandbox-fields-written-at-each-start)) | Does not rebuild the image. The CLI writes them at each start, with no new image. |
| A value that only the Daemon reads: a value source, a registry credential, an MCP server | Restarts the Daemon. |
| Nothing | Prints `Running already`. |

`la-boiste rebuild` is the explicit forced rebuild. Use it to rebuild the images when `start` sees no change.

Notes on the table:

- The Daemon reads the frozen copy of the last `start`. So each change needs a new `start`. Until then, the next SSH connection does not restart a dead Daemon. It tells you to run `start`.
- msb applies the network, the resources and the mounts when it creates the sandbox. So `start` creates a new sandbox for such a change. Until then, the old rules stay. A rule that you removed stays active. `status` reports `! Sandbox ... its configuration changed: start recreates it` or `! Config the file changed since the start`. Run `start` in both cases.
- `git` and its signing key are not in the image: the CLI writes `/etc/gitconfig` at each start. A change of `git`, or a new key in the file of `git.sign`, does not rebuild the image. Not tested: which command applies such a change to a sandbox that runs.
- A new commit on the dotfiles branch does not make the image stale. Run `la-boiste rebuild` to take it.
- A rebuild builds again only the image steps that changed.
- The staleness hash covers the Dockerfile text (written by the library `mise` for a managed image), the target, the arguments, the build rules and the context tree. It does not cover `knownHosts`, `files`, `sshAgent` and `provision`.
- Builds run one after the other (a lock file). Each build stops the builder MicroVM `lb-builder` at its end, and the next build starts it again. The CLI creates it again when `build.allowOutbound` or `build.resources` change. See [Builder](../sandbox/reference.md#builder).

## After a rebuild

- Only the declared volumes keep their files. This holds for `rebuild` and for a `start` that rebuilds or recreates the sandbox. The rest of the root file system is new.
- The sandbox has a new SSH host key. The Daemon handles the `known_hosts` file. See [Daemon reference](../daemon/reference.md#state-directory).
- The ADE must use the `ssh_config` of the state directory. If it uses another SSH configuration, the client can refuse the new key.
- The first connection accepts the new host key. See [About the design of the CLI](design.md#rebuild-gives-a-new-sandbox-identity).

## Apply a change after an update of the CLI

The CLI is strict. An update can refuse a field that it removed, and a new build can give a different image from the same configuration. See [About the configuration](../configuration.md#how-the-configuration-changes-with-the-cli).

1. Run `la-boiste check`. It tells you which fields the new CLI refuses.
2. Run `la-boiste plan`. It shows what the new CLI will do.
3. Run `la-boiste rebuild` to apply the new version to the sandbox. `start` does it only if an input of an image changed.

## If something fails

See [How to troubleshoot la boiste](troubleshooting.md).

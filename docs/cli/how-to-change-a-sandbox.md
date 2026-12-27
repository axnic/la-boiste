# How to change a sandbox

This guide shows how to apply a change of the configuration to a sandbox that already exists.

> **In short.** Edit `Boistefile.cue`, run `la-boiste check` and `la-boiste plan`, then `la-boiste start`. `start` shows the changes, asks you to approve them, and rebuilds the images or creates a new main MicroVM when it must. Only the declared volumes keep their files.
>
> Sections: [steps](#steps) · [add a tool](#add-a-tool-to-the-image) · [a file from another person](#apply-a-boistefile-from-another-person) · [see a change](#see-a-change-before-start) · [start now, build later](#start-now-build-later) · [which command](#which-command-applies-the-change) · [update the tools](#update-the-tools-and-the-agent-clis) · [after a rebuild](#after-a-rebuild) · [after a CLI update](#apply-a-change-after-an-update-of-the-cli)

## Before you start

- You have a sandbox that runs. See [Your first sandbox with Claude Code](../getting-started.md).
- You know which part of the configuration to change. See [About the configuration](../configuration.md).
- Files outside the declared volumes are lost when `start` rebuilds an image or recreates the main MicroVM. Copy anything that you need (see [Files and code in and out with no forge](commands.md#files-and-code-in-and-out-with-no-forge)). Or move the files into a declared volume (`mv` in the sandbox) before the change.

## Steps

An AI agent shows you the plan before it says that the change is done: [Agent guide](../agent-guide.md#protocol).

1. Edit the configuration of the sandbox, `Boistefile.cue`.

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

4. Optional. Back up the data of your volumes that you cannot get back. La boiste has no snapshot command. With the sandbox running, copy a volume out with `ssh -F ~/.local/state/la-boiste/<name>/ssh_config <name> 'tar -c -C ~/work .' | tar -x -C <empty folder>`, for the volume `work`. See [Files and code in and out with no forge](commands.md#files-and-code-in-and-out-with-no-forge). Not known: that a copy of the folder `~/.microsandbox/volumes/<name>_<volume>` of a stopped sandbox is a supported backup.

5. Apply the change with `la-boiste start`. It follows the change, as the table below shows. It stops a running sandbox when it must, after it builds the changed images, so you do not need `stop` before it. If the change adds or changes a `from: command:` value, `start` asks you to approve it.

6. Check the state.

   ```text
   la-boiste status
   ```

   `status` shows no stale item when `start` applied the change.

## Go back to the previous configuration

La boiste has no undo command. To keep the way back, copy the file before you edit it.

1. Before the change: `cp Boistefile.cue Boistefile.cue.bak`. If the change touches data, copy the volume out as in step 4 above.
2. To go back, put the old file back: `cp Boistefile.cue.bak Boistefile.cue`. Run `la-boiste check`, then `la-boiste plan`, then `la-boiste start`. Read the plan: it shows what `start` changes to return to the old file. If the change touched an input of the image, `start` builds the image again. This needs the network, and it can give other versions of what the file does not pin (see [Image](../sandbox/reference.md#image)).
3. If you copied a volume, start the sandbox, then copy the data back with `tar` (see [Files and code in and out with no forge](commands.md#files-and-code-in-and-out-with-no-forge)): `tar -c -C <folder of the copy> . | ssh -F ~/.local/state/la-boiste/<name>/ssh_config <name> 'tar -x -C <mount path>'`. Not known: no run of this restore was recorded.
4. A volume that the old file does not declare is `undeclared`: la boiste keeps it and does not mount it. See [Volume lifetime](../sandbox/reference.md#volume-lifetime). A volume that the new file added stays on the Host after you go back: `la-boiste volume ls` shows it, and `la-boiste volume prune` removes it.

## Add a tool to the image

1. For a language, add `lang.<language>.#use`, for example `lang.go.#use`: it installs the tool and opens its hosts (see [Languages](../boiste-library.md#languages)). For another tool, add it to `tools`. The key format is in the `tools` row of the [Sandbox reference](../sandbox/reference.md#image). With `dotfiles`, add the tool to `[tools]` of the mise configuration of the repository instead. Then set `ref` to the new tag and run `start`, or run `rebuild` for a branch.
2. A tool in `tools` opens no download host. Add the hosts of its source to `#mise.buildOutbound`: the library adds the hosts of mise itself only. To find the source, read the entry of the tool in the [mise registry](https://mise.jdx.dev/registry.html) and its backend, for example for `neovim` or `tmux`.
3. Run `la-boiste check`, `la-boiste plan`, then `la-boiste start`. `start` rebuilds the image.

## Apply a Boistefile from another person

1. Keep a copy of your file: `cp Boistefile.cue Boistefile.cue.bak`.
2. Put the new file in its place, as `Boistefile.cue`.
3. In the new file, keep your `name`, your `volumes` and your `mounts`. A volume that the new file does not declare becomes `undeclared`, and `la-boiste volume prune` deletes its data (see [Volume lifetime](../sandbox/reference.md#volume-lifetime)).
4. Run `la-boiste check`, then `la-boiste plan`. Read each change (see [How to describe the access of a sandbox](../sandbox/how-to-describe-the-access-of-a-sandbox.md)). The plan shows a change of the managed image only as a new `hash`. To see the tools and the packages, run `diff Boistefile.cue.bak Boistefile.cue` (see [plan](commands.md#plan)). Then run `la-boiste start`.

## See a change before start

To see the effect of a change, run `plan`:

```text
la-boiste plan
```

`plan` shows only the changes since the last `start`, in one block for each resource, as `terraform plan` does (`+` add, `~` change, `-` remove), and ends with `Plan: N to add, N to change, N to remove, N to build.` With no change it prints `No changes: <name> is as at the last start.` `plan --all` shows everything. An image that is a Dockerfile (also a managed image) shows as a block with its `hash` (the first 12 hex digits of the hash of its inputs). A new hash shows as `~ hash = "<built>" -> "<new>"   # start rebuilds it`; a missing image as `+ hash = "<new>"   # to build`. When a command gives an input or an input is not resolved yet, the hash is `(known after start)`. An image with an existing reference shows as `image = "ghcr.io/x/y:1.2"`, with no hash. When the image changed, the plan shows the lines of the Dockerfile that changed under the hash: see [plan](commands.md#plan). `NO_COLOR` and `--color auto|always|never` set the colours. To see it as a diagram, choose the format. The plan goes to the standard output, so redirect it to keep it:

```text
la-boiste plan --format html > plan.html
la-boiste plan --format mermaid > plan.mmd
```

The forms are `human` (default), `mermaid` and `html` (a web page: open the file in a browser). Use `--dark` or `--light` to match your terminal. Green is added, orange is changed, and red with a dashed line is removed. Check that each new network opening and each new secret destination is expected. The [`plan` reference](commands.md#plan) lists the forms and what the diagram shows.

To build the new images with no restart, run `la-boiste build`. It starts nothing.

`start` and `rebuild` show the changes of the plan (the same blocks as `plan`) and the images to build, then ask `Validate N change(s) and N build(s)? [y/N]`, or `[y/n/(S)kip build]` when every image exists (see [Start now, build later](#start-now-build-later)). Enter is then `s`. Answer `n` to cancel: nothing is built, stopped or started. With no terminal, the command prints one ID for each thing and exits with code 3: run the `la-boiste ... --allow-<id>` line that it prints. There is no `--yes`. See [Validation of changes](commands.md#validation-of-changes).

## Start now, build later

Use this when a change needs a build and you do not want to wait for it. Every image must be built one time already.

1. Run `la-boiste start --skip-build`, or run `la-boiste start` and answer `s` to the last question. The other changes apply. See [Start with no build](commands.md#start-with-no-build) for what replaces the main MicroVM.
2. Later, optional: run `la-boiste build`. It builds the images while the sandbox runs.
3. Run `la-boiste start`. It uses the new images.

## Which command applies the change

| What you changed | What `start` does |
|---|---|
| The image: tools, packages, agent CLIs, dotfiles (`#mise` of `mise.#Sandbox`), Dockerfile, build network | Rebuilds the stale images and creates a new main MicroVM. |
| The size of the memory, the number of CPUs, the allow list, a volume or a mount, an environment variable of the sandbox | Creates a new main MicroVM. It does not rebuild the images. |
| The kind or the size of a volume that exists on the Host | Refuses and changes nothing. [Copy the data](commands.md#files-and-code-in-and-out-with-no-forge), then run `la-boiste stop` and `la-boiste volume rm <name>@<volume>`, then `start`. See [Volume lifetime](../sandbox/reference.md#volume-lifetime). |
| The Git identity, the signing key, `knownHosts`, `files`, `sshAgent` or `provision` (see [Sandbox fields written at each start](../sandbox/reference.md#sandbox-fields-written-at-each-start)) | Does not rebuild the image. The CLI writes them at each start, with no new image. |
| A value that only the Daemon reads: a value source, a registry credential, an MCP server | Restarts the Daemon. |
| Nothing | Prints `Running already`. |

`la-boiste rebuild` is the explicit forced rebuild. Use it to rebuild the images when `start` sees no change.

Notes on the table:

- The Daemon reads the frozen copy of the last `start`. So each change needs a new `start`. An SSH connection does not apply it (see [Daemon reference](../daemon/reference.md#process)).
- msb applies the network, the resources and the mounts when it creates the main MicroVM. So `start` creates a new main MicroVM for such a change. Until then, the old rules stay. A rule that you removed stays active. `status` reports `! Sandbox ... its configuration changed: start recreates it` or `! Config the file changed since the start`. Run `start` in both cases.
- `git` and its signing key are not in the image: the CLI writes `/etc/gitconfig` at each start. A change of `git`, or a new key in the file of `git.sign`, does not rebuild the image. Not known: which command applies such a change to a sandbox that runs.
- A new commit on the dotfiles branch does not make the image stale. Run `la-boiste rebuild` to take it.
- A rebuild without `--no-cache` takes the unchanged image steps from the layer cache.
- The staleness hash covers the Dockerfile text (written by the library `mise` for a managed image), the target, the arguments, the build rules and the context tree. It does not cover `knownHosts`, `files`, `sshAgent` and `provision`.
- Builds run one after the other (a lock file). Each build stops the builder MicroVM `lb-builder` at its end, and the next build starts it again. The CLI creates it again when `build.allowOutbound` or `build.resources` change. See [Builder](../sandbox/reference.md#builder).

## Update the tools and the agent CLIs

`start` does not take a newer version of what the file does not pin: see the row `Build cache` of [Image](../sandbox/reference.md#image).

A new terminal of a managed image can show the updates of the tools and of the agent CLIs (see [Login message](../sandbox/reference.md#login-message)). Optional: for this check, add `mise-versions.jdx.dev:443` and `registry.npmjs.org:443` to `sandbox.allowOutbound`. The sandbox can then send data to these hosts, and the npm registry also accepts publications.

There are two ways to update:

- All, also the agent CLIs: on the Host, run `la-boiste rebuild --no-cache`. Every step of the builds runs again, so the builds take longer than with the cache. Only the declared volumes keep their files (see [After a rebuild](#after-a-rebuild)). The agent cannot update the agent CLIs: `root` installs them in the image.
- The mise tools only: in the sandbox, run `mise upgrade`. It acts at once, with no rebuild. It needs the download hosts of the tools in `sandbox.allowOutbound`. It changes this main MicroVM only, not the image: a new main MicroVM (`rebuild`, or a `start` that recreates it) has the version of the image again.

Do not use `build --no-cache` for this: see [build](commands.md#build).

## After a rebuild

- Only the declared volumes keep their files. This holds for `rebuild` and for a `start` that rebuilds or recreates the main MicroVM. The rest of the root file system is new.
- A new main MicroVM keeps the SSH host key of the sandbox (the file `host_key` of the state directory). The first rebuild after an upgrade from a version with no `host_key` gives one new key. See [Daemon reference](../daemon/reference.md#state-directory).
- The ADE must use the `ssh_config` of the state directory. If it uses another SSH configuration, the client can refuse the key.
- The Daemon deletes `known_hosts`, and the client accepts the same key again. See [About the design of the CLI](design.md#rebuild-gives-a-new-main-microvm-identity).

## Apply a change after an update of the CLI

The CLI is strict. An update can refuse a field that it removed, and a new build can give a different image from the same configuration. See [About the configuration](../configuration.md#how-the-configuration-changes-with-the-cli).

1. Run `la-boiste check`. It tells you which fields the new CLI refuses.
2. Run `la-boiste plan`. It shows what the new CLI will do.
3. Run `la-boiste rebuild` to apply the new version to the sandbox. `start` does it only if an input of an image changed.
4. If you ran `rebuild` in step 3, the Daemon has the new version. If not, run `la-boiste stop`, then `la-boiste start`.

To go back to an older CLI, install the older release with the steps of [Install la-boiste from a release archive](how-to-install.md#install-la-boiste-from-a-release-archive), with the tag of that release. Not known: that an older CLI reads the state directory of a newer one.

If you also update msb, stop each sandbox before you install. The order is in [Update msb](how-to-install.md#update-msb).

## If something fails

See [How to troubleshoot la boiste](troubleshooting.md).

---
titre: How to change an environment
statut: draft
date: 2026-12-20
auteur: Alexandre
---

# How to change an environment

This guide shows how to apply a change of the configuration to an environment that already exists.

## Before you start

- You have an environment that runs. See [Your first sandbox with Claude Code](../getting-started.md).
- You know which part of the configuration to change. See [About the configuration](../configuration.md).
- Files outside the declared volumes are lost at a rebuild. Copy anything that you need.

## Steps

1. Edit the configuration of the environment, `la-boiste.cue` by default.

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

4. Optional. Copy the data of your volumes that you cannot get back. The first version has no snapshot command.

5. Apply the change. Use the table below to choose. `rebuild` stops a running environment first, so you do not need `stop` before it. If the change adds or changes a `from: command:` value, `start` and `rebuild` ask you to approve it.

6. Check the state.

   ```text
   la-boiste status
   ```

   `status` reports a stale image or a stale sandbox until you run `rebuild`. The CLI does not rebuild on its own.

## Which command applies the change

| What you changed | Command |
|---|---|
| A value source or a registry credential | `la-boiste stop`, then `la-boiste start` |
| The image: tools, packages, agent CLIs, dotfiles, Dockerfile, build network | `la-boiste rebuild` |
| The size of the memory, the number of CPUs | `la-boiste rebuild` |
| The allow list | `la-boiste rebuild` |
| A volume or a mount | `la-boiste rebuild` |

Notes on the table:

- The Daemon reads the frozen copy of the last `start`. So each change needs a new `start` or a `rebuild`. Until then, the next SSH connection does not restart a dead Daemon. It tells you to run `start`.
- msb applies the network, the resources and the mounts when it creates the sandbox. `status` and `start` report a stale sandbox. Until the rebuild, the old rules stay. A rule that you removed stays active.
- A new commit on the dotfiles branch does not make the image stale. Run `la-boiste rebuild` to take it.
- A rebuild builds again only the image steps that changed.

## After a rebuild

- Only the declared volumes keep their files. The rest of the root file system is new.
- The sandbox has a new SSH host key. The Daemon handles the `known_hosts` file. See [Daemon reference](../daemon/reference.md#state-directory).
- The ADE must use the `ssh_config` of the state directory. If it uses another SSH configuration, the client can refuse the new key.
- The first connection accepts the new host key. See [About the design of the CLI](design.md#rebuild-gives-a-new-sandbox-identity).

## Apply a change after an update of the CLI

The CLI is strict. An update can refuse a field that it removed, and a new build can give a different image from the same configuration. See [About the configuration](../configuration.md#how-the-configuration-changes-with-the-cli).

1. Run `la-boiste check`. It tells you which fields the new CLI refuses.
2. Run `la-boiste plan`. It shows what the new CLI will do.
3. Run `la-boiste rebuild` to apply the new version to the sandbox.

## If something fails

See [How to troubleshoot la boiste](troubleshooting.md).

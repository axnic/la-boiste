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

1. Edit the configuration of the environment.

2. Check the configuration.

   ```text
   la-boiste check
   ```

   If the command fails, read the field and the reason in the error. Fix the configuration. Run `check` again.

3. Read the plan.

   ```text
   la-boiste plan
   ```

   Make sure that the plan shows the change that you want. The plan shows each secret by name and source, not by value.

4. Optional. Stop the sandbox, then make a disk snapshot, to go back if the change is wrong.

   ```text
   la-boiste stop
   la-boiste snapshot create <name>
   ```

   Do not use a snapshot as a safety net yet: nobody knows if it holds the named volumes. See [How to use snapshots](../sandbox/how-to-use-snapshots.md).

5. Apply the change. Use the table below to choose. `rebuild` stops a running environment first, so you do not need `stop` before it.

6. Check the state.

   ```text
   la-boiste status
   ```

## Which command applies the change

| What you changed | Command |
|---|---|
| A secret source or a registry credential | `la-boiste stop`, then `la-boiste start` |
| The image: tools, packages, agent CLIs, dotfiles | `la-boiste rebuild` |
| The size of the memory, the number of CPUs | `la-boiste rebuild` |
| The allowed domains | `la-boiste rebuild` |
| A volume | `la-boiste rebuild` |

Notes on the table:

- The Daemon reads the secrets when it starts. So a change of a secret needs a restart of the Daemon.
- The prototype applied the memory, the CPUs and the allowed domains when it created the sandbox. Whether a running sandbox can take a new value is not tested. Use `rebuild` to be sure.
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

# How to connect an ADE to a sandbox

This guide shows how to connect an ADE, for example Orca, to the sandbox of an environment over SSH. La boiste gives the SSH target. The ADE does all the other work: worktrees, agent sessions and port forwarding.

Orca is the only ADE that is verified, through its server and its `orca` CLI. The status of the other ADEs is not known. See [Verification status](../verification.md#platforms-and-resources).

## Before you start

- The environment runs. See [How to start and stop a sandbox](how-to-start-and-stop-a-sandbox.md).
- The ADE can connect to a remote machine over SSH, and it can use an SSH configuration file.
- The sandbox has enough memory for the server of the ADE. See [Give the sandbox enough memory](#give-the-sandbox-enough-memory).

> **In short.** Give the sandbox 3G of memory or more, take the SSH target from the `ssh_config` file of the state directory, and add it in the ADE as a remote machine. Put the data of the ADE server and the worktrees in volumes. Only Orca is verified.
>
> Sections: [memory](#give-the-sandbox-enough-memory) · [SSH target](#find-the-ssh-target) · [Orca](#connect-orca) · [before a rebuild](#before-a-rebuild) · [after a rebuild](#after-a-rebuild) · [shell without the ADE](#open-a-shell-without-the-ade)

## Give the sandbox enough memory

The Orca server uses about 520 MB of memory. It ran with 3G and with 4G. The default of la boiste, 2G, is not known to work with Orca. Set 3G or more in `Boistefile.cue`:

```cue
sandbox: resources: memory: "3G"
```

Then run `la-boiste start`. It creates a new sandbox with the new memory. The volumes stay. The other values are in the [Sandbox reference](reference.md#resources).

## Find the SSH target

The CLI writes an `ssh_config` file in the [state directory](../glossary.md#state-directory) of the environment. This file holds the host name of the sandbox, the user `agent` and the `ProxyCommand`. The `ProxyCommand` runs `la-boiste -c <file> connect` with the absolute path of the configuration file, so it works from any folder. `connect` opens the msb SSH stream into the sandbox. The CLI does not edit `~/.ssh`.

1. Find the `ssh_config` file. `start` prints its path on its last line, for example `ssh config: ~/.local/state/la-boiste/quickstart/ssh_config`. On macOS, the path is `~/.local/state/la-boiste/<name>/ssh_config`. The rule is in the [Daemon reference](../daemon/reference.md#state-directory).
2. Read the host name in the `ssh_config` file. It is the name of the environment.
3. Test the target from a terminal of the Host:

   ```text
   ssh -F <state directory>/ssh_config <host name> true
   ```

   The command exits with code 0.

## Authentication

You do not give a key to the ADE. At `start`, the CLI makes one login key for the environment and registers it in msb. The `ssh_config` of the state directory uses this key. `la-boiste remove` deletes the key and its registration. The files and the registration are in [CLI and the Host](../cli/host-integration.md#ade-login-key).

## Connect a generic ADE

1. In the ADE, add a remote machine over SSH.
2. Give the ADE the `ssh_config` file of the state directory and the host name. Do not copy the entry into `~/.ssh/config`: there, it gets the options of your other entries, for example `ForwardAgent yes` in `Host *`. The options of the file are in [CLI and the Host](../cli/host-integration.md#files-that-the-cli-writes).
3. Connect. The ADE opens a session as `agent`.
4. To reach a server in the sandbox, for example a web application, use the port forwarding of the ADE. La boiste has no port forwarding feature. Without an ADE, see [Reach a server in the sandbox without an ADE](#reach-a-server-in-the-sandbox-without-an-ade).

If the connection fails and the message tells you to run `start`, you edited the file since the last `start`. Run `la-boiste start` on the Host, then connect again. The rule is in [Daemon reference](../daemon/reference.md#process).

### VS Code Remote-SSH

Not known. These settings come from the [VS Code Remote Development FAQ](https://code.visualstudio.com/docs/remote/faq), read on 2026-12-23.

- Set `remote.SSH.configFile` to `<state directory>/ssh_config`, and connect to the host name of the environment. VS Code then reads this file only: your other SSH hosts and other environments are not in its list. Do not add an `Include` line for this file to `~/.ssh/config`: the options of your other entries, for example `ForwardAgent yes` in `Host *`, would apply to it, and the sandbox would get the whole SSH agent of the Host.
- VS Code downloads its server on the remote machine by default. The documentation gives the hosts `update.code.visualstudio.com` and `vscode.download.prss.microsoft.com`, on port 443. Two choices:
  - Set `remote.SSH.localServerDownload` to `always`. VS Code downloads the server on the Host and copies it over SSH. The sandbox needs no rule for it.
  - Or add the two hosts to `allowOutbound`, with port 443.
- Not known: the memory that the VS Code server needs. The value for Orca is in [Give the sandbox enough memory](#give-the-sandbox-enough-memory).
- Extensions from the Marketplace need `marketplace.visualstudio.com` and `*.gallerycdn.vsassets.io`. What a wildcard rule matches is not known. An extension can also come from a VSIX file.

## Connect Orca

Orca is the example ADE. It copies its Linux server into the remote machine, starts it, and reaches it through an SSH port forward.

1. Declare a volume for the data of the Orca server and a volume for the worktrees. Orca puts its worktrees in `~/orca/workspaces`, so mount a volume on `/home/agent/orca`. A rebuild then keeps them. See [Sandbox reference](reference.md#storage).

   ```cue
   volumes: {
       orca:  {kind: "dir"} // worktrees
       orcad: {kind: "dir"} // data of the Orca server
   }
   sandbox: mounts: {
       "/home/agent/orca":   volumes.orca
       "/home/agent/.orcad": volumes.orcad
   }
   ```

   The path `/home/agent/.orcad` comes from [experiment 09](../experimentations/09-end-to-end/DESIGN.md), where the test set `ORCA_USER_DATA`. The path that the Orca application uses is not known.
2. In the Orca application, open Settings, then Hosts, and add an SSH remote machine. Use the environment name as the host name, the file `<state directory>/ssh_config` as the SSH config file (not `~/.ssh/config`), and `agent` as the user.
3. Connect. Orca deploys its server in the sandbox and opens the port forward. The install needs no `allowOutbound` entry: Orca copies the server over `scp`.
4. Add a repository under `/home/agent/work`, then create the worktrees and the agent sessions in Orca.

No `orca` CLI command adds an SSH target. The steps in the interface come from the Orca settings.

The Orca server in the sandbox ignores `TERM`. `la-boiste stop` waits the 30 s grace, then kills it. A stop takes about 34 s.

## Open a shell without the ADE

Run `la-boiste ssh`. It uses the same `ssh_config` as the ADE. You are the user `agent`.

The CLI has no root login. When the image has `docker`, the user `agent` is equal to `root` through the group `docker`. See [Sandbox reference](reference.md#users-and-rights).

## Reach a server in the sandbox without an ADE

Use the local port forwarding of SSH. For example, a web server listens on port 80 in the sandbox. Run this command in a terminal of the Host:

```text
ssh -F <state directory>/ssh_config -L 8080:localhost:80 <host name>
```

Then open `http://localhost:8080` on the Host. The forward stays open while the SSH session stays open. The short form is `la-boiste ssh <name> -L 8080:localhost:80`: see [`ssh`](../cli/commands.md#ssh).

- By default, the SSH client listens on the loopback addresses of the Host only (`127.0.0.1` and `::1`). Other machines cannot reach port 8080.
- The forward is an inbound flow. It needs no `allowOutbound` rule.
- A forward from the sandbox to the Host (`ssh -R`) does not work: the msb SSH server answers "remote port forwarding failed" (verified 2026-12-23, msb 0.8.5). Only `-L` works.

## Before a rebuild

Close the ADE and the IDE that connect to the sandbox, or disconnect their SSH host. Close also the open `ssh` sessions. Do this before `rebuild`, and before a `start` that creates a new sandbox. The environment runs during the build: you can wait for the line `Image` `Built` of the last image. Connect again when the command ends.

An ADE or an IDE connects again by itself. From the end of the build to the end of the command, la boiste refuses the new connections, so the ADE can show an error. This refusal needs the new `ssh_config`: an environment that an older CLI started does not refuse them at the first `rebuild`. A new connection can then start the old sandbox again, and the rebuild can end with the old sandbox still in use.

## After a rebuild

After `rebuild`, the sandbox has the same name and the same SSH host key: the CLI keeps one key for each environment. The reason is in [Rebuild gives a new sandbox identity](../cli/design.md#rebuild-gives-a-new-sandbox-identity). The ADE must keep working with no step. The steps below are for two cases that give a new key: the first rebuild after an upgrade (the sandbox was created before the CLI kept the key), and `remove` of the environment. An ADE that keeps its own record of the host can then say that this is not the same machine, and refuse the connection or lose it. The CLI cannot change a record that the ADE owns.

1. Check if the ADE reads the `ssh_config` of the state directory (see [Find the SSH target](#find-the-ssh-target)). If it does, the client accepts the key and you do nothing. See the [Daemon reference](../daemon/reference.md#state-directory).
2. If the ADE keeps its own record of the host (its own `known_hosts`, a stored fingerprint or a remote id), remove the old entry for this host in the ADE.
3. Connect again. The ADE accepts the new key and keeps it.

The volumes stay after a rebuild, so the data of the ADE server and the worktrees stay (see [Connect Orca](#connect-orca)).

| ADE | How it keeps the record of the host |
|---|---|
| Orca | Not known |
| VS Code Remote-SSH | Not known |
| Other ADEs | Not known |

Status: [Verification status](../verification.md#daemon-storage-and-ade). For the message of the SSH client, see [Troubleshooting](../cli/troubleshooting.md#ssh-says-that-the-remote-host-identification-changed).

## Check the result

- The ADE shows a session in the sandbox as `agent`.
- If the file declares a signing key (`sshAgent`, which `git.sign` of `#mise` sets), `echo $SSH_AUTH_SOCK` in a terminal of the ADE shows `/run/lb/ssh-agent.sock`. With no signing key, the sandbox has no SSH agent, and the variable is empty.

## Related

- [How to run parallel agents](how-to-run-parallel-agents.md)
- [Network reference](network-reference.md#inbound-flows)
- [How to troubleshoot la boiste](../cli/troubleshooting.md)

---
titre: How to connect an ADE to a sandbox
statut: draft
date: 2026-12-20
auteur: Alexandre
---

# How to connect an ADE to a sandbox

This guide shows how to connect an ADE, for example Orca, to the sandbox of an environment over SSH. La boiste gives the SSH target. The ADE does all the other work: worktrees, agent sessions and port forwarding.

## Before you start

- The environment runs. See [How to start and stop a sandbox](how-to-start-and-stop-a-sandbox.md).
- The ADE can connect to a remote machine over SSH, and it can use an SSH configuration file.
- The sandbox has enough memory for the server of the ADE. The Orca server does not start with the default memory of msb. The tests used 3G and 4G, and the Orca server started. With 4G, the sandbox used 604 MB with 2 agents and the Orca server. The default of la boiste, 2G, is not tested with the Orca server. If the server stops with an out-of-memory error, set the memory to 3G. The values are in the [Sandbox reference](reference.md#resources).

## Find the SSH target

The CLI writes an `ssh_config` file in the [state directory](../glossary.md#state-directory) of the environment. This file holds the host name of the sandbox, the user `agent` and the `ProxyCommand`. The `ProxyCommand` runs `la-boiste -c <file> connect` with the absolute path of the configuration file, so it works from any folder. `connect` opens the msb SSH stream into the sandbox. The CLI does not edit `~/.ssh`.

1. Find the state directory. Its location is in the [Daemon reference](../daemon/reference.md#state-directory).
2. Read the host name in the `ssh_config` file.
3. Test the target from a terminal of the Host:

   ```text
   ssh -F <state directory>/ssh_config <host name> true
   ```

   The command exits with code 0.

## Authentication

You do not give a key to the ADE. At `start`, the CLI makes one login key for the environment and registers it in msb. The `ssh_config` of the state directory uses this key. `la-boiste remove` deletes the key and its registration. The files and the registration are in [CLI and the Host](../cli/host-integration.md#ade-login-key).

## Connect a generic ADE

1. In the ADE, add a remote machine over SSH.
2. Give the ADE the `ssh_config` file of the state directory and the host name. Do not copy the entry into `~/.ssh/config`.
3. Connect. The ADE opens a session as `agent`.
4. To reach a server in the sandbox, for example a web application, use the port forwarding of the ADE. La boiste has no port forwarding feature.

If the Daemon is dead, `la-boiste connect` starts it again before it opens the stream. It does this only while the configuration file equals the frozen copy of the last `start`. If you edited the file since that `start`, the connection fails and the message tells you to run `start`. Run `la-boiste start` on the Host, then connect again.

## Connect Orca

Orca is the example ADE. It copies its Linux server into the remote machine, starts it, and reaches it through an SSH port forward.

1. Declare a volume for the data of the Orca server and a volume for the worktrees. Orca puts its worktrees in `~/orca/workspaces`, so mount a volume on `/home/agent/orca`. A rebuild then keeps them. See [Sandbox reference](reference.md#storage).
2. In the Orca application, open Settings, then Hosts, and add an SSH remote machine. Use the environment name as the host name, the file `<state directory>/ssh_config` as the SSH config file (not `~/.ssh/config`), and `agent` as the user.
3. Connect. Orca deploys its server in the sandbox and opens the port forward. The install needs no `allowOutbound` entry: Orca copies the server over `scp`.
4. Add a repository under `/home/agent/work`, then create the worktrees and the agent sessions in Orca.

No `orca` CLI command adds an SSH target. The tests started the real Orca server over `ssh -F <state directory>/ssh_config` and drove it with the real `orca` CLI as a stand-in. Not tested: adding the host in the Orca application itself, so the steps in the interface come from the Orca settings, not from a run.

The Orca server in the sandbox ignores `TERM`. `la-boiste stop` waits the 30 s grace, then kills it. A stop takes about 34 s.

## Open a shell without the ADE

Run `la-boiste ssh`. It uses the same `ssh_config` as the ADE. You are the user `agent`.

The CLI has no root login. When the image has `docker`, the user `agent` is equal to `root` through the group `docker`. See [Sandbox reference](reference.md#users-and-rights).

## After a rebuild

A rebuild gives the sandbox a new SSH host key. The client accepts the new key when the ADE uses the `ssh_config` of the state directory. See the [Daemon reference](../daemon/reference.md#state-directory).

## Check the result

- The ADE shows a session in the sandbox as `agent`.
- In a terminal of the ADE, `echo $SSH_AUTH_SOCK` shows `/run/lb/ssh-agent.sock`.

## Related

- [How to run parallel agents](how-to-run-parallel-agents.md)
- [Network reference](network-reference.md#inbound-flows)
- [How to troubleshoot la boiste](../cli/troubleshooting.md)

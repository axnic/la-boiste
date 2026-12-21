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
- The sandbox has enough memory for the server of the ADE. The Orca server does not start with the default memory of msb. The default of la boiste, 3G, is enough. The values are in the [Sandbox reference](reference.md#resources).

## Find the SSH target

The CLI writes an `ssh_config` file in the [state directory](../glossary.md#state-directory) of the environment. This file holds the host name of the sandbox, the user `agent` and the `ProxyCommand`. The `ProxyCommand` runs `la-boiste connect`, which opens the msb SSH stream into the sandbox. The CLI does not edit `~/.ssh`.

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

1. Declare a volume for the data of the Orca server and a volume for the worktrees. A rebuild then keeps them. See [Sandbox reference](reference.md#storage).
2. In Orca, add a remote machine with the `ssh_config` of the state directory and the host name.
3. Connect. Orca deploys its server in the sandbox and opens the port forward.
4. Create the worktrees and the agent sessions in Orca.

The tests did not use the Orca desktop application. They did the same SSH steps with the Orca server and the `orca` CLI. How the Orca application reads an SSH configuration file was not tested.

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

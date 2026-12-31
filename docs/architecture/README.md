# Architecture

This folder explains how the parts of la boiste fit together.

- This page: overview, words, msb, inside a sandbox.
- [Builder](builder.md): how an image is built.
- [Daemon](daemon.md): the Host process of a sandbox, and the files on the Host.
- [Connections](connections.md): the vsock channel, SSH, MCP and the registry proxy.
- [Lifecycle](lifecycle.md): `start`, `stop`, `rebuild`, `remove`, and what is kept.

## Overview

```mermaid
flowchart LR
  ADE -- SSH --> CLI
  CLI -- starts --> Daemon
  CLI -- builds in --> Builder
  CLI -- SSH stream --> msb
  Daemon -- drives --> msb
  msb --> Sandbox[Sandbox MicroVM]
  msb --> MCP[MCP MicroVMs]
  Sandbox -- vsock --> Daemon
  Sandbox -- allowed domains --> Internet
```

The CLI and the [Daemon](daemon.md#daemon) run on your Host. The agent runs in the sandbox MicroVM, which has no
network route to the Host: it reaches the Daemon through one [vsock channel](connections.md#channel). [msb](#msb) runs
the MicroVMs. The [words](#words) are below.

## Words

| Word | Meaning |
|---|---|
| Host | Your computer. |
| sandbox | Everything that one Boistefile makes. The agent works in its main MicroVM. |
| MicroVM | A small virtual machine with its own kernel. |
| Daemon | The Host process that serves one running sandbox. |
| Toolset | The side tools of the [sandbox](#overview): registry access and MCP servers. |
| builder | The MicroVM that builds images. All sandboxes share it. |
| managed image | The image that the `mise` library writes for you. |
| ADE | The application that connects to the sandbox over SSH and runs agent sessions, for example Orca. |

## msb

[msb](../choices.md#msb) (microsandbox) is the MicroVM manager that la boiste drives.

| msb does | la boiste adds |
|---|---|
| Runs MicroVMs, keeps images and volumes | One file that describes them, the image build, your approval of each change |
| [Filters the network](../security/network.md#network), outside the MicroVM | The allow list from your file |
| Keeps the real value of each secret on the Host | The sources that read each value |

msb keeps its data in `~/.microsandbox`, or in `MSB_HOME`. See [the boundaries](../security/README.md#boundaries),
[versions](../compatibility.md) and [update](../day-2/update.md).

## Inside

Every image gets these paths, each one only when your file needs it.

| Path | Content |
|---|---|
| `/run/lb/ssh-agent.sock` | The filtered SSH agent. Login shells get it in `SSH_AUTH_SOCK`. |
| `/etc/ssh/ssh_known_hosts` | The keys of `knownHosts`. |
| `/etc/la-boiste/mcp.json` | The MCP servers to declare in your agent. |
| `/usr/local/bin/lbguest` | The command that reaches a stdio MCP server. |
| `/.msb/tls/ca.pem` | The CA of msb, when the sandbox has an allow list. |

msb decrypts HTTPS with that CA, adds the CA to the system bundle and sets `SSL_CERT_FILE`, `REQUESTS_CA_BUNDLE`,
`CURL_CA_BUNDLE` and `NODE_EXTRA_CA_CERTS`. `su - agent` drops these variables:
see [troubleshooting](../day-2/troubleshooting.md).

### Login user

| `image` | SSH login |
|---|---|
| Built: [managed image](../configuration/mise.md) | `agent`, which the image creates |
| Built: [your Dockerfile](../configuration/image.md#image) | `agent`, which your Dockerfile must create |
| Existing image | `root` |

[Issue #6](https://github.com/axnic/la-boiste/issues/6) tracks a setting for this.

In your Dockerfile, create the user and group `agent` with UID and GID 1000 and the home `/home/agent`. la boiste uses
this user for:

- the SSH login, and the `check` commands of the reminders;
- the owner of the volumes and `files` under `/home/agent`, and of the SSH agent socket;
- the processes that `stop` ends cleanly.

`provision` steps do not use the login user. They run as the default user of the image: keep it `root`.

> [!WARNING]
> With an existing image, `stop` does not ask your `root` processes to exit. The MicroVM stops under them.

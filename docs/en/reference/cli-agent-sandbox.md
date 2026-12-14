# Reference: agent-sandbox CLI

This page lists the commands of `la-boiste-agent`, the program that runs in the agent-sandbox.

`la-boiste-agent` is the only binary in the image. It lives at `/usr/local/bin/la-boiste-agent`. `mise run build` also compiles it on the host, in `bin/la-boiste-agent`.

Related pages:

- [User CLI](cli-utilisateur.md): the host commands.
- [`status` lines](statut.md).
- [`motd` sheet](ux/motd.md).
- [Role of `la-boiste-agent`](../explanation/lieux/cli-agent-sandbox.md) and [the agent-sandbox](../explanation/lieux/agent-sandbox.md).

## Syntax

```text
la-boiste-agent <command> [options]
```

With no argument or with `--help`, the command prints the help (code 0).

## Command inventory

| Command   | Role                                      | Shown in help |
| --------- | ----------------------------------------- | ------------- |
| `status`  | The agent's checks, seen from the inside. | yes           |
| `motd`    | The login banner.                         | yes           |
| `_ serve` | The agent's gRPC server.                  | no (hidden)   |

A host command (`up`, `mcp`, `ssh`, `wake`, `supervisor run`, `install`...) does not exist here: it is an unknown command, with code 2 and a message that starts with `la-boiste-agent:`.

## Exit codes

| Code | Case                                                         |
| ---- | ------------------------------------------------------------ |
| 0    | Success. `motd` always exits with 0.                         |
| 1    | Error. `status`: a KO line, or the server cannot be reached. |
| 2    | Usage error: unknown command or option.                      |

## status

`la-boiste-agent status`

No options. Asks the agent's server for its checks and prints them, one line each, under the title `State of the agent-sandbox`. Code 1 if a line is KO or has no verdict, or if the server cannot be reached (`agent unreachable: <error>`). Lines: [statut.md](statut.md).

The client connects to `127.0.0.1:4484` over mTLS:

- It verifies the server with the link's CA, `/etc/boiste/pki/ca.crt`. The expected server name is `la-boiste-agent`.
- It presents its own certificate, `/run/boiste-cli/agent-cli.crt` and `agent-cli.key`. The server writes these files for the `agent` user.
- It holds no key able to sign a certificate.

Run on the host, `la-boiste-agent status` does not reach the server and exits with code 1.

## motd

`la-boiste-agent motd`

No options. Writes the login banner. The image's `/etc/zsh/zshrc` file calls it at each interactive zsh session, the shell of the `agent` user. The exit code is always 0. If the server cannot be reached, an `agent` line with `✗` gives the error.

| Label           | Content                                                   |
| --------------- | --------------------------------------------------------- |
| `User`          | `<user>@<machine>`                                        |
| check lines     | The `status` lines.                                       |
| `Disk (~/work)` | Used and free space of the `~/work` volume, with a gauge. |
| `Repositories`  | Number of `.git` entries up to 3 levels under `~/work`.   |
| `Load`          | The first three fields of `/proc/loadavg`.                |

Sheet: [ux/motd.md](ux/motd.md).

## \_ serve

`la-boiste-agent _ serve`

Hidden command. The image's entrypoint starts it in the background, next to sshd (which runs in the foreground), under the `la-boiste-agent` system user (never root). It is not meant for direct use.

| Item                 | Value                                                                                                    |
| -------------------- | -------------------------------------------------------------------------------------------------------- |
| Listens on           | `:4484`, over TCP. `guard` publishes this port on the host's `127.0.0.1:4484`.                           |
| CA key               | `/run/boiste-agent/ca.key`, copied by the entrypoint (root) from `/etc/boiste/private/ca.key`.           |
| Server certificate   | Name `la-boiste-agent`, alternative names `la-boiste-agent` and `localhost`, address `127.0.0.1`.              |
| CLI certificate      | Name `boiste-agent-cli`, written in `/run/boiste-cli`, owned by `agent`.                                 |
| Lifetime and renewal | Each certificate lasts 6 hours. It is renewed every 4 hours. A failed renewal is retried after 1 minute. |
| Service              | `Status.Get`, allowed callers: `boiste-supervisor` and `boiste-agent-cli`.                               |
| TLS                  | Version 1.3 at minimum, client certificate required.                                                     |

Without a CA, or without a readable CA key, the command fails with `la-boiste-agent _ serve : <cause>` and never listens without TLS. The `agent` user cannot read the CA key: the `/etc/boiste/private` folder is 0700, owned by root.

## SSH access

`la-boiste-agent` does not sign any SSH key. sshd trusts the public half of the host's SSH CA (`/etc/ssh/boiste-ca.pub`, `TrustedUserCAKeys` option). There is no `authorized_keys` (`AuthorizedKeysFile none`) and only the `agent` user can log in (`AllowUsers agent`). The CA and the user's certificate are created by `mise run install`: see [taches-mise.md](taches-mise.md).

## Environment variables

| Variable        | Read by | Effect                                                                           |
| --------------- | ------- | -------------------------------------------------------------------------------- |
| `BOISTE_INSIDE` | all     | When it is `1`, a missing `compose.yaml` above the binary is no longer an error. |
| `HOME`          | `motd`  | Base of `~/work`.                                                                |

Full list: [variables-d-environnement.md](variables-d-environnement.md).

<!-- markdownlint-disable MD033 MD041 -->

<p align="center">
<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/assets/logo.full.dark.png">
  <img src="docs/assets/logo.full.png" alt="the la-boiste" width="260">
</picture>
</p>

<p align="center"><strong>Code agents keep watch in a sealed box, where no token or key sleeps. Free of tribute, free and local.</strong></p>

The *la-boiste* runs Claude Code (or another agent) in a Docker container. You connect to it over SSH from your
terminal, your IDE or an orchestrator. The agent works in the container, and your credentials stay on your workstation.

- **No secrets in the container.** No cloud, forge or ticketing token, no private key from your workstation.
  Commit signatures go through your workstation's SSH agent, and the key never leaves it.
- **Tools go through a single point.** Your MCP servers are linked to a vMCP, and the agent sees only one URL.
- **Everything runs on your workstation.** No remote service, no account, no telemetry.

> [!NOTE]
> The project is being prepared for publication. The repository is not public yet.

## Quick start

You need Docker and [mise](https://mise.jdx.dev/) on the workstation. Then, from a terminal:

```sh
git clone https://github.com/axnic/la-boiste ~/.local/share/la-boiste && cd ~/.local/share/la-boiste
mise trust
mise install
mise run build
mise run install
ssh la-boiste
```

- `git clone` fetches the repository into `~/.local/share/la-boiste`, the standard place for application data on Linux and macOS. `cd` moves into it.
- `mise trust` allows mise to run the tasks of this repository. Without it, mise refuses.
- `mise install` installs the tools at the versions pinned in `.mise.toml` (Go, gitleaks, bats, and the rest).
- `mise run build` compiles the two binaries: `bin/la-boiste`, which handles the SSH connection, and `bin/la-boiste-agent`,
  which runs in the container.
- `mise run install` prepares the workstation: state folders, certificate authorities (gRPC and SSH), certificate, git
  identity, then builds the container image. It creates the `~/.local/bin/la-boiste` link to `bin/la-boiste`, which puts the command on the PATH. It writes the `la-boiste` alias in `~/.ssh/config.d/la-boiste` and adds
  `Include config.d/*` at the top of `~/.ssh/config` if it is missing. This is the only step that touches your SSH
  configuration. It can be run again.
- `ssh la-boiste` opens a session in the agent. If the stack is not started, the command starts it before connecting.

The step-by-step walkthrough, with what to check at each step, is in the [tutorial](docs/en/tutorial/premier-demarrage.md).

## What the *la-boiste* protects

The agent is a program like any other: it can read everything it has access to, and act with everything it is given.
The *la-boiste* limits what it can reach. It covers four risks.

| Risk                                                                                       | What the *la-boiste* does                                                                                                                                                                                                                    |
| ------------------------------------------------------------------------------------------ | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Accessing your workstation's file system                                                   | The container sees only the files the *la-boiste* mounts into it: the gRPC authority certificate, the SSH authority public key, and a read-only shared folder. Your home folder is not mounted, and repositories live in a dedicated volume. |
| Using credentials you would not want to give it                                            | No private key from your workstation is in the container, and it cannot log in with a password or as root. Registry tokens are visible only to the service that uses them. Signatures go through your workstation's SSH agent.            |
| Exploiting services that listen on your workstation's localhost                            | The container cannot reach your workstation through `host.docker.internal`: a firewall rule blocks this address, and the agent does not have the rights to remove it.                                                                     |
| Acting outside without explicit permission (pushing images, acting on Kubernetes clusters) | The *la-boiste* does not filter outbound traffic. The agent can act with any credential you give it, for example an MCP server you link. Link and provide only what you want it to use.                                                      |

What remains open:

- **The internet and the local network.** No outbound filtering: the agent can reach any service.
- **MCP servers.** The vMCP has no authentication, and the *la-boiste* does not filter tools. Any process in the
  container can call the linked MCP servers.
- **Signing.** As long as a session is open, the agent can ask your workstation's SSH agent for a signature.
  Keep the confirmation of each signature enabled in that agent.
- **The agent's Docker daemon.** The agent runs its containers in a rootless Docker daemon, which runs with relaxed security settings (`seccomp`, `apparmor`, `systempaths`). The host socket is never mounted. Its containers do not reach your workstation's address, but they do reach the internet and the local network. See [the Docker daemon](docs/en/explanation/composants/docker.md).
- **The shared kernel.** The container is not a virtual machine: a kernel flaw affects your workstation. BuildKit
  runs with `seccomp` and `apparmor` set to `unconfined`, which rootless BuildKit requires to create its namespaces.

The details and the decisions behind them are in [the explanations](docs/en/explanation/README.md). The commands are described
in the [CLI reference](docs/en/reference/cli-utilisateur.md), and `la-boiste --help` lists them.

## Alternatives

Two projects do the same kind of thing. They do not target the same need.

|                      | **the *la-boiste***                                                  | [coop](https://github.com/trailofbits/coop)                                 | [paddock](https://github.com/vakovalskii/paddock)              |
| -------------------- | ----------------------------------------------------------------- | --------------------------------------------------------------------------- | -------------------------------------------------------------- |
| License              | MIT                                                               | Apache-2.0                                                                  | MIT                                                            |
| Isolation            | Container, shared kernel                                          | One virtual machine per project                                             | One container per user, `cap_drop: ALL`                        |
| Where the agent runs | Your workstation                                                  | Your workstation (VM)                                                       | A server (VPS), browser access                                 |
| How you connect      | SSH, from any client                                              | `coop claude` or `coop codex` CLI                                           | Web interface, password and 2FA                                |
| Credentials          | None in the container; signatures via the workstation's SSH agent | Optional direct pass-through, or a proxy that keeps credentials on the host | Per-user harness token, outbound network through a proxy chain |
| Several people       | No                                                                | No                                                                          | Yes                                                            |
| Agents               | Claude Code by default                                            | Claude Code, Codex, Grok Build                                              | Codex today, others planned                                    |
| MCP servers          | Linked to a vMCP, started by you                                  | Depends on the VM                                                           | Built-in tools (CLI and skill)                                 |

What coop does better: a VM isolates the kernel, so a container flaw does not reach the workstation. What paddock does
better: it serves several people from one server, with a browser and a proxy chain for blocked APIs.

### Why the *la-boiste*

I use Orca, which connects to its remotes over SSH. The *la-boiste* takes up that model: the agent runs in a container, and you
connect to it like a remote. I had no VM manager on my Mac, but Docker was already installed, and I did not want to add a
second one. Hence the container rather than the VM. The price is weaker isolation than coop's.

This project is largely vibe-coded. I worked on it a lot and reviewed a good part of the code, but it does not have the
test of time of hand-written software. Treat it accordingly.

## Documentation

All the documentation is classified according to [Diátaxis](https://diataxis.fr/): [docs/en](docs/en/README.md). A French version is in [docs/fr](docs/fr/README.md).

- [Tutorial: first start](docs/en/tutorial/premier-demarrage.md)
- [How-to guides](docs/en/how-to/README.md): MCP, registries, dotfiles, port forwarding, updating, diagnosis
- [Reference](docs/en/reference/README.md): commands, state files, compose, network and telemetry, interface
- [Explanations](docs/en/explanation/README.md): architecture and how it works

## Contributing

See [CONTRIBUTING.md](CONTRIBUTING.md), the [code of conduct](CODE_OF_CONDUCT.md) and the [security policy](SECURITY.md).

## License

[MIT](LICENSE).

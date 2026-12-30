---
title: POC - One vsock channel for all host services of the VM
status: one run done, 16 PASS, 1 FAIL
date: 2026-12-18
author: Alexandre
---

# POC - One vsock channel for all host services of the VM

> [!NOTE] \
> One run gave 16 PASS and 1 FAIL. One `virtio-vsock` channel carried the registry proxy, MCP (HTTP and stdio) and a filtered SSH agent. The agent VM had no network route to the host. A keeper and a daemon kept the VM and the services alive, with no system service.
> The FAIL is T17, an option: `msb --proxy` does not work with the proxy. Not proved: Linux, real registries, a real Git forge, Secretive and the ADE.
> See [RESULT.md](RESULT.md) for the results and [DESIGN.md](DESIGN.md) for the design and the tests.

## 1. Context and goal

The agent VM needs services that only the host can give: a registry proxy, MCP servers, and a Git push and signing path. Each service keeps its secret on the host. The VM must have no network route to the host. The network policies of the micro-VM tools are weak ([experiment 01](../01-sandbox-vm/RESULT.md): T10 FAIL, T8 and T13 PARTIAL).

[Experiment 03](../03-registry-proxy/README.md) proved a registry proxy in Go on the host. The VM holds no registry credential. But the VM reaches the proxy with the rule "TCP to the host port of the proxy". That rule keeps a network path from the VM to the host.

Two other needs have the same problem:

- MCP servers run in their own VMs. No tool links two VMs ([experiment 01](../01-sandbox-vm/RESULT.md), T10 FAIL). The host process must relay the traffic.
- Git push and commit signing must not put a private key in the VM.

The question: can one channel over `virtio-vsock` (`microsandbox --vsock`) carry all these services, so that the VM has no route to the host? Can the host process that serves them keep the VM and itself alive, with no system service? The requirements and the approach are in [DESIGN.md](DESIGN.md#2-requirements-and-approach).

> [!NOTE] \
> [Experiment 01](../01-sandbox-vm/README.md) chose [`microsandbox`](https://github.com/superradcompany/microsandbox). [Experiment 03](../03-registry-proxy/README.md) gives the registry proxy. This experiment reuses it.

## 2. Decision recap

The author keeps these choices for the design. The reasons are in [DESIGN.md](DESIGN.md#7-alternatives-considered).

- One `vsock` channel for all services. The VM has no network route to the host. The channel needs no port on the host and no `sshd` in the VM.
- The registry uses the proxy of experiment 03. The VM holds no registry credential and no credential helper.
- Git push uses the SSH agent of the host, through a filter. The filter shows and signs with the declared keys only. There is no Git credential helper.
- Commit signing uses SSH keys only. GPG and X.509 signing are not supported.
- One daemon for each VM, and a keeper that restarts it. No `launchd`, no `systemd`, no root, no change to a system file.
- A `ProxyCommand` entry point starts the keeper again if it is dead.
- The guest relay is a static Go binary, not `socat`.
- `msb --proxy` is not used (T17 FAIL).

One choice stays open for the author: keep the proxy token on the `vsock` path, or drop it. T3 supports dropping it: see [RESULT.md](RESULT.md#t3---socket-identity).

Validation table. One run, one Mac. The tests are in [DESIGN.md](DESIGN.md#12-test-scenarios). The status of each test is in [RESULT.md](RESULT.md#3-status-of-each-experimentation).

| Requirement of the author | Tests | Status |
|---|---|---|
| The VM has no network route to the host | T1, T2 | PASS |
| All services use one channel | T4, T5, T6, T7, T8 | PASS |
| The VM holds no key and no credential | T4, T7, T8 | PASS |
| The VM never runs without its daemon | T9, T10, T11, T12, T14 | PASS |
| No change to the system | T14 | PASS |
| Performance is acceptable | T15, T16 | PASS, with one limit (T16) |
| Option: `msb --proxy` removes the proxy token | T17 | FAIL |

T3 and T13 are observations. They record a fact. They do not prove a requirement. The limit of T16 is documented in [DESIGN.md](DESIGN.md#81-limit-of-256-connections).

## 3. Scope and limits of the tests

These limits come from the design of the tests. The limits of the run are in [RESULT.md](RESULT.md#6-limits-of-this-run).

- No ADE test. The ADE handles the dev ports and the SSH access. No test on our side.
- No dev port forwarding.
- No GPG signing and no Git credential helper.
- Linux was not run.
- No real Git forge. The push goes to a small SSH server of the host, through a test route. In the product, a push goes to a public forge through the public egress of the template.
- No restart at OS login. Only the keeper, the daemon and `lbhost connect` start the daemon.
- `microsandbox` only. `smolvm` is not tested.
- T4 uses the `docker` client only. `podman` and `buildah` are not tested.
- The test MCP is the reference server `@modelcontextprotocol/server-everything`. It holds no secret. It is not a real MCP server.
- The source SSH agent of the test is an in-memory Go keyring with throwaway keys. Secretive and Touch ID are not tested.
- T7 tests the filter with a raw sign request, because `ssh-keygen` sends no request for a key that the agent does not list.
- `lbhost` is a stand-in for the `la-boiste` CLI. The tests use `config.json`, not a CUE template.
- T11 adds a throwaway key to `~/.microsandbox/ssh/authorized_keys` and removes it at the end.

## 4. Rerun

### 4.1 Requirements

- A Mac Apple Silicon (aarch64).
- `mise`, which installs Go 1.27.5 from `mise.toml` (the version of [experiment 03](../03-registry-proxy/mise.toml)).
- `microsandbox` 0.8.5 installed.
- `ssh`, `ssh-keygen` and `git` on the host.
- Access to Docker Hub for the VM images (`docker:29.10.2-dind`, `node:22-alpine`) and for `alpine:3.21` and `python:3.13-slim`. Docker Hub limits anonymous pulls.
- Access to `registry.npmjs.org` and to the Alpine `apk` mirror, from the MCP VM.

### 4.2 Run

The code is a Go module, `la-boiste/experimentations/hostchannel`. Its program directory is `channel/`. The `mise` tasks are in `mise.toml` and `.mise/tasks/` of this directory. Run them from this directory. The first time, run `mise trust` on the `mise.toml` files.

| Task | Effect |
|---|---|
| `mise run` | Runs the channel series, then `cleanup`. |
| `mise run cleanup` | Stops the `lbhost` keepers and daemons of the state dirs `lb-hc-*`. Removes the VMs `lb-hc-*` and the files `$TMPDIR/lb-hc-*`. |
| `mise run lint` | Runs `gofmt`, `go vet` and the unit tests. No VM. |
| `mise run test` | Runs only the unit tests. No VM, no network. |

The results go to `results/channel/`. The exact flags, the result files, the statuses and the exit codes are in the [SDK README](../00-experimentations-sdk/README.md).

Run one experiment program at a time: the VM names are fixed (`lb-hc-*`). Your numbers differ from [RESULT.md](RESULT.md), because the results depend on the host and the network.

### 4.3 Clean up

The program removes what it creates, also after a failed test. All temporary files are under `$TMPDIR/lb-hc-*`. After a crash or Ctrl+C, run this task:

```text
mise run cleanup
```

It touches only the names of this series: the state dirs `lb-hc-*` and the VMs `lb-hc-*`. It does not touch other `lb-*` VMs.

Manual way:

```text
msb ls                                  # sandboxes: look for names that start with lb-hc-
msb rm -f <name> [<name>...]            # stop and remove a sandbox
```

If T11 stops before its teardown, a throwaway key stays in `~/.microsandbox/ssh/authorized_keys`. Its comment is `lb-hc-t11`. Remove that line by hand.

### 4.4 Troubleshooting

| Problem | Cause | Action |
|---|---|---|
| A VM `lb-hc-*` already exists | An earlier run stopped before its clean-up. | Run `mise run cleanup`. Or run `msb ls`, then `msb rm -f <name>`. |
| Pull error or HTTP 429 from Docker Hub | Rate limit on anonymous pulls. | Wait, then run again. |
| `npm install` or `apk add` fails in the MCP VM | No access to `registry.npmjs.org` or to the Alpine mirror. | Check the network, then run again. |

## Appendix A. Glossary

| Term | Meaning |
|---|---|
| micro-VM, VM | A light virtual machine that runs a Linux guest. |
| host | The machine of the user. |
| `vsock`, `virtio-vsock` | A socket family between a host and a guest VM. It uses no network. The guest connects to a CID and a port. |
| CID | Context ID. The address of a peer on `vsock`. The host is CID 2. |
| route | A `microsandbox` option, `--vsock HOST_PATH:PORT`. It links a guest `vsock` port to a host socket. |
| host socket | A Unix socket of the host, in the state dir. One host socket serves one service. |
| guest relay | An `lbguest` process in the VM. It turns a `vsock` port into a local TCP port or a Unix socket. |
| `lbguest` | The static Go binary that the daemon copies into the VM. It has the guest relays and the probes of the tests. |
| `lbhost` | The Go program that stands in for the `la-boiste` CLI. Its commands are `up`, `keeper`, `daemon`, `connect` and `down`. |
| daemon | The process of one VM. It opens the host sockets, makes the VM run and serves the services. |
| keeper | A small detached process. It runs the daemon as a child and restarts it after each exit. |
| `ProxyCommand` | An SSH setting. A command opens the stream for the connection. Here: `lbhost connect`. |
| ADE | The development environment that drives the VM, for example Orca. |
| MCP | Model Context Protocol. A protocol that gives tools to an agent. It runs over HTTP or stdio. |
| SSH agent | A process that holds private keys and signs on request. It never gives the key. |
| filter | A Go component on the host. It lists and signs with the declared keys only. It refuses all other requests. |
| state dir | The directory of one VM. It holds the host sockets, the lock files, the logs and the state of the proxy. |
| gateway rule | The network rule of experiment 03: TCP to the host port of the proxy. |
| glob | A pattern for a repository path. |
| template | The CUE file of the user. |

## Appendix B. References

- [DESIGN.md](DESIGN.md): requirements, architecture, lifecycle, alternatives and test protocols.
- [RESULT.md](RESULT.md): run context, results and conclusion.
- [Experiment SDK](../00-experimentations-sdk/README.md): flags, result files, statuses and exit codes.
- [Experiment 01](../01-sandbox-vm/RESULT.md): isolation tests of the micro-VM tools (T8, T10, T13).
- [Experiment 03](../03-registry-proxy/DESIGN.md): the registry proxy and its tests.
- microsandbox, host sockets: https://docs.microsandbox.dev/networking/host-sockets.md
- microsandbox, sandbox commands: https://docs.microsandbox.dev/cli/sandbox-commands.md
- DevPod, services over SSH: https://github.com/loft-sh/devpod/blob/main/pkg/tunnel/services.go
- DevPod, credentials server: https://github.com/loft-sh/devpod/blob/main/pkg/credentials/server.go
- DevPod, Docker credentials: https://github.com/loft-sh/devpod/blob/main/pkg/dockercredentials/dockercredentials.go
- DevPod, Git credentials: https://github.com/loft-sh/devpod/blob/main/cmd/agent/git_credentials.go
- DevPod, SSH command: https://github.com/loft-sh/devpod/blob/main/cmd/ssh.go
- Go SSH agent package: https://pkg.go.dev/golang.org/x/crypto/ssh/agent
- Test MCP server: https://www.npmjs.com/package/@modelcontextprotocol/server-everything

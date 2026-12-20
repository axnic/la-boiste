---
titre: POC - Secrets and files of an MCP server in its own micro-VM
statut: one run done after two fix rounds, 18 PASS, 0 FAIL
date: 2026-12-20
auteur: Alexandre
---

# POC - Secrets and files of an MCP server in its own micro-VM

> [!NOTE] \
> One run gave 18 PASS and 0 FAIL, after a fix round of the tests and two new tests (T17, T18). An MCP server in a micro-VM used a token that it could not read. The real value reached only the allowed host. Limit: if the allowed host sends the `Authorization` header back in its answer, the VM can read the value (T6). File credentials were read-only and followed the host. A name that the template does not declare did not leave by DNS (T17). `msb` did not write the real value in the scanned state on the host (T18). A directory mount can miss a renamed file for about 5 s (T12).
> T6 and T12 are observations. See [RESULT.md](RESULT.md).
> The design and the tests are in [DESIGN.md](DESIGN.md).

## 1. Context and goal

An MCP server runs in its own `microsandbox` micro-VM. The server needs credentials from the Mac: API tokens, and file credentials such as a kubeconfig token or Teleport (`tsh`) files. The server is not fully trusted. It can leak what it can read.

The author has four goals:

1. The MCP uses a token and cannot read its real value.
2. The MCP reaches only its declared hosts.
3. File credentials have a read-only mount. A change on the host reaches the VM with no restart.
4. A CUE template describes all of this and follows the schema of the project.

`microsandbox` has a mechanism for goal 1. The VM env var holds a placeholder. The network proxy of `microsandbox` replaces the placeholder with the real value, only in requests to the allowed hosts. The experiment tests this mechanism, the network filter and the mounts with an MCP server of our own. It tests the limits of the mechanism too (query, body, redirect, reflection, TLS).

> [!NOTE] \
> [Experiment 01](../01-sandbox-vm/README.md) chose [`microsandbox`](https://github.com/superradcompany/microsandbox). [Experiment 03](../03-registry-proxy/README.md) kept registry credentials out of the VM with a host proxy. This experiment tests the secret mechanism that is built into `microsandbox`. [Experiment 04](../04-host-channel/README.md) gave the `vsock` channel.

## 2. Decision recap

The author keeps these choices for the experiment:

- The source of a secret is the host environment only (`from: env`). The `store` source and `fnox` are out of scope.
- The mounts simulate a kubeconfig token and `tsh` files with one token file. No real Kubernetes is used.
- The MCP server of the tests is `mcptest`, a small Go server. It is not a real MCP server.
- The fake upstream is on the Mac ([DESIGN.md](DESIGN.md#42-fake-upstream)).

Validation table. The tests are in [DESIGN.md](DESIGN.md#7-test-scenarios). The statuses are from one run: see [RESULT.md](RESULT.md).

| Requirement of the author | Tests | Status |
|---|---|---|
| The MCP uses a token and cannot read its real value | T1, T2 | PASS |
| The real value goes only to the allowed hosts | T3, T4, T5, T7 | PASS |
| The MCP reaches only its declared hosts, DNS included | T8 | PASS |
| An undeclared name does not leave by DNS | T17 | PASS |
| The MCP has no access to the host | T9 | PASS |
| File credentials are read-only in the VM | T10, T13, T14 | PASS |
| A change on the host reaches the VM with no restart | T11 | PASS |
| One CUE template describes all this, and holds no secret value | T15 | PASS |
| `msb` does not write the real secret on the host | T18 | PASS |
| No real secret, no home path and no tmp path in the results | T16, task `leak-scan` | PASS |
| Observation: the upstream reflects the secret | T6 | PASS (observation: the real value comes back if the upstream echoes `Authorization`) |
| Observation: update by rename | T12 | PASS (observation: about 5 s for a directory mount) |

All tests except T6 and T12 must pass: T1 to T5, T7 to T11 and T13 to T18. In the run, all of them passed. T6 and T12 are observations. They record a fact. They do not prove a requirement.

## 3. Scope and limits of the tests

- OAuth is not tested.
- The `store` source and `fnox` are not tested.
- Every name that the MCP must resolve is in `network.allow`. The DNS proxy of `microsandbox` answers only these names. This includes `host.microsandbox.internal`.
- The template must set a URL-safe `placeholder`. A client that URL-encodes a `$` in the default placeholder breaks the substitution.
- A server can read the real value if the upstream echoes the header that carries it (T6).
- A client in a directory mount must list the directory and retry after `ENOENT` for a renamed file (T12). Mount each credential file alone.
- No real Kubernetes MCP and no real `tsh`. One token file simulates them.
- The root bypass of the network filter is not tested. See [experiment 01](../01-sandbox-vm/RESULT.md) (T11). `mcptest` runs as root: this is a choice of the test bench.
- The `vsock` path is not tested. See [experiment 04](../04-host-channel/README.md). The path from an agent VM to the MCP VM is out of scope too.
- T18 scans only the directories `db`, `run`, `sandboxes`, `sandbox-tls` and `volumes` of `$MSB_HOME` (default `~/.microsandbox`). It does not scan `bin`, `lib`, `cache` and `ssh`. It reads regular files only, and it skips a file over 512 MiB and counts it. A value in a place that is not scanned is not tested.
- T16 runs before T17 and T18, so it does not scan their values. The task `leak-scan` covers them, in clear text and not in base64.
- The substitution modes `passthrough`, a wildcard in `allow`, `Authorization: Basic` and HTTP/2 are not tested.
- The test client ignores the `path` field of the `mcp` block. It always calls `/mcp`.
- Linux is not run. `microsandbox` only. `smolvm` is not tested.
- The loader supports `from: env` only, and a Dockerfile with one `FROM` line. It does not build an image.
- The test client calls `mcptest`, not a real MCP server. `mcptest` answers JSON only.
- A value that is read from the environment at start time is missing after a reboot, when a process starts without that environment. [Experiment 04](../04-host-channel/DESIGN.md#45-known-limits) records this limit for a registry password. The same limit applies here. The product must read the secret from a secret store at use time.
- The test values are random for each run and start with `lbsec-`. They are not real secrets.
- The result is for one Mac and for `microsandbox` 0.8.5.

## 4. Rerun

### 4.1 Requirements

- A Mac Apple Silicon (aarch64).
- Internet access to `example.com` (HTTPS) and to `1.1.1.1` (UDP 53). T8 needs them. T17 needs no external service: its DNS server runs on the host.
- `mise`, which installs Go from `mise.toml` (the version of [experiment 04](../04-host-channel/mise.toml)).
- `microsandbox` 0.8.5 installed. The install steps are in the [README of experiment 01](../01-sandbox-vm/README.md).
- Access to Docker Hub for the VM images. Docker Hub limits anonymous pulls.

### 4.2 Run

The code is a Go module, `la-boiste/experimentations/mcpsecrets`. Its program directory is `mcpsecrets/`. The `mise` tasks are in `mise.toml` of this directory. Run them from this directory. The first time, run `mise trust` on the `mise.toml` files.

| Task | Effect |
|---|---|
| `mise run` | Runs the `mcpsecrets` series, then `leak-scan`, then `cleanup`. |
| `mise run leak-scan` | Scans `results/mcpsecrets/` for test values, `/var/folders/` and the home directory. Fails if it finds one. |
| `mise run cleanup` | Removes the VMs `lb-ms-*` and the files `$TMPDIR/lb-ms-*`. |
| `mise run lint` | Runs `gofmt`, `go vet` and the unit tests. No VM. |
| `mise run test` | Runs only the unit tests. No VM, no network. |

The results go to `results/mcpsecrets/`. The exact flags, the result files, the statuses and the exit codes are in the [SDK README](../00-experimentations-sdk/README.md).

Run one experiment program at a time. The VM names are fixed (`lb-ms-*`). The values of the secrets are random in each run. The results must not contain them (T16 and `leak-scan`).

### 4.3 Clean up

The program removes what it creates, also after a failed test. All temporary files are under `$TMPDIR/lb-ms-*`. After a crash or Ctrl+C, run this task:

```text
mise run cleanup
```

It touches only the names of this series. It does not touch other `lb-*` VMs.

Manual way:

```text
msb ls                                  # sandboxes: look for names that start with lb-ms-
msb rm -f <name> [<name>...]            # stop and remove a sandbox
```

### 4.4 Troubleshooting

| Problem | Cause | Action |
|---|---|---|
| A VM `lb-ms-*` already exists | An earlier run stopped before its clean-up. | Run `mise run cleanup`. Or run `msb ls`, then `msb rm -f <name>`. |
| Pull error or HTTP 429 from Docker Hub | Rate limit on anonymous pulls. | Wait, then run again. |
| Every request from the VM gets HTTP 403 from `msb` | The host name is not known to `microsandbox`, or the port is not in the host rule. | See [DESIGN.md](DESIGN.md#42-fake-upstream) for the host names and the ports. |
| A bind mount is refused | The host path goes through a symlink (`/var` is a link to `/private/var` on macOS). | The program resolves the path. Use a real path in a template. |
| A name does not resolve in the VM | The name is not in `network.allow`. The DNS proxy answers only these names. | Add the name to `network.allow`. |
| `leak-scan` fails | A result file holds a test value or a host path. | Read the file list that the task prints. Do not publish the results. |
| T3 stops the VM | This is the expected result of `block-and-terminate`. | Not a problem. The next step makes a new VM. |

## Appendix A. Glossary

| Term | Meaning |
|---|---|
| micro-VM, VM | A light virtual machine that runs a Linux guest. |
| host | The machine of the user. |
| MCP | Model Context Protocol. A protocol that gives tools to an agent. |
| MCP VM | The micro-VM that runs the MCP server. |
| secret | An env var of the VM with a real value on the host and a placeholder in the VM. |
| placeholder | A text that stands for the real value in the VM. The network proxy replaces it. |
| allow list | The hosts that receive the real value of a secret. |
| passthrough host | A host that receives the placeholder unchanged. |
| violation | A request that sends the placeholder to a host that is not in the allow list. |
| TLS identity | The verified certificate of the upstream. Without it, the proxy does not substitute. |
| upstream | The remote server that the MCP calls. Here: the fake upstream of the host. |
| bind mount | A host path that is shown in the VM. |
| in-place write | A write that changes the same file (same inode). |
| rename write | A write to a temporary file, then a rename over the target. The inode changes. |
| template | The CUE file of the user. |
| plan | The text that the loader prints: hosts, secret names, mounts and ports, with no secret value. |
| control | A case that must succeed, or a planted value that a scan must find. It proves that a check can fail. |

## Appendix B. References

- [RESULT.md](RESULT.md): run, results and conclusion.
- [DESIGN.md](DESIGN.md): requirements, architecture, template, tests and protocols.
- [Experiment SDK](../00-experimentations-sdk/README.md): flags, result files, statuses and exit codes.
- [Experiment 01](../01-sandbox-vm/RESULT.md): isolation tests of the micro-VM tools (T11, root bypass).
- [Experiment 03](../03-registry-proxy/DESIGN.md): the registry proxy and the result rules.
- [Experiment 04](../04-host-channel/DESIGN.md): the `vsock` channel and the limit of a password from the environment.
- microsandbox: https://github.com/superradcompany/microsandbox
- CUE Go API: https://pkg.go.dev/cuelang.org/go/cue

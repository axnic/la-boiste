---
titre: POC - Comparison of microsandbox and smolvm
statut: one run of each tool done, decision `microsandbox` (choice of the author), mandatory network tests T8, T10 and T13 not fully met
date: 2026-12-17
auteur: Alexandre
---

# POC - Comparison of microsandbox and smolvm

> [!IMPORTANT] \
> Decision of the author: use [`microsandbox`](https://github.com/superradcompany/microsandbox) for la-boiste.
> Both tools FAIL the mandatory network test T10, so the data alone does not force this choice.
> See [RESULT.md](RESULT.md) for the results and the reasoning.

## 1. Context and goal

la-boiste is the work environment of the agents. Each agent environment is a sandbox, and each sandbox uses a Linux micro-VM. This experimentation chooses the micro-VM manager: [`microsandbox`](https://github.com/superradcompany/microsandbox) or [`smolvm`](https://github.com/smol-machines/smolvm). The choice is based on measurements and real capabilities, not on announced features.

The experimentation has 27 tests (T1 to T27) that answer 7 questions: memory, performance, storage, network, lifecycle, integration and guest. The code groups the tests in 5 domains, the values of `--domain`: `memory`, `network`, `lifecycle`, `integration` and `scenario`. The question of each theme is in [DESIGN.md](DESIGN.md#1-compared-tools-and-themes). The tests, their protocols and the comparison criteria are in [DESIGN.md](DESIGN.md). The results of the reference run are in [RESULT.md](RESULT.md).

## 2. Decision recap

Network isolation is mandatory. Neither tool meets it fully: both FAIL T10 (no rule between micro-VMs), and both have PARTIAL on T8 and T13. The author keeps `microsandbox` for la-boiste, because it is simpler and has fewer PARTIAL and FAIL. The PARTIAL and FAIL tests of `microsandbox` stay open points.

Validation table. Each cell gives the worst status of the tests. The status of each test is in [RESULT.md](RESULT.md#3-status-of-each-experimentation), and the reason of each PARTIAL, FAIL and SKIP is in [RESULT.md](RESULT.md#4-reasons-for-partial-fail-and-skip).

| Requirement | Tests | `microsandbox` | `smolvm` | Note |
|---|---|---|---|---|
| Memory | T1 to T5, T7 | PASS | PASS | Same status. The RSS values are unreliable on macOS. |
| Performance | T6, T17 | PASS | PARTIAL (T17) | `smolvm` cold start is slower. |
| Storage | T14 to T16 | PASS | SKIP | `smolvm` has no named volume on macOS. |
| Network (mandatory) | T8 to T13 | FAIL (T10), PARTIAL (T8, T13) | FAIL (T10, T12), PARTIAL (T8, T9, T13) | No rule between micro-VMs in both tools. |
| Lifecycle | T18 to T21 | PASS | PARTIAL (T19 to T21) | Same cause as Storage. |
| Integration | T22 to T25 | PARTIAL (T22) | PARTIAL (T22, T23, T25) | T22 needs a second host. |
| Guest | T26, T27 | PASS | PARTIAL (T27) | Same cause as Storage. |

## 3. Scope and limits of the tests

These limits come from the design of the tests. The limits of the reference run are in [RESULT.md](RESULT.md#6-limits-of-this-run).

Scope:
- Included: CPU and memory, volumes, network and isolation, micro-VM lifecycle, guest configuration.
- Excluded: Orca ADE integration, image building, real agents, orchestration, user interface, distributed deployment.

Limits of the method:
- T11 covers only routes, `/etc/hosts`, `resolv.conf` and IPv4/IPv6.
- T5 tests memory only. The peak depends on the sampling interval.
- Some configurations are not equivalent between the tools: network policies (T8, T12) and the memory limit. `smolvm` has only `--mem` (T1, T2).
- The `smolvm` SDK has gaps. For each one, the test uses the CLI and records it. The list is in [DESIGN.md](DESIGN.md#5-sdk-gaps).

Risks to check:
- `microsandbox` is a 0.8.x version (beta).
- TLS: the proxy of the host can see HTTPS credentials in clear text. Test clients with a pinned certificate.
- Relayed SSH agent: any process of the guest can request signatures (T25).
- A `host` rule for the MCP opens a port of the Mac (T12).
- The `smolvm` SDK Go uses a local server (`smolvm serve start`, `127.0.0.1:8080` by default). Evaluate its lifecycle, authentication and exposure.

## 4. Rerun

Follow the steps in order. Run every command from the `docs/experimentations/01-sandbox-vm/` directory, unless the text says otherwise.

Warning: the tests start real micro-VMs. T1 and T5 use VMs with up to 16 GiB of declared memory. Close other heavy programs before a run.

### 4.1 Requirements

| Item | Needed |
|---|---|
| Host | A Mac with Apple Silicon. The guests are aarch64 Alpine Linux. |
| RAM | Keep at least 16 GiB free for the largest VMs (T1, T5). A Mac with less RAM was not tested. |
| Disk | Free space for the image cache. After one run, the `microsandbox` cache (`~/.microsandbox`) is about 175 MB. |
| Network | Internet access to Docker Hub (the `alpine` image), `dl-cdn.alpinelinux.org` and `cdn.alpinelinux.org` (guest packages). |
| `mise` | Installs Go from `mise.toml`. |
| `microsandbox` | Install it with `brew install superradcompany/tap/microsandbox`. |
| `smolvm` | Install it with `brew tap smol-machines/tap && brew install smolvm`. |
| Host tools | `ssh`, `ssh-keygen`, `ssh-add`, `ssh-agent`, `ps`, `lsof` and `curl` from macOS, and `git`. The tests call them on the host. |

The tested versions are in [RESULT.md](RESULT.md#1-context-of-the-run).

Optional: `mighty` is the volume engine of `smolvm`. The tests only try to use it to remove a named volume. Without it, the tests continue and record the limit.

### 4.2 Get the code

Clone the whole repository. The module uses a relative `replace` to `../00-experimentations-sdk`, so this directory must exist.

```text
git clone https://github.com/axnic/la-boiste la-boiste
cd la-boiste/experimentations/01-sandbox-vm
```

### 4.3 Check the setup

```text
mise run lint
```

This task runs `gofmt`, `go vet` and the unit tests of this series. It starts no VM. From the root of the repository, `mise run lint` does the same for the SDK and the three series. To check by hand, run these commands in this directory:

```text
mise install
go vet ./...
go test ./...
go run ./microsandbox --list
go run ./smolvm --list
```

Each `--list` command must show the 27 experimentations, T1 to T27. The checks do not start a micro-VM.

### 4.4 Run

Run the two tools one after the other. Never run them at the same time: they share the machine, and this changes the memory measures.

The `mise` tasks of this series are in `mise.toml` and `.mise/tasks/` of this directory. Run them from this directory, with the Go version of its `mise.toml`. The first time, run `mise trust` on the `mise.toml` files.

| Task | Effect |
|---|---|
| `mise run` | Runs `microsandbox`, then `smolvm`, then `cleanup`. |
| `mise run microsandbox` | Runs only `microsandbox`. |
| `mise run smolvm` | Runs only `smolvm`. |

From the root of the repository, `mise run experimentations:sandbox-vm` does the same as `mise run` here. At the root, `mise run` runs the lint, then the three series one after the other (setup, run and clean up of each series).

The results go to `results/<program>/`. When a program ends with exit code 1 (at least one experimentation is FAIL), this is a result, not an error: the task prints a warning and continues. Exit code 2 (usage or configuration error) stops the task.

The `smolvm` task starts the server (`smolvm serve start --listen 127.0.0.1:8080`) when it does not answer, and stops it at the end.

The tasks run the full series only. To run one experimentation or one domain, use `go run` in this directory. For `smolvm`, start the server first in another terminal, and keep it running during the run. Stop it with Ctrl+C in its terminal after the run.

```text
smolvm serve start --listen 127.0.0.1:8080
```

| Command | Effect |
|---|---|
| `go run ./microsandbox --results results/microsandbox` | Runs the 27 experimentations of `microsandbox`. |
| `go run ./smolvm --results results/smolvm` | Runs the 27 experimentations of `smolvm`. |
| `go run ./microsandbox --domain network --results results/microsandbox` | Runs one domain: `memory`, `network`, `lifecycle`, `integration` or `scenario`. |
| `go run ./microsandbox --id T1 --results results/microsandbox` | Runs one experimentation. A list is possible: `--id T1,T3`. |

The flags, the result files, the statuses, the exit codes and the log format are those of the SDK: see the [SDK README](../00-experimentations-sdk/README.md). To keep several runs, store each run in a dated subfolder of `results/`.

Duration of the reference run:

| Run | Duration |
|---|---|
| Full `microsandbox` run | 1391 s (about 23 minutes). |
| Full `smolvm` run | 1151 s (about 19 minutes). |
| T1 (memory limit) | 362 s for `microsandbox`, 370 s for `smolvm` (about 6 minutes). |
| T4 (memory release) | 245 s for `microsandbox`, 226 s for `smolvm` (about 4 minutes). |

Other long experimentations: T3, T5, T6, T7 and T17. They take 64 s to 143 s for `microsandbox` and 73 s to 122 s for `smolvm`. T13 takes 250 s for `microsandbox`.

Warning for `smolvm` only: T12 opens port 8000 on the LAN address of the Mac for the whole experimentation. Run it on a network that you trust.

### 4.5 Clean up

An interrupted run (Ctrl+C or crash) can leave micro-VMs and temporary files. Run this task:

```text
mise run cleanup
```

It removes only the names that this series makes: `lb-t<N>-*` and `lb-test-*` (`microsandbox` sandboxes and volumes, `smolvm` machines, and entries in `$TMPDIR`). It does not touch other `lb-*` VMs.

Manual way: list the micro-VMs, then remove each one.

| Tool | List | Remove |
|---|---|---|
| `microsandbox` | `msb ls` | `msb rm --force NAME` |
| `smolvm` | `smolvm machine ls` | `smolvm machine stop -n NAME`, then `smolvm machine delete -n NAME --force` |

The `msb rm` command also accepts several names, and `--label KEY=VALUE`.

### 4.6 Troubleshooting

| Problem | Cause and action |
|---|---|
| The `smolvm` program prints `smolvm serve start --listen 127.0.0.1:8080` and stops. | The server does not answer. This happens only with `go run`: the mise task starts the server. Run this command in another terminal, then run the program again. |
| The `smolvm` image pull fails. | Docker Hub can limit the pulls. Set `SMOL_IMAGE` to the path of a local guest rootfs. |
| T14 to T16 are SKIP with `smolvm`. | This is a result, not an error: see [RESULT.md](RESULT.md#4-reasons-for-partial-fail-and-skip). |
| T12 fails during setup with `listen on ...`. | `smolvm` only: the test needs a LAN address on the Mac, and port 8000 free. Connect the Mac to a network and free the port. |
| The `httpd` command is missing in the guest. | The Alpine image has no `httpd` applet. The tests install the `busybox-extras` package, which needs access to `dl-cdn.alpinelinux.org`. |

## Appendix A. Glossary

| Term | Meaning |
|---|---|
| sandbox | An isolated agent environment. It uses one micro-VM. |
| micro-VM | A light virtual machine that runs a Linux guest. |
| guest | The Linux system that runs in the micro-VM. |
| host | The Mac that runs the micro-VMs. |
| volume | A persistent storage unit. The host manages it independently of the micro-VMs. |
| destroy | Remove the micro-VM. This action does not remove the volumes. |
| rebuild | Create the micro-VM again. The new micro-VM can reuse the volumes. |
| RSS, VSZ | The physical memory of a process on the host, and its virtual address space. |
| grow, resize | Change the memory of a running micro-VM. The `Resize` function of the lab package does this for both tools. |
| experimentation | One test, with an ID such as T1, a name and a domain. |
| lab | The package of shared helpers in each tool. Both tools expose the same API. |
| la-boiste | The work environment of the agents. |

## Appendix B. References

- [DESIGN.md](DESIGN.md): the tests, the criteria and the SDK gaps.
- [RESULT.md](RESULT.md): the results of the reference run.
- [Experiment SDK](../00-experimentations-sdk/README.md): flags, result files, statuses, exit codes and log format.
- microsandbox docs: https://docs.microsandbox.dev
- microsandbox repository: https://github.com/superradcompany/microsandbox
- microsandbox Go SDK: https://github.com/superradcompany/microsandbox/tree/main/sdk/go
- smolvm repository: https://github.com/smol-machines/smolvm
- smolvm Go SDK: https://github.com/smol-machines/smolvm-sdk/tree/main/smolvm-go

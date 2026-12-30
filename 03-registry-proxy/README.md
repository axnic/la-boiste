---
title: POC - Registry proxy in Go, no registry credential in the VM
status: one run done, 13 PASS, 0 FAIL
date: 2026-12-18
author: Alexandre
---

# POC - Registry proxy in Go, no registry credential in the VM

> [!SUCCESS] \
> One run gave 13 PASS and 0 FAIL. A micro-VM with no registry credential pulls and pushes images through a small HTTPS forward proxy in Go.
> Not proved: real registries and Linux (fakes and a local `registry:3` were used).
> See [RESULT.md](RESULT.md) for the results and [DESIGN.md](DESIGN.md) for the design and the tests.

## 1. Context and goal

A micro-VM must pull images from registries, and sometimes push images. Some registries need a credential. Code that runs in the VM can read a credential and send it out. Thus the credentials stay on the host, and a proxy on the host gives the VM access to the registries.

The question: can a small proxy in Go do this with no registry credential in the VM, and push only to the permitted repositories? The requirements and the approach are in [DESIGN.md](DESIGN.md#2-requirements-and-approach).

> [!NOTE] \
> [Experiment 01](../01-sandbox-vm/README.md) compared micro-VM tools. The author chose [`microsandbox`](https://github.com/superradcompany/microsandbox).
> [Experiment 02](../02-build-image/README.md) compared image builds. On 2026-12-18, the author changed the decision from `buildah` to [`buildkit`](https://github.com/moby/buildkit).
> This experiment tests `docker`, `podman` and `buildah` as clients of the VM. No test uses `buildkit` as a client.

## 2. Decision recap

The author keeps these choices for the next steps:

- The registry credentials stay on the host. The VM holds only a proxy token and the CA certificate of the proxy.
- A small proxy in Go with no cache. `zot` is not needed, because the requirements do not need a cache.
- Push is refused by default, and permitted by repository globs.
- The VM uses the proxy token, not mTLS and not `microsandbox` secrets alone. The reasons are in [DESIGN.md](DESIGN.md#8-alternatives-considered).
- A `podman` or `buildah` VM needs a client setup so that containers get no proxy token: [DESIGN.md](DESIGN.md#42-vm-client-setup).

Validation table. One run, one Mac. The tests are in [DESIGN.md](DESIGN.md#12-test-scenarios). The status of each test is in [RESULT.md](RESULT.md#3-status-of-each-experimentation).

| Requirement of the author | Tests | Status |
|---|---|---|
| The VM holds no registry credential | T3, T6, T12, T13, T14 | PASS |
| The VM reaches registries only through the proxy | T3, T5 | PASS |
| Unconfigured registry: anonymous pull, push refused | T2, T4, T5 | PASS |
| Configured registry: the proxy authenticates for pull and push | T3, T4, T7, T12, T13 | PASS |
| Push only inside the repository globs | T4, T12, T13 | PASS |
| Credentials from `fnox`, `gh` or `gcloud`, renewed after expiry | T1, T7 | PASS |
| Clients: `docker`, `podman`, `buildah` | T2, T12, T13 | PASS |
| One proxy for each VM | No dedicated test | Not tested |

T8 only measures the footprint. T9 and T10 test the alternatives, and PASS means that the expected behavior was seen: see [RESULT.md](RESULT.md#5-what-the-results-show).

## 3. Scope and limits of the tests

These limits come from the design of the tests. The limits of the run are in [RESULT.md](RESULT.md#6-limits-of-this-run).

- No real private registry, `ghcr.io`, `gcr.io` or Artifact Registry, `gh`, `gcloud` or `fnox` was used. The tests use fakes and a local `registry:3`. The only real registry is Docker Hub, anonymous.
- Linux was not run.
- The clients are the `docker` daemon, `podman` and `buildah`. `skopeo`, `containerd` and `buildkit` were not tested.
- `buildah` was tested with `vfs` storage and `chroot` isolation only.
- The `quay.io` images are not pinned.
- From the VM, the refusal of private addresses was tested with IP literals only.
- T9 used plain HTTP only, not HTTPS.
- T10 tested pulls only, not the legacy graphdriver and not other runtimes.

## 4. Rerun

### 4.1 Requirements

- A Mac Apple Silicon (aarch64).
- `mise`, which installs Go 1.27.5 from `mise.toml`.
- `microsandbox` 0.8.5 installed. The VM tests need it.
- Access to Docker Hub for the VM images (`docker:29.10.2-dind`, `registry:3`) and for `alpine:3.21`. Docker Hub limits anonymous pulls (100 for each 6 hours and each IP address).
- Access to `quay.io` for `quay.io/podman/stable` and `quay.io/buildah/stable`.

The tests use fake `fnox`, `gh` and `gcloud`. They do not need the real tools.

This experiment is not yet pushed to the remote repository, thus there is no clone command. `go.mod` uses a relative path to `../00-experimentations-sdk`: keep the whole repository.

### 4.2 Run

The `mise` tasks of this series are in `mise.toml` and `.mise/tasks/` of this directory. Run them from this directory, with the Go version of its `mise.toml`. The first time, run `mise trust` on the `mise.toml` files.

| Task | Effect |
|---|---|
| `mise run` | Runs the proxy series, then `cleanup`. |
| `mise run lint` | Runs `gofmt`, `go vet` and the unit tests of this series. No VM. |
| `mise run test` | Runs only the unit tests. No VM, no network. |

From the root of the repository, `mise run experimentations:registry-proxy` does the same as `mise run` here. At the root, `mise run` runs the lint, then the three series one after the other (setup, run and clean up of each series).

The results go to `results/proxy/`. When the program ends with exit code 1 (at least one experimentation is FAIL), this is a result, not an error: the task prints a warning and continues. Exit code 2 (usage or configuration error) stops the task.

The tasks run the full series only. To run some experimentations, use these commands in `03-registry-proxy/`:

```text
mise install
mise run lint
go run ./proxy --list
go run ./proxy --id T1,T5 --results /tmp/x
```

The local `mise run lint` checks only this series (`gofmt`, `go vet` and the unit tests, no VM). The flags, the result files, the statuses and the exit codes are in the [SDK README](../00-experimentations-sdk/README.md).

Run one experiment program at a time: the VM names are fixed (`lb-r-*`). Your numbers differ from [RESULT.md](RESULT.md), because the results depend on the host and the network.

### 4.3 Clean up

The program removes its VMs and temporary directories, also after a failed test. After a crash or Ctrl+C, run this task:

```text
mise run cleanup
```

It removes only the names that this series makes: `lb-r-*` and `lb-registry-proxy*`. It does not touch other `lb-*` VMs.

Manual way:

```text
msb ls                                  # sandboxes: look for names that start with lb-r-
msb rm -f <name> [<name>...]            # stop and remove a sandbox
```

### 4.4 Troubleshooting

| Problem | Cause | Action |
|---|---|---|
| A VM `lb-r-*` already exists | An earlier run stopped before its clean-up. | Run `msb ls`, then `msb rm -f <name>`. |
| Pull error or HTTP 429 from Docker Hub | Rate limit on anonymous pulls. | Wait, then run again. |
| A `RUN` step exits 0 with empty output | Known, cause not found. | See [constraints](DESIGN.md#9-technical-constraints). The tests add `sleep 2`. |

## Appendix A. Glossary

| Term | Meaning |
|---|---|
| micro-VM, VM | A light virtual machine that runs a Linux guest. |
| host | The machine of the user. |
| upstream | The real registry behind the proxy, for example `ghcr.io`. |
| forward proxy | A proxy that the client selects with `HTTPS_PROXY` settings. The client sends `CONNECT host:port` to it. |
| TLS interception | The proxy ends the TLS connection of the client with a certificate that it makes. It then opens its own connection to the upstream. |
| CA | The certificate authority of one proxy. The VM trusts its certificate. |
| proxy token | A random password that the VM sends to use the proxy. |
| configured registry | A registry with an entry in the template. It has one credential set. |
| anonymous registry | A registry with no entry in the template. |
| template | The CUE file of the user. It has a `registry` block. |
| glob | A pattern for a repository path. `*` matches all characters. |
| fake upstream | A registry in memory with Basic or Bearer authentication. The tests start it. |

## Appendix B. References

- [DESIGN.md](DESIGN.md): requirements, architecture, template and protocol of each test.
- [RESULT.md](RESULT.md): results and conclusion of the run.
- [Experiment SDK](../00-experimentations-sdk/README.md): flags, result files, statuses and exit codes.
- go-containerregistry: https://github.com/google/go-containerregistry
- OCI distribution specification: https://github.com/opencontainers/distribution-spec
- CUE Go API: https://pkg.go.dev/cuelang.org/go/cue
- Docker daemon proxy settings: https://docs.docker.com/engine/daemon/proxy/
- microsandbox: https://github.com/superradcompany/microsandbox

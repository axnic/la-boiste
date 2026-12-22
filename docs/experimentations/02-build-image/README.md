---
titre: POC - Build of OCI images from a Dockerfile
statut: one run of each approach done, decision `buildkit` (choice of the author, review of 2026-12-18)
date: 2026-12-17
auteur: Alexandre
---

# POC - Build of OCI images from a Dockerfile

> [!SUCCESS] \
> Decision: the author chooses `buildkit` for `la-boiste`. It replaces the earlier choice `buildah` (review of 2026-12-18).
> The data alone did not force this choice.
> One run of each approach gave 0 FAIL.
> See [RESULT.md](RESULT.md) for the results and the conclusion.

## 1. Context and goal

The `la-boiste` CLI is one Go binary for macOS on Apple Silicon. It must build an OCI image from a Dockerfile. Then the CLI loads the image into [`microsandbox`](https://github.com/superradcompany/microsandbox). `microsandbox` only pulls or loads OCI images.

The question: which build approach works, is simple, and keeps the build network under control? The author prefers a library fully embedded in the Go binary.

The four approaches (`docker`, `buildkit`, `buildah`, `registry`) and the tests are in [DESIGN.md](DESIGN.md).

## 2. Decision recap

The author chooses [`buildkit`](https://github.com/moby/buildkit), with `buildkitd` in a `microsandbox` micro-VM. The reason: `buildkit` has no CLI to drive. The host uses the typed Go client `github.com/moby/buildkit/client` (`client.New`, `Solve`). `buildah` needs a CLI that the host drives through exec and whose text output the host parses. `buildkit` passes every need except the host footprint (T7), which is PARTIAL because it needs a daemon in a micro-VM. The data did not force this choice. The pros and the costs are in [RESULT.md](RESULT.md#7-conclusion).

Validation table. One run, one Mac. The test column gives the ID in [DESIGN.md](DESIGN.md#10-tests).

| Need | Test | `docker` | `buildkit` | `buildah` | `registry` |
|---|---|---|---|---|---|
| Build with `COPY` | T1 | PASS | PASS | PASS | PASS |
| `RUN` step | T2 | PASS | PASS | PASS | SKIP |
| Multi-stage build | T4 | PASS | PASS | PASS | SKIP |
| Cache | T3 | PASS | PASS | PASS | PASS |
| Load in `microsandbox` | T5 | PASS | PASS | PASS | PARTIAL |
| Digest stability | T6 | PASS | PASS | PASS | PASS |
| Host footprint | T7 | PARTIAL | PARTIAL | PARTIAL | PASS |
| Allow-list of hosts for each build | T8 | PARTIAL | PASS | PASS | SKIP |

The alternative is [`buildah`](https://github.com/containers/buildah), for its smaller host binary and its absence of a daemon in the micro-VM.

## 3. Scope and limits of the tests

These limits come from the design of the tests.

- The tests use three small Dockerfiles. They do not cover large images or many layers.
- `registry` reads only a subset of the Dockerfile.
- The `apk` versions are not pinned. They come from the current Alpine repositories, so a later run can use other versions.
- The guest is one Alpine micro-VM on Apple Silicon.
- A PARTIAL status means the test has limits. It does not always mean a defect.

The limits of the run itself are in [RESULT.md](RESULT.md#6-limits-of-this-run).

## 4. Rerun

### 4.1 Requirements

| Item | Value |
|---|---|
| Host | Mac Apple Silicon (aarch64). The guests are aarch64 Alpine micro-VMs. |
| Memory | `buildkit`: one micro-VM of 3 GiB (3072 MiB, 2 CPUs). `buildah`: up to two micro-VMs of 2 GiB (2048 MiB, 2 CPUs each). |
| Disk | `buildah` makes an ext4 loop file of 6 GB in its VM. The file is sparse: it grows only with the data written. Add the image cache of `microsandbox` and the OCI archives, which are in the user temporary directory (`$TMPDIR`, directories `lb-b-<approach>-*`). |
| Network | Access to `registry-1.docker.io`, `auth.docker.io`, `production.cloudflare.docker.com`, `production.cloudfront.docker.com`, `dl-cdn.alpinelinux.org` and `cdn.alpinelinux.org`. Docker Hub can rate limit anonymous pulls. |
| `mise` | Installs Go 1.27.5 from `mise.toml`. |
| `microsandbox` | Version 0.8.5. Command: `brew install superradcompany/tap/microsandbox`. All approaches need it, because T5 loads the archives into `microsandbox`. |
| Docker daemon | `docker` approach only. The author used OrbStack. The other approaches need no Docker. |

For the `docker` approach, the program pings the daemon through the Docker environment. When the daemon does not answer, the program runs `orbctl start` and runs `orbctl stop` at the end. With another Docker daemon, start it before the run.

### 4.2 Get the code

Clone the whole repository. `go.mod` uses `replace` with relative paths to `../00-experimentations-sdk` and `../01-sandbox-vm` (package `microsandbox/lab`). Both directories must be present.

```text
git clone https://github.com/axnic/la-boiste
cd la-boiste/experimentations/02-build-image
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
go run ./docker --list
```

The last command lists T1 to T8 and does not start a build.

### 4.4 Run

Run one approach at a time. Do not run two approaches in parallel. They share the image cache of `microsandbox` and the VM names `lb-b-*`.

The `mise` tasks of this series are in `mise.toml` and `.mise/tasks/` of this directory. Run them from this directory, with the Go version of its `mise.toml`. The first time, run `mise trust` on the `mise.toml` files.

| Task | Effect |
|---|---|
| `mise run` | Runs `docker`, `buildkit`, `buildah` and `registry` one after the other, then `cleanup`. |
| `mise run <approach>` | Runs one approach (`docker`, `buildkit`, `buildah` or `registry`). |

From the root of the repository, `mise run experimentations:build-image` does the same as `mise run` here. At the root, `mise run` runs the lint, then the three series one after the other (setup, run and clean up of each series).

The results go to `results/<approach>/`. When a program ends with exit code 1 (at least one experimentation is FAIL), this is a result, not an error: the task prints a warning and continues. Exit code 2 (usage or configuration error) stops the task.

The tasks run the full series only. To run some experimentations or one domain, use `go run` in this directory:

```text
go run ./<approach> --results results/<approach>
```

`<approach>` is `docker`, `buildkit`, `buildah` or `registry`. Shared code is in `internal/`. The flags, the result files, the statuses and the exit codes are in the [SDK README](../00-experimentations-sdk/README.md). Examples:

```text
go run ./buildkit --results results/buildkit
go run ./buildah --id T1,T2,T5 --results results/buildah
go run ./registry --domain build --results results/registry
```

T5 loads the archives that T1 and T2 built in the same run. `--id T5` alone gives SKIP. Use `--id T1,T2,T5`. Without T2, T5 gives PARTIAL, because it does not check `curl`.

Your numbers differ from [RESULT.md](RESULT.md), because the results depend on the host and the network.

Duration of a full run (T1 to T8, one run on one Mac, from `results/*/run.txt`):

| Approach | Duration |
|---|---:|
| `docker` | about 15 s |
| `buildkit` | about 47 s |
| `buildah` | about 45 s |
| `registry` | about 8 s |

### 4.5 Clean up

After a crash or a stop with Ctrl+C, a run can leave VMs, images and temporary files. Run this task:

```text
mise run cleanup
```

It removes only the names that this series makes: `lb-b-*` (sandboxes, volumes, the T5 image tags, `docker` images, and entries in `$TMPDIR`). It does not touch other `lb-*` VMs.

Manual way: T5 uses the image tags `lb-b-t5-simple:latest` and `lb-b-t5-run:latest`. `msb load` also registers the tags that the archives store (`lb-b-t1:latest` and `lb-b-t2:latest`).

```text
msb ls                                  # sandboxes: look for names that start with lb-b-
msb rm -f <name> [<name>...]            # stop and remove a sandbox
msb image ls                            # cached images
msb image rm lb-b-t5-simple:latest lb-b-t5-run:latest lb-b-t1:latest lb-b-t2:latest
docker images 'lb-b-*'                  # docker approach only
docker rmi <image> [<image>...]
rm -rf "${TMPDIR:-/tmp}"/lb-b-*          # archives and temporary directories (lb-b-<approach>-*)
```

### 4.6 Troubleshooting

| Problem | Cause | Action |
|---|---|---|
| `docker daemon does not answer` and `orbctl start failed` | OrbStack is not installed or not running. | Start OrbStack, or start another Docker daemon. Check with `docker info`. |
| A VM `lb-b-*` already exists | An earlier run stopped before its clean-up. | Run `msb ls`, then `msb rm -f <name>`. |
| Pull error or HTTP 429 from Docker Hub | Rate limit on anonymous pulls. | Wait, then run again. |
| `apk` gives `certificate verify failed` | TLS interception CA not trusted in the guest. | See [TLS CA](DESIGN.md#7-technical-constraints). |
| A pull of a Docker Hub blob fails when the network policy is on | Redirect to a host that is not in the allow-list. | See [Cloudfront redirect](DESIGN.md#7-technical-constraints). |
| `EINVAL` when `buildah` or `buildkitd` starts | Overlay on an overlay. | See [Overlay on overlay](DESIGN.md#7-technical-constraints). |

## Appendix A. Glossary

| Term | Meaning |
|---|---|
| OCI archive | A tar file that holds an image in the OCI format (or in the docker format). The host writes it, and `microsandbox` loads it. |
| Dockerfile | A text file that lists the build instructions of an image. |
| `RUN` | A Dockerfile instruction that runs a command during the build. It needs a Linux kernel. |
| Multi-stage | A Dockerfile with more than one `FROM`. A later stage copies files from an earlier stage with `COPY --from`. |
| Layer | A set of file changes. Each instruction can add one layer to the image. |
| Cache | The layers of an earlier build. A new build reuses them when the instruction and its input do not change. |
| Cold build | A build with no build cache and no locally stored base image. |
| Digest | A hash that identifies an image or a layer. |
| Daemon | A background process that does the work for a client. `dockerd` and `buildkitd` are daemons. |
| Micro-VM | A light virtual machine that runs a Linux guest. `microsandbox` creates them. |
| Builder | The Go implementation of the `Builder` interface for one approach. |
| Caps | The four capabilities that a builder reports: `Run`, `MultiStage`, `NetworkPolicy` and `NeedsDaemon`. |
| Experimentation | One test, with an ID such as T1 and a name. |

## Appendix B. References

- [DESIGN.md](DESIGN.md): approaches, architecture and protocol of each test.
- [RESULT.md](RESULT.md): results and conclusion of the run.
- [Experiment SDK](../00-experimentations-sdk/README.md): flags, result files, statuses and exit codes.
- buildkit repository: https://github.com/moby/buildkit
- buildah repository: https://github.com/containers/buildah
- go-containerregistry repository: https://github.com/google/go-containerregistry
- moby repository (Docker SDK): https://github.com/moby/moby
- microsandbox repository: https://github.com/superradcompany/microsandbox

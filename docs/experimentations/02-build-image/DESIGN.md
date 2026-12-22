# POC - Design of the experimentations for the build of OCI images

This document explains the question, the approaches, the architecture and the protocol of each test. It has no measured results. The results are in [RESULT.md](RESULT.md). The goal and the way to rerun are in [README.md](README.md).

## 1. Context

The context and the goal of the experimentation are in [README.md](README.md#1-context-and-goal). The tests compare the four approaches of [section 2](#2-approaches).

## 2. Approaches

The four approaches run the same test series.

| Name | Approach |
|------|----------|
| `docker` | Baseline. The [Docker SDK](https://github.com/moby/moby) talks to the Docker daemon on the Mac (OrbStack). |
| `buildkit` | The [`moby/buildkit`](https://github.com/moby/buildkit) client runs on the host. `buildkitd` runs in a `microsandbox` micro-VM (Alpine, `apk add buildkit`). The host reaches its socket. |
| `buildah` | [`buildah`](https://github.com/containers/buildah) (from `apk`) runs in a `microsandbox` micro-VM. The host drives it with the SDK exec. It uses `--isolation chroot` and the `overlay` storage driver on an ext4 loop file ([section 7](#7-technical-constraints)). If the loop file fails, it uses `vfs`. The host binary does not import `buildah` as a Go library. |
| `registry` | The [`go-containerregistry`](https://github.com/google/go-containerregistry) library builds the image in the Go process. It writes layers and config. It has no `RUN` and no Dockerfile engine. It reads a subset of the Dockerfile (about 60 lines of parser): `FROM`, `COPY`, `ENV`, `WORKDIR`, `ENTRYPOINT` and `CMD`. |

### Why `buildah` and `buildkitd` run in a micro-VM

- A `RUN` step runs a command in a root filesystem. This needs a Linux kernel.
- The `imagebuildah` package of `buildah` has a no-op stub on non-Linux systems. A build with `RUN` does not work on macOS.
- `buildkitd` runs on Linux and Windows only. The `buildctl` client exists on macOS.
- Its maintainers archived Kaniko in June 2025. Do not choose it.

Result: a build with `RUN` on macOS needs a Linux kernel. The kernel comes from a Docker daemon (`docker`) or from a micro-VM (`buildkit`, `buildah`). The `registry` approach avoids this need, because it does not run commands.

## 3. Architecture

```mermaid
flowchart LR
    CLI["Host binary (macOS, Go)"] --> I{"Builder"}
    I -->|"docker"| D["Docker daemon (OrbStack)"]
    I -->|"buildkit"| BK["buildkitd in a micro-VM"]
    I -->|"buildah"| BH["buildah in a micro-VM"]
    I -->|"registry"| R["go-containerregistry, in process"]
    D --> A["OCI archive on the host"]
    BK --> A
    BH --> A
    R --> A
    A --> L{"Load"}
    L --> M["microsandbox"]
    M --> V["Micro-VM runs the image"]
```

## 4. Builder interface and Caps

The `builder` package defines the interface. Each approach has its own package that exports `New()`. The experiments live once in the `exp` package. They call the current builder and adapt to its Caps.

- A `Request` holds the context directory, the Dockerfile path, the tag, a no-cache flag and a list of allowed hosts. The list of allowed hosts applies only if `Caps.NetworkPolicy` is true.
- A `Result` holds the archive path, the digest, the duration, the number of cached steps and the end of the build log. The number of cached steps is -1 if it is unknown.
- A builder has five methods: `Name`, `Caps`, `Start`, `Build` and `Stop`.
- `Start` checks or starts the daemon or the micro-VM. It is idempotent.
- `Stop` removes what `Start` created. The micro-VM names start with `lb-b-`.
- Caps are the four capabilities that a builder reports: `Run`, `MultiStage`, `NetworkPolicy` and `NeedsDaemon`.

## 5. Code layout

The programs use the experiment SDK in [../00-experimentations-sdk/](../00-experimentations-sdk/README.md).

```text
02-build-image/
├── docker/        main and builder of the docker approach
├── buildkit/      main and builder of the buildkit approach
├── buildah/       main and builder of the buildah approach
├── registry/      main and builder of the registry approach
├── internal/
│   ├── builder/   Builder interface (Caps, Request, Result) and a fake builder for tests
│   ├── exp/       experimentations T1 to T8, written once for all approaches (helpers/ inside)
│   └── testdata/  Dockerfiles: simple, run, multistage
├── results/       run results, one folder for each approach
├── RESULT.md      results and conclusion
├── DESIGN.md      this file
└── README.md      goal, limits, rerun
```

Each approach directory is a `main` package: it holds `main.go` and the builder. Each `main` calls `builder.Use(...)`, then starts the SDK. The `internal/exp` package calls `builder.Current()` and adapts to the Caps of the builder.

## 6. Equal conditions

- Cold build: a build with no build cache and no locally stored base image. The approach pulls the base image again. For cold builds, `docker` also removes the base image tag from the daemon store of the user (forced).
- T6: each approach uses the strongest reproducibility setting that it supports, and T6 logs the setting.

  | Approach | Setting |
  |----------|---------|
  | `buildkit` | `SOURCE_DATE_EPOCH=0` and `rewrite-timestamp` |
  | `buildah` | `--timestamp 0` |
  | `docker` | Build-arg `SOURCE_DATE_EPOCH=0`. The client API has no `rewrite-timestamp` option. With `RUN` steps, the mtimes of the layer files would not be clamped. |
  | `registry` | None to set. The output is deterministic by construction (sorted entries, zero mtime, root owner, no creation time). |

  Without a setting, the image creation time and the history change the digest.
- T8: the allowed step must succeed (`curl` is in the archive). The blocked step passes only when the build error matches a network-block signature. The signatures are: connection reset or refused, TLS or certificate error, DNS failure, 403 or forbidden, timeout, and network unreachable.

## 7. Technical constraints

These constraints come from the micro-VM and its network policy.

- Overlay on overlay: the root of the micro-VM is an overlay. An overlay on an overlay fails with `EINVAL`. `buildah` uses an ext4 loop file on `/var/lib/containers`. `buildkitd` uses the `native` snapshotter.
- TLS CA: when the network policy is on, the micro-VM intercepts TLS. The guest does not trust the interception CA, and `apk` gives `certificate verify failed`. Mount the interception CA in the `RUN` containers.
- Cloudfront redirect: Docker Hub blobs redirect to `production.cloudfront.docker.com`. The allow-list needs this host.
- `netavark`: `buildah` needs `netavark` in the guest.

## 8. Result rules

Each result has one of four states.

| State | Meaning |
|-------|---------|
| PASS | The experiment runs and all the checks succeed. |
| PARTIAL | The experiment runs, but a check fails for a known limit of the approach. The log gives the exact reason. |
| FAIL | The experiment must work with the Caps of the approach, and it does not. |
| SKIP | The Caps of the approach do not allow the experiment. The log gives the missing capability. |

Rules for all experiments:

1. Read the Caps of the current builder before the first step.
2. Use SKIP when a capability that the experiment needs is false. Do not use FAIL.
3. Use FAIL for a bug or an error with a capability that is true.
4. Write the reason in the log for each PARTIAL, FAIL and SKIP.
5. Remove everything that the experiment creates, also after an error.

The exit codes and the result files are in the [SDK README](../00-experimentations-sdk/README.md).

```mermaid
flowchart TD
    S["Experiment starts"] --> C{"Caps allow the experiment?"}
    C -->|"no"| SK["SKIP with the missing capability"]
    C -->|"yes"| R["Run the steps"]
    R --> E{"Error?"}
    E -->|"yes"| F["FAIL with the error"]
    E -->|"no"| K{"All checks succeed?"}
    K -->|"yes"| P["PASS"]
    K -->|"no, known limit"| PA["PARTIAL with the reason"]
    K -->|"no, other cause"| F
```

Summary of the rules by Caps:

| Experiment | Needs | False capability gives |
|------------|-------|------------------------|
| T1 | None | Not used |
| T2 | `Run` | SKIP |
| T3 | None | PARTIAL if the approach reports no cache |
| T4 | `MultiStage` and `Run` | SKIP |
| T5 | None | PARTIAL if there is no T2 archive |
| T6 | None | Not used |
| T7 | None | PARTIAL if `NeedsDaemon` is true or a micro-VM is necessary |
| T8 | `NetworkPolicy` | PARTIAL if `Run` is true. SKIP if `Run` is false. |

In the state tables below, a state that is not listed is not used.

## 9. Fixtures

| Directory | Dockerfile content |
|-----------|--------------------|
| `testdata/simple` | `FROM alpine:3.21`, `COPY hello.txt`, `CMD` |
| `testdata/run` | The `simple` Dockerfile plus `RUN apk add --no-cache curl` |
| `testdata/multistage` | Stage `b` runs `RUN echo built > /out.txt`. The last stage runs `COPY --from=b /out.txt /out.txt`. |

Each directory has a `hello.txt` file.

## 10. Tests

| ID | Domain | Test | Expected result |
|---|---|---|---|
| T1 | build | Build with `COPY`, no cache | The archive is valid. `hello.txt` is in a layer. |
| T2 | build | Build with `RUN apk add --no-cache curl` | `curl` is in the image. |
| T3 | build | Cache: cold, same input, changed input | Build 2 is faster. Build 3 rebuilds only the later steps. |
| T4 | build | Multi-stage with `COPY --from` | `/out.txt` contains `built`. |
| T5 | load | Load the archives into `microsandbox` | `cat /hello.txt` and `curl --version` work. |
| T6 | build | Digest stability of two clean builds | The two digests are equal. |
| T7 | host | Host footprint | Daemon, micro-VM, extra binaries, Go packages and binary size. |
| T8 | network | Allow-list of hosts for the build | A `RUN` step reaches `dl-cdn.alpinelinux.org` and `curl` is in the archive. A `RUN` step to `example.com` fails with a network-block error. |

### T1 - build-copy

1. Start the builder.
2. Build `testdata/simple` with no cache.
3. Measure the total time in milliseconds.
4. Open the archive.
5. Check that the archive is a valid OCI or docker archive.
6. Check that `hello.txt` is in a layer.

| State | Rule |
|-------|------|
| PASS | The build ends. The archive is valid. `hello.txt` is in a layer. The test records the time. |
| PARTIAL | The archive is valid, but the approach cannot check a part of it. The log gives the part. |
| FAIL | The build fails, the archive is not valid, or `hello.txt` is not in a layer. |

All approaches must build a `COPY`. For `registry`, the Dockerfile uses only the supported subset. A failure is FAIL.

### T2 - build-run

```mermaid
stateDiagram-v2
    [*] --> Start
    Start : Builder started
    Start --> Build : build testdata/run
    Build : RUN apk add --no-cache curl
    Build --> Inspect : archive written
    Inspect : Layers inspected for curl
    Inspect --> [*]
```

1. Check `Caps.Run`.
2. Build `testdata/run`. It adds `RUN apk add --no-cache curl`.
3. Measure the total time in milliseconds.
4. Check that `curl` exists in the image. Inspect the layers, or run the image in T5.

| State | Rule |
|-------|------|
| PASS | `Caps.Run` is true. The build ends. `curl` exists in the image. The test records the time. |
| PARTIAL | The build ends, but the check for `curl` is only by layer names. The log says so. |
| FAIL | `Caps.Run` is true and the build fails, or `curl` is not in the image. |
| SKIP | `Caps.Run` is false. |

### T3 - build-cache

```mermaid
stateDiagram-v2
    [*] --> First
    First : Build 1, cold
    First --> Second : same input
    Second : Build 2, must be faster
    Second --> Changed : change hello.txt
    Changed : Build 3, only later steps rebuild
    Changed --> [*]
```

1. Build `testdata/run` as a cold build. Record the time and `CachedSteps`.
2. Build it again with the same input. Record the time and `CachedSteps`.
3. Change `hello.txt`.
4. Build it a third time. Record the time and `CachedSteps`.
5. Compare the three times.
6. Check that the third build rebuilds only the steps after the change.

| State | Rule |
|-------|------|
| PASS | Build 2 is strictly faster than build 1. In build 3, only the steps from the changed `COPY` rebuild. The test records the three times. |
| PARTIAL | Build 2 is not faster than build 1, but it reports cached steps or `CachedSteps` is unknown (-1). Or build 3 does not show a partial rebuild (`CachedSteps` is -1, no step cached, or no step invalidated). The log gives the reason. |
| FAIL | Build 2 is not faster than build 1 and no step is cached. Or build 3 uses the old file. |

For `registry`, no `RUN` step exists. If the approach has no cache, the result is PARTIAL with this reason.

### T4 - build-multistage

1. Check `Caps.MultiStage` and `Caps.Run`.
2. Build `testdata/multistage`.
3. Measure the total time in milliseconds.
4. Check that `/out.txt` exists in the last image.
5. Check that the content of `/out.txt` is `built`.

| State | Rule |
|-------|------|
| PASS | Both Caps are true. The build ends. `/out.txt` contains `built`. |
| PARTIAL | The build ends, but the check reads only the layer file list. The log says so. |
| FAIL | Both Caps are true and the build fails, or `/out.txt` is missing or wrong. |
| SKIP | `Caps.MultiStage` or `Caps.Run` is false. |

### T5 - load-in-vm

```mermaid
flowchart LR
    A1["T1 archive"] --> M["microsandbox"]
    A2["T2 archive"] --> M
    M --> C1["cat /hello.txt"]
    M --> C2["curl --version"]
```

1. Take the archive of T1. Take the archive of T2 if it exists.
2. Load each archive into `microsandbox` with `msb load -i <archive> -t <ref>`.
3. With the SDK, create a micro-VM from the ref.
4. Run `cat /hello.txt`.
5. If the T2 archive exists, run `curl --version`.
6. Remove the micro-VMs and the images. Also remove the tags that the archive stores (`lb-b-t1:latest` and `lb-b-t2:latest`).
7. Record the gaps.

| State | Rule |
|-------|------|
| PASS | Both checks pass. |
| PARTIAL | The hello check passes and the approach has no `RUN` support, so no T2 archive exists. The reason is "no T2 archive, curl not checked". |
| FAIL | The archive does not load, or a command returns a wrong output. |
| SKIP | The T1 archive does not exist. |

T5 needs the archives of T1 and T2 from the same run.

### T6 - digest-stability

1. Apply the strongest reproducibility setting that the approach supports (see [section 6](#6-equal-conditions)). Log the setting.
2. Build `testdata/simple` with no cache. Record the digest.
3. Build it again with no cache. Record the digest.
4. Compare the two digests.
5. If the digests differ, compare the layers (`diff_ids`) and the fields of the image config one by one.

| State | Rule |
|-------|------|
| PASS | The two digests are equal. |
| PARTIAL | The digests differ, the layers (`diff_ids`) are equal, and only fields of the image config differ. The log names the fields. |
| FAIL | The digests differ and the layers differ, or a build fails. |

### T7 - host-footprint

1. Record if the approach needs a daemon.
2. Record the extra binaries that the host needs.
3. Record if the approach needs a micro-VM.
4. Log the binaries of `docker`, `msb`, `buildctl`, `buildkitd` and `buildah` that the host has in its `PATH`.
5. Run `go list -deps` on the main package of the approach. Log the number of packages of the whole binary (shared code included).
6. Build the main package and measure the size of the Go binary.

This experiment gives information. It does not judge the build.

| State | Rule |
|-------|------|
| PASS | The test records all measures. The approach needs no daemon and no micro-VM. |
| PARTIAL | The test records all measures, and the approach needs a daemon (`Caps.NeedsDaemon`) or a micro-VM. The log names which. |
| FAIL | A measure cannot be taken. |

### T8 - build-network

```mermaid
flowchart LR
    B["RUN step in the build"] --> P{"AllowHosts policy"}
    P -->|"dl-cdn.alpinelinux.org and registries"| OK["Reachable"]
    P -->|"example.com"| KO["Blocked, RUN fails"]
```

1. Check `Caps.NetworkPolicy`.
2. Set `AllowHosts` to the registries and `dl-cdn.alpinelinux.org`.
3. Build an image with `RUN apk add --no-cache curl`. The step uses `apk` to reach `dl-cdn.alpinelinux.org`.
4. Check that the build succeeds and that `usr/bin/curl` is in the archive. If this check fails, stop: the blocked step means nothing.
5. Build an image with a `RUN wget https://example.com` step.
6. Check that the build fails. Check that the error matches a network-block signature (see [section 6](#6-equal-conditions)). If the build fails for another reason, the state is FAIL.

| State | Rule |
|-------|------|
| PASS | `Caps.NetworkPolicy` is true. The CDN step works. The `example.com` step fails. |
| PARTIAL | `Caps.NetworkPolicy` is false and `Caps.Run` is true. The log says: the approach has no per-build network policy (no allow-list of hosts for each build). |
| FAIL | `Caps.NetworkPolicy` is true, and the `example.com` step works, the CDN step fails, or the `example.com` step fails without a network-block signature. |
| SKIP | `Caps.Run` is false. The approach has no network for a `RUN` step. |

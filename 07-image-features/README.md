---
title: POC - Container engines in the managed image, behind the registry proxy
status: one run done after the fix round, 12 PASS, 0 FAIL
date: 2026-12-20
author: Alexandre
---

# POC - Container engines in the managed image, behind the registry proxy

> [!NOTE] \
> This experiment tests one path. A managed image has `docker` (BuildKit) or `podman` (`buildah`, rootless or root) inside the sandbox, wired to the registry proxy of experiment 03. The last run gave 12 PASS, 0 FAIL.
> The design and the tests are in [DESIGN.md](DESIGN.md). The run, the results and the conclusion are in [RESULT.md](RESULT.md).

## 1. Context and goal

[Experiment 06](../06-managed-image/README.md) made a managed image from a CUE spec. The base is Wolfi. BuildKit builds the image in a micro-VM, and `msb load` loads it. The schema has a field `features`, and the generator refuses it with the text `experiment 07`.

[Experiment 03](../03-registry-proxy/README.md) made a registry proxy on the host. The registry credentials stay on the host. The VM holds only a proxy token and the CA of the proxy. The sandbox network allows only TCP to the proxy port.

The question: can the managed image give the agent container engines inside the sandbox? Can they use the proxy of experiment 03 with no registry credential in the image or in the VM? The requirements and the approach are in [DESIGN.md](DESIGN.md#2-requirements-and-approach).

## 2. Decision recap

The author keeps these choices for the experiment:

- The engines come in two sets. One image has one set only:
  - `docker` with BuildKit. `dockerd` and `containerd` run as root. BuildKit is the builder of `dockerd`. The client is `docker buildx`.
  - `podman` with `buildah`. `podman` is rootless for the agent user by default. It can also run in root mode (see the matrix).
- The engine matrix is below. `docker` is root only. `podman` is root or rootless, and rootless is the default.

| Engine | Root | Rootless | Free software |
|---|---|---|---|
| `docker` | yes | no | yes |
| `podman` | yes | yes (default) | yes |

The column "Free software" is a fact of the licences (Apache 2.0 for both engines and their builders). It has no test.

- Root mode of `podman`: the service `podman system service` runs as root. The agent is a remote client through a socket of the group `podman`. `buildah` has no service, so it runs as root only: the agent cannot use it in this mode.
- The proxy of experiment 03 is the target design. The experiment copies its code and does not change it.
- The schema of the field `features` has one engine at most. `rootless: false` gives the root mode of `podman`. The schema and its refused cases are in [DESIGN.md](DESIGN.md#4-schema).
- The images of `podman` (both modes) hold two wrappers (`podman` and `buildah`, first in `PATH`). They add `--http-proxy=false` to build commands (`build`, `bud`, `build-using-dockerfile`, `image build` and `buildx build`), because the setting `http_proxy = false` does not apply to builds ([RESULT.md](RESULT.md#2-run-history-and-design-fixes)).
- The image holds the software and the static configuration. The proxy URL, the token and the CA are per instance. They are written in the VM at start.
- The membership of the group `docker` (and of the group `podman` in root mode) is equal to root in the VM. The author accepts this limit. T10 makes it visible.

Validation table. The tests are in [DESIGN.md](DESIGN.md#10-test-scenarios).

| Requirement of the author | Tests | Status |
|---|---|---|
| `features` accepts the three forms and refuses the cases of the [schema](DESIGN.md#4-schema) | T1 | PASS |
| The generator is deterministic and the context holds no instance value | T1 | PASS |
| Each image (`docker`, `podman`, `podman` root) builds and holds no per-instance file. The proxy is made after the build, so the image has no token and no CA by construction. The strings are searched in the config, the manifest and the index only | T2 | PASS |
| `docker` with BuildKit runs as root and the agent uses it | T3, T4, T5 | PASS |
| `podman` and `buildah` run rootless for the agent | T7, T8 | PASS |
| `podman` runs in root mode: root service, remote client for the agent | T11 | PASS |
| Pull and build go through the proxy | T4, T5, T7, T8, T11 | PASS |
| Push only to the allowed repositories | T6, T8, T11 | PASS |
| The VM has no direct route to a registry. The probes are by name and by IP, from the docker VM, from the root podman VM and from a docker bridge container. The rootless podman VM has the pull check only | T9 | PASS |
| A `RUN` step does not see the proxy token | T5, T7, T8, T11 | PASS |
| The VM has no registry credential, and the limit of the token is visible | T10 | PASS |
| No secret in the results | T12 | PASS |

## 3. Scope and limits of the tests

- One run (the last of several trial runs), one Mac. The numbers are in [RESULT.md](RESULT.md). The results have no statistics.
- The scan of T2 searches strings only in the config, the manifest and the index of the archive. The layers are checked by file name only.
- The proof of "no direct route" uses the name and the IP literal. It runs from the docker VM, the root podman VM and a docker bridge container. It does not run from a `podman` container. The rootless podman VM has the pull check only.
- The only real registry is Docker Hub, anonymous. The push tests use the fake registry of experiment 03 (in the program, on the host) behind the proxy, with a fake credential.
- The engines are `docker` with BuildKit and `podman` with `buildah`. `skopeo`, `nerdctl` and a standalone `buildkitd` are not tested.
- Membership of the group `docker` is equal to root in the VM. The agent can read the proxy token through a container. In root mode, the group `podman` is equal to root in the same way: the agent reads `/etc/la-boiste/podman.conf` (token) through `podman run -v /etc/la-boiste:/h` (T10 control). The agent cannot read this file directly (owner root, mode 600). Experiment 03 already accepted the token as "in the VM". Registry credentials are never in the VM.
- Risk of this limit: the token gives only what the VM can already do through the proxy. That is pull from the configured registries, and push inside the globs. It is per instance and dies with the VM. The proxy listens on `127.0.0.1` of the host. Only this VM has a network rule to its port. Thus a copied token is of no use outside the VM. The registry credentials stay on the host.
- Consequence: with `docker`, the agent is root in the VM. The user separation between agent and root is not a security limit there. The agent can change the root-owned harnesses and the system files of its own VM, for the life of the instance. The security limit is the micro-VM and the host controls: network policy, proxy and secrets substituted on the host. Choose `podman` when the agent must not be root.
- The token file of rootless `podman` is readable by the agent. This is by design: the engine is rootless.
- In root mode, the agent cannot use `buildah`: it has no service. Only root runs it.
- The wrappers of `podman` and `buildah` have a ceiling:
  - They read only the first argument. A global flag before the subcommand (`podman --log-level debug build`) skips the wrapper.
  - An explicit `--http-proxy=true` after the injected flag wins.
  - The agent can call `/usr/bin/podman` or `/usr/bin/buildah` directly.
  - The same wrappers are in the root image. The real binaries are recorded in both modes ([RESULT.md](RESULT.md#6-results-of-each-test), T8 and T11).
  - A `buildah from` followed by `buildah run`, and an `ARG HTTPS_PROXY` in a Dockerfile, are not tested.
  - So the wrappers protect the build steps (the code of the Dockerfiles and of the base images). They do not protect against the agent, who can read the token anyway.
  - Risk if a `RUN` step gets the token: it can pull from the configured registries and push inside the globs through the proxy, without the agent. The token is of no use outside the VM.
- The version of the tools matters. The setting `http_proxy = false` does not apply to builds with the tools of this image, and [experiment 03](../03-registry-proxy/README.md) saw no leak with other versions. The measures and the open question are in [RESULT.md](RESULT.md#2-run-history-and-design-fixes). A new version can change the result, in both ways.
- The storage of the engines is on `tmpfs` in the VM (the root of the VM is an overlay). It is lost at the end of the VM, and it uses memory.
- `podman` containers use the network of the VM (`netns = "host"`), in both modes, because Wolfi has no `pasta` and podman 6 has no `slirp4netns`. Other network modes are not tested.
- The test of a rootless engine depends on the kernel of `microsandbox`: user namespaces, `newuidmap`, the storage driver, `cgroup` v2 with no `systemd`.
- The base image tag of experiment 06 is not pinned by digest.
- No test checks that the rootless agent has no path to root (`id`, setuid binaries, `sudo`).
- The packages `slirp4netns` (rootless image), `fuse-overlayfs` and `aardvark-dns` stay in the images, but the tests may not use them. The choice to remove them is open.
- That the group `docker` (and the group `podman` in root mode) is equal to root is a product choice. It is not a defect to fix in this experiment.
- The test runs on Apple Silicon (`arm64`) only.
- The disk of the host is a limit. Experiment 06 saw a builder disk fill the host. Each test removes its VMs, and the program records the free disk of the host.

## 4. Rerun

### 4.1 Requirements

- A Mac Apple Silicon (`aarch64`).
- `mise`, which installs Go from `mise.toml`.
- `microsandbox` 0.8.5 installed, with `msb` in the path.
- Access to Docker Hub for `alpine` and `busybox`, and to the build domains of [experiment 06](../06-managed-image/DESIGN.md#44-build-network).
- Free disk space on the host. Experiment 06 needed about 12 GB. This experiment adds three images (about 233 MB, 177 MB and 177 MB as archives) and the disk of the VMs. The lowest free disk of the run is in [RESULT.md](RESULT.md#5-key-measures).

### 4.2 Run

The `mise` tasks of this series are in `mise.toml` of this directory. Run them from this directory. The first time, run `mise trust` on the `mise.toml` files.

| Task | Effect |
|---|---|
| `mise run` | Runs the `imagefeatures` series, then `cleanup`. |
| `mise run cleanup` | Removes the VMs `lb-if-*`, the images `lb-if-*` and the temporary directories `lb-if-*`. |

The results go to `results/imagefeatures/`. The flags, the result files, the statuses and the exit codes are in the [SDK README](../00-experimentations-sdk/README.md).

Run one experiment program at a time. The VM names are fixed (`lb-if-*`).

### 4.3 Clean up

The program removes what it creates, also after a failed test. After a crash or Ctrl+C, run this task:

```text
mise run cleanup
```

It touches only the names of this series.

Manual way:

```text
msb ls                                  # sandboxes: look for names that start with lb-if-
msb rm -f <name> [<name>...]            # stop and remove a sandbox
msb image ls                            # images: look for names that start with lb-if-
msb image rm -f <image> [<image>...]    # remove an image
rm -rf "${TMPDIR:-/tmp}"/lb-if-*         # temporary directories of the series
```

## Appendix A. Glossary

| Term | Meaning |
|---|---|
| micro-VM, VM | A light virtual machine that runs a Linux guest. |
| host | The machine of the user. |
| managed image | An image that the project generates from the CUE. |
| feature | A block of the CUE field `features`. It adds a container engine to the image. |
| engine | A program that runs containers and builds images: `docker` or `podman`. |
| wrapper | A shell script in `/usr/local/bin` that adds `--http-proxy=false` to the build commands of `podman` and `buildah` (`build`, `bud`, `build-using-dockerfile`, `image build` and `buildx build`), then runs the real binary. |
| remote client | The `podman` CLI that sends its commands to a `podman system service` through a socket. |
| glob | A repository pattern that the proxy permits for a push, for example `team/*`. |
| builder | The part of an engine that builds an image: BuildKit for `docker`, `buildah` for `podman`. |
| rootless | The engine runs as a user that is not root. |
| root mode | The `podman` service runs as root. The agent is a remote client of its socket. |
| registry proxy | The HTTPS forward proxy of experiment 03. It runs on the host and holds the registry credentials. |
| proxy token | A random password that the VM sends to use the proxy. |
| CA | The certificate authority of one proxy. The VM trusts its certificate. |
| allowed repository | A repository that a push glob of the proxy permits. |
| control | A case that must succeed, or a planted value that a scan must find. It proves that a check can fail. |

## Appendix B. References

- [DESIGN.md](DESIGN.md): requirements, schema, generator, runtime setup, tests and protocols.
- [RESULT.md](RESULT.md): the run, the results and the conclusion.
- [Experiment SDK](../00-experimentations-sdk/README.md): flags, result files, statuses and exit codes.
- [Experiment 03](../03-registry-proxy/DESIGN.md): the registry proxy and the client setup.
- [Experiment 06](../06-managed-image/DESIGN.md): the managed image and its generator.
- Wolfi: https://github.com/wolfi-dev
- BuildKit: https://github.com/moby/buildkit
- Podman: https://podman.io
- Buildah: https://buildah.io

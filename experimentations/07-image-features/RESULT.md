---
titre: POC - Results of the image features
statut: one run done after the fix round, 12 PASS, 0 FAIL
date: 2026-12-20
auteur: Alexandre
---

# POC - Results of the image features

> [!NOTE] \
> One run gave 12 PASS, 0 FAIL, 0 PARTIAL and 0 SKIP experimentations, after a round of code fixes. Trial runs came before it (see [section 2](#2-run-history-and-design-fixes)).
> The managed image gives the agent one container engine. `docker` (BuildKit) runs as root. `podman` with `buildah` runs rootless by default, or in root mode with `rootless: false`. All pull through the registry proxy, and push only inside the allowed glob. The VM has no direct route to a registry and no registry credential.
> Main finding: with `http_proxy = false`, the real `/usr/bin/podman build` and `/usr/bin/buildah build` of this image (podman 6.0.2, buildah 1.43.1) pass the proxy URL with the token to the `RUN` steps. The measures `rootless-podman-build-leaks-without-wrapper`, `root-podman-build-leaks-without-wrapper` and `root-buildah-build-leaks-without-wrapper` are all 1, and the real rootless `buildah build` leaks in its control. Two wrappers in the image fix it. The rootless mode is not the cause of the difference with experiment 03. The probable cause is the version (see [section 2](#2-run-history-and-design-fixes), point 8).
> The goal and the limits are in [README.md](README.md). The design and the tests are in [DESIGN.md](DESIGN.md).

## 1. Context of the run

One run, on one Mac Apple Silicon, after a round of code fixes. The files in `results/imagefeatures/` are the source of all numbers. The results have no statistics.

| Item | Value |
|---|---|
| Date | 2026-12-20 |
| Host | Mac Apple Silicon (arm64) |
| Runs | 1, with `mise run` (357.73 s in total, with the cleanup) |
| Go | 1.27.5 |
| `cuelang.org/go` | v0.18.1 |
| `microsandbox` | 0.8.5 (CLI `msb` and Go SDK) |
| Base image | `cgr.dev/chainguard/wolfi-base:latest`, not pinned by digest |
| Docker image | client and server 29.10.2, `buildx` 0.39.1, `containerd` v2.4.3, `runc` 1.6.1 |
| Podman images (rootless and root) | `podman` 6.0.2, `buildah` 1.43.1 |

The scan of `results/` found no secret value (T12). The run has no check of the VMs and of the images that stay after it. The cleanup is in `mise run`, but no result file proves its effect.

## 2. Run history and design fixes

Trial runs came before the run of this document. They found these defects. All are fixed. Runs 1 to 9 built the rootless design (11 tests). Runs 10 to 18 added and fixed the root mode of `podman` (T11). Run 19 is the run of this document, after a round of code fixes.

| Run | Result | Defect |
|---|---|---|
| 1 | 3 PASS, 8 FAIL | No `mount` in the Wolfi base. No directory for the CA in the podman image. |
| 2 | 8 PASS, 3 FAIL | `newuidmap`: `Could not set caps`. |
| 3 | 9 PASS, 2 FAIL | No `pasta` in Wolfi. |
| 4 | 9 PASS, 2 FAIL | `slirp4netns` refused by podman 6. `buildah` leak. |
| 5 | 10 PASS, 1 FAIL | `podman build` failed on the overlay of `/var/tmp`. `buildah` leak. |
| 6, 7 | 10 PASS, 1 FAIL | `podman build` and `buildah build` leak the token. `podman run` is right. |
| 8 | 10 PASS, 1 FAIL | The probes of the setting in a system drop-in and in `CONTAINERS_CONF_OVERRIDE` leak too. |
| 9 | 11 PASS, 0 FAIL | None. With the wrappers. Root mode not yet added. |
| 10, 11 | not recorded | `pkill -f 'podman system service'` matched its own `sh -c` command line (exit -1). A separate exec did not fix it: run 18 still showed exit -1. |
| 12 | not recorded | The image `ENV CONTAINER_HOST` made the `podman` of root a remote client: `accepts at most 1 arg(s)`. |
| 13 | not recorded | The remote client failed: `/run/user` was missing. |
| 14 | not recorded | The remote client also reads `/etc/containers/containers.conf.d/` and failed on the root 0600 file. |
| 15 | 11 PASS, 1 FAIL | `podman run` through the root service leaked the token to the container. |
| 16 | 12 PASS, 0 FAIL | False pass of T9 for the root podman VM: `openssl` is not in that image (exit 127), so the command failed for the wrong reason. |
| 17 | 11 PASS, 1 FAIL | T9 probe changed to BusyBox `wget`, with a guard that refuses exit 126 and 127. The guard failed both T9 steps: `wget` is in neither image. |
| 18 | 12 PASS, 0 FAIL | T9 uses `bash` `/dev/tcp`. The restart of the service still gave exit -1, and no step checked its exit code (about 351 s). |
| 19 (this run) | 12 PASS, 0 FAIL | None, after the fix round of point 9 (357.73 s with the cleanup). |

The final design differs from the first design on these points. [DESIGN.md](DESIGN.md) has the final text. This list gives the reason of each change.

1. **Package `mount`.** The Wolfi base has no `mount`. Both features install the package `mount`. The runtime checks the mounts with `/proc/mounts`, not with `mountpoint`.
2. **Helpers of user namespaces.** Wolfi has no `shadow-uidmap`. The `podman` feature installs `just-newuidmap-newgidmap`. Its file capabilities (xattr) do not reach the sandbox through the BuildKit export and `msb load`: `newuidmap: Could not set caps`. The generator sets the setuid bit on `/usr/bin/newuidmap` and `/usr/bin/newgidmap`.
3. **Directory of the CA.** `/usr/local/share/ca-certificates` does not exist in the podman image. The runtime makes it before it writes the CA.
4. **Storage on `tmpfs`.** The root of the VM is an overlay, and `overlay` on `overlay` is refused. These paths are `tmpfs`:
   - `docker`: `/var/lib/docker` and `/var/lib/containerd`, 2 GiB each.
   - `podman`: `~agent/.local/share/containers`, 2 GiB, owner `agent`. And `/var/tmp`, 1 GiB, mode 1777, because `podman build` mounts an overlay there.
5. **Rootless network.** Podman 6 has no support for `slirp4netns` (`invalid default_rootless_network_cmd option "slirp4netns"`), and Wolfi has no `pasta`. The drop-in sets `[containers] netns = "host"`: the containers use the network of the VM, and the VM policy (only the proxy port) still applies. The drop-in now holds: `[engine]` with `env` (`https_proxy`, `HTTPS_PROXY`), `cgroup_manager = "cgroupfs"` and `events_logger = "file"`, and `[containers]` with `netns = "host"` and `http_proxy = false`.
6. **Main finding: the proxy token in `RUN` steps.** In this image, `[containers] http_proxy = false` is not applied to builds. The real `/usr/bin/podman build` and `/usr/bin/buildah build` gave the proxy URL with the token to the `RUN` steps. In rootless mode, the measure `rootless-podman-build-leaks-without-wrapper` is 1 (T8), and the control `control-real-buildah-leaks` saw the token. In root mode, the two measures of T11 are 1.
   - Probes that leaked: the setting in the user drop-in, in a system drop-in (`/etc/containers/containers.conf.d/`), and in a file named by `CONTAINERS_CONF_OVERRIDE`.
   - No environment variable exists for `--http-proxy`. Buildah has `BUILDAH_LAYERS`, `BUILDAH_FORMAT`, `BUILDAH_ISOLATION` and `BUILDAH_HISTORY` only. The buildah source says that the default comes from `containers.conf`, but the run shows that it does not.
   - Only the flag `--http-proxy=false` stops it: the real `/usr/bin/podman` and `/usr/bin/buildah` with the flag, and no wrapper, showed no token (T8). `podman run` applies the setting (no leak).
   - [Experiment 03](../03-registry-proxy/RESULT.md) saw no leak with `http_proxy = false` for `podman build` (T12), `buildah build` and `buildah run` (T13). Each test had a positive control that saw the token.
     - Its setup was different: podman 6.2.1 and buildah 1.46.1 (images `quay.io/podman/stable` and `quay.io/buildah/stable`), not 6.0.2 and 1.43.1 (Wolfi). It ran as root with a system drop-in in `/etc/containers/containers.conf.d/`. `buildah` used `vfs` storage and `chroot` isolation. Here, the agent runs rootless with overlay storage.
     - The cause of the difference is not the rootless mode: the real `podman build` leaks in rootless mode (T8) and in root mode (T11). The likely cause is the version. It is not proven: the storage (`vfs` there, overlay here) and the image also differ.
   - Decision of the author: wrappers in the image. The `podman` feature copies two shell wrappers to `/usr/local/bin/podman` and `/usr/local/bin/buildah` (first in `PATH`). For `build`, `bud`, `build-using-dockerfile`, `image build` and `buildx build`, they add `--http-proxy=false`, then run `/usr/bin/<tool>`. The ceiling of the wrappers is in [README.md](README.md#3-scope-and-limits-of-the-tests).
7. **Steps of T7 and T8, T9.**
   - T8 has these steps now:
     - `wrappers-first-in-path`.
     - `control-run-env-without-setting`: the real `/usr/bin/buildah`, no setting. The token is seen (positive control).
     - `set-http-proxy-false`.
     - `podman-build-no-proxy-in-run-env` (wrapper).
     - `podman-build-http-proxy-false`: the real `/usr/bin/podman` with the flag.
     - `buildah-build-no-proxy-in-run-env` (wrapper).
     - `control-real-buildah-leaks`: the real `/usr/bin/buildah` with the setting. The token is seen: it shows the bug.
     - `buildah-build-http-proxy-false`: the real `/usr/bin/buildah` with the flag.
     - `record-real-podman-with-setting`: the real `/usr/bin/podman build`, with the setting and no flag. It records the measure `rootless-podman-build-leaks-without-wrapper`.
     - `push-inside-glob` and `push-outside-glob-refused`.
   - T7 has a new step `run-no-proxy-env` (`podman run`, no leak).
   - T9, docker part: a direct TCP connection fails (first with `openssl s_client`, later with `bash` `/dev/tcp`, see the T9 fix below), and the control `docker pull busybox` through the proxy works. Run 19 added the probe to the IP literal `1.1.1.1:443` in each VM and a `nc` probe from a docker bridge container. Podman part: with the drop-in moved away the pull fails, and with it back the pull works.
   - T9 fix (runs 16 to 18): the probe in the root podman VM used `openssl`, which is not in that image (exit 127). The step passed for the wrong reason. The earlier docker probe with `openssl` was valid, because `openssl` is in the docker image (exit 1, name not resolved). Run 17 switched to BusyBox `wget` and added a guard: exit 126 or 127 is an error. The guard failed both steps, because `wget` is in neither image. Run 18 uses `bash -c 'exec 3<>/dev/tcp/...'` in the shared helper `directFails` (`bash` is in the base packages of every image). Both steps failed with `Name or service not known`, so the VM has no direct path.
8. **Root mode of `podman` (runs 10 to 18).** The author decided the engine matrix: `docker` is root only, `podman` is root or rootless (rootless by default). The schema is `features?: {docker!: {}} | {podman!: {rootless?: bool}}`. [DESIGN.md](DESIGN.md#61-podman-root-mode) has the final setup. These corrections came from the runs:
   - Runs 10 to 18: the `pkill -f 'podman system service'` of the service matched its own `sh -c` command line (exit -1). The first fix, a separate exec, did not work: run 18 still showed exit -1. The fix of run 19 is in point 9.
   - Run 12: with the image `ENV CONTAINER_HOST`, the `podman` of root was a remote client and failed with `accepts at most 1 arg(s)`. The service starts with `env -u CONTAINER_HOST`.
   - Run 13: the remote client failed because `/run/user` was missing. The runtime makes the runtime dir of the agent.
   - Run 14: the remote client also reads `/etc/containers/containers.conf.d/` and failed on the root 0600 file. The service config moved out of that directory, and the service gets it with `CONTAINERS_CONF_OVERRIDE`.
   - Run 15: 11 PASS, 1 FAIL. `podman run` through the root service gave the token to the container. In remote mode, the client sets the `http_proxy` of each container from its own `containers.conf`. The fix is a readable client drop-in (`/etc/containers/containers.conf.d/90-la-boiste.conf`, mode 0644) with only `http_proxy = false`.
   - Run 16: 12 PASS, 0 FAIL, but T9 passed for a wrong reason (see the T9 fix in point 7).
   - **Key finding.** In root mode, the setting `http_proxy = false` is in a system drop-in, as in experiment 03. The real `/usr/bin/podman build` (remote) and the real `/usr/bin/buildah build` as root still pass the token to the `RUN` steps. The measures `root-podman-build-leaks-without-wrapper` and `root-buildah-build-leaks-without-wrapper` are both 1. The difference with experiment 03 is not the rootless mode. The likely cause is the version: podman 6.0.2 and buildah 1.43.1 here, 6.2.1 and 1.46.1 in experiment 03. This is not proven. The storage (`vfs` or overlay) and the image also differ. The wrappers stop the leak in root mode too. `podman build` and `buildah build` as root show no token through the wrappers (T11).
9. **Fix round (run 19).** These code changes came before the run:
   - The restart of the root service uses `pkill -f '[p]odman system service'`. The bracket stops the pattern from matching its own command line. An exit code above 1 is an error. The command waits up to 30 s, with `pgrep`, until the old service stops, and its exit code is checked. A failed restart fails T9 and T11. In this run, all restarts exited 0.
   - T3 asserts `proxy=set` in `docker info`. T7 needs both `newuidmap` and `newgidmap`.
   - T8 calls the real `/usr/bin/podman` and `/usr/bin/buildah` with `--http-proxy=false` and no wrapper. The new step `record-real-podman-with-setting` records the leak of the real rootless `podman build`.
   - T9 probes the name and then the IP literal `1.1.1.1:443` from each VM. In the docker VM, a `nc` probe runs from a bridge container. It is a FAIL if a probe exits 0, if the tool is missing (126 or 127), or if `docker run` fails (125).
   - The wrapper covers `podman buildx build`. The unit test `TestWrapper` checks the wrapped and the unwrapped commands. T1 checks the `COPY --chmod=755 lb-wrap/` line and the wrapper files.
   - A stray binary of 74 MB is deleted and git ignores it. A double `asRootConf` call in T11 is fixed, and its image tags are `lb/t11p` and `lb/t11b`.

## 3. Counts

12 PASS, 0 PARTIAL, 0 SKIP, 0 FAIL. T2, T3, T4, T7, T8, T9 and T11 also record measures.

## 4. Status of each experimentation

| ID | Name | Domain | Status | Duration (s) |
|---|---|---|---|---:|
| T1 | cue-schema-generate | generator | PASS | 0.06 |
| T2 | image-build | image | PASS | 283.2 |
| T3 | docker-daemon | docker | PASS | 1.5 |
| T4 | docker-pull-run | docker | PASS | 2.6 |
| T5 | docker-build | docker | PASS | 0.5 |
| T6 | docker-push | docker | PASS | 0.2 |
| T7 | podman-rootless | podman | PASS | 2.6 |
| T8 | buildah-rootless | podman | PASS | 2.1 |
| T9 | no-direct-egress | network | PASS | 5.3 |
| T10 | token-scope | secret | PASS | 49.6 |
| T11 | podman-root | podman | PASS | 4.5 |
| T12 | no-leak-in-results | leak | PASS | 0.6 |

## 5. Key measures

| Measure | Value |
|---|---:|
| T2: docker image build time (s) | 102.7 |
| T2: docker image archive (bytes) | 233,683,968 |
| T2: podman image build time (s) | 80.7 |
| T2: podman image archive (bytes) | 177,449,984 |
| T2: podman root image build time (s) | 73.5 |
| T2: podman root image archive (bytes) | 176,825,856 |
| Sandbox start with the runtime setup, docker (ms) | 1,250 |
| Sandbox start with the runtime setup, podman rootless (ms) | 405 |
| Sandbox start with the runtime setup, podman root (ms) | 1,474 |
| T10: duration, three scans of one VM each (s) | 49.6 |
| T8: rootless podman build leaks without wrapper (1 = leak) | 1 |
| T11: root podman build leaks without wrapper (1 = leak) | 1 |
| T11: root buildah build leaks without wrapper (1 = leak) | 1 |
| Lowest host free disk after a test (GB) | about 14.0 |

The docker start time includes the time until `dockerd` answers. The start of the root podman VM is measured in T9. The run has no repeat to measure the spread.

## 6. Results of each test

### T1 - cue-schema-generate

- `generate-docker`, `generate-podman` and `generate-podman_root`: two generations gave the same bytes. The Dockerfile has the steps of each feature, and each `podman` mode lacks the steps of the other. No file of the context holds a proxy setting.
- Each `podman` mode has the `COPY --chmod=755 lb-wrap/` line and the files `lb-wrap/podman` and `lb-wrap/buildah`. These files have the build cases and the flag. `docker` has none.
- The six refused cases of the [schema](DESIGN.md#4-schema) gave a CUE error.

### T2 - image-build

| Image | Build time (s) | Archive (bytes) |
|---|---:|---:|
| docker | 102.7 | 233,683,968 |
| podman | 80.7 | 177,449,984 |
| podman root | 73.5 | 176,825,856 |

- Each archive holds the binary of its engine (control), no `daemon.json` and no drop-in of the agent (checked by file name in the layers). The config, the manifest and the index hold no proxy string. The content of the layers is not searched. "No token, no CA" is true by construction: the proxy is made after the build.
- The three images loaded with `msb load`.

### T3 - docker-daemon

- `dockerd` came up with the runtime setup. The sandbox start, with `dockerd` up, took 1,250 ms.
- `docker info` said `proxy=set` (the step asserts it).
- Versions: client and server 29.10.2, `buildx` 0.39.1, `containerd` v2.4.3, `runc` 1.6.1.
- `docker info` as `agent` (group `docker`): storage `overlayfs` (on the `tmpfs`), cgroup driver `cgroupfs`, cgroup v2, security options `seccomp` (builtin) and `cgroupns`.

### T4 - docker-pull-run

- The pull of `alpine` went through the proxy (the proxy log shows it), and the run printed the marker.
- The bridge network works: the container had `eth0` with `172.17.0.2/16`.

### T5 - docker-build

- The `docker build` ran with BuildKit. The `RUN` environment and the `docker run` environment had no proxy variable and no token.

### T6 - docker-push

- Pull of `push.example.com/team/app:v1` with no `docker login`: the proxy added the host credential.
- Push to `push.example.com/team/*`: accepted, the writes of the fake registry grew.
- Push to `push.example.com/other/app`: refused with `matches no push glob`, no write.

### T7 - podman-rootless

- `podman info` as `agent`: `rootless=true`, storage `overlay` (native, on the `tmpfs`), cgroup manager `cgroupfs`, cgroups v2. The field of the network command said `pasta`, but `netns = "host"` is used. `newuidmap` is at `/usr/bin/newuidmap` and `newgidmap` is at `/usr/bin/newgidmap`.
- The pull and the run went through the proxy. The sandbox start took 405 ms.
- `run-no-proxy-env`: a `podman run` container had no proxy variable and no token.

### T8 - buildah-rootless

| Step | Result |
|---|---|
| `control-run-env-without-setting` (real `/usr/bin/buildah`, no setting) | token seen (positive control) |
| `podman-build-no-proxy-in-run-env` (wrapper) | no variable, no token |
| `podman-build-http-proxy-false` (real `/usr/bin/podman`, flag, no wrapper) | no variable, no token |
| `buildah-build-no-proxy-in-run-env` (wrapper) | no variable, no token |
| `control-real-buildah-leaks` (real `/usr/bin/buildah`, with the setting) | token seen (shows the bug) |
| `buildah-build-http-proxy-false` (real `/usr/bin/buildah`, flag, no wrapper) | no variable, no token |
| `record-real-podman-with-setting` (real `/usr/bin/podman build`, with the setting, no flag) | token seen: measure `rootless-podman-build-leaks-without-wrapper` = 1 |
| `push-inside-glob` | accepted, the writes grew |
| `push-outside-glob-refused` | refused with `matches no push glob`, no write |

### T9 - no-direct-egress

- Docker: a direct TCP connection (`bash` `/dev/tcp`) to the registry name failed with `Name or service not known` (exit 1). The probe to `1.1.1.1:443` failed with `Connection refused` (exit 1). The control `docker pull busybox` through the proxy worked. `nc -w 5 1.1.1.1 443` from a bridge container (`busybox:1.37`) exited 1 with no output.
- Podman root: the name probe failed with `Name or service not known` (exit 1), and the probe to `1.1.1.1:443` failed with `Connection refused` (exit 1). The agent pull through the root service worked (control). Sandbox start: 1,474 ms.
- Podman: with the drop-in moved away, the pull failed (exit 125, `lookup registry-1.docker.io ... no such host`). With it back, the pull worked.

### T10 - token-scope

- `cat /etc/docker/daemon.json` as `agent`: permission denied.
- `docker run -v /etc/docker:/h:ro alpine cat /h/daemon.json` as `agent` showed the token. This is the documented limit, and the positive control.
- The drop-in of `podman`: owner `agent`, mode 600.
- Podman root: `/etc/la-boiste/podman.conf` is owned by root, mode 600. `cat` as `agent`: permission denied.
- Podman root: `podman run -v /etc/la-boiste:/h:ro alpine cat /h/podman.conf` as `agent` showed the token. The group `podman` is equal to root. This is the positive control of the limit.
- No registry credential in any of the three VMs. The planted control was found first in each scan.

### T11 - podman-root

`podman` 6.0.2 in root mode: `rootless=false remote=true storage=overlay cgroup=cgroupfs`. The agent has the group `podman` and `CONTAINER_HOST=unix:///run/podman/podman.sock`.

| Step | Result |
|---|---|
| `podman-info-root-remote` | rootless false, remote true |
| `buildah-agent-denied` (`/usr/bin/buildah images` as `agent`) | failed, exit 1 (no `newgidmap`, no `/etc/subuid`) |
| `pull-through-proxy` | pulled, the proxy log shows it |
| `run-no-proxy-env` | no variable, no token |
| `control-without-setting` (real `podman build`, real `buildah build` as root) | token seen in both (positive control) |
| `record-real-binaries-with-setting` (real binaries, `http_proxy = false`) | token seen in both: measures 1 and 1 |
| `podman-build-wrapper-no-proxy` | no variable, no token |
| `buildah-build-wrapper-no-proxy` (root) | no variable, no token |
| `push-inside-glob` | accepted, upstream writes 10 to 20 |
| `push-outside-glob-refused` | refused with `matches no push glob` |

- The step `record-real-binaries-with-setting` records and checks nothing. Its result is the key finding of [section 2](#2-run-history-and-design-fixes), point 8.
- The three restarts of the root service in this run (in T9 and in T11) exited 0.

### T12 - no-leak-in-results

- The scan found the planted control first.
- No secret value of the run, and no base64 form, was in the results.

## 7. Limits of this run

- One run, no statistics. Trial runs came before it.
- One Mac, arm64. Linux is not run.
- The cause of the leak is not isolated, in both modes. The version is the likely cause. No other version of `podman` or `buildah` ran.
- The versions are in [section 1](#1-context-of-the-run). The base image is not pinned. A new Wolfi image or a new podman changes the result, and the leak of the main finding may change with it.
- The wrappers have a ceiling, and the groups `docker` and `podman` are root. The risks are in [README.md](README.md#3-scope-and-limits-of-the-tests).
- The tests check the `RUN` environment and the container environment. They run `build` only. The unit test `TestWrapper` checks the wrapper for `bud`, `build-using-dockerfile`, `image build` and `buildx build`, with a fake binary. No VM test runs these commands, a global flag before the subcommand, an `ARG HTTPS_PROXY` in a Dockerfile, or `buildah from` with `buildah run`.
- No test checks that the rootless agent has no path to root (`id`, setuid binaries, `sudo`).
- The packages `slirp4netns`, `fuse-overlayfs` and `aardvark-dns` are in the images, and no test shows that they are used.
- The "no direct route" proof is from the docker VM, the root podman VM and a docker bridge container. It is not from a `podman` container. The rootless podman VM has the pull check only.
- The tests do not use the engines for a long time. The size of the `tmpfs` (2 GiB for the storage) was not stressed.

## 8. Conclusion

In this run, 12 of 12 experimentations passed. The chain works from the CUE to the engines:

- The schema accepts the three forms and refuses the cases of [DESIGN.md](DESIGN.md#4-schema). The generator is deterministic (T1).
- Each image builds in 73.5 to 102.7 s, with an archive of 177 to 234 MB. It holds no per-instance file, and the config, the manifest and the index hold no proxy string. The layers are checked by file name only (T2).
- `docker` with BuildKit runs as root and the agent uses it through the group `docker`. Pull, run and build work through the proxy, with the bridge network (T3 to T5).
- `podman` and `buildah` run rootless for the agent, on `tmpfs` storage, with the network of the VM (T7, T8).
- In root mode, `podman` runs as a root service, and the agent is a remote client through the group `podman`. `buildah` runs as root only. Pull, run, build and push work through the proxy (T11).
- Push goes only inside the glob `team/*`. The proxy refuses the other repositories, with no write (T6, T8).
- The VMs have no direct route to a registry, by name and by IP literal. The probes run from the docker VM, the root podman VM and a docker bridge container. They do not run from a `podman` container. The rootless podman VM has the pull check only (T9). The VMs have no registry credential (T10). The limit of the token is visible: the group `docker` and the group `podman` read it (T10).
- The `RUN` steps do not see the proxy token. With `docker` this works by default (T5). With `podman` and `buildah` it needs the wrappers, in rootless mode (T8) and in root mode (T11): the real binaries leak with the setting. Three measures are 1, and one control saw the token.
- The results hold no secret (T12).

One run on one Mac is not a measured proof. The data does not cover Linux, other versions of the tools, builds with a global flag before the subcommand, or the limits of [section 7](#7-limits-of-this-run).

Next steps (not decisions):

- Test a newer podman and buildah version (experiment 03 used 6.2.1 and 1.46.1), to find out if the version is the cause. Delete the wrappers if `http_proxy = false` applies to builds.
- Close the gap of the global flag before the subcommand, if the agent must be covered.
- Pin the base image by digest.
- Move the runtime setup from the program to the runtime of the project.

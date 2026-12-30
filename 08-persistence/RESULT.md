---
title: POC - Results of the persistent volumes
status: one run done after the fix round, 11 PASS
date: 2026-12-20
author: Alexandre
---

# POC - Results of the persistent volumes

> [!NOTE] \
> One run of the full series gave 11 PASS, 0 FAIL, 0 PARTIAL and 0 SKIP experimentations. It is the official run after a fix round of the code. Earlier runs are in [section 2](#2-run-history-and-design-fixes).
> A rebuild with a new managed image keeps the data of the declared volumes (owner `agent`) and loses all other files. `docker` and `podman` (rootless and root) keep their image cache on `disk` volumes (ext4). No secret of an instance is in a volume.
> Main findings: a `dir` volume (virtiofs) cannot hold the storage of `docker` (the default driver starts and the first container fails, but `vfs` works). After a hard kill that follows a `sync`, the ext4 volumes mount and the docker cache survives. After a hard kill with no `sync`, this run broke the cache: `docker run` failed with `exec format error` (T9). 3 s of writes with no `sync` are lost.
> The goal and the limits are in [README.md](README.md). The design and the tests are in [DESIGN.md](DESIGN.md).

## 1. Context of the run

One run, on one Mac Apple Silicon. The files in `results/persistence/` are the source of all numbers. The results have no statistics.

| Item | Value |
|---|---|
| Date | 2026-12-20 |
| Host | Mac Apple Silicon (arm64) |
| Runs | 1 of the full series, with `mise run` (782.68 s with the cleanup, 778.2 s until the summary, `run.txt`) |
| Go | 1.27.5 |
| `cuelang.org/go` | v0.18.1 |
| `microsandbox` | 0.8.5 (CLI `msb` and Go SDK) |
| Images | The `docker`, `podman` and `podman` root images of [experiment 07](../07-image-features/RESULT.md#1-context-of-the-run), built in this run. Version b adds the package `jq` |
| `docker compose` | v5.8.1.m (plugin in the docker image) |

The scan of `results/` found no secret value (T11).

## 2. Run history and design fixes

Runs of single tests came before a first full run (2026-12-19, 11 PASS). They found six defects in the first design. All are fixed. A fix round of the code followed the first full run. The run of this document replaced the files of the first full run. [DESIGN.md](DESIGN.md) has the final design. The records of the development runs are not in `results/`. The facts of the table below come from the development notes of the author, except where the table points to a record of this run.

| # | Test | Defect | Fix |
|---|---|---|---|
| 1 | T2 | The package of the change (`tree`) was already in image A (docker dependency). The change was not visible. | The change of image B is the package `jq` (`image_b.cue`). The control checks that image A has no `jq`. |
| 2 | all rebuilds | A hard kill and a removal before a rebuild left corrupted image layers on the disk volume (`exec format error` when `alpine` ran after the rebuild). The compose data was lost. | `shutdown` in `runtime.go`: the sequence is in [DESIGN.md](DESIGN.md#71-runtime-setup). The future runtime needs the same sequence. Record of this run: T9, steps `unsynced-pull-kill` and `unsynced-cache-state`. |
| 3 | T3 | `dockerd` starts with `overlayfs` on `dir` volumes, but the first container fails: `mount callback failed ... mkdir .../dev/pts: read-only file system`. A start alone does not prove the storage. | T3 runs a container for each driver. The fallback `--storage-driver=vfs` starts and runs a container. Record of this run: T3 (the failing path is `dev/shm` in this run). |
| 4 | T10 | The first design put the volume on `/var/lib/containerd`. Its allocated size did not change after a pull. Docker 29 of Wolfi (`docker-29`) runs its own managed `containerd`, with its data under `/var/lib/docker/containerd`. `dockerd` does not use `/var/lib/containerd`. | T10 mounts the volume on `/var/lib/docker`. The engine path to declare for `docker` is `/var/lib/docker`. The fix round removed the volume on `/var/lib/containerd` from all tests. |
| 5 | T2, T5, T8 | `microsandbox` shows owned volumes and `disk` volumes as owned by root. The mount option `MountOwner` applies to named `dir` volumes only. | The runtime runs `chown agent:agent` on the owned volumes and `disk` volumes under `/home/agent`. The named `dir` volumes under `/home/agent` get the SDK owner uid and gid 1000. |
| 6 | T9 | The loop file did not exist after the kill: 3 s of writes with no `sync` were all lost, with the creation of the file. | Before the loop, T9 runs `sync` after the pull (the kernel writeback flushes older data in about 30 s). The step `record-data-lost` accepts a missing file. Record of this run: T9, `loop-file-survives` = 0. |

The cause of defect 6 is likely the ext4 commit interval (5 s by default). This is not proven. No test changed the interval.

The defects 2, 3 and 6 are now backed by records of this run (T9 and T3). The fix of defect 1 (control in T2) and of defect 5 (owner `agent` in T2 and T5) is checked by steps. The first symptoms of the defects 1, 4 and 5 still rest on the notes of the author.

### Fix round after the first full run

| Area | Change |
|---|---|
| Clean stop | `shutdown` returns an error. An engine alive after 30 s, a failed `Stop` or a failed `WaitStopped` fails the rebuild step. After a clean rebuild of a sandbox with a `disk` volume, `noExt4Recovery` reads `dmesg` (see [DESIGN.md](DESIGN.md#71-runtime-setup)). |
| `chown` | Not recursive. It touches only the six directories that the rootless setup creates, because the storage of rootless `podman` keeps files of subordinate UIDs. T5 has the new steps `chown-in-storage-<mode>` and `owner-kept-<mode>`. |
| T7 | Instance 1 keeps a container and runs a `docker build`. The planted control is in the `dir` volume and in the `disk` volume. Instance 2 keeps a container before the scan. |
| Volumes | The volume on `/var/lib/containerd` is removed everywhere. T9 has two ext4 volumes (`/data` and `/var/lib/docker`). |
| T9 | New negative control of the clean stop: `unsynced-pull-kill` and `unsynced-cache-state`. |
| Code | `ParseVolumes` returns the clean paths as keys (new unit test). `mask` also masks the home directory and the temporary directory. Dead code is removed. |

The run of this document is the first full run after this round: 11 PASS, 0 FAIL.

## 3. Counts

11 PASS, 0 PARTIAL, 0 SKIP, 0 FAIL. T2, T3, T5, T8, T9 and T10 also record measures.

## 4. Status of each experimentation

| ID | Name | Domain | Status | Duration (s) |
|---|---|---|---|---:|
| T1 | cue-schema | schema | PASS | 0.08 |
| T2 | rebuild-new-image | persistence | PASS | 199.1 |
| T3 | docker-storage-dir | engine | PASS | 7.1 |
| T4 | docker-storage-disk | engine | PASS | 5.7 |
| T5 | podman-storage-disk | engine | PASS | 332.0 |
| T6 | compose-volume | engine | PASS | 19.3 |
| T7 | no-instance-secret-in-volumes | secret | PASS | 196.7 |
| T8 | orphan-and-owned | lifecycle | PASS | 1.3 |
| T9 | hard-kill | crash | PASS | 11.8 |
| T10 | host-disk | host | PASS | 4.5 |
| T11 | no-leak-in-results | leak | PASS | 0.7 |

The images are built on first use. So the durations of T2 and T5 include the builds. The two scans of T7 took 44.6 s and 143.1 s.

## 5. Key measures

| Measure | Value |
|---|---:|
| Image build time, docker a / b (s) | 92.9 / 92.9 |
| Image build time, podman a / b (s) | 72.2 / 75.7 |
| Image build time, podman root a / b (s) | 72.8 / 75.9 |
| Sandbox start, docker (ms) | 671 to 1,174 |
| Sandbox start, podman rootless (ms) | 334 to 451 |
| Sandbox start, podman root (ms) | 1,367 to 2,803 |
| Sandbox start, no engine (T2, T8) (ms) | 298 to 554 |
| T3: `dir-default-driver-works` (1 = a container runs) | 0 |
| T3: `dir-vfs-works` | 1 |
| T8: `owned-survives-rebuild` | 0 |
| T9: `loop-file-survives` | 0 |
| T9: `records-lost-min` (records of 9 bytes) | 1,513,386 |
| T9: `unsynced-kill-cache-works` (negative control) | 0 |
| T10: `disk` volume apparent size, empty and after the pull (bytes) | 4,294,967,296 |
| T10: `disk` volume allocated size, empty (bytes) | 3,801,088 |
| T10: `disk` volume allocated size, after the pull of `alpine` (bytes) | 21,004,288 |
| T10: free disk of the host, change after the removal (bytes) | -8,192 |
| Free disk of the host after T1 (bytes) | 15,962,750,976 (about 16.0 GB) |
| Lowest free disk of the host during the run (bytes) | 12,996,800,512 (about 13.0 GB, after T7) |

The sandbox start of `docker` includes the time until `dockerd` answers. The graceful stop of a sandbox took 71 to 179 ms (the log line `stopped gracefully`). The engines stopped after 0 to 12 s. The run has no repeat to measure the spread.

## 6. Results of each test

### T1 - cue-schema

- The accepted cases gave no error: `accept-named-dir` (the default `kind` is `dir`), `accept-named-disk`, `accept-owned`, `accept-engine-path` (`/var/lib/containers`, `disk`, 4G) and `near-reserved-accepted` (`/etc/docker2` and `/home/agent/work`, the control of the check by component).
- Each refused case gave an error:
  - a relative path
  - the five reserved paths
  - the parents of a reserved path (`/`, `/etc`, `/home/agent/.config`, `/home/agent`)
  - a child of a reserved path (`/etc/docker/certs.d`)
  - a nested path
  - a duplicate path (`/data` and `/data/`)
  - two paths with one name
  - a `size` without `kind: "disk"`
- The shape of a volume is checked by CUE. The rules of the paths and the names are checked by Go (`internal/spec/volumes.go`).

### T2 - rebuild-new-image

- Files written as `agent` in `/home/agent/work` and `/home/agent/.claude` (`dir` volumes) have the owner `agent`.
- Control: image A has no `jq`.
- After the rebuild with image B (same volumes, new sandbox), both files have the same content and the owner `agent`. The three files outside the volumes (`/home/agent`, `/etc`, `/opt`) are gone. `jq` is in image B.
- Starts: 554 ms (A), 439 ms (B).

### T3 - docker-storage-dir

| Step | Result |
|---|---|
| `default-driver` | `dockerd` starts, `docker info` says `overlayfs` on the `dir` volume. The first container fails: `mount callback failed on /tmp/containerd-mount...: mkdir .../dev/shm: read-only file system` (exit 125). Measure `dir-default-driver-works` = 0. This is a record. |
| `fallback-vfs` | `dockerd --storage-driver=vfs` starts, `docker info` says `vfs`, and a container runs. Measure `dir-vfs-works` = 1. |

- The hypothesis of [DESIGN.md](DESIGN.md#51-engine-storage) is true for a container: the driver starts, but it cannot run one. The cause of the read-only error is not isolated. The `dir` volume is a virtiofs share.
- Starts: 900 ms (default driver), 671 ms (`vfs`).

### T4 - docker-storage-disk

- On the `disk` volume (ext4), `docker info` says `overlayfs` before and after the rebuild.
- The pull of `alpine` through the proxy made 4 manifest requests (control).
- After the rebuild (image B, same volumes, new proxy): `docker image inspect` works, a container runs, and the proxy log of the new instance has no manifest request.
- The rebuild step passed its own checks: the engines stopped, the sandbox stopped, and the kernel log of the new sandbox has no `recovery complete`. The same holds for the rebuilds of T5, T6 and T7.
- Starts: 947 ms, 714 ms.

### T5 - podman-storage-disk

| Mode | Storage (graphroot, driver) | After the rebuild |
|---|---|---|
| Rootless | `/home/agent/.local/share/containers/storage`, `overlay`, `rootless=true` | `podman image inspect` works, a container runs, no manifest request in the new proxy log |
| Root | `/var/lib/containers/storage`, `overlay`, `rootless=false` | The same |

- Each volume is a `disk` volume of 4G. The pull made a manifest request in both modes (control).
- A file with the owner `123:456`, made in a `podman` volume in the storage, keeps `123:456` after the rebuild, in both modes (`chown-in-storage-<mode>`, `owner-kept-<mode>`).
- In rootless mode, `podman` warns `"/" is not a shared mount, this could cause issues or missing mounts with rootless containers`. The run records it. It did not fail a step.
- Starts: rootless 451 ms and 334 ms, root 2,803 ms and 1,367 ms.

### T6 - compose-volume

- `docker compose version` works as `agent` (v5.8.1.m). The image needed no change.
- One service (`alpine`, `sleep`) and one named compose volume, on the docker `disk` volumes. The file written through the service is in the compose volume after the rebuild and a new `docker compose up -d --wait`, with the same content.
- The sandbox starts took 1,174 ms and 1,035 ms.

### T7 - no-instance-secret-in-volumes

- Scanned paths: `/home/agent/work`, `/home/agent/.claude` (`dir`), `/var/lib/docker` (`disk`). Image: docker only.
- Instance 1 kept a container and ran a `docker build`. Instance 2 kept a container before the scan.
- Control: a planted copy of the token of instance 1 in `/home/agent/work` (`dir`) and in `/var/lib/docker` (`disk`) was found in both places, and then removed.
- After the rebuild (instance 2: new token and new CA), the scan found no match. It had three needles: the token of instance 1, one base64 line of the CA PEM of instance 1, and the token of instance 2.
- `/etc/docker/daemon.json` of instance 2 holds the token of instance 2 and not the token of instance 1.

### T8 - orphan-and-owned

- The owned volume is on the host in `~/.microsandbox/sandboxes/lb-ps-t8/owned-volumes/`.
- After the rebuild without `lb-ps-t8-orphan` in the CUE, the file of the owned volume is gone. A rebuild makes a new sandbox, so it makes a new owned volume. Measure `owned-survives-rebuild` = 0.
- `msb volume ls` still shows `lb-ps-t8-orphan`. It keeps its file (mounted in a test sandbox, owner `agent`).
- The function `orphans()` (`sandboxes.go`) lists the `lb-ps-` volumes that the CUE does not declare: it gave `[lb-ps-t8-orphan]`, not `lb-ps-t8-keep`.
- After the removal of the sandbox, the owned directory is gone and `lb-ps-t8-keep` still exists (control).

### T9 - hard-kill

- The loop wrote up to the record 1,513,385 (about 1.51 million records of 9 bytes, about 13.6 MB) in 3 s, with no `sync`. The loop ran on a `disk` volume of 1G mounted on `/data`.
- After the kill (SDK `Kill`), the test removes the sandbox and creates it again with the same volumes: the two ext4 volumes (`/data`, `/var/lib/docker`) mount `rw`. The kernel log shows `EXT4-fs: recovery complete` for each of them.
- `dockerd` starts with `overlayfs`. `docker image inspect alpine:3.21` works and a container prints `lb-run-ok`.
- The loop file does not exist. `loop-file-survives` = 0 and `records-lost-min` = 1,513,386. The file creation is lost too. The minimum is a lower bound: the loop ran until the kill.
- The pull of `alpine` and the `sync` that follows it came before the loop. This data survived.
- Negative control of the clean stop (`unsynced-pull-kill`, `unsynced-cache-state`): the test ran `docker rmi` and `docker pull` of `alpine`. It then killed the VM at once, with no engine stop and no `sync`, and created the sandbox again. `docker image inspect` still gave the image ID, but `docker run` failed with exit 255: `exec /bin/echo: exec format error`. `unsynced-kill-cache-works` = 0. This is the recorded proof for the rule of [DESIGN.md](DESIGN.md#71-runtime-setup). It is one observation, and the corruption is not deterministic.
- Starts: 1,148 ms, 691 ms, 791 ms.

### T10 - host-disk

| Moment | Apparent size (bytes) | Allocated size (bytes) |
|---|---:|---:|
| Empty | 4,294,967,296 | 3,801,088 |
| After the pull of `alpine` | 4,294,967,296 | 20,742,144 |

- The named `disk` volume is the file `~/.microsandbox/volumes/lb-ps-t10-docker/disk.raw` (raw, ext4). It is sparse.
- The free disk of the host changed by -8,192 bytes after the removal. This is noise at this size. The result says only that the file is removed.
- Start: 896 ms.

### T11 - no-leak-in-results

- The planted control was found first.
- No test value of the run, and no base64 form, was in the results.

## 7. Limits of this run

- One run of the full series, no statistics. Runs of single tests came before it.
- One Mac, arm64. Linux is not run.
- The records of the development runs are not in `results/`. Of the six design fixes, the defects 2, 3 and 6 are backed by records of this run (T9 and T3). The first symptoms of the defects 1, 4 and 5 rest on the notes of the author.
- The cause of the read-only error on the `dir` volume (T3) is not isolated.
- The cause of the loss in T9 (the ext4 commit interval) is not proven. No test measured how much `sync` or a shorter interval saves. The test has one kill for the loop and one kill for the negative control. The broken cache of the control is one observation: the test does not give the rate of the corruption.
- T7 scanned the docker image only. For the per-instance file, it checked `daemon.json`. The `podman` drop-ins were not checked. The `podman` volumes were not scanned.
- The size of the volume after the removal (T10) is within the noise of the free-disk measure. The space freed is not known.
- The size of the volumes of the tests (4G, 1G) was not stressed. The cases that [README.md](README.md#3-scope-and-limits-of-the-tests) lists as not tested were not run.
- The volumes are not encrypted at rest on the host. This was not tested.
- The base image is not pinned. A new Wolfi image or a new engine version can change the result.

## 8. Conclusion

In this run, 11 of 11 experimentations passed. The chain works from the CUE to the volumes:

- The schema accepts `named` and `owned` volumes of kind `dir` and `disk`, and refuses the invalid cases. CUE checks the shape and Go checks the rules of the paths and the names (T1).
- A rebuild with a new image keeps the files of the declared volumes with the owner `agent`, and loses the other files. The change of the image is there (T2). An `owned` volume does not survive a rebuild: it is scratch storage for one life of a sandbox (T8).
- For `docker`, the path to declare is `/var/lib/docker`. On a `dir` volume the default driver starts but cannot run a container, and `vfs` works (T3). On a `disk` volume, `overlayfs` works and the image cache survives a rebuild, with no new pull and no ext4 journal replay (T4, T10). A compose volume keeps its data (T6).
- For `podman`, a `disk` volume on the graphroot keeps the image cache and the file owners across a rebuild, in rootless and in root mode (T5).
- No token and no CA of any instance is in a volume, also after kept containers and a build. The reserved paths and the runtime keep them outside (T7).
- The program lists the orphans and does not remove them (T8).
- After a hard kill that follows a `sync`, the ext4 volumes mount (the journal is replayed) and the docker cache survives. Without `sync`, this run broke the cache after a pull: `docker run` failed with `exec format error`. 3 s of writes with no `sync` are lost (T9).
- A `disk` volume is a sparse file on the host. It uses about 20 MB after the pull of `alpine`, for an apparent size of 4 GiB (T10).
- The results hold no secret (T11).

A requirement for the future runtime: a rebuild must stop the sandbox cleanly ([DESIGN.md](DESIGN.md#71-runtime-setup)). The negative control of T9 backs it with one record. The defect list of [section 2](#2-run-history-and-design-fixes) is now partly backed by records of this run.

One run on one Mac is not a measured proof. The data does not cover Linux, a full volume, or other versions of the tools.

Next steps (not decisions):

- Repeat the negative control of T9 to measure how often the cache breaks.
- Measure the loss after a kill with `sync` and with a shorter ext4 commit interval, to find the cause in T9.
- Scan the `podman` volumes and drop-ins for the per-instance secrets, as T7 did for `docker`.
- Isolate the cause of the read-only error on a `dir` volume (T3).
- Test the cases that [README.md](README.md#3-scope-and-limits-of-the-tests) lists as not tested (full `disk` volume, change of a named volume, two VMs on one volume).
- Build the command `plan` on the function `orphans()`.
- Move the volume code and the clean stop from the program to the runtime of the project.

---
title: POC - Design and test protocols of the persistent volumes
status: one run done after the fix round, 11 PASS
date: 2026-12-20
author: Alexandre
---

# POC - Design and test protocols of the persistent volumes

This document gives the design, the tests and the steps of each experimentation. It gives the final design, after the corrections of the development runs and of the fix round. The results, the measures and the run history are in [RESULT.md](RESULT.md). The goal, the limits, the way to rerun and the glossary are in [README.md](README.md).

## 1. Question

Can a sandbox keep the declared data across a rebuild with a new managed image of [experiment 06](../06-managed-image/DESIGN.md), and lose everything else? Can the container engines of [experiment 07](../07-image-features/DESIGN.md) keep their storage on a volume? Does no per-instance secret survive in a volume?

The reason for the experimentation is in [README.md](README.md#1-context-and-goal).

## 2. Requirements and approach

The requirements of the author:

1. The CUE field `volumes` is valid for the cases of [section 4](#4-schema). Each refused case gives an error (T1).
2. A rebuild with a new image, with the same volumes, keeps the data of the volumes with the owner `agent`. The files outside the volumes are gone. The change of the new image is there (T2).
3. The engine storage is a choice in the CUE. The default is `tmpfs`. A volume on the path of the storage keeps it (T3 to T6).
4. No per-instance secret (proxy token, CA) is in a volume. The runtime writes them outside the volumes (T7).
5. A volume that the CUE no longer declares is never removed by the program. The program lists it. An `owned` volume is removed with the sandbox (T8).
6. After a hard kill, a `disk` volume mounts again and the engine starts. The data lost is a measure. A negative control records what a kill with no `sync` does to the docker cache (T9).
7. The host size of a `disk` volume is a measure (T10).
8. The results hold no secret (T11).

Already proved by [experiment 01](../01-sandbox-vm/DESIGN.md#73-storage-and-lifecycle) (T14, T15, T16, T18, with `alpine`):

- A named volume survives the destroy of the VM.
- After destroy and recreate, the files outside the volume are lost.
- Detach, reattach, read-only and remove work.
- A file outside the volume survives stop and start.

These points are not tested again.

Facts about `microsandbox` 0.8.5 (from `msb --help` and the Go SDK v0.8.5):

- `msb volume create --kind dir|disk --size <SIZE>`. The kind `dir` (default) is a host directory shared with virtiofs. The kind `disk` is an ext4 disk image with a fixed capacity.
- The Go SDK has `CreateVolume(ctx, name, WithVolumeKind, WithVolumeSize(MiB), WithVolumeQuota, WithVolumeLabels)`, `GetVolume`, `ListVolumes`, `RemoveVolume` and `WithMounts(map[string]MountConfig)`. The program uses these calls:
  - `ms.Mount.NamedWith(name, MountOptions{Owner}, NamedVolumeOptions{Mode: NamedVolumeEnsureExists, Kind, SizeMiB})` for a named volume.
  - `ms.Mount.Owned(OwnedVolumeOptions{Kind, SizeMiB})` for an owned volume.
  - `ms.WithMounts` at the creation of the sandbox.
  - `ms.CreateVolume`, `ms.RemoveVolume` and `Volume.Path()` (T10).
- On the host, a named `disk` volume is the file `~/.microsandbox/volumes/<name>/disk.raw` (raw, ext4). An owned volume is under `~/.microsandbox/sandboxes/<sandbox>/owned-volumes/`, and `microsandbox` removes it with the sandbox.
- `microsandbox` shows an owned volume and a `disk` volume as owned by root. The mount option `MountOwner` applies to named `dir` volumes only.
- The CLI mounts are `--mount-named NAME:DEST[:uid=N,gid=N]`, `--mount-owned DEST[:kind=disk,size=10G]` (a private volume, removed with the sandbox) and `--tmpfs`.

The approach:

- The program of experiment 07 gets the field `volumes`. It checks the field, creates the volumes and mounts them at the start of the sandbox.
- The image holds no volume data. The volumes are mounted at start, on top of the image.
- The runtime mounts `tmpfs` on the engine paths that are not declared volumes ([section 5](#5-engine-storage-and-secrets)).
- A rebuild stops the sandbox cleanly ([section 7.1](#71-runtime-setup)).
- The program reuses the experiment SDK and the code of experiments 06 and 07: generator, BuildKit builder, proxy, fake registry.
- A host program stands in for the future runtime. It makes the rebuild (new image, `msb load`, recreate the sandbox with the same volumes). It verifies the result with commands in the VM.

## 3. Architecture

```mermaid
flowchart LR
    subgraph host["Machine of the user"]
        V1["volume work (dir)"]
        V2["volume docker (disk, ext4)"]
        P["proxy of experiment 03<br/>CA, token"]
        subgraph VM["micro-VM from the managed image"]
            W["/home/agent/work"]
            D["/var/lib/docker"]
            S["/etc/docker, /etc/la-boiste,<br/>CA directories (not volumes)"]
        end
        V1 --> W
        V2 --> D
        P -.->|"token and CA written at start"| S
    end
```

Volume data is in the volumes. The software and the per-instance secrets are in the image layer of the VM, and they die with the instance.

## 4. Schema

The schema is a subset of the field `volumes` of the root `schema.cue` (`internal/spec/schema.cue`). The key is the absolute path in the VM.

```cue
volumes?: [=~"^/"]: #Volume

#Size: =~"^[0-9]+[MG]$"
#Volume: {named!: =~"^[a-z0-9][a-z0-9-]*$", kind: *"dir" | "disk", size?: #Size} | {owned!: true, kind: *"dir" | "disk", size?: #Size}
```

Example:

```cue
volumes: {
	"/home/agent/work":    named: "work"
	"/home/agent/.claude": named: "claude"
	"/var/lib/docker":     {named: "docker", kind: "disk", size: "40G"}
}
```

The schema refuses:

- A relative path.
- A reserved path. The reserved paths are the paths where the runtime writes a per-instance secret:
  - `/etc/docker`
  - `/etc/la-boiste`
  - `/home/agent/.config/containers`
  - `/usr/local/share/ca-certificates`
  - `/etc/ssl/certs`
- A nested or a duplicate volume path.
- Two paths with the same volume name.
- A `size` without `kind: "disk"`.

The rule for the paths:

- The program cleans each path (no trailing `/`, no `.` or `..` part) and compares paths by component, not by text. `/home/agent/work` is not a child of `/home/agent/wor`.
- Two paths conflict if they are equal, or if one is a parent of the other. This rule applies to a volume path and a reserved path, and to two volume paths.
- So a volume path must not be equal to, a parent of, or a child of a reserved path. The paths `/`, `/etc`, `/home/agent/.config` and `/home/agent` are refused because they are parents of a reserved path.
- Two volume paths conflict by the same rule (nested or duplicate).

CUE checks the shape:

- The key is an absolute path (pattern `^/`).
- The name has the pattern `^[a-z0-9][a-z0-9-]*$`.
- The kind is `dir` or `disk`.
- `size` has the pattern `^[0-9]+[MG]$`.

Go checks the rules of the paths and the names, in `internal/spec/volumes.go` (`ParseVolumes`, then `CheckVolumes`). The rules are: the clean path, the conflict by component, the reserved paths, one path per name, and `size` only with `kind: "disk"`. `ParseVolumes` returns the clean paths as keys (`/data/` gives `/data`). The unit test `internal/spec/volumes_test.go` checks it. T1 tests the result of CUE and Go.

## 5. Engine storage and secrets

### 5.1 Engine storage

The engine paths are:

| Engine | Paths |
|---|---|
| `docker` | `/var/lib/docker` |
| `podman` rootless | `/home/agent/.local/share/containers` |
| `podman` root | `/var/lib/containers` |
| both `podman` modes | `/var/tmp` (the overlay of `podman build`) |

The default is `tmpfs`, as in experiment 07: the storage is clean at each start. To keep the storage, the CUE declares a volume on the path. The runtime mounts `tmpfs` only on the engine paths that are not declared volumes.

`dockerd` of Docker 29 (Wolfi package `docker-29`) runs its own managed `containerd`, with its data under `/var/lib/docker/containerd`. It does not use `/var/lib/containerd`. So the path to declare for `docker` is `/var/lib/docker`. The tests declare this path only. The evidence is in [RESULT.md](RESULT.md#2-run-history-and-design-fixes).

Hypothesis: `overlay` does not work on a `dir` volume (virtiofs), and works on a `disk` volume (ext4). T3 and T4 test it. A start of `dockerd` alone does not prove the storage, so T3 runs a container for each driver.

### 5.2 Per-instance secrets

The runtime of experiment 07 writes these files in each instance:

| File | Content | Engine |
|---|---|---|
| `/etc/docker/daemon.json` | proxy token | `docker` |
| `/home/agent/.config/containers/containers.conf.d/90-la-boiste.conf` | proxy token | `podman` rootless |
| `/etc/la-boiste/podman.conf` | proxy token | `podman` root |
| `/usr/local/share/ca-certificates` and `/etc/ssl/certs` | CA of the proxy | all |

Each instance gets a new token and a new CA. These paths are the reserved paths of [section 4](#4-schema), so no volume can hold them. T7 checks it with the volumes.

### 5.3 Orphan and owned volumes

- A `named` volume that the CUE no longer declares is an orphan. The program never removes it. It lists the orphans with the function `orphans()` (`sandboxes.go`): the `lb-ps-` volumes of `msb volume ls` that the CUE does not declare. This is the base of the future command `plan`.
- An `owned` volume belongs to one sandbox. It is removed with the sandbox. A rebuild makes a new sandbox, so an owned volume does not survive a rebuild. Use it for scratch storage of one life of a sandbox only.

## 6. Code layout

The program uses the experiment SDK in [../00-experimentations-sdk/](../00-experimentations-sdk/README.md).

```text
08-persistence/
├── internal/
│   ├── spec/, gen/, builder/, vm/   copies from experiments 06 and 07 (spec: schema.cue with the field volumes, volumes.go with the rules of the paths)
│   ├── proxy/, gabarit/             copies from experiment 03 (proxy and its template)
│   └── fakeup/                      copy from experiment 03 (fake upstream registry)
├── persistence/
│   ├── main.go
│   ├── common.go        shared fixtures, images built on first use
│   ├── runtime.go       runtime setup: startEnv (with the volumes), shutdown, stopEngines
│   ├── sandboxes.go     start, rebuild, volume helpers, orphans()
│   ├── t01 to t11       the experimentations (tNN_name.go)
│   └── *.cue            image_docker, image_podman, image_podman_root (version a), image_b (version b),
│                        t02_rebuild (volumes of T2), fixture_proxy; embedded with go:embed
├── .mise/tasks/cleanup  removes the lb-ps- VMs, images, volumes and temporary directories
├── results/persistence/   run results
├── go.mod           module la-boiste/experimentations/persistence, replace to ../00-experimentations-sdk
├── mise.toml        Go version and tasks: mise run, mise run cleanup
├── DESIGN.md        this file: design and test protocols
├── RESULT.md        run history, results, measures, conclusion
└── README.md        goal, limits of the tests, rerun, glossary
```

The VM names, the image references and the volume names start with `lb-ps-`. `mise run cleanup` removes only these names (VMs, images, volumes and temporary directories).

## 7. Runtime and fixtures

### 7.1 Runtime setup

The setup of experiment 07 stays the same, with two changes:

1. The program mounts the declared volumes at the creation of the sandbox, with the paths of the CUE (`ms.WithMounts`). A named volume is created if it does not exist (`NamedVolumeEnsureExists`). For a named `dir` volume under `/home/agent`, it gives the owner uid and gid 1000 (`agent`). For an owned volume and a `disk` volume under `/home/agent`, the runtime runs `chown agent:agent` on the path. The `chown` is not recursive: the storage of `podman` rootless can be a volume, and its layers hold files of subordinate UIDs. In the rootless setup, the `chown` touches only the six directories that the setup creates. A `disk` volume outside `/home/agent` stays owned by root.
2. The `tmpfs` mounts of the engine paths are skipped for the paths that are declared volumes.

The rebuild has these steps:

1. Generate the context and build image B. Run `msb load`.
2. Stop the sandbox cleanly (`shutdown` in `runtime.go`). The rebuild step fails if one of these actions fails:
   - Send `TERM` to `dockerd` and `podman`.
   - Wait up to 30 s for `dockerd`, `containerd` and `podman` to exit. If an engine is alive after 30 s, the step fails.
   - Run `sync`.
   - Stop the sandbox with the graceful stop of the SDK (`Stop`), and wait until it is stopped (`WaitStopped`). If one call fails, the step fails.
   - Remove the sandbox, not the volumes.
3. Create the sandbox from image B with the same volumes. Run the setup again.
4. If the sandbox has a `disk` volume, read the kernel log (`dmesg`, function `noExt4Recovery`). The step fails if the log has `recovery complete` (an ext4 journal replay: the stop was not clean). It also fails if the log has no `EXT4-fs` line (control: the check could not see a replay).

A hard kill and a removal before the rebuild is not allowed: it can corrupt the image layers on a `disk` volume. This is a requirement for the future runtime. The negative control is in T9 ([section 9.9](#99-t9---hard-kill)).

### 7.2 Result rules

| State | Meaning |
|-------|---------|
| PASS | All steps succeed. |
| FAIL | A step fails. |
| SKIP | The experimentation did not run its check. |

Rules for all experimentations:

1. A check that cannot detect a failure is not a check. A control is a case that must succeed, or a planted value that a scan must find.
2. A secret does not go to a log, a result file or an error message. The tests use random fake secrets. The function `mask` also replaces the home directory with `~` and the temporary directory with `$TMPDIR`.
3. Remove what the experimentation creates (VMs, images, volumes, fake registries, temporary files), also after an error.

### 7.3 Fixtures

| Item | Content |
|------|---------|
| Docker Hub | `alpine:3.21`, anonymous pull through the proxy. |
| Registry | The in-process fake registry of experiment 03 (`internal/fakeup`), behind the proxy. The proxy log shows each manifest request. |
| Proxy | One proxy for each sandbox, as in experiment 07. A rebuild starts a new proxy: new token and new CA. |
| Images | Six images, built on first use: docker, podman and podman root, each in version a and version b. Version b adds the package `jq` (`image_b.cue`). T2 uses the docker images. T3 to T10 use the docker image, or the podman images (T5). |
| Volumes | Named `lb-ps-<name>`. `work` and `claude` (`dir`, T2). The `disk` volumes for the engines: 4G for `/var/lib/docker` (helper `diskVols`), 4G for each `podman` storage. T9 adds a `disk` volume of 1G on `/data`. |
| Compose | T6 needs the `docker compose` plugin in the docker image. The first step of T6 checks it. The test does not change the image. |
| Sandboxes | A new sandbox for each test that needs a rebuild. T11 stops the shared fixtures. The environment variable `LB_PS_REUSE=1` (development only) reuses the images that a former run left loaded. The series does not use it. |

## 8. Test scenarios

| ID | Name | Domain | Test | Expected result |
|---|---|---|---|---|
| T1 | cue-schema | schema | Accepted cases and each refused case of [section 4](#4-schema). No VM. | Accepted cases give no error. Each refused case gives an error. |
| T2 | rebuild-new-image | persistence | Image A (no `jq`), files in the volumes and outside. Change of the CUE (package `jq`), image B, same volumes. | Volume files intact, owner `agent`. Files outside gone. The change of B is there. |
| T3 | docker-storage-dir | engine | `/var/lib/docker` on a `dir` volume. | A container runs with the default driver or with the recorded fallback `vfs`. |
| T4 | docker-storage-disk | engine | `/var/lib/docker` (4G) on a `disk` volume. Pull, rebuild. | `overlayfs` works. The image stays in the cache with no new pull. No ext4 journal replay after the rebuild. |
| T5 | podman-storage-disk | engine | `podman` rootless and root, storage on `disk` volumes. Pull, a file with a set owner in the storage, rebuild. | The image stays with no new pull. The owner of the file stays. |
| T6 | compose-volume | engine | One compose service, one named compose volume, on the docker `disk` volume. Rebuild. | The data of the compose volume is there. |
| T7 | no-instance-secret-in-volumes | secret | Token and CA of instance 1. Kept containers and a `docker build`. Rebuild (instance 2). Scan of all volumes. | No token and no CA of instance 1, no token of instance 2 in the volumes. The planted controls (dir volume and disk volume) are found. The new files hold the new token only. |
| T8 | orphan-and-owned | lifecycle | A volume removed from the CUE, then recreate. An `owned` volume, then remove the sandbox. | The orphan exists and keeps its data. The program lists it. The `owned` volume is gone. |
| T9 | hard-kill | crash | Writes in a loop on a `disk` volume, `dockerd` running on its `disk` volume. Kill the VM. Negative control: a pull, then a kill with no `sync`. | The ext4 volumes mount, `dockerd` starts, the cache is usable. The data lost is recorded. The state of the cache after the control is recorded. |
| T10 | host-disk | host | Host size of a `disk` volume on `/var/lib/docker` before and after a pull, and after its removal. | Allocated size and apparent size are recorded. The change of the free disk is recorded. |
| T11 | no-leak-in-results | leak | Scan of the results directory. Runs last. | No secret found. The planted control is found. |

## 9. Protocols

The protocols follow the order of the IDs. Each step name is the name in the result files.

### 9.1 T1 - cue-schema

No VM and no network.

1. `accept-named-dir`, `accept-named-disk`, `accept-owned`, `accept-engine-path`: accepted. The cases are the example of [section 4](#4-schema), an `owned` volume, and a `disk` volume with `size` on `/var/lib/containers`. The default `kind` is `dir` (checked in `accept-named-dir`).
2. `relative-path-refused`: the key `work` gives an error.
3. `reserved-path-refused`: `/etc/docker`, `/etc/la-boiste`, `/home/agent/.config/containers`, `/usr/local/share/ca-certificates` and `/etc/ssl/certs` give an error.
4. `parent-of-reserved-refused`: `/`, `/etc`, `/home/agent/.config` and `/home/agent` give an error.
5. `child-of-reserved-refused`: `/etc/docker/certs.d` gives an error.
6. `near-reserved-accepted`: `/etc/docker2` and `/home/agent/work` are accepted (control: the check is by component).
7. `nested-refused`: `/home/agent/work` with `/home/agent/work/sub` gives an error.
8. `duplicate-refused`: the same path twice (after cleaning, for example `/data` and `/data/`) gives an error.
9. `same-name-refused`: two paths with `named: "work"` give an error.
10. `size-without-disk-refused`: `size` with the kind `dir` gives an error.

PASS if steps 1 to 10 hold.

### 9.2 T2 - rebuild-new-image

1. `generate-build-load-a`: generate, build and load image A (the docker image, version a).
2. `start-a`: start the sandbox with the volumes `/home/agent/work` and `/home/agent/.claude` (`dir`, `t02_rebuild.cue`), with the setup of [section 7.1](#71-runtime-setup). Control: image A has no `jq`.
3. `write-in-volumes`: as `agent`, write a file in each volume. Record the owner. The owner must be `agent`.
4. `write-outside`: write a file in `/home/agent`, in `/etc` and in `/opt` (as root).
5. `build-load-b`: generate, build and load image B (image A plus the package `jq`, `image_b.cue`).
6. `recreate-same-volumes`: stop and remove sandbox A (not the volumes), as in [section 7.1](#71-runtime-setup). Create the sandbox from image B with the same volumes.
7. `volume-files-intact`: the files of the volumes exist with the same content and the owner `agent`.
8. `outside-files-gone`: the three files outside the volumes do not exist.
9. `image-b-change-present`: `jq` is there.

PASS if steps 1 to 9 hold.

### 9.3 T3 - docker-storage-dir

1. `default-driver`: create the sandbox with a `dir` volume on `/var/lib/docker`. No `tmpfs` on this path. Start `dockerd` with no flag. Record the storage driver of `docker info`. Run `docker run --rm alpine:3.21 echo lb-run-ok`. Record the result in the measure `dir-default-driver-works` (1 or 0), and the error text if it fails. This step records and does not fail.
2. `fallback-vfs`: if step 1 did not run a container, create the sandbox again and start `dockerd --storage-driver=vfs`. Run the same container. Record the measure `dir-vfs-works`. If step 1 worked, the step logs that no fallback is needed.

PASS if a container runs with the default driver or with the fallback. FAIL if the fallback fails too. A start of `dockerd` alone is not enough: the storage is proven by a container only. On a `dir` volume, `docker info` can say `overlayfs` (Docker 29 uses the containerd image store with its `overlayfs` snapshotter) and the first container can still fail. The fallback to record is `vfs`.

### 9.4 T4 - docker-storage-disk

1. `images`: build and load the docker images, versions a and b.
2. `start-docker`: start the sandbox with a `disk` volume on `/var/lib/docker` (4G), and `dockerd`. `docker info` must say `overlayfs`, as in experiment 07.
3. `pull-through-proxy`: `docker pull alpine:3.21` as `agent`. The proxy log shows the manifest request. Record the number of requests.
4. `rebuild`: rebuild as in T2 (image B, same volumes). The rebuild fails in the cases of [section 7.1](#71-runtime-setup): an engine alive after 30 s, a failed stop, or an ext4 journal replay. Start `dockerd` again. `docker info` must say `overlayfs`.
5. `image-still-cached`: `docker image inspect alpine:3.21` works, and a container runs.
6. `no-new-pull`: the proxy log of the new instance shows no manifest request for `alpine`.

PASS if steps 1 to 6 hold.

### 9.5 T5 - podman-storage-disk

Run for the rootless image, then the root image.

1. `images-<mode>`: build and load the podman images, versions a and b.
2. `start-<mode>`: rootless, a `disk` volume (4G) on `/home/agent/.local/share/containers`, owner `agent`. Root, a `disk` volume (4G) on `/var/lib/containers`. Start the sandbox and the setup of experiment 07 ([rootless](../07-image-features/DESIGN.md#6-runtime-setup), [root](../07-image-features/DESIGN.md#61-podman-root-mode)). `podman info` shows the graphroot on the volume. Record the storage driver and `rootless`.
3. `pull-through-proxy-<mode>`: `podman pull docker.io/library/alpine:3.21`. The proxy log shows the manifest request.
4. `chown-in-storage-<mode>`: as `agent`, create a `podman` volume (`lbown`). In a container, create a file in it and run `chown 123:456` on the file. The file is in the storage, on the `disk` volume (it uses subordinate UIDs in rootless mode). Read the owner with `stat`. Control: it must be `123:456`.
5. `rebuild-<mode>`: rebuild (image B, same volumes), with the checks of [section 7.1](#71-runtime-setup). Start `podman` again. The graphroot is on the volume.
6. `owner-kept-<mode>`: read the owner of the file again. It must be `123:456`.
7. `image-still-there-<mode>`: `podman image inspect` works, and a container runs.
8. `no-new-pull-<mode>`: the proxy log of the new instance shows no manifest request for `alpine`.

The mode is `podman` (rootless) or `podman-root`. PASS if steps 1 to 8 hold in both modes.

### 9.6 T6 - compose-volume

1. `images`, `start-docker`: build and load the docker images, then start the sandbox with the docker `disk` volume of T4.
2. `compose-available`: `docker compose version` works as `agent`.
3. `compose-up`: on the docker `disk` volumes, `docker compose up -d --wait` with one service (`alpine`, `sleep`) and one named compose volume.
4. `write-data`: write a file in the compose volume through the service.
5. `rebuild`: rebuild (image B, same volumes). Start `dockerd` again.
6. `compose-up-again`: `docker compose up -d` with the same file.
7. `data-present`: the file is in the compose volume with the same content.

PASS if steps 1 to 7 hold.

### 9.7 T7 - no-instance-secret-in-volumes

1. `images`, `start-instance-1`: build and load the docker images. Start the sandbox with the `dir` volumes `/home/agent/work` and `/home/agent/.claude`, and the docker `disk` volume of T4. A pull, a container that stays (`docker run` with no `--rm`) and a `docker build` (`RUN env`) fill the docker storage. A kept container has its configuration there. A build leaves its cache and history there. Record the token and the CA of instance 1 (in memory, not in a result file). The test uses the docker image only.
2. `plant-control`: write a copy of the token of instance 1 in the `dir` volume (`/home/agent/work/lb-planted`) and in the `disk` volume (`/var/lib/docker/lb-planted`) (controls).
3. `scan-finds-control`: scan all volumes. The scan must find both planted copies. Remove them.
4. `rebuild-instance-2`: rebuild. Instance 2 has a new token and a new CA. Instance 2 runs a container that stays, before the scan.
5. `scan-volumes`: scan all the declared volumes. The needles are the token of instance 1, one base64 line of the CA PEM of instance 1, and the token of instance 2. No match is allowed.
6. `new-files-hold-new-token`: `/etc/docker/daemon.json` of instance 2 holds the token of instance 2, and not the token of instance 1. The test does not check the drop-ins of `podman`.

PASS if steps 1 to 6 hold. The scanned paths are `/var/lib/docker`, `/home/agent/work` and `/home/agent/.claude`.

### 9.8 T8 - orphan-and-owned

1. `start-with-volumes`: start a sandbox (no engine) with the named `dir` volumes `lb-ps-t8-keep` and `lb-ps-t8-orphan` and one `owned` volume, under `/home/agent`. Write a file in each.
2. `owned-on-host`: the owned volume is in `~/.microsandbox/sandboxes/lb-ps-t8/owned-volumes/`.
3. `remove-from-cue`: remove `lb-ps-t8-orphan` from the CUE. Rebuild the sandbox. Record if the file of the owned volume exists (the measure `owned-survives-rebuild`).
4. `orphan-exists`: `msb volume ls` shows `lb-ps-t8-orphan`.
5. `orphan-keeps-data`: mount it in a test sandbox: the file is there, with the owner `agent`.
6. `program-lists-orphan`: `orphans()` lists `lb-ps-t8-orphan`, and does not list `lb-ps-t8-keep`.
7. `owned-removed`: remove the sandbox. The owned directory is gone on the host. Control: `lb-ps-t8-keep` still exists.

PASS if steps 1 to 7 hold. The measure of step 3 is a record.

### 9.9 T9 - hard-kill

1. `start-docker`: start the docker sandbox with the docker `disk` volume of T4 and a `disk` volume of 1G on `/data`. Pull `alpine:3.21`.
2. `sync-old-data`: run `sync`. The pull is then on the disk. (The kernel writeback flushes older data in about 30 s.)
3. `write-loop`: in the VM, write numbered records of 9 bytes in a loop on `/data`. Do not call `sync`. After 3 s, read the last record that the VM shows.
4. `kill-vm`: kill the VM with the `Kill` call of the SDK.
5. `start-again`: remove the sandbox and create it again with the same volumes, and run the setup.
6. `volume-mounts`: the two ext4 volumes (`/data` and `/var/lib/docker`) mount. Record the kernel messages of ext4.
7. `dockerd-starts`: `dockerd` starts with `overlayfs`.
8. `cache-usable`: `docker image inspect alpine:3.21` works, and `docker run --rm alpine:3.21 echo lb-run-ok` prints `lb-run-ok`.
9. `record-data-lost`: read the last record in the loop file. The file can be missing. Record if the file exists (`loop-file-survives`). Record the number of records lost (`records-lost-min`). It is the last record seen before the kill, minus the last record that is there (-1 if the file is missing). The loop also ran until the kill, so the number is a lower bound. This step only records.
10. `unsynced-pull-kill`: negative control of the clean stop. As `agent`, run `docker rmi alpine:3.21`, then `docker pull alpine:3.21`. Kill the VM at once: no engine stop and no `sync`. Remove the sandbox and create it again with the same volumes, and run the setup.
11. `unsynced-cache-state`: run `docker image inspect alpine:3.21` and `docker run --rm alpine:3.21 echo lb-run-ok`. Record the measure `unsynced-kill-cache-works` (1 if both work, 0 if not) and the output. This step only records. The corruption is not deterministic: the value 1 is a valid outcome and proves nothing. The value 0 is the recorded proof of the rule of [section 7.1](#71-runtime-setup).

PASS if steps 1 to 8 and 10 hold. Steps 9 and 11 are records, not guarantees.

### 9.10 T10 - host-disk

1. `create-disk-volume`: create a `disk` volume with a size of 4G (`ms.CreateVolume`). Find its file on the host (`Volume.Path()`, then `disk.raw` in the directory).
2. `record-size-empty`: record the apparent size (`ls -l`) and the allocated size (`du`). If the allocated size is much lower than the apparent size, the file is sparse.
3. `pull-image`: mount it on `/var/lib/docker`, run `dockerd` and pull `alpine:3.21`. Stop the sandbox cleanly.
4. `record-size-after-pull`: record the two sizes again.
5. `remove-volume`: remove the volume (`ms.RemoveVolume`). Record the free space of the host before and after. The file must be gone.

PASS if steps 1 to 5 run. All values are records. The change of the free disk is noise for a volume of this size: it does not show the space freed.

### 9.11 T11 - no-leak-in-results

It has the last ID, thus it runs after all experimentations that write a result file. It stops the shared fixtures.

1. `scan-finds-control`: write a planted value in a file of the results directory. The scan must find it.
2. `scan-results`: scan all files of the results directory. The needles are the test values of the run and their base64 forms. The test values are the proxy tokens of all instances, the fake registry credentials, their `Basic` forms and the PEM text of the CAs. No match is allowed.
3. Teardown (`stopShared`): stop the shared builder, remove the images, and remove the `lb-ps-` volumes that stay. It does not stop the sandboxes and the proxies: each test removes its own, also after an error.

PASS if steps 1 and 2 hold.

## 10. Alternatives

| Alternative | Reason not chosen |
|---|---|
| Engine storage on a volume by default | The author wants a clean storage at each start. The volume is a choice in the CUE. |
| `dir` volume for the engine storage | T3 tests the hypothesis of [section 5.1](#51-engine-storage). `disk` is the other choice, and `vfs` is the fallback on `dir`. |
| Automatic removal of the orphan volumes | The data loss risk is too high. The program lists the orphans. |
| Secrets in a volume | A volume survives the instance, so the old token and the old CA would stay. The runtime writes them outside the volumes. |
| A mount of `/home/agent` as one volume | `/home/agent` is a parent of a reserved path. The schema refuses it. The CUE declares each directory to keep. |

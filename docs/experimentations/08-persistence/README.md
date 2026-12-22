---
titre: POC - Persistent volumes across a rebuild of the managed image
statut: one run done after the fix round, 11 PASS
date: 2026-12-20
auteur: Alexandre
---

# POC - Persistent volumes across a rebuild of the managed image

> [!NOTE] \
> This experiment tests one path. The CUE declares volumes. A new managed image replaces the old one. The sandbox keeps the data of the declared volumes and loses all other data. The container engines can keep their storage on a volume. No secret of one instance stays in a volume.
> The design and the tests are in [DESIGN.md](DESIGN.md). The run history, the results and the conclusion are in [RESULT.md](RESULT.md).

## 1. Context and goal

[Experiment 01](../01-sandbox-vm/README.md) chose `microsandbox` and proved the base of persistence:

- A named volume survives the destroy of the VM (T14).
- After destroy and recreate, the files outside the volume are lost, and the volume is intact (T15).
- Detach, reattach, read-only and remove work (T16).
- A file outside the volume survives stop and start (T18).

These points are not tested again here.

[Experiment 06](../06-managed-image/README.md) made a managed image from a CUE spec. [Experiment 07](../07-image-features/README.md) added container engines (`docker` and `podman`) to the image, behind the registry proxy. In experiment 07, the storage of the engines is on `tmpfs`, because the kernel refuses `overlay` on the overlay root of the VM. So all images and all compose volumes are lost at each stop. The runtime of experiment 07 also writes per-instance secrets in the VM: the proxy token and the CA of the proxy.

The questions:

1. Can a sandbox keep the declared data across a rebuild with a new managed image, and lose everything else?
2. Can the container engines keep their storage on a volume?
3. Does no per-instance secret survive in a volume?

The requirements and the approach are in [DESIGN.md](DESIGN.md#2-requirements-and-approach).

## 2. Decision recap

The author keeps these choices for the experiment:

- The CUE field `volumes` declares the volumes. The key is the absolute path in the VM. A volume is `named` (it lives after the sandbox) or `owned` (it is removed with the sandbox). The kind is `dir` (default) or `disk`.
- A `dir` volume is a host directory shared with virtiofs. A `disk` volume is an ext4 disk image with a fixed capacity. The field `size` is for `disk` only.
- The schema refuses these cases:
  - a path that the runtime reserves
  - a nested path and a duplicate path
  - a relative path
  - two paths with the same volume name
  - a `size` without `kind: "disk"`

  CUE checks the shape. Go checks the rules. The exact rule is in [DESIGN.md](DESIGN.md#4-schema).
- The storage of the engines is a choice in the CUE. The default is `tmpfs` (clean at each start, as in experiment 07). To keep the storage, the CUE declares a volume on the path of the storage. The runtime mounts `tmpfs` only on the engine paths that are not declared volumes.
- The runtime writes the per-instance secrets (proxy token, CA) outside the volumes.
- The program never removes a volume that the CUE no longer declares (an orphan). It lists the orphan with the function `orphans()`. A future command `plan` will show it. An `owned` volume is removed with the sandbox, so it does not survive a rebuild.
- The engine to declare for `docker` is `/var/lib/docker` ([DESIGN.md](DESIGN.md#51-engine-storage)).
- A rebuild stops the engines and the sandbox cleanly before it removes the sandbox. The rule is in [DESIGN.md](DESIGN.md#71-runtime-setup). The recorded proof is the negative control of T9 ([RESULT.md](RESULT.md#t9---hard-kill)).
- The hypothesis on the engine storage on a `dir` volume and on a `disk` volume is in [DESIGN.md](DESIGN.md#51-engine-storage). The answer is in [RESULT.md](RESULT.md#t3---docker-storage-dir).

Validation table. The tests are in [DESIGN.md](DESIGN.md#8-test-scenarios).

| Requirement of the author | Tests | Status |
|---|---|---|
| The schema accepts the valid volumes and refuses each invalid case | T1 | PASS |
| A rebuild with a new image keeps the declared volumes (owner `agent`), loses the other files, and applies the change of the image. A rebuild that does not stop cleanly fails | T2 | PASS |
| `docker` on a `dir` volume: a container runs with the default driver or with the recorded fallback `vfs` | T3 | PASS |
| `dockerd` on a `disk` volume uses `overlayfs`, and keeps the image cache across a rebuild, with no ext4 journal replay | T4 | PASS |
| `podman` (rootless and root) on `disk` volumes keeps the image cache and the file owners of its storage across a rebuild | T5 | PASS |
| A compose volume keeps its data across a rebuild | T6 | PASS |
| No token and no CA of any instance are in the volumes, also with kept containers and a build | T7 | PASS |
| An orphan volume is kept and listed. An `owned` volume is removed with the sandbox | T8 | PASS |
| After a hard kill, `disk` volumes mount again and `dockerd` starts. A kill with no `sync` after a pull is recorded as a negative control | T9 | PASS |
| The host size of a `disk` volume is recorded | T10 | PASS |
| No secret in the results | T11 | PASS |

## 3. Scope and limits of the tests

- macOS host only. `microsandbox` 0.8.5 only. One Mac. The results will have no statistics.
- The registry is a fake registry (the one of experiment 03) behind the proxy. The only real registry is Docker Hub, anonymous, for `alpine`.
- T7 scans the volumes of the docker image only. It checks `daemon.json` as the per-instance file. It does not check the drop-ins of `podman`.
- No real Orca. The host program stands in for the future runtime.
- Data integrity after a crash is a measure (T9), not a guarantee. The negative control of T9 is one observation: the corruption is not deterministic.
- A `disk` volume has a fixed capacity.
- Limits that are product choices, not fixed here:
  - Two projects that declare the same named volume share it. If both mount a `disk` volume (ext4) at the same time, the file system can be corrupted.
  - A `disk` volume outside `/home/agent` stays owned by root. The runtime runs `chown` for the paths under `/home/agent` only.
- Not tested: a full `disk` volume, a change of the size or of the kind of an existing named volume, and two VMs on one volume.
- T10 shows that the file is removed. It does not measure the space freed on the host: the free-disk change is noise at this size.
- The volumes are not encrypted at rest on the host. This is a fact to check. The experiment does not test it.
- Backup of the volumes is out of scope.
- The command `plan` does not exist. T8 checks only the list of orphans that the program makes.
- The tests are not a stress test of the engines. They use `alpine` and one compose service.
- The test runs on Apple Silicon (`arm64`) only.
- The disk of the host is a limit. Each test removes its VMs and volumes, and the program records the free disk of the host. The lowest value of the run is in [RESULT.md](RESULT.md#5-key-measures).

## 4. Rerun

### 4.1 Requirements

- A Mac Apple Silicon (`aarch64`).
- `mise`, which installs Go from `mise.toml`.
- `microsandbox` 0.8.5 installed, with `msb` in the path.
- Access to Docker Hub for `alpine`, and to the build domains of [experiment 06](../06-managed-image/DESIGN.md#44-build-network).
- Free disk space on the host: plan for about 3 GB. The series builds six images and creates sparse `disk` volumes. In the official run, the free disk went down by about 3 GB (values in [RESULT.md](RESULT.md#5-key-measures)). The size of the volumes of the tests is in [DESIGN.md](DESIGN.md#73-fixtures).

### 4.2 Run

The `mise` tasks of this series are in `mise.toml` of this directory. Run them from this directory. The first time, run `mise trust` on the `mise.toml` files.

| Task | Effect |
|---|---|
| `mise run` | Runs the `persistence` series, then `cleanup`. |
| `mise run cleanup` | Removes the VMs, the images, the volumes and the temporary directories `lb-ps-*`. |
| `mise run test` | Runs the unit tests (no VM, no network). |
| `mise run lint` | Runs `gofmt`, `go vet` and the unit tests. |

The full series takes about 13 min (782.68 s with the cleanup in the official run). The images are built in the run.

The results go to `results/persistence/`. The flags, the result files, the statuses and the exit codes are in the [SDK README](../00-experimentations-sdk/README.md).

Run one experiment program at a time. The VM and volume names are fixed (`lb-ps-*`).

Development option: the variable `LB_PS_REUSE=1` reuses the images that a former run left loaded, and so skips the builds. The series does not use it. Remove the images with `mise run cleanup` before a real run.

### 4.3 Clean up

The program removes what it creates, also after a failed test. After a crash or Ctrl+C, run this task:

```text
mise run cleanup
```

It touches only the names of this series. Other `lb-*` names are not touched.

Manual way:

```text
msb ls                                  # sandboxes: look for names that start with lb-ps-
msb rm -f <name> [<name>...]            # stop and remove a sandbox
msb volume list                         # volumes: look for names that start with lb-ps-
msb volume rm <name>                    # remove a volume
```

## Appendix A. Glossary

| Term | Meaning |
|---|---|
| micro-VM, VM | A light virtual machine that runs a Linux guest. |
| host | The machine of the user. |
| managed image | An image that the project generates from the CUE. |
| volume | Storage that is not in the image. It keeps its data when the sandbox is destroyed. |
| named volume | A volume with a name in the CUE. It lives after the sandbox. |
| owned volume | A private volume of one sandbox. It is removed with the sandbox. |
| `dir` volume | A host directory shared with the VM through virtiofs. |
| `disk` volume | An ext4 disk image with a fixed capacity. |
| orphan volume | A named volume that the CUE no longer declares. |
| engine storage | The directories where `docker` and `podman` keep images, layers and containers. |
| instance | One run of a sandbox. It has its own proxy token and its own CA. |
| proxy token | A random password that the VM sends to use the proxy. |
| CA | The certificate authority of one proxy. The VM trusts its certificate. |
| sparse file | A file whose unwritten parts use no disk space on the host. |
| control | A case that must succeed, or a planted value that a scan must find. It proves that a check can fail. |

## Appendix B. References

- [DESIGN.md](DESIGN.md): requirements, schema, runtime, tests and protocols.
- [RESULT.md](RESULT.md): run history, results, measures and conclusion.
- [Experiment SDK](../00-experimentations-sdk/README.md): flags, result files, statuses and exit codes.
- [Experiment 01](../01-sandbox-vm/DESIGN.md): the volume tests T14 to T18.
- [Experiment 03](../03-registry-proxy/DESIGN.md): the registry proxy and the fake registry.
- [Experiment 06](../06-managed-image/DESIGN.md): the managed image and its generator.
- [Experiment 07](../07-image-features/DESIGN.md): the engines and the runtime setup.

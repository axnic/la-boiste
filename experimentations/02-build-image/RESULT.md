---
titre: POC - Results of the build of OCI images from a Dockerfile
statut: one run of each approach done, decision `buildkit` (choice of the author, review of 2026-12-18)
date: 2026-12-17
auteur: Alexandre
---

# POC - Results of the build of OCI images from a Dockerfile

> [!SUCCESS] \
> One run of each approach gave 0 FAIL.
> The author chooses `buildkit`. The data alone did not force this choice.
> See [section 7](#7-conclusion) for the conclusion. The goal and the tests are in [README.md](README.md) and [DESIGN.md](DESIGN.md).

## 1. Context of the run

One run of each approach, on one Mac Apple Silicon, with an Alpine guest. The results have no statistics. The files in `results/` are the source of all numbers.

| Item | Value |
|---|---|
| Date | 2026-12-17 |
| Host | Mac Apple Silicon (aarch64), macOS Darwin 27.2.0 |
| Go | 1.27.5 |
| `microsandbox` | 0.8.5 |

Versions that the logs record (in the `Start` step of T1, and again in T8 for the micro-VMs):

| Approach | Versions |
|---|---|
| `docker` | Docker SDK, Docker daemon of OrbStack: Docker Engine 29.8.2, containerd v2.3.6, runc 1.5.2, docker-init 0.19.0 (API 1.56) |
| `buildkit` | Client `github.com/moby/buildkit` 0.35.2 on the host. `apk` in the micro-VM: `buildkit` 0.33.0-r1, `runc` 1.6.0-r0 |
| `buildah` | `apk` in the micro-VM: `buildah` 1.46.1-r0, `crun` 1.31-r0, `netavark` 2.1.0-r1 |
| `registry` | `go-containerregistry` v0.22.1 |

## 2. Counts

| Approach | PASS | PARTIAL | SKIP | FAIL |
|---|---:|---:|---:|---:|
| `docker` | 6 | **2** (T7, T8) | 0 | 0 |
| `buildkit` | 7 | **1** (T7) | 0 | 0 |
| `buildah` | 7 | **1** (T7) | 0 | 0 |
| `registry` | 4 | **1** (T5) | 3 (T2, T4, T8) | 0 |

## 3. Status of each experimentation

Bold shows a status that is not PASS or SKIP. PARTIAL means the test has limits. It does not always mean a defect.

| ID | Name | `docker` | `buildkit` | `buildah` | `registry` |
|---|---|---|---|---|---|
| T1 | build-copy | PASS | PASS | PASS | PASS |
| T2 | build-run | PASS | PASS | PASS | SKIP |
| T3 | build-cache | PASS | PASS | PASS | PASS |
| T4 | build-multistage | PASS | PASS | PASS | SKIP |
| T5 | load-in-vm | PASS | PASS | PASS | **PARTIAL** |
| T6 | digest-stability | PASS | PASS | PASS | PASS |
| T7 | host-footprint | **PARTIAL** | **PARTIAL** | **PARTIAL** | PASS |
| T8 | build-network | **PARTIAL** | PASS | PASS | SKIP |

What the statuses show:
- All approaches build a `COPY` image (T1).
- Only `docker`, `buildkit` and `buildah` run `RUN` and multi-stage builds (T2, T4).
- Only `buildkit` and `buildah` pass the allow-list test for each build (T8).
- Only `registry` needs no daemon and no micro-VM (T7).
- All approaches give the same digest twice (T6), each with its own reproducibility setting (see [DESIGN.md](DESIGN.md#6-equal-conditions)).

## 4. PARTIAL and SKIP reasons

From the `T*.txt` logs.

| ID | Approach | Status | Why |
|---|---|---|---|
| T7 | `docker` | PARTIAL | The approach needs a daemon on the host (for example Docker or OrbStack). |
| T7 | `buildkit` | PARTIAL | The approach needs a daemon, inside a micro-VM. A micro-VM tool and its image must be available. |
| T7 | `buildah` | PARTIAL | The approach needs a micro-VM. |
| T8 | `docker` | PARTIAL | The approach has no allow-list of hosts for each build. A `RUN` step has the network of its engine. |
| T5 | `registry` | PARTIAL | No T2 archive exists, because `RUN` is not supported. The test did not check `curl`. |
| T2 | `registry` | SKIP | The approach cannot execute `RUN` steps (`Caps.Run` is false). |
| T4 | `registry` | SKIP | The test needs `Caps.Run` and `Caps.MultiStage`. |
| T8 | `registry` | SKIP | The approach cannot execute `RUN` steps, so it has no build network. |

## 5. Key measures

From the `T*.txt` logs. Times are in ms. T3 gives the cold, same-input and changed-input builds. The binary size and the package count are those of the program of each approach.

| Measure | `docker` | `buildkit` | `buildah` | `registry` |
|---|---:|---:|---:|---:|
| T1 build-copy (ms) | 1628 | 4266 | 3685 | 1202 |
| T2 build-run (ms) | 2248 | 5149 | 5261 | not run (SKIP) |
| T3 cold (ms) | 2115 | 4857 | 5336 | 830 |
| T3 same input (ms) | 727 | 850 | 1469 | 762 |
| T3 changed input (ms) | 895 | 2256 | 1920 | 756 |
| T4 build-multistage (ms) | 1771 | 5239 | 6275 | not run (SKIP) |
| Go binary size (MiB) | 45.4 | 62.3 | 41.2 | 45.2 |
| Go packages (`go list -deps`) | 313 | 543 | 221 | 268 |

`Go packages` counts every package of the whole binary (shared code included), not only the approach code. The `buildkit` Dockerfile parser adds 35 packages. `registry` has its own Dockerfile parser of about 60 lines.

Cached steps reported by T3 (cold, same input, changed input): `docker` 1, 3, 2. `buildkit` 0, 2, 1. `buildah` 0, 3, 1. `registry` 0, 2, 1.

## 6. Limits of this run

- One run, on one Mac Apple Silicon, with one Alpine guest. No statistics.
- `docker` and OrbStack keep a shared cache. The cold build of `docker` still reports the `FROM` step as cached, because the BuildKit of OrbStack keeps the base layers in its own cache.
- The ms values of `buildkit` and `buildah` include the exchange with the micro-VM.
- The `apk` versions of section 1 are those of this run. A later run can use other versions.

## 7. Conclusion

Decision: `buildkit` (choice of the author, review of 2026-12-18). The reason of the author: `buildah` needs a CLI, and `buildkit` does not. The data alone did not force this choice. One run on one Mac is not a measured proof.

What `buildkit` brings:
- The host drives the build with the typed Go client `github.com/moby/buildkit/client` (`client.New`, `Solve`). It uses no CLI. The SDK exec only installs and starts `buildkitd` in the micro-VM.
- It gives structured status events and an exact count of cached steps.
- The rebuild is faster when the cache is warm (T3 same input: 850 ms against 1469 ms for `buildah`). The multi-stage build is also faster (T4: 5239 ms against 6275 ms).
- Both `buildkit` and `buildah` pass T2, T6 and T8.

What `buildkit` costs:
- `buildkitd` runs in a micro-VM. It needs a published port, the `native` snapshotter and a wrapper around `runc` that mounts the TLS interception CA in the `RUN` containers. An image that keeps its CA elsewhere is not covered.
- The client (0.35.2) and the daemon (0.33.0 from `apk`) have different versions.
- A change of the network policy recreates the VM. The cache is lost.
- The host binary is larger: 62.3 MiB and 543 packages, against 41.2 MiB and 221 packages for `buildah`.

`buildah` is the alternative. It runs in a micro-VM, and the host drives each build through the `buildah` CLI over the SDK exec and parses its text output.

What `buildah` brings:
- The host binary is smaller: 41.2 MiB and 221 packages.
- It needs no daemon in the micro-VM.

What `buildah` costs:
- It needs a CLI. The host parses the text output. Its cached steps come from the text (`Using cache`).
- The rebuild is slower when the cache is warm (T3 same input: 1469 ms against 850 ms for `buildkit`). The multi-stage build is also slower (T4: 6275 ms against 5239 ms).
- It needs an ext4 loop file on `/var/lib/containers` for the storage.

| Need | Fit from the data |
|---|---|
| Full Dockerfile, `RUN`, and an allow-list of hosts for each build | `buildkit` (decision) or `buildah` (alternative), in a `microsandbox` micro-VM |
| Typed Go API, no CLI to drive, and faster warm cache | `buildkit` |
| Smallest host binary and no daemon in the micro-VM | `buildah` |
| No VM, no daemon, and no `RUN` | `registry` |
| Baseline for comparison | `docker`, which needs a daemon |

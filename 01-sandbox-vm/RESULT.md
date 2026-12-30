---
title: POC - Results of the comparison of microsandbox and smolvm
status: one run of each tool done, decision `microsandbox` (choice of the author)
date: 2026-12-17
author: Alexandre
---

# POC - Results of the comparison of microsandbox and smolvm

> [!NOTE] \
> One run of each tool gave FAIL on the mandatory network test T10.
> - [`microsandbox`](https://github.com/superradcompany/microsandbox): 23 PASS, 3 PARTIAL (T8, T13, T22) and 1 FAIL (T10).
> - [`smolvm`](https://github.com/smol-machines/smolvm): 11 PASS, 11 PARTIAL, 3 SKIP (T14 to T16) and 2 FAIL (T10, T12).
>
> The data alone does not force a choice. The author chooses `microsandbox`: see [section 7](#7-conclusion). The goal and the limits of the tests are in [README.md](README.md). The tests are in [DESIGN.md](DESIGN.md).

## 1. Context of the run

One run of each tool, on one Mac, with an Alpine guest. The files in `results/microsandbox/` and `results/smolvm/` are the source of all numbers. Both tools ran on the same host, with the same image, CPU and memory configuration, scenarios, load and measurement tools. The image was in the cache.

| Item | Value |
|---|---|
| Date | 2026-12-17 |
| Host | Mac Apple Silicon (aarch64), 10 cores, 24 GB of RAM, macOS Darwin 27.2.0 |
| Guest | Alpine Linux, aarch64 |
| Go | 1.27.5 |
| `microsandbox` | 0.8.5 (`msb` CLI and SDK Go) |
| `smolvm` | 1.41.3 (CLI and SDK Go `smolvm-go`, `smolvm serve` server required) |
| Host memory | `internal/hostmem`, RSS read with `ps` |
| Guest memory | `/proc/meminfo` |
| Passes | One pass for each test, except T3, T4 and T5 (3 passes each) and T17 (10 cold starts and 30 warm starts). For these, the logs give min, median, p95 and max. |

## 2. Counts

| Tool | PASS | PARTIAL | SKIP | FAIL |
|---|---:|---:|---:|---:|
| `microsandbox` | 23 | **3** (T8, T13, T22) | 0 | **1** (T10) |
| `smolvm` | 11 | **11** (T8, T9, T13, T17, T19, T20, T21, T22, T23, T25, T27) | 3 (T14 to T16) | **2** (T10, T12) |

## 3. Status of each experimentation

Bold shows a status that is not PASS or SKIP.

| ID | Name | `microsandbox` | `smolvm` |
|---|---|---|---|
| T1 | memory-limit | PASS | PASS |
| T2 | hot-grow | PASS | PASS |
| T3 | memory-consumption | PASS | PASS |
| T4 | memory-release | PASS | PASS |
| T5 | memory-load | PASS | PASS |
| T6 | density | PASS | PASS |
| T7 | cpu-limit | PASS | PASS |
| T8 | outgoing-filter | **PARTIAL** | **PARTIAL** |
| T9 | sandbox-isolation | PASS | **PARTIAL** |
| T10 | sandbox-communication | **FAIL** | **FAIL** |
| T11 | root-bypass | PASS | PASS |
| T12 | mcp-access | PASS | **FAIL** |
| T13 | microvm-isolation | **PARTIAL** | **PARTIAL** |
| T14 | volume-persistence | PASS | SKIP |
| T15 | volume-rebuild | PASS | SKIP |
| T16 | volume-lifecycle | PASS | SKIP |
| T17 | start-time | PASS | **PARTIAL** |
| T18 | stop-start | PASS | PASS |
| T19 | guest-crash | PASS | **PARTIAL** |
| T20 | virt-crash | PASS | **PARTIAL** |
| T21 | resource-cleanup | PASS | **PARTIAL** |
| T22 | ssh-access | **PARTIAL** | **PARTIAL** |
| T23 | no-host-key | PASS | **PARTIAL** |
| T24 | signed-commit | PASS | PASS |
| T25 | ssh-agent | PASS | **PARTIAL** |
| T26 | docker | PASS | PASS |
| T27 | workspace-rebuild | PASS | **PARTIAL** |

Durations of each test are in `results/<tool>/summary.md`.

## 4. Reasons for PARTIAL, FAIL and SKIP

Each reason is in one row, from the `T*.txt` logs of this run.

| ID | Tool | Status | Why |
|---|---|---|---|
| T8 | `microsandbox` | PARTIAL | UDP outside DNS is not measured in this run. |
| T8 | `smolvm` | PARTIAL | The egress allow-list takes IP addresses and CIDR blocks, not domain names. The DNS proxy answers a forbidden resolver. |
| T9, T13 | `smolvm` | PARTIAL | Both micro-VMs have the same guest address (100.96.0.2). The test shows that no route exists. It does not show that a filter blocks the traffic. In T9, the step `same-guest-address` is PARTIAL. |
| T10 | `microsandbox` | FAIL | `msb` 0.8.5 has no object that links two micro-VMs. The SDK network settings have no peer or named network. The test cannot declare an inter-VM rule. The steps `declare-rule`, `check-allowed` and `remove-rule` FAIL with "not supported natively". The steps `start-two` and `check-blocked-by-default` run and PASS. |
| T10 | `smolvm` | FAIL | A micro-VM joins a named network only at creation. No rule can change at run time. The steps `declare-rule`, `check-allowed` and `remove-rule` FAIL with "not supported natively". |
| T12 | `smolvm` | FAIL | The MCP stand-in on the LAN address of the Mac is unreachable (connection refused). A micro-VM created with the API server cannot reach a listener on the Mac. The checks of the forbidden destinations pass trivially and prove nothing about the filter. |
| T13 | `microsandbox` | PARTIAL | The SDK shows no host path of the root disk. The test checked only the guest side. |
| T14 to T16 | `smolvm` | SKIP | `smolvm` does not support named volumes on macOS. This is a result, not an error. |
| T19, T20, T27 | `smolvm` | PARTIAL | The micro-VM restarts without a volume (T19, T20), or with a host directory instead of the named volume (T27). Cause: named volumes are not supported on macOS. |
| T21 | `smolvm` | PARTIAL | The step `check-volumes-kept` cannot run. Cause: named volumes are not supported on macOS. |
| T17 | `smolvm` | PARTIAL | 3 starts out of 40 (all in the warm runs) showed no SSH banner within 5 s. |
| T22 | `microsandbox` | PARTIAL | No second host was available. The SSH port is bound to 127.0.0.1, and the LAN address of the Mac did not answer from the Mac. |
| T22 | `smolvm` | PARTIAL | No second host was available. The SSH port is bound to `[::1]`, and the LAN address of the Mac did not answer from the Mac. |
| T23 | `smolvm` | PARTIAL | One host private key needs a passphrase. The test did not compare it. |
| T25 | `smolvm` | PARTIAL | Any guest process that reaches the agent socket can ask for signatures. |

## 5. Key measures

| Measure | `microsandbox` | `smolvm` |
|---|---:|---:|
| T17 create time, cold start, median | 245 ms | 1156 ms |
| T17 guest ready, cold start, median | 273 ms | 1254 ms |
| T17 SSH ready, cold start, median | 282 ms | 1270 ms |
| T1 host RSS at start, 16 GiB limit | 503 MiB | 508 MiB |
| T1 host RSS after 2 min, 16 GiB limit | 399 MiB | 46 MiB |
| T4 host RSS at rest, median of 3 passes | 277 MiB | 357 MiB |
| T4 host RSS at peak, median of 3 passes | 1421 MiB | 1758 MiB |
| T4 host RSS 60 s after the release, median of 3 passes | 269 MiB | 244 MiB |
| T19 time until the state `stopped` | 18.5 ms | 3248 ms |

The `smolvm` T17 median is about 4 to 5 times the `microsandbox` median.

T19: `microsandbox` crashes the guest kernel with `sysrq` (a real crash). For `smolvm`, `sysrq` had no effect, so the test used a hard stop with the CLI.

T17 reports cold starts and warm starts separately. The T17 values above are cold starts.

## 6. Limits of this run

- One run, on one Mac Apple Silicon, with an Alpine guest. The results do not give a statistic about other hosts.
- Only T17 (10 cold and 30 warm starts) and T3 to T5 (3 passes each) have several passes. The other tests ran one pass and have no statistics.
- The RSS values are unreliable on macOS: the system compresses memory. Example: in T1, the RSS of the `smolvm` micro-VM with the 16 GiB limit fell from 508 MiB at start to 46 MiB after 2 minutes.
- PARTIAL means the test has limits or adaptations. It does not always mean a defect of the tool.
- The limits of the tests by design are in [README.md](README.md#3-scope-and-limits-of-the-tests).

## 7. Conclusion

The data does not show a winner:
- Network isolation is mandatory (see [DESIGN.md](DESIGN.md#4-comparison-criteria)). Both tools FAIL T10 and have PARTIAL on T8 and T13.
- `microsandbox` has PASS where `smolvm` has PARTIAL, FAIL or SKIP on T9, T12, T14 to T17, T19 to T21, T23, T25 and T27. `smolvm` has no test with a better status than `microsandbox`. Both tools have PASS on T1 to T7, T11, T18, T24 and T26.
- `microsandbox` has more PASS and fewer PARTIAL. This does not replace a decision on the network tests.

The author chooses `microsandbox`. It is simpler and has fewer PARTIAL and FAIL, so it seems better.

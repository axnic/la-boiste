---
title: POC - Results of the msb update test
status: run done
date: 2026-12-24
author: Alexandre
---

# POC - Results of the msb update test

## Context of the run

| Item | Value |
|---|---|
| Date | 2026-12-24 |
| Host | Apple M4, 24 GB, macOS 27.2.1 (26B131) |
| msb | 0.8.5 (`fded4dd9...6910cc`), 0.8.7 (`5f2392c9...fed1ac`), release assets verified |
| Install script | byte-identical in the releases 0.8.5 and 0.8.7 |
| CLI | commit `8b2da7d`, Go SDK 0.8.5, `lbguest` built as `mise run build` does |

## Data

| Marker | 0.8.5 to 0.8.7, after `start` | 0.8.7 to 0.8.5, after `start` |
|---|---|---|
| `dir` volume `work` | kept, same SHA-256 | kept |
| `dir` volume `claude` | kept | kept |
| `disk` volume `data` | kept | kept |
| Root disk of the sandbox | kept | kept |

The three volumes also kept their data after each `rebuild`. A `rebuild` replaced the root disk, as it does with no update.

`check`, `start`, `ssh`, `stop` and `rebuild` worked on each version. No command gave an error from msb. The only failed commands in the logs are the reads of `rootfs-marker` after a `rebuild`. Logs: [phaseB](results/phaseB.log), [phaseC](results/phaseC.log).

## Builder

| Case | Same builder disk (`marker-A`) | `(cached)` steps of the next build | Time of the image build |
|---|---|---|---|
| 0.8.5, builder running ([phaseA](results/phaseA.log)) | yes | 8 | 14 s |
| 0.8.5, after `msb stop lb-builder`, no update ([control](results/control.log)) | no | 0 | 1 min 10 s |
| After the update to 0.8.7 ([phaseB](results/phaseB.log)) | no | 0 | 1 min 10 s |
| 0.8.7, builder running ([phaseB-cached](results/phaseB-cached.log)) | - | 8 | 14 s |
| After the return to 0.8.5 ([phaseC](results/phaseC.log)) | no | 0 | 1 min 12 s |
| 0.8.5, builder running ([phaseC-cached](results/phaseC-cached.log)) | - | 8 | 14 s |

msb kept the builder disk through each change of version: before the `rebuild`, `marker-A` and about 3 GB of `/var/lib/buildkit` were present. La boiste then created the builder again (`builder: recreate lb-builder`), because the builder did not run. Thus the loss of the cache comes from the stop, not from the update. `msb remove --force lb-builder` was not necessary.

## Runtime that la boiste used

| Part | After the update | Source |
|---|---|---|
| `msb` and `libkrunfw` in `$MSB_HOME` | 0.8.7: the install script replaces them | process list and `ls -lR` in [phaseB](results/phaseB.log) |
| FFI library of the Go SDK | 0.8.5: it is in the CLI, and it is written to `$MSB_HOME/lib/v0.8.5/` | `ls -lR` in [phaseB](results/phaseB.log) |

La boiste downloaded no runtime of its own: the MicroVMs ran with `$MSB_HOME/bin/msb`. Thus the pair SDK 0.8.5 and runtime 0.8.7 was in use. An msb installed by another method is not tested.

## Conclusion

- An update from 0.8.5 to 0.8.7, and the return, kept the volumes and the root disk of the sandbox. The copy of the volumes was not necessary in the test.
- The first build after the update had no layer cache.
- Other versions are not tested.

## Findings for the product

1. A stop of `lb-builder` discards its layer cache at the next build. `ensureBuilder` uses again only a builder that runs, and `builderConfig` sets `Replace: true` (`internal/image/builder.go`). The pages [Builder](https://github.com/axnic/la-boiste/blob/30ab79bfba207c4a177b3f26397abd6ece10f0ab/docs/sandbox/reference.md#builder) and [Update msb](https://github.com/axnic/la-boiste/blob/30ab79bfba207c4a177b3f26397abd6ece10f0ab/docs/cli/how-to-install.md#update-msb) do not say this. The effect of a restart of the Host is not tested.
2. `ForgetKey` reads `~/.microsandbox/ssh/authorized_keys` and ignores `MSB_HOME` (`internal/runtime/msb/ssh.go`, function `ForgetKey`). msb wrote its `authorized_keys` in `$MSB_HOME/ssh/`. Thus `la-boiste remove` with `MSB_HOME` set does not remove the key from the correct file. Found in the code: `remove` was not run.

## Notes on the run

- The logs are the output of the final script. The progress bars are removed, and the user name is replaced by `<user>`.
- Nothing in the real `~/.microsandbox` changed during the run.

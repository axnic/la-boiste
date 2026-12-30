---
title: POC - Update of msb with existing data
status: run done
date: 2026-12-24
author: Alexandre
---

# POC - Update of msb with existing data

> [!NOTE]\
> The update from msb 0.8.5 to 0.8.7, and the return to 0.8.5, kept the data of the `dir` volumes, of the `disk` volume and of the root disk of the sandbox. The steps of the update stop `lb-builder`, and la boiste then creates a new builder: the layer cache is lost. The same loss occurred with no update. See [RESULT.md](RESULT.md).

## Why

[How to install, Update msb](https://github.com/axnic/la-boiste/blob/30ab79bfba207c4a177b3f26397abd6ece10f0ab/docs/cli/how-to-install.md#update-msb) said that an update of msb with existing data was not tested, and told the reader to copy the data of the volumes first. A copy of a large volume is not possible on a full disk.

The question: what occurs to the volumes, to the work folder and to the builder when the user updates msb from 0.8.5 to 0.8.7, and when the user goes back?

## Limits

- One Mac, one run of the final script.
- `HOME`, `MSB_HOME` and `XDG_RUNTIME_DIR` were in a temporary folder. The real `~/.microsandbox` was not used.
- msb 0.8.5 to 0.8.7, then 0.8.7 to 0.8.5. Other versions are not tested.
- The volumes were small (markers of 1 MiB, a `disk` volume of 512 MiB). A large volume is not tested.
- The CLI came from commit `8b2da7d`, with the Go SDK 0.8.5 of msb.
- This test is not a full verification of la boiste on msb 0.8.7. It ran `check`, `start`, `ssh`, `stop` and `rebuild` on one environment.
- An update while an environment or the builder runs is not tested.

## How to run it again

You need macOS on Apple Silicon, `go`, `gh` (signed in), `curl` and network access. Run the steps of [run.sh](run.sh) in this order, with one new folder for all of them:

```sh
E=$(mktemp -d /private/tmp/x13.XXXXXX)
for s in setup install085 phaseA control phaseB cached phaseC cached cleanup; do
    sh run.sh "$E" "$s"
done
rm -rf "$E"
```

Do not use `la-boiste remove` in the folder of the experiment: see [Findings](RESULT.md#findings-for-the-product).

The tests are in [DESIGN.md](DESIGN.md). The logs are in [results/](results/).

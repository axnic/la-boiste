# POC - Design of the msb update test

## Environment

The [quickstart example](https://github.com/axnic/la-boiste/blob/30ab79bfba207c4a177b3f26397abd6ece10f0ab/examples/quickstart/Boistefile.cue), with one more volume `data` (`disk`, 512 MiB). The [script](run.sh) makes this file.

## Isolation

Each command runs with `env -i`, with `HOME`, `MSB_HOME` and `XDG_RUNTIME_DIR` in the folder of the experiment. The msb binaries of this folder are first in the `PATH`. The script stops if `command -v msb` is not the binary of the experiment.

`HOME` is redirected because the install script of msb also makes links in `$HOME/.local/bin`.

The release assets are verified with `gh release verify-asset` in the step `setup`. The install script downloads the archive again and compares its SHA-256 with `checksums.sha256`. The SHA-256 of each installed `msb` is in the logs, to compare with the verified archive.

## Markers

Four files of 1 MiB of random data. Their SHA-256 is read after each step.

| File | Where it is |
|---|---|
| `/home/agent/work/marker` | `dir` volume `work`, the work folder of the clones |
| `/home/agent/.claude/marker` | `dir` volume `claude` |
| `/home/agent/data/marker` | `disk` volume `data` |
| `/home/agent/rootfs-marker` | root disk of the sandbox |

Builder: a file `/root/marker-A` in `lb-builder` shows if the builder disk is the same. The number of `(cached)` steps in `build-sandbox.log` shows if BuildKit used its layer cache.

## Tests

| Step | msb | Actions | Question |
|---|---|---|---|
| `phaseA` | 0.8.5 | `check`, `plan`, `start`, write the markers, `rebuild` with the builder running | Baseline: data and cache |
| `control` | 0.8.5 | `stop`, `msb stop lb-builder`, `start`, `rebuild` | What does the stop of the builder do, with no update? |
| `phaseB` | 0.8.7 | The steps of [Update msb](https://github.com/axnic/la-boiste/blob/30ab79bfba207c4a177b3f26397abd6ece10f0ab/docs/cli/how-to-install.md#update-msb), then `check`, `start`, markers, `rebuild` | Does the update keep the data and the builder? |
| `cached` | 0.8.7 | `rebuild` with the builder running | Does the new builder use its cache? |
| `phaseC` | 0.8.5 | The same steps as `phaseB`, back to 0.8.5 | Does the return to 0.8.5 work? |
| `cached` | 0.8.5 | `rebuild` with the builder running | Does the builder use its cache? |

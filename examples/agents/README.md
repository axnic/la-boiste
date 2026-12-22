# Agents

Five harnesses in one sandbox: `claude`, `codex`, `gemini`, `copilot` and `opencode`. Each harness keeps its sign-in and its history in its own volume.

## What it shows

- One helper of `la-boiste.dev/boiste` for each harness. Each helper is a function: it takes its volume in `#volume`, and the sandbox embeds its `out`. The outputs merge, so one sandbox can embed several helpers.
- `#OpenCode` takes two volumes: one for the data, one for the settings.
- One `boiste.outbounds` entry for the provider of each harness, joined with `list.Concat`.

## Run

```sh
la-boiste check
la-boiste start
la-boiste ssh
```

Sign in to each harness in the sandbox. Stop with `la-boiste stop`, run `la-boiste rebuild`, then start again: each harness is still signed in.

Stop with `la-boiste stop`, then `la-boiste remove`.

## Not tested

- This example passes `la-boiste check` only. It did not start on a MicroVM.
- The paths and the hosts of the helpers come from the documentation of each harness. They are not tested in a sandbox.

# Agents

Five harnesses in one sandbox: `claude`, `codex`, `gemini`, `copilot` and `opencode`. Each harness keeps its sign-in and its history in its own volume.

## What it shows

- One product of `la-boiste.dev/boiste/agentic` for each harness, for example `agentic.claude`. The function `#use` of the product takes its volume in `#state`, and the sandbox embeds its `out`. The `out` installs the harness in the managed image and mounts the volume. The outputs merge, so one sandbox can embed several products. The file does not write `harness`.
- `agentic.opencode.#use` takes two volumes: one for the data, one for the settings.
- The `outbounds` of each product, joined with `&`.
- A closed build list: `boiste.mise.base` and `boiste.mise.npm`. All five harnesses install from npm.

## Run

```sh
la-boiste check
la-boiste start
la-boiste ssh
```

Sign in to each harness in the sandbox. Stop with `la-boiste stop`, run `la-boiste rebuild`, then start again: each harness is still signed in.

Stop with `la-boiste stop`, then `la-boiste remove`.

## Limits

The paths and the hosts of the helpers come from the documentation of each harness.

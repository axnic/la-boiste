# Agents

Five harnesses in one sandbox: `claude`, `codex`, `gemini`, `copilot` and `opencode`. Each harness keeps its sign-in and its history in its own volume.

## What it shows

- One product of `la-boiste.dev/boiste/agentic` for each harness, for example `agentic.claude`. The product takes its volume in `#state`, and its `#use` joins the sandbox with `&`: it mounts the volume, opens the hosts of the harness, and adds the harness to the managed image (`mise.#Sandbox`). The `#use` values merge, so one sandbox can join several products. The file does not write `harness`.
- `agentic.opencode` takes two volumes: one for the data, one for the settings.
- The hosts of each harness are open by the `#use` of its product. A rule that is set to `false` closes one.
- A closed build list, set by the library `mise` (the base image and npm). All five harnesses install from npm.

## Run

```sh
la-boiste check
la-boiste start
la-boiste ssh
```

Sign in to each harness in the sandbox. Stop with `la-boiste stop`, run `la-boiste rebuild`, then start again: each harness is still signed in.

Stop with `la-boiste stop`, then `la-boiste remove`.

## Limits

The paths and the hosts of the products come from the documentation of each harness.

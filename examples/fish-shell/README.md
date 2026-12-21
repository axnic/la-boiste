# Fish shell

The login shell of the agent is `fish`, with an alias and a `mise` tool.

## What it shows

- `shell: "fish"` (`"zsh"` is the default, `"bash"` is also valid).
- `aliases` and `tools` of the managed image, active in an interactive shell of that shell.
- The difference between `la-boiste ssh` and `la-boiste ssh -- cmd`.

## Run

```sh
la-boiste check
la-boiste start
la-boiste ssh                       # an interactive fish, as a login shell
la-boiste ssh -- "fish -ic 'echo \$SHELL; greet; jq --version'"
la-boiste ssh -- 'echo $SHELL; echo $0'
```

Stop with `la-boiste stop`, then `la-boiste remove`.

## What to check

- `la-boiste ssh -- "fish -ic '...'"` prints `/bin/fish`, then `hello-from-alias` (the alias `greet`), then `jq-1.8.2` (the tool `jq`, from `mise`).
- `la-boiste ssh` opens fish as a login shell: `status is-login` is true, and `greet` works.
- `la-boiste ssh -- cmd` runs `cmd` with `sh -c`, not with the login shell. `echo $0` prints `/bin/sh`, and `greet` fails with `greet: not found`, because an alias exists only in an interactive shell. Call the shell yourself: `fish -ic 'greet'`. Quote the whole command in one argument, or `sh` splits it.
- `$SHELL` is `/bin/fish` even in `sh -c`. It is the login shell of the user, not the shell that runs.
- Tools of `mise` are also on the `PATH` through the shims. `jq` works in `sh -c` too.

## Try bash

Change `shell` to `"bash"`. The same checks pass with `bash -ic 'greet; jq --version'` and `$SHELL` is `/bin/bash`. Bash in a non-interactive `-ic` over `ssh` prints `cannot set terminal process group`: it is harmless.

## Not tested

- `zsh`, the default shell.
- Dotfiles that replace the fish configuration (see [daily-driver](../daily-driver)).

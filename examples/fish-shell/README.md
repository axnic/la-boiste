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
la-boiste ssh -- fish -ic 'echo $SHELL; greet; jq --version'
la-boiste ssh -- sh -c 'echo $SHELL; echo $0; greet'
```

Stop with `la-boiste stop`, then `la-boiste remove`.

## What to check

- `la-boiste ssh -- fish -ic '...'` prints `/bin/fish`, then `hello-from-alias` (the alias `greet`), then `jq-1.8.2` (the tool `jq`, from `mise`).
- `la-boiste ssh` opens fish as a login shell: `status is-login` is true, and `greet` works.
- `la-boiste ssh -- cmd` runs `cmd` with `sh -c`, not with the login shell. In the second command, `echo $0` prints `sh`, and `greet` fails with `greet: not found`, because an alias exists only in an interactive shell. Call the shell yourself: `fish -ic 'greet'`. Each argument after `--` reaches the sandbox as one word, so the command line of `fish -ic` or `sh -c` is one argument.
- `$SHELL` is `/bin/fish` even in `sh -c`. It is the login shell of the user, not the shell that runs.
- The mise tools work in `sh -c` (see [Environment variables](../../docs/sandbox/reference.md#environment-variables)). Only the aliases and `SSH_AUTH_SOCK` need the login shell: `fish -ic 'greet'`.

## Try bash

Change `shell` to `"bash"`. The same checks pass with `bash -ic 'greet; jq --version'` and `$SHELL` is `/bin/bash`. Bash in a non-interactive `-ic` over `ssh` prints `cannot set terminal process group`: it is harmless.

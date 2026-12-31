# Dotfiles

Bring your tools, aliases and dotfiles from a git repository.

## Make the repository

At the root, put a `mise.toml` (or `config.toml`) in the [mise format](https://mise.jdx.dev), and the files that it
names:

```toml
[settings]
experimental = true

[tools]
jq = "1.7.1"

[shell_alias]
ll = "ls -la"

[dotfiles]
"~/.gitconfig" = { source = "git/config", mode = "copy" }
```

Push it to the branch `main` of a public HTTPS repository. Put no secret in it.

## Declare it

Add at the end of `Boistefile.cue`, with your repository:

```cue
sandbox: #mise: dotfiles: {repository: "https://github.com/me/dotfiles", ref: "main"}
```

The build opens the host of the repository by itself. With `dotfiles`, `#mise` cannot have `tools` or `aliases`: put them
in the repository. A tool that downloads from another host needs it in [`buildOutbound`](../configuration/mise.md).

## Build and check

```sh
la-boiste start
la-boiste ssh
```

In the sandbox:

```sh
jq --version
alias ll
```

They print `jq-1.7.1` and `ll='ls -la'`.

A new commit in the repository does not change `Boistefile.cue`, so `start` does not rebuild. Run:

```sh
la-boiste rebuild
```

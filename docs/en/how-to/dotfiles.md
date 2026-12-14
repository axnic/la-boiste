# Apply a dotfiles repository to the agent-sandbox

This page explains how to import a dotfiles repository into the home folder of the `agent` user.

A dotfile is a personal configuration file (`.zshrc`, `.gitconfig`, ...). The repository is imported when the image is built, and nothing is read at startup.

The repository can deploy files and install tools. It cannot install system packages: they need root rights, which the import does not have.

Related pages: [the agent-sandbox](../explanation/lieux/agent-sandbox.md), [the mise tasks](../reference/taches-mise.md), [update](mettre-a-jour.md).

These commands run on the host, in the *la-boiste* repository.

## Before you start

- The repository is in mise format: a git repository with a `mise.toml` at its root. Its `[dotfiles]` (files) and `[tools]` (tools) tables are applied. Its packages are not.
- For a private repository, use an SSH URL (`git@host:path`). The clone happens during the build, with the host SSH agent. This agent must be running, with the repository key loaded (`ssh-add -l`). No key enters the image.
- The repository host must be listed in `GIT_KNOWN_HOSTS` (`.env` file). Otherwise the build fails.
- An HTTPS URL only works if the repository is public.
- Use a repository that is your own or that you trust. Its templates can run commands, with the agent's rights.

## Register the repository

```sh
mise run dotfiles:set git@gitlab.example.com:moi/dotfiles.git
```

For a branch, a tag or a commit, add `?ref=<branch>` to the URL.

The task refuses a URL with a space or a quote. It writes `DOTFILES_REPO="..."` to `.env`, then rebuilds the `agent-sandbox` image.

## Apply

```sh
la-boiste up
```

`up` recreates the container with the new image.

During the build, `dotfiles-import.sh` clones the repository into `~/.local/share/la-boiste.dotfiles`, then applies its `[dotfiles]` and installs its `[tools]` as the `agent` user.

The repository tools are active for the agent: its `mise.toml` is copied to `~/.config/mise/conf.d/dotfiles.toml`, and the shims are recreated. The versions pinned by the *la-boiste* (`claude`, `node`, `fzf`, `kubectl`, ...) keep priority: in case of a conflict with the repository, the *la-boiste* version applies.

## Check

```sh
grep DOTFILES_REPO .env
```

In the agent-sandbox, look at a file from the repository. In `symlink` mode, `ls -l ~/<file>` points to `~/.local/share/la-boiste.dotfiles/`.

If the import fails, the build fails. The output of `docker compose build agent-sandbox` gives the cause. The previous image stays in place.

## Change repository

Run `mise run dotfiles:set <new URL>` again, then `la-boiste up`.

## Remove the repository

```sh
mise run dotfiles:unset
la-boiste up
```

`dotfiles:unset` removes the line from `.env` and rebuilds the image without the repository.

## Limits

- A file already present in the image home folder, and different from the one in the repository, makes the build fail. Fix the repository, then run `dotfiles:set` again.
- The image provides a minimal `~/.zshrc`. It is set aside during the import, then put back if the repository does not bring its own `~/.zshrc`.
- A repository without a `mise.toml` at the root cannot be imported.
- The whole `mise.toml` of the repository becomes the agent's configuration: not only its `[tools]` table. Its `[env]` and `[tasks]` are therefore active too.
- Packages (`[packages]`) are not applied.
- The import has a timeout of 600 seconds.

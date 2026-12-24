# Daily driver

A Node project that you work on every day.

The dotfiles of this example are a mise configuration repository, not a stow or chezmoi repository: see the `dotfiles` row of [Image](../../docs/sandbox/reference.md#image).

## What it shows

- Your tools (`mise`) and aliases, which come with your dotfiles from a Git repository. The example sets no `tools` and no `aliases`: with `dotfiles`, they are a schema error.
- System packages (`apk`): `openssh-keygen`, `jq` and `ripgrep`. The resources of the sandbox: 4 CPUs and 8G of memory.
- Two agent CLIs with `boiste.claude.#use` and `boiste.codex.#use`, each with its own volume. Give each harness its own volume: two harnesses on one volume write in one folder (see [Harnesses](../../docs/boiste-library.md#harnesses)).
- GitHub on port 443 only: clone and push over HTTPS.
- Signed commits with a key that stays on the Host. The public key and the Git identity are in the managed image block.

## Dotfiles

`dotfiles.repository` is a public Git repository. The image build fetches it: nothing is mounted from your machine. The repository brings the `mise` configuration: `config.toml` or `mise.toml` at its root, cloned into `~/.config/mise`. The image build applies the dotfiles with `mise dotfiles apply`. A dotfiles package that ships its own `home/.config/mise/config.toml` conflicts with the clone (rare). An `https` URL gets `.git` appended. The default `ref` is `main`: set `ref` for a repository whose branch is `master`. In this file, the tools go in `[tools]` and the aliases in `[shell_alias]`: see the [configuration of mise](https://mise.jdx.dev/configuration.html). `la-boiste plan` shows the URL and the `ref` of the dotfiles, not the tools: the image build reads them. Not verified: a build where `tools` or aliases come from the repository (see [Verification status](../../docs/verification.md#build-and-image)). See [the dotfiles tutorial](../../docs/sandbox/tutorial-import-dotfiles.md).

## Prepare

1. Create your dotfiles repository, or remove the `dotfiles` line.
2. In `Boistefile.cue`, set the repository URL, your name and your email. The CLI reads the public key of `git.sign` from `~/.ssh/lb_signing.pub` when it builds the image. Make a new key for it: `ssh-keygen -t ed25519 -f ~/.ssh/lb_signing`. The [rule for this key](../../docs/sandbox/how-to-sign-commits.md#push-the-commit) applies.
3. Add the private key to the SSH agent of the Host: `ssh-add ~/.ssh/lb_signing`.

## Run

```sh
la-boiste check
la-boiste plan
la-boiste start
la-boiste ssh
```

In the sandbox:

```sh
git clone https://github.com/me/my-project.git ~/work/my-project
cd ~/work/my-project
pnpm install
ssh-add -L   # shows only the declared key
```

After a change of the configuration, run `la-boiste start`: it rebuilds an image whose inputs changed, and it recreates a stale sandbox. A new commit in the dotfiles repository is not seen: run `la-boiste rebuild`.

`la-boiste ssh -- <cmd>` runs `sh -c`: no `SSH_AUTH_SOCK` and no alias. The mise shims are in `PATH`. Use `la-boiste ssh -- zsh -lic '<command line>'` for `SSH_AUTH_SOCK` and the aliases.

## Limits

- A private repository needs a token: see [How to work on one of your projects](../../docs/sandbox/how-to-work-on-a-project.md).
- A push over SSH to `github.com` works with the key of `git.sign`, but the example opens port 443 only, so it uses HTTPS (see [How to sign commits](../../docs/sandbox/how-to-sign-commits.md#push-the-commit)).

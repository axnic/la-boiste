# Daily driver

A Node project that you work on every day.

## What it shows

- Your tools (`mise`) and aliases, which come with your dotfiles from a Git repository. The example sets no `tools` and no `aliases`: with `dotfiles`, they are a schema error.
- System packages (`apk`) and variables.
- Two agent CLIs, each with its own volume.
- Signed commits with a key that stays on the Host. The public key and the Git identity are in the managed image block.

## Dotfiles

`dotfiles.repository` is a public Git repository. The image build fetches it: nothing is mounted from your machine. The repository brings the `mise` configuration: `config.toml` or `mise.toml` at its root, cloned into `~/.config/mise`. The image build applies the dotfiles with `mise dotfiles apply`. A dotfiles package that ships its own `home/.config/mise/config.toml` conflicts with the clone (rare). An `https` URL gets `.git` appended. The default `ref` is `main`: set `ref` for a repository whose branch is `master`. See [the dotfiles tutorial](../../docs/sandbox/tutorial-import-dotfiles.md).

## Prepare

1. Create your dotfiles repository, or remove the `dotfiles` line.
2. In `Boistefile.cue`, set the repository URL, your name and your email. The CLI reads your public key from `~/.ssh/id_ed25519.pub` for `git.sign` when it builds the image. Change the path if your key is in another file.
3. Add the private key to the SSH agent of the Host: `ssh-add ~/.ssh/id_ed25519`.

## Run

```sh
la-boiste check
la-boiste plan
la-boiste start
la-boiste ssh
```

In the sandbox:

```sh
git clone git@github.com:me/my-project.git ~/work/my-project
cd ~/work/my-project
pnpm install
ssh-add -L   # shows only the declared key
```

After a change of the configuration, run `la-boiste start`: it rebuilds an image whose inputs changed, and it recreates a stale sandbox. A new commit in the dotfiles repository is not seen: run `la-boiste rebuild`.

`la-boiste ssh -- <cmd>` runs `sh -c`: no `SSH_AUTH_SOCK`, no alias and no mise shims in `PATH`. Use `la-boiste ssh -- zsh -lic '<cmd>'` for them.

## Host keys

`knownHosts: "github.com": "auto"`: at the first `start`, the CLI reads the key, shows its fingerprint and records it in `Boistefile.lock`. Check the fingerprint and commit the file. It keeps builds reproducible, and a changed key is noticed. `stop` and `remove` never delete it. Delete it, or run `la-boiste lock --update`, to resolve the keys again.

## Not tested

- A clone and a push over SSH to a real forge. The network filter can block SSH.
- A sign-in of an agent CLI in the sandbox.
- A dotfiles URL with `ssh://` or `git@`.
- The example ran on a real MicroVM. The dotfiles path is proven only with a throwaway local repository, not with a real one.
- A tool that uses GitHub attestations needs `tuf-repo-cdn.sigstore.dev` in the build list.

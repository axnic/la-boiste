# Daily driver

A Node project that you work on every day.

## What it shows

- Tools (`mise`), system packages (`apk`), aliases and variables.
- Your dotfiles from a Git repository.
- Two agent CLIs, each with its own volume.
- Signed commits with a key that stays on the Host.

## Dotfiles

`dotfiles.repository` is a public Git repository. The image build fetches it: nothing is mounted from your machine. It needs a `mise.toml` file at its root. See [the dotfiles tutorial](../../docs/sandbox/tutorial-import-dotfiles.md).

## Prepare

1. Create your dotfiles repository, or remove the `dotfiles` line.
2. In `la-boiste.cue`, set the repository URL, your public key, your name and your email.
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

After a change of the image (tools, packages, dotfiles), run `la-boiste rebuild`.

## Host keys

`knownHosts: "github.com": "auto"`: at the first `start`, the CLI reads the key, shows its fingerprint and records it in `la-boiste.lock`. Check the fingerprint and commit the file. Only `la-boiste lock --update` changes it.

## Not tested

- A clone and a push over SSH to a real forge. The network filter can block SSH.
- A sign-in of an agent CLI in the sandbox.

# How to install la boiste

This guide gives the other ways to install la boiste: on Linux, with a full check of the release, with mise, or from the source. It also says how to remove la boiste. On a Mac, the short path is in [Install in the README](../../README.md#install), and [Your first sandbox with Claude Code](../getting-started.md) explains it step by step.

## Before you start

- Find your Host in [Compatibility](../../README.md#compatibility). Read [Requirements](../../README.md#requirements).
- Open a terminal. The commands below are for `zsh`, the default shell of macOS, unless the text names another shell.

## Install msb

1. Install msb 0.8.7 with the install script of msb. The script puts msb in `~/.microsandbox` and a link to `msb` in `~/.local/bin`. It does not change the `PATH`. With no `--version`, it installs the latest stable release, which can be a version that is not known to work.

   ```sh
   curl -fsSL https://install.microsandbox.dev | sh -s -- --version 0.8.7
   ```

2. On Linux, msb needs KVM. The other ways to install msb are in the [msb repository](https://github.com/superradcompany/microsandbox). Homebrew (`brew install superradcompany/tap/microsandbox`) installs the latest release of msb, which can be a version that is not known to work. `la-boiste` finds the runtime of a Homebrew install: you do not set `MSB_PATH`.

## Verify the msb install script

Use these steps in place of the `curl` command of step 1 to check the script before you run it. You need the [GitHub CLI](https://cli.github.com) (`gh`). msb 0.8.7 is an immutable GitHub release of `superradcompany/microsandbox` with signed release attestations. On 2026-12-26, its `install.sh` was byte-identical to `https://install.microsandbox.dev`.

```sh
cd "$(mktemp -d)"
gh release download v0.8.7 -R superradcompany/microsandbox -p install.sh
gh release verify-asset v0.8.7 install.sh -R superradcompany/microsandbox
```

The output of the last command includes `✓ Verification succeeded! install.sh is present in release v0.8.7`. Only then, run the script:

```sh
sh install.sh --version 0.8.7
```

The script checks the SHA-256 of the msb archive against `checksums.sha256` of the same release. It has no signature check of its own.

## Add `~/.local/bin` to the `PATH`

The install script of msb and the steps below put the programs in `~/.local/bin`. A new Mac does not have this folder in the `PATH`. Add it in the configuration file of your shell, then open a new terminal:

| Shell | Command |
|---|---|
| `zsh` (default on macOS) | `echo 'export PATH="$HOME/.local/bin:$PATH"' >> ~/.zprofile` |
| `bash` | `echo 'export PATH="$HOME/.local/bin:$PATH"' >> ~/.bashrc` |
| `fish` | `fish_add_path ~/.local/bin` |

Check: `msb --version` shows `0.8.7`.

## Install la-boiste from a release archive

1. Find the archive of your Host on the [releases page](https://github.com/axnic/la-boiste/releases). Its name is `la-boiste-<tag>-<os>-<arch>.tar.gz`. Use the latest release. It has the archives `darwin-arm64`, `linux-arm64` and `linux-amd64`. The Linux archives need glibc 2.28 or later. For the test status of Linux, see [Verification](../verification.md#platforms-and-resources).
2. Download the archive and `checksums.txt` with `curl`. Replace `<tag>`, `<os>` and `<arch>`:

   ```sh
   cd "$(mktemp -d)"
   curl -fsSLO https://github.com/axnic/la-boiste/releases/download/<tag>/la-boiste-<tag>-<os>-<arch>.tar.gz
   curl -fsSLO https://github.com/axnic/la-boiste/releases/download/<tag>/checksums.txt
   ```

3. Check the archive. The first check needs no other tool. It compares the archive with `checksums.txt`, and the output ends with `OK`:

   ```sh
   shasum -a 256 --ignore-missing -c checksums.txt
   ```

   This check does not prove who made `checksums.txt`. To prove it, also run the `cosign` and `gh` steps of [Verify a release](../../SECURITY.md#verify-a-release). They need [cosign](https://docs.sigstore.dev) and the [GitHub CLI](https://cli.github.com).

4. Extract the archive, and put the binary in `~/.local/bin`:

   ```sh
   tar -xzf la-boiste-<tag>-<os>-<arch>.tar.gz
   mkdir -p ~/.local/bin && mv la-boiste ~/.local/bin/
   ```

5. On macOS, the binary is signed ad hoc and it is not notarized by Apple. A web browser marks a downloaded file with the quarantine attribute, and macOS can then refuse to open `la-boiste`. `curl` and `gh release download` do not add this attribute. If you downloaded the archive with a web browser, run:

   ```sh
   xattr -d com.apple.quarantine ~/.local/bin/la-boiste
   ```

## Install la-boiste with mise

This uses the same release archives, with no web browser:

```sh
mise use -g github:axnic/la-boiste@<tag>
```

Replace `<tag>` with a release tag. msb must still match [Compatibility](../../README.md#compatibility).

The shell must activate mise. If `la-boiste` is not found, run `mise doctor`.

## Build la-boiste from the source

The build needs Go and a C compiler. See [Development environment](../../CONTRIBUTING.md#development-environment).

## Check the result

```sh
msb --version
la-boiste --version
git --version
```

Each command prints a version. On macOS, if `git --version` opens a window that asks to install the command line developer tools, accept it. You can also run `xcode-select --install`. If the shell says `command not found`, see [How to troubleshoot la boiste](troubleshooting.md#the-shell-says-la-boiste-command-not-found).

## Update msb

Do not use `msb update`: it has no version option, and it can install a version that is not tested. The tested versions are in [Compatibility](../../README.md#compatibility). Install an msb version only when the Compatibility table of your release of la boiste lists it as tested.

When a new CLI and a new msb are both out, this order applies: stop, msb, CLI, then `check`, `plan` and `rebuild`.

1. Run `la-boiste list`, then `la-boiste stop <name>` for each sandbox that runs. The CLI stops the builder at the end of each build (see [Builder](../sandbox/reference.md#builder)).
2. Install the version with the install script. Replace `<n>`. To check the script first, see [Verify the msb install script](#verify-the-msb-install-script), with this version:

   ```sh
   curl -fsSL https://install.microsandbox.dev | sh -s -- --version 0.8.<n>
   ```

3. Run `msb --version`.
4. To update the CLI too, install the new release as in [Install in the README](../../README.md#install).
5. In the folder of each sandbox, run `la-boiste check`. After an update of the CLI, then run `la-boiste plan` and `la-boiste rebuild` (see [Apply a change after an update of the CLI](how-to-change-a-sandbox.md#apply-a-change-after-an-update-of-the-cli)). If macOS asks for the keychain password, click **Always Allow** (see [troubleshooting](troubleshooting.md#macos-asks-for-the-keychain-password-at-each-start)).

An update from msb 0.8.5 to 0.8.7, and the return to 0.8.5, kept the data of the volumes and of the root disk of the sandbox (see [experiment 13](../experimentations/13-update-msb/README.md)). Large volumes and other version pairs are not tested. The tested version is in [Compatibility](../../README.md#compatibility).

## Remove la boiste

1. Remove each sandbox and the data of msb, as [Clean the Host fully](../sandbox/how-to-remove-a-sandbox.md#clean-the-host-fully) says.
2. Remove the binary: `rm ~/.local/bin/la-boiste`, or `mise unuse -g github:axnic/la-boiste` with mise.
3. Remove the state of la boiste: `rm -rf ~/.local/state/la-boiste`. The location on Linux is in [State directory](../daemon/reference.md#state-directory).

## Related

- [Update](../../README.md#update)
- [Compatibility](../../README.md#compatibility)
- [Your first sandbox with Claude Code](../getting-started.md)
- [Guide for an AI agent](../agent-guide.md): an agent that writes your Boistefile

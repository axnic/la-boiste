# Other installs

The short path, on macOS and Linux, is in [getting started](getting-started.md#install). For an error, see
[troubleshooting](day-2/troubleshooting.md).

## Linux

msb needs KVM: your user must be able to read and write `/dev/kvm`. See the
[Linux page of msb](https://docs.microsandbox.dev/troubleshooting/linux). The `linux-amd64` and `linux-arm64` archives
need glibc 2.28 or later.

```sh
ls -l /dev/kvm
```

## With mise

To stay on one version:

```sh
mise use -g github:axnic/la-boiste@<version>
```

The shell must [activate mise](https://mise.jdx.dev/getting-started.html#activate-mise).

## From an archive

Take the archive of your system and `checksums.txt` from the
[releases page](https://github.com/axnic/la-boiste/releases). The commands are in
[getting started](getting-started.md#install).

The checksum does not prove who made the files. To check that, [verify the release](../SECURITY.md#verify-a-release).
If a check fails, do not run the binary, and [report it](security/README.md#report).

## Path

The msb script and the archive install put programs in `~/.local/bin`. Add it to the `PATH`, then open a new terminal.

| Shell | Command |
|---|---|
| zsh | `echo 'export PATH="$HOME/.local/bin:$PATH"' >> ~/.zprofile` |
| bash | `echo 'export PATH="$HOME/.local/bin:$PATH"' >> ~/.bashrc` |
| fish | `fish_add_path ~/.local/bin` |

## From the source

You need Go and a C compiler. See [development environment](../CONTRIBUTING.md#development-environment).

# Update

## The CLI

```sh
mise upgrade github:axnic/la-boiste
```

Installed from an archive: [install](../getting-started.md#install) the new release the same way. Then update each sandbox.

> [!WARNING]
> `rebuild` keeps your volumes, for example `~/work`, and [nothing else](../architecture/lifecycle.md#what-is-kept).
> Copy or push the rest first.

In the folder of the sandbox:

```sh
la-boiste check && la-boiste plan && la-boiste rebuild
```

To go back, install the older release: `mise use -g github:axnic/la-boiste@<version>`.

## msb

Use the latest [msb](../architecture/README.md#msb). Only if a sandbox fails with it, install the latest tested version,
from the [compatibility page](../compatibility.md). `la-boiste doctor` shows your version.

> [!WARNING]
> This changes msb for all its sandboxes, also the ones that la boiste did not make. Stop them first.

```sh
la-boiste list
la-boiste stop my-project
curl -fsSL https://install.microsandbox.dev | sh
msb --version
```

For a given version, add `-s -- --version <version>` after `sh`. To update msb and the CLI together, stop the sandboxes,
update msb, then the CLI.

## The tools in the sandbox

A new version of la boiste or of a tool does not reach an image by itself. `start` builds only when the inputs of the
image change, such as your file. What you did not [pin](../configuration/mise.md) keeps its version.

| To update | Run |
|---|---|
| Everything, agent CLIs included | `la-boiste rebuild --no-cache` on the Host. |
| A new commit of your dotfiles branch | `la-boiste rebuild` on the Host. |
| The mise tools, until the next new MicroVM | `mise upgrade` in the sandbox. Their download hosts must be allowed. |

## Your configuration

There is no undo. Copy the file before you edit it.

```sh
cp Boistefile.cue Boistefile.cue.bak
```

To go back, copy it over `Boistefile.cue`, then run `la-boiste plan` and `la-boiste start`. A volume
that the old file does not declare stays on the Host, not mounted.

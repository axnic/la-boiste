# Getting started

> [!TIP]
> Let your agent do it. With Claude, the command is:
>
> ```sh
> curl -fsSL https://raw.githubusercontent.com/axnic/la-boiste/main/llms.txt | claude
> ```
>
> It installs la boiste and writes the file with you, asking before each step. You run `la-boiste start`.

## What it is

La boiste configures sandboxes for AI agents. You describe the sandbox in one file, `Boistefile.cue`: the agent, its
tools, its volumes and the hosts that it can reach. The agent runs in its own MicroVM and gets nothing else.
See [what it protects](security/README.md).

## Requirements

- macOS on Apple Silicon, or Linux with KVM (`/dev/kvm`). No sandbox was tested on Linux yet.
- More than 8 GB of memory, and about 12 GB of free disk space.
- `git` and `ssh`.
- A direct Internet connection, without an HTTP proxy.
- A Claude account that can use Claude Code.

## Install

1. Install msb, which runs the MicroVMs: follow the
   [microsandbox quickstart](https://docs.microsandbox.dev/getting-started/quickstart). If a sandbox fails
   with the latest version, use the [tested one](compatibility.md).

2. Install `la-boiste`, in one of two ways.

   **With [mise](https://mise.jdx.dev/getting-started.html) (recommended).** The same command works on macOS and Linux:

   ```sh
   mise use -g github:axnic/la-boiste
   ```

   **Without mise.** On Linux, set `TARGET` to `linux-amd64` or `linux-arm64`:

   ```sh
   TARGET=darwin-arm64
   URL=https://github.com/axnic/la-boiste/releases
   VERSION=$(curl -fsSL -o /dev/null -w '%{url_effective}' $URL/latest | sed 's#.*/##')
   cd "$(mktemp -d)"
   curl -fsSLO $URL/download/$VERSION/la-boiste-$VERSION-$TARGET.tar.gz
   curl -fsSLO $URL/download/$VERSION/checksums.txt
   grep "$TARGET.tar.gz$" checksums.txt > sum.txt
   (sha256sum -c sum.txt || shasum -a 256 -c sum.txt) &&
     tar -xzf la-boiste-$VERSION-$TARGET.tar.gz &&
     mkdir -p ~/.local/bin && mv la-boiste ~/.local/bin/ && cd
   ```

3. Run `la-boiste doctor`, and fix each `✗` line. If the shell does not find `la-boiste`,
   [activate mise](https://mise.jdx.dev/getting-started.html#activate-mise) or
   [add `~/.local/bin` to the `PATH`](other-installs.md#path).

## First Boistefile

```sh
la-boiste init ~/first-sandbox && cd ~/first-sandbox
```

```cue
package lb

import (
	"la-boiste.dev/boiste/mise"
	"la-boiste.dev/boiste/mise/agentic"
	"la-boiste.dev/boiste/mise/scm"
)

name: "first-sandbox"

// Only the volumes survive a rebuild.
volumes: {
	work:   {kind: "dir"} // your clones
	claude: {kind: "dir"} // sign-in and history of claude
}

// Each "#use" installs a product and opens its hosts. All the others are denied.
sandbox: mise.#Sandbox &
	(agentic.claude & {#state: volumes.claude}).#use &
	scm.github.#use & // HTTPS only
	{
		mounts: "/home/agent/work": volumes.work
	}
```

`init` writes this `Boistefile.cue` for you. Yours also has your Git author and a commented `allowOutbound` example.

## First session

```sh
la-boiste start
la-boiste ssh
```

`start` shows the changes: read them, then answer `y`. The first build takes a few minutes.
`ssh` opens a shell in the sandbox. Run `claude` in it.
Open the URL that `claude` shows in the browser of your computer, and paste the code back if the page gives one.

## Your code

The sandbox does not see the folders of your computer. In the sandbox, clone your project from GitHub:

```sh
cd ~/work
git clone https://github.com/<you>/<project>.git
cd <project>
claude
```

To get the work on your computer, let the agent push a branch, or use [Git over SSH](cli/README.md#access).

A rebuild keeps only `~/work` and the state of Claude. A private repository, or a push,
[needs a token](tutorials/private-repository.md).

## Stop and resume

Leave the sandbox with `exit`, then run:

```sh
la-boiste stop
```

Later, run `la-boiste start` in the same folder. It does not rebuild, and your files are still there.

## Next

- [Allow a domain](tutorials/allow-a-domain.md)
- [Change the configuration](configuration/README.md)
- [Connect Orca or VS Code](tutorials/connect-an-editor.md)
- [Know what is protected, and what is not](security/limits.md)
- [Fix a failure](day-2/troubleshooting.md)

# Building a sandbox with your own dotfiles

In this tutorial, we will put our own tools, aliases, tasks and dotfiles in the sandbox from a git repository. We will make a small dotfiles repository for `mise`, give it to the managed image, and see the result in the sandbox. Then we will change the repository and rebuild. It takes about 20 minutes.

Along the way, we will meet the managed image, the `plan` of the CLI and the rebuild.

## Before we start

- You completed [Your first sandbox with Claude Code](../getting-started.md). You have an environment that starts, with a managed image.
- You can push to a public git repository on GitHub over HTTPS. Step 2 adds the hosts of mise to the list of the build.
- You know the basics of git.

You do not need `mise` on the Host. `mise` runs only inside the image build.

## Step 1: make the dotfiles repository

Create a new empty repository on GitHub, for example `my-dotfiles`. Clone it on the Host.

At the root of the repository, create the file `mise.toml` with this content. This file uses the format of `mise`, not a format of la boiste:

```toml
[settings]
experimental = true

[tools]
jq = "1.7.1"
ripgrep = "14.1.1"

[env]
EDITOR = "vi"

[shell_alias]
ll = "ls -la"

[bootstrap.packages]
"apk:file" = "latest"

[dotfiles]
"~/.gitconfig" = { source = "git/config", mode = "copy" }

[tasks.hello]
run = "echo hello-from-repo"
```

Create the file `git/config` with your git name:

```ini
[user]
	name = Your Name
```

Commit the two files and push them to the branch `main`.

Notice that the file `mise.toml` is at the root of the repository. The managed image reads the `mise` configuration at the root only: `config.toml` or `mise.toml`. The repository is cloned into `~/.config/mise`, so it brings the whole `mise` configuration. For this reason, `dotfiles` cannot go with `tools` or `aliases` in the same managed image: `check` gives a schema error. Put the tools and the aliases in the repository. `harness`, `shell`, `packages`, `containerEngine`, `knownHosts` and `git` stay usable.

## Step 2: give the repository to the managed image

In `Boistefile.cue`, give the URL of your repository to the managed image, in the input `dotfiles` of `#mise`. Keep the branch `main`. The file of [Your first sandbox with Claude Code](../getting-started.md#step-2-write-the-configuration) has a `#mise` block in the sandbox: add `dotfiles` in it.

```cue
#mise: dotfiles: {repository: "https://github.com/<you>/my-dotfiles", ref: "main"}
```

The repository has `[tools]`. `mise.#Sandbox` adds the build hosts of mise when `dotfiles` is set, so the build network needs no change. Replace `<you>` with your GitHub account. The other inputs of the managed image stay as they are. Remove `tools` and `aliases` if you set them: with `dotfiles`, they are an error.

Notes. The default `ref` is `main`: a repository whose branch is `master` fails until you set `ref`. An `https` URL gets `.git` appended. The image build runs `mise dotfiles apply`. A dotfiles package that ships its own `home/.config/mise/config.toml` conflicts with the clone of the repository in `~/.config/mise`. This is rare. Not known: a build where `tools` or aliases come from the repository (see [Verification status](../verification.md#build-and-image)).

Now run:

```text
la-boiste plan
```

The plan shows a new `hash` of the image: the Dockerfile changed, so the image is stale. It does not show the repository: the library `mise` writes the repository in the Dockerfile, and the plan shows the hash only. The plan lists the hosts of the build in `build_allow_outbound`.

## Step 3: build and start

Run:

```text
la-boiste rebuild
```

The CLI builds a new image with your repository, then creates a new sandbox. The build takes one or two minutes, because the tools come from the network.

## Step 4: look at the result

Open a shell in the sandbox:

```text
la-boiste ssh
```

Notice that the prompt shows the user `agent`. Now check each item of the repository:

```text
jq --version
alias ll
echo $EDITOR
cat ~/.gitconfig
which file
mise run hello
```

The output should look like this:

```text
jq-1.7.1
ll='ls -la'
vi
[user]
	name = Your Name
/usr/bin/file
[hello] $ echo hello-from-repo
hello-from-repo
```

Each result comes from one section of your `mise.toml`. The tool, the alias, the variable, the dotfile, the system package and the task are all there.

Close the shell with `exit`.

## Step 5: change the repository and rebuild

In the repository on the Host, add one more alias to the `[shell_alias]` section:

```toml
gs = "git status"
```

Commit and push the change. A new commit on the branch does not change `Boistefile.cue`, so `la-boiste status` does not report a stale image, and `la-boiste start` does not rebuild. Force the rebuild yourself:

```text
la-boiste rebuild
```

This build is faster. The steps before the repository come from the cache. Only the steps from the repository to the end run again.

Open a shell with `la-boiste ssh` and run `alias gs`. The output is `gs='git status'`.

## Step 6: change one value for this environment only

Sometimes one environment needs a different value than the repository. In `Boistefile.cue`, give the variable `EDITOR` the value `nano` in the `env` of the sandbox:

```cue
sandbox: env: EDITOR: "nano"
```

Run `la-boiste start`. It creates a new sandbox, because the variables of the sandbox changed, and it does not rebuild the image. Then run `la-boiste ssh`, then:

```text
echo $EDITOR
jq --version
```

The output is `nano`, then `jq-1.7.1`. The override wins over the repository. The values that you did not override stay.

## What we built

We have a sandbox that takes our tools, aliases, variables and dotfiles from one git repository. We changed the repository and saw the change after a rebuild. We also changed one value for one environment, and the other values stayed.

The same repository can feed all our environments.

## Next steps

- [How to change an environment](../cli/how-to-change-an-environment.md): the rebuild and what it keeps.
- [Building your own sandbox image](tutorial-custom-image.md): when the managed image is not enough.
- [About the configuration](../configuration.md): all the parts of an environment.
- The `mise` documentation at <https://mise.jdx.dev> for the format of `mise.toml`.

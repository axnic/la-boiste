---
titre: Building a sandbox with your own dotfiles
statut: draft
date: 2026-12-20
auteur: Alexandre
---

# Building a sandbox with your own dotfiles

In this tutorial, we will put our own tools, aliases, tasks and dotfiles in the sandbox from a git repository. We will make a small dotfiles repository for `mise`, give it to the managed image, and see the result in the sandbox. Then we will change the repository and rebuild. It takes about 20 minutes.

Along the way, we will meet the managed image, the `plan` of the CLI and the rebuild.

## Before we start

- You completed [Your first sandbox with Claude Code](../getting-started.md). You have an environment that starts, with a managed image.
- You can push to a public git repository on GitHub over HTTPS. The build can reach GitHub with no change.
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

Notice that the file `mise.toml` is at the root of the repository. The managed image reads the `mise` configuration at the root only.

## Step 2: give the repository to the managed image

In the configuration of the environment, declare the URL of your repository as the dotfiles source of the managed image. Keep the branch `main`.

Now run:

```text
la-boiste plan
```

The plan shows the repository and its branch. It also shows the steps of the image build. Notice the step that fetches your repository.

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

Commit and push the change. Then run:

```text
la-boiste rebuild
```

This build is faster. The steps before the repository come from the cache. Only the steps from the repository to the end run again.

Open a shell with `la-boiste ssh` and run `alias gs`. The output is `gs='git status'`.

## Step 6: change one value for this environment only

Sometimes one environment needs a different value than the repository. In the configuration of the environment, declare an override of the variable `EDITOR` with the value `nano`.

Run `la-boiste rebuild`, then `la-boiste ssh`, then:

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
- The `mise` documentation at https://mise.jdx.dev for the format of `mise.toml`.

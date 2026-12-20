---
titre: Building your own sandbox image
statut: draft
date: 2026-12-20
auteur: Alexandre
---

# Building your own sandbox image

In this tutorial, we will build a sandbox from our own Dockerfile and not from the managed image. The image will have the user `agent`, Claude Code, and `git` with `openssh-keygen` installed. To sign commits later, see [How to sign commits from the sandbox](how-to-sign-commits.md). Along the way, we will meet the parts of an image that la boiste expects. They are the agent user, the trust of the CAs, the harness, the order of the layers and the two networks. It takes about 30 minutes.

## Before we start

- You completed [Your first sandbox with Claude Code](../getting-started.md).
- You know how to write a Dockerfile.
- The Host is a Mac with Apple Silicon. The image must be for `arm64`.

You do not need Docker on the Host. The CLI builds the image in a builder MicroVM.

## Step 1: make the build folder

Create an empty folder for the image, for example `~/my-image`. Create a file `Dockerfile` in it, with this first line:

```dockerfile
FROM cgr.dev/chainguard/wolfi-base:latest
```

We use Wolfi, the base of the managed image. Its package manager is `apk`.

## Step 2: add the base packages

Add this line:

```dockerfile
RUN apk add --no-cache git bash libstdc++ zsh openssh-client openssh-keygen curl
```

Each package has a reason:

- `git` for the repositories.
- `bash` because `npm` needs it, and `libstdc++` because `node` needs it.
- `openssh-client` and `openssh-keygen` because git calls `ssh-keygen` to sign commits.
- `curl` for the check of Step 8.

## Step 3: add the agent user

Add this line:

```dockerfile
RUN adduser -D -s /bin/zsh agent
```

La boiste expects a user with the name `agent`:

- The SSH connection opens a session as `agent`.
- At a stop, the Daemon stops all the processes of the user `agent`, with the uid 1000.
- The CLI gives the volumes under `/home/agent` to `agent`.

The first user that `adduser` creates gets the uid 1000. Do not create another user before `agent`.

## Step 4: add the harness last

Add these lines at the end:

```dockerfile
RUN apk add --no-cache nodejs-24 npm && \
    npm install -g --no-fund --no-audit --allow-scripts=@anthropic-ai/claude-code @anthropic-ai/claude-code
ENV NPM_CONFIG_UPDATE_NOTIFIER=false DISABLE_AUTOUPDATER=1
```

Notice three points:

- The harness is the last large layer. The builder copies the full parent layer for each step. A large layer at the start makes every later step slow and fills the disk of the builder.
- `--allow-scripts` names the Claude Code package only. Claude Code gets its native binary in an install script. The scripts of the other packages stay blocked.
- The auto-update is off. The image does not change after the build. To get a new version, rebuild the image.

Keep the last user of the image as `root`. Do not add a `USER` line at the end.

## Step 5: declare the image and its build network

In the configuration of the environment, declare the folder `~/my-image` as the image of the environment, with its Dockerfile. This replaces the managed image.

The builder MicroVM has its own network. It reaches only a base list of domains: the Wolfi packages, GitHub and a few release servers. The npm registry is not in this list. In the configuration of the environment, declare these two domains in the build network:

- `registry.npmjs.org`, for `npm install`.
- `storage.googleapis.com`, for the native binary of Claude Code.

Run:

```text
la-boiste plan
```

The plan shows the Dockerfile as the image source, and the two build domains.

## Step 6: allow one domain for the sandbox

The sandbox network is not the build network. The sandbox denies every domain that you do not declare. In the configuration of the environment, declare the domain `example.com` in the egress allow list.

We will use this domain in the last check.

## Step 7: build and start

Run:

```text
la-boiste rebuild
```

The CLI builds the image in the builder MicroVM, then creates a new sandbox. The first build takes a few minutes, because Claude Code is large.

## Step 8: check the sandbox

Open a shell:

```text
la-boiste ssh
```

Run these commands:

```text
id
claude --version
which ssh-keygen
curl -sS -o /dev/null -w '%{http_code}\n' https://example.com/
```

Check the output:

- `id` shows `uid=1000(agent)`.
- `claude --version` shows a version line with `Claude Code`.
- `which ssh-keygen` shows a path.
- `curl` shows `200`.

The `curl` check shows that the image trusts the CA of msb. msb reads the HTTPS traffic to check the domain names. For this, it puts its own CA in the sandbox at the start. The image must keep the system CA store of the base image. The reasons are in [About the network of a sandbox](network.md).

If `curl` fails with a certificate error, the image has no usable system CA store. Use a base image that has one.

## What we built

We have a sandbox from our own Dockerfile. It has the user `agent`, Claude Code with no auto-update, and `git` with `openssh-keygen`. It trusts the CA that msb puts in it, and it reaches the one domain that we declared. We did not sign a commit in this tutorial. The signing steps are in [How to sign commits from the sandbox](how-to-sign-commits.md).

## Next steps

- [How to sign commits from the sandbox](how-to-sign-commits.md)
- [Sandbox reference](reference.md): users, rights and storage
- [Building a sandbox with your own dotfiles](tutorial-import-dotfiles.md): the managed image with your tools

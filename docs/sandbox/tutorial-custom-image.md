# Building your own sandbox image

In this tutorial, we will build a sandbox from our own Dockerfile and not from the managed image. The image will have the user `agent`, Claude Code, and `git` with `openssh-keygen` installed. To sign commits later, see [How to sign commits from the sandbox](how-to-sign-commits.md). Along the way, we will meet the parts of an image that la boiste expects. They are the agent user, the trust of the CAs, the harness, the order of the layers and the two networks. It takes about 30 minutes.

## Before we start

- You completed [Your first sandbox with Claude Code](../getting-started.md).
- You know how to write a Dockerfile.
- The image must be for the architecture of the guest, which is the architecture of the Host (`arm64` or `amd64`). See [Sandbox reference](reference.md#image).

You do not need Docker on the Host. The CLI builds the image in a builder MicroVM.

## Step 1: make the build folder

Go to the folder of the environment, where `Boistefile.cue` is. Create an empty folder `image` in it. Create a file `Dockerfile` in `image`, with this first line:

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

The first user that `adduser` creates gets the uid 1000. Do not create another user before `agent`. For a Debian or `node` image, which has a user with the uid 1000 already, see [From a Debian or `node` image](../../examples/custom-dockerfile/README.md#from-a-debian-or-node-image) (not known: no build ran).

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

In `Boistefile.cue`, replace the `image` of the sandbox with the Dockerfile of the folder `image`. Remove `mise.#Sandbox &` from the sandbox: it sets `image` too, and the two values conflict. Add `#install: false` to the product, `(agentic.claude & {#state: volumes.claude, #install: false}).#use`: the Dockerfile installs Claude Code, and the product keeps its mount, its variable and its hosts. Relative paths start at the folder of `Boistefile.cue`:

```cue
sandbox: image: {
	from: dockerfile: {
		path:    "./image/Dockerfile"
		context: "./image"
	}

	// This set closes the build network. It is the whole set.
	build: allowOutbound: {
		"cgr.dev":                    true // base image
		"apk.cgr.dev":                true // apk
		"9236a389bd48b984df91adc1bc924620.r2.cloudflarestorage.com": true // layers and apk files
		"registry.npmjs.org":         true // npm install and the native binary of Claude Code
	}
}
```

The builder MicroVM has its own network. With no `build.allowOutbound`, the build reaches the whole public Internet. With a set, the set is the whole set: la boiste adds only the two Alpine mirrors that the builder needs to start. So the set must hold the domains of the base image and of `apk`, not only the npm domains. The R2 host is the host of Chainguard only: do not replace it with `*.r2.cloudflarestorage.com`, because any R2 account matches that rule. If the build fails on a name, add the name to the set. A Dockerfile that starts with `# syntax=docker/dockerfile:1` needs `registry-1.docker.io` and `auth.docker.io`. The pull of a base image follows the build list, and Docker Hub also needs `production.cloudfront.docker.com`. Packages go into the `apk` line of the image. An `npm` install under a closed list needs `NODE_EXTRA_CA_CERTS`: the builder sets it (see [Builder](reference.md#builder)). A tool that checks GitHub attestations needs `tuf-repo-cdn.sigstore.dev`.

Run:

```text
la-boiste plan
```

The plan shows the Dockerfile as the image source, and the build domains.

## Step 6: allow one domain for the sandbox

The sandbox network is not the build network. The sandbox denies every domain that you do not declare. In `Boistefile.cue`, add the domain `example.com` to `sandbox.allowOutbound`:

```cue
sandbox: allowOutbound: {"example.com": true}
```

If the set already holds other rules, add `"example.com": true` to it.

We will use this domain in the last check.

## Step 7: build and start

Run:

```text
la-boiste rebuild
```

The CLI builds the image in the builder MicroVM, then creates a new sandbox. The first build takes a few minutes, because Claude Code is large. Later, when you change the Dockerfile, `status` reports a stale image, and `la-boiste start` rebuilds it. `la-boiste rebuild` forces the rebuild.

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

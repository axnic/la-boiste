# Custom Dockerfile

A Node.js monorepo (pnpm) with its own image: the Dockerfile of a dev container.

## What it shows

- `from: dockerfile` with `path`, `context`, `target` and `args`.
- A closed build network, separate from the sandbox network.
- The reuse of a Dockerfile: it needs a user `agent` (uid 1000), a system CA store, the agent CLI (here Claude Code, because the file sets `#install: false`) and `root` as the last user.

## Files

| File | Use |
|---|---|
| `Boistefile.cue` | The environment |
| `image/Dockerfile` | The image, stage `dev` |
| `image/.dockerignore` | Keeps the context small |

## Run

```sh
la-boiste check
la-boiste plan
la-boiste start
la-boiste ssh
```

In the sandbox, clone your repository over HTTPS, then run `pnpm install`. If `pnpm` fails with a certificate error, run `export NODE_EXTRA_CA_CERTS=/.msb/tls/ca.pem` first (see [Environment variables](../../docs/sandbox/reference.md#environment-variables)). For a private repository, add a token as in [How to work on one of your projects](../../docs/sandbox/how-to-work-on-a-project.md).

With a Dockerfile image, `#mise: git` has no effect, so the commits have no identity. In the sandbox, run `git config --global user.name` and `git config --global user.email`. A token is a `secrets` entry, as in this block:

```cue
sandbox: secrets: GH_TOKEN: {from: file: "~/.config/la-boiste/github-token", sendTo: "github.com": true}
```

After a change of the Dockerfile, run `la-boiste rebuild`.

## From a Debian or `node` image

The Dockerfile of the example starts from Wolfi. If your dev container starts from a Debian or `node` image, `adduser -D -s /bin/zsh agent` is not the Debian syntax, and `node:22-bookworm` has a user `node` with the uid 1000 already (from the documentation of the image, not from a build). Add a separate stage, so that the dev container does not change:

```dockerfile
FROM node:22-bookworm AS devcontainer
# ... your dev container, unchanged

FROM devcontainer AS agent
USER root
ENV CLAUDE_CONFIG_DIR=/home/agent/.claude NPM_CONFIG_UPDATE_NOTIFIER=false DISABLE_AUTOUPDATER=1
RUN apt-get update && apt-get install -y --no-install-recommends git bash zsh openssh-client curl ca-certificates \
 && rm -rf /var/lib/apt/lists/* \
 && groupmod -n agent node \
 && usermod -l agent -d /home/agent -m -s /bin/zsh node \
 && npm install -g --no-fund --no-audit --allow-scripts=@anthropic-ai/claude-code @anthropic-ai/claude-code
```

`USER root` is needed because a dev container often ends with `USER node`. The paths in `/home/node` become `/home/agent`. Then set `target: "agent"`. The build list needs the host of `apt` (`deb.debian.org`), the hosts of the registry of the base image (for Docker Hub: `registry-1.docker.io`, `auth.docker.io` and `production.cloudfront.docker.com`) and `registry.npmjs.org`. Not known: no build ran with this stage. For the steps, see [Building your own sandbox image](../../docs/sandbox/tutorial-custom-image.md).

## Variants

- `from: dockerfile: {inline: "FROM ...", context: "./image"}` puts the Dockerfile in the configuration.
- `from: "ghcr.io/me/agent:1"` uses an image that already exists, with no build. Remove `build`. The same rules apply to the image.
- A build secret (`image: build: secrets`) exists in one build step and is not in the image: see [Sandbox reference](../../docs/sandbox/reference.md#builder).

## Build list for Docker Hub

The pull of the base image follows the build allow list. For Docker Hub, the list needs `registry-1.docker.io`, `auth.docker.io` and `production.cloudfront.docker.com`. A Dockerfile that starts with `# syntax=` needs `registry-1.docker.io` and `auth.docker.io` in the build list.

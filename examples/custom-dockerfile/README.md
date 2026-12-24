# Custom Dockerfile

A Node.js monorepo (pnpm) with its own image: the Dockerfile of a dev container.

## What it shows

- `from: dockerfile` with `path`, `context`, `target` and `args`.
- A closed build network, separate from the sandbox network.
- The reuse of a Dockerfile: it needs a user `agent` (uid 1000), a system CA store and `root` as the last user.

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

In the sandbox, clone your repository over HTTPS, then run `pnpm install`. For a private repository, add a token as in [How to work on one of your projects](../../docs/sandbox/how-to-work-on-a-project.md).

After a change of the Dockerfile, run `la-boiste rebuild`.

## Variants

- `from: dockerfile: {inline: "FROM ...", context: "./image"}` puts the Dockerfile in the configuration.
- `from: "ghcr.io/me/agent:1"` uses an image that already exists, with no build. Remove `build`. The same rules apply to the image.
- A build secret (`image: build: secrets`) exists in one build step and is not in the image: see [Sandbox reference](../../docs/sandbox/reference.md#builder).

## Build list for Docker Hub

The pull of the base image follows the build allow list. For Docker Hub, the list needs `registry-1.docker.io`, `auth.docker.io` and `production.cloudfront.docker.com`. A Dockerfile that starts with `# syntax=` needs `registry-1.docker.io` and `auth.docker.io` in the build list.

# Custom Dockerfile

A Python API with its own image.

## What it shows

- `from: dockerfile` with `path`, `context`, `target` and `args`.
- A closed build network, separate from the sandbox network.
- A build secret. It exists in one build step and is not in the image.

## Files

| File | Use |
|---|---|
| `Boistefile.cue` | The environment |
| `image/Dockerfile` | The image, stage `dev` |
| `image/requirements.txt` | Python dependencies of the image |
| `image/.dockerignore` | Keeps the context small |

## Run

```sh
export PIP_INDEX_URL="https://user:token@pypi.example.com/simple"   # optional
la-boiste check
la-boiste plan
la-boiste start
la-boiste ssh
```

With no private index, remove `pypi.example.com` and the `secrets` line.

After a change of the Dockerfile, run `la-boiste rebuild`.

## Variants

- `from: dockerfile: {inline: "FROM ...", context: "./image"}` puts the Dockerfile in the configuration.
- `from: "ghcr.io/me/agent:1"` uses an image that already exists, with no build. Remove `build`. The same rules apply to the image.

## Build list for Docker Hub

The pull of the base image follows the build allow list. For Docker Hub, the list needs `registry-1.docker.io`, `auth.docker.io` and `production.cloudfront.docker.com`. A Dockerfile that starts with `# syntax=` needs `registry-1.docker.io` and `auth.docker.io` in the build list.

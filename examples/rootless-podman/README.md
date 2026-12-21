# Rootless Podman

A managed image with Podman as the container engine, run by the `agent` user and not by root.

## What it shows

- `containerEngine: podman: rootless: true` (the default for Podman).
- A `disk` volume for the image storage of Podman.
- Pulls through the registry proxy, from Docker Hub and from another public registry.
- A push to a registry that is not declared in `toolset.registries` fails.

## Run

```sh
la-boiste check
la-boiste start
la-boiste ssh
```

In the sandbox:

```sh
podman info | grep rootless       # rootless: true
podman run --rm alpine echo hello-from-podman
podman tag alpine docker.io/nobody/nothing:1
podman push docker.io/nobody/nothing:1    # fails
```

`./acceptance.sh` does all of this on a real MicroVM and removes the sandbox and the volume at the end. Run `mise run build` first.

## What to check

- `podman info` prints `rootless: true`, and `id -un` prints `agent`.
- The pull works with no `podman login` and no proxy setting: the registry proxy is the HTTPS proxy of Podman.
- `quay.io/libpod/alpine:latest` also pulls. The proxy is open to every public registry on port 443. This is the default.
- The push exits with an error. Podman first checks whether the blob exists in the target repository, and that check already fails (HTTP 403 or 502). The `push refused: ... not configured` message of the proxy shows only for a client that goes on to upload, like Docker (see [host-engine](../host-engine)).
- A registry in plain HTTP (`127.0.0.1:5000`) does not work: Podman reaches the registries in HTTPS only.
- After `la-boiste stop` and `la-boiste start`, `podman info` still works. The runtime directory `/run/user/1000` is a tmpfs that `start` mounts again each time.

## Not tested

- A push that the proxy lets through: no registry with a credential was available. The declared-registry case with a push glob is tested in `host-engine` with Docker.
- `rootless: false` (root Podman with a socket and the `podman` group).
- A container that listens on a port, and container networking (`slirp4netns`).

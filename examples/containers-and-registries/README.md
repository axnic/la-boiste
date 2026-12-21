# Containers and registries

An app and a PostgreSQL database with Docker Compose, inside the sandbox.

## What it shows

- A container engine in the sandbox, with its storage on a `disk` volume.
- Registry credentials that stay on the Host.
- A push limited to the repositories in `push`.

Clone a project that has a `compose.yaml` file. The code is not mounted from your machine.

## Run

```sh
export DOCKERHUB_TOKEN="..."   # optional
# The fnox secret GHCR_TOKEN: a token with the packages scope only.
la-boiste start
la-boiste ssh
```

In the sandbox:

```sh
git clone https://github.com/me/shop ~/work/shop
cd ~/work/shop
docker compose up -d --build   # the build needs the package hosts in allowOutbound
docker compose logs
docker compose push app
```

All the agents share one engine. Give each worktree its own `COMPOSE_PROJECT_NAME`.

## Notes

- With no `DOCKERHUB_TOKEN`, the Daemon skips Docker Hub and writes a warning. Remove the block to pull with no account.
- The proxy serves every public registry, also the ones that are not listed. This is a choice of the product.
- A `docker compose build` that installs packages (for example `apk add`) fails under the default allow list. Add the package hosts to `allowOutbound`.
- Port 5000 on the loopback of the sandbox is the relay of the registry proxy. A `registry:2` on `localhost:5000` in the sandbox gets `407`. Use another port.
- A bad `DOCKERHUB_TOKEN` breaks every pull, public images included. "upstream registry did not answer" can hide a refusal of the registry.

## Not tested

The example ran on real MicroVMs (Compose with an app and PostgreSQL, a build, pulls through the proxy) with these substitutions:

- The push went to a `registry:2` with basic authentication in the sandbox, on port 5001. A push to `ghcr.io` reached the upstream registry and got `401` with a fake token.
- The push globs are not distinguishable in this run (unit tests cover them).
- No private registry with a trusted TLS certificate was possible on the Host.

Not tested: the CA of the network filter inside the containers of the sandbox, and a real `ghcr.io` push.

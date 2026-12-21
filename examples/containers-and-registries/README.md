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
docker compose up -d --build
docker compose logs
docker compose push app
```

All the agents share one engine. Give each worktree its own `COMPOSE_PROJECT_NAME`.

## Notes

- With no `DOCKERHUB_TOKEN`, the Daemon skips Docker Hub and writes a warning. Remove the block to pull with no account.
- The proxy serves every public registry, also the ones that are not listed. This is a choice of the product.

## Not tested

The CA of the network filter inside the containers of the sandbox.

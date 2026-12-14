# Update the *la-boiste*

This page explains how to recompile the binaries and rebuild the agent-sandbox.

Related pages: [the mise tasks](../reference/taches-mise.md), [the lifecycle](../explanation/cycle-de-vie.md), [reset and uninstall](remise-a-zero-et-desinstallation.md), [the SSH certificate](certificat-ssh.md).

These commands run on the host, in the repository.

## Before you start

- `go` is installed (by `mise install`).
- The network answers: the base images are downloaded again.
- The repository is up to date. `mise run upgrade` does not run `git pull`. Do it yourself.

## Update

```sh
mise run upgrade
```

What does this task do?

1. It runs `mise run build`: it recompiles `bin/la-boiste` and `bin/la-boiste-agent`.
2. It runs `bin/la-boiste up --upgrade`.

`up --upgrade` asks the supervisor to:

1. prepare the zot files;
2. write `buildkitd.toml`;
3. build the images with `docker compose build --pull` (`up` builds on every call; `--pull` only comes from `--upgrade`);
4. recreate the services (`docker compose up -d --build --force-recreate`): `guard`, the agent-sandbox, the registry, BuildKit and, if there are backends, the vMCP.

The volumes are kept. See [reset and uninstall](remise-a-zero-et-desinstallation.md).

If SSH sessions are open, the supervisor refuses. Close them, or add `--force`: `bin/la-boiste up --upgrade --force`. The container is recreated: the sessions are cut.

Then check:

```sh
la-boiste status
```

## Restart the supervisor

The supervisor keeps running during the update. It therefore keeps the old binary in memory. For it to use the new one:

```sh
la-boiste down
```

Then open `ssh boiste` or run `la-boiste up`. A new supervisor starts.

## Rebuild without downloading the base images again

```sh
la-boiste up
```

`la-boiste up` rebuilds the image (the layer cache makes it fast) and recreates the services. It does not recompile the binaries.

## Sequence

```mermaid
sequenceDiagram
    actor U as User
    participant M as mise run upgrade
    participant C as la-boiste up --upgrade
    participant S as Supervisor
    participant D as docker compose

    U->>M: mise run upgrade
    M->>M: go build : bin/la-boiste, bin/la-boiste-agent
    M->>C: bin/la-boiste up --upgrade
    C->>S: starts the supervisor if needed
    C->>S: Refresh(sandbox, upgrade)
    S->>D: build --pull
    S->>D: up -d --build --force-recreate
    D-->>S: services recreated
    S-->>C: ok
    C-->>U: Update done.
```

## If your client keeps data in volumes

A client can add its own volumes in `compose.override.yaml`. See [the client overlay](../../../override/README.md).

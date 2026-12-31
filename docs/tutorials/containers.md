# Containers

Run Docker or Podman inside the sandbox.

## Add the engine

Add `"la-boiste.dev/boiste/mise/preset"` to the `import` block, then add at the end of `Boistefile.cue`:

```cue
volumes: docker: {kind: "disk", size: "10G"}

sandbox: (preset.container.docker & {#state: volumes.docker}).#use
```

The volume keeps the images after a stop. Without `#state`, the storage is in memory and a stop deletes it.

For Podman, use `preset.container.podman` and a volume `podman`. Use one engine only.

| | Docker | Podman |
|---|---|---|
| Runs as | `root`: the agent can become root in the sandbox | `agent`, rootless |
| Compose | `docker-compose` (not `docker compose`) | not installed |
| Build | `docker buildx` | `buildah` |

See [the presets](../configuration/library.md#container-engine) and [the limits](../security/limits.md).

## Check

```sh
la-boiste check
la-boiste start
la-boiste ssh -- docker run --rm hello-world
```

The last command prints `Hello from Docker!`.

For a service such as PostgreSQL, put a `compose.yaml` in your project and run `docker-compose up -d` in the sandbox.
A published port is on `localhost` of the sandbox. To reach it from your computer, use
[`la-boiste port-forward 5432`](../cli/README.md#access).

- The engine pulls public images with no `allowOutbound` rule.
- A running container and a `RUN` step of a build follow your rules: [allow their hosts](allow-a-domain.md).
- The Docker preset has [open points](../security/to-validate.md).

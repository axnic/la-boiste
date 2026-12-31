# Resources and storage

## Resources

`resources` sets the CPUs, the memory and the root disk of a MicroVM.

```cue
sandbox: {
	resources: {cpus: 4, memory: "8G", disk: "20G"}
	image: build: resources: {memory: "6G", disk: "64G"}
}
```

| MicroVM | Field | CPUs | Memory |
|---|---|---:|---:|
| Sandbox | `sandbox.resources` | 2 | 2G |
| MCP server with an image | `toolset.mcp.servers.<name>.resources` | 1 | 512M |
| [Builder](../architecture/builder.md) | `sandbox.image.build.resources` | 2 | 4G |

`cpus` goes from 1 to 8. A size is a number with `M` or `G`. `disk` is the root disk; for the builder, it is the
build cache, 32G at least. `image.build` needs a built image (a Dockerfile or the managed image).

On the Host, plan for the memory of the sandbox and of each MCP server, plus the builder during a build. A build
waits up to 10 minutes for this memory, then starts anyway.

> [!WARNING]
> A change of `sandbox.resources` makes `start` create a new sandbox: you lose
> [the files outside the volumes](../architecture/lifecycle.md#what-is-kept).

## Storage

Declare a volume in `volumes`, then mount it by its path in the sandbox.

```cue
volumes: {
	work:  {kind: "dir"}
	cache: {kind: "disk", size: "10G"}
}

sandbox: mounts: {
	"/home/agent/work":      volumes.work
	"/data":                 volumes.cache
	"/etc/app/config.yaml": {kind: "file", path: "./config.yaml"}
}
```

| `kind` | What it is | Use it for |
|---|---|---|
| `dir` | A folder that msb keeps on the Host. No fixed size. | Code, agent state, caches. |
| `disk` | A disk image with a fixed `size`. | The storage of a [container engine](library.md#container-engine). |
| `file` | One file of the Host. Not declared in `volumes`. | A config file or a credential. |

- A volume survives a rebuild. Read [the trust rule](../security/mcp-builder-volumes.md#volumes) before you use its
  content on the Host.
- To mount a volume read-only, write `volumes.work & {mode: "ro"}`. A `disk` volume has one mount only.
- Under `/home/agent`, a volume belongs to `agent`. With another [user](image.md#user), their home has the same rules.
- A `file` mount is read-only unless you write `mode: "rw"`. It belongs to `root`. Its `path` starts with `~/`, `/`, or
  `./` for the folder of the Boistefile. A folder is refused.
- A mount path cannot be `/etc`, `/home/agent` or `/home/agent/.config`, or be in `/etc/docker`, `/etc/la-boiste`,
  `/etc/ssl/certs`, `/usr/local/share/ca-certificates` or `/home/agent/.config/containers`.

You cannot change the `kind` or the `size` of a volume that exists: `start` stops with an error. Copy the data that
you need, then [remove the volume](../cli/README.md#data). This deletes its data.

```sh
la-boiste stop
la-boiste volume rm <sandbox>@<volume>
la-boiste start
```

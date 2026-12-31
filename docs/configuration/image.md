# The image of the sandbox

## Image

`sandbox.image` is an existing image or a Dockerfile. To get tools and agents without a Dockerfile, use the
[managed image](mise.md).

An existing image is `sandbox: image: from: "alpine:3"`. You connect to it as `root`, or as
[the user that you declare](#user). It must be built for the architecture of your computer.

A Dockerfile is a file (`path`) or a text (`inline`). la boiste builds it in the [builder](../architecture/builder.md).

```cue
package lb

name: "own-dockerfile"

sandbox: image: {
	from: dockerfile: inline: """
		FROM cgr.dev/chainguard/wolfi-base:latest
		RUN apk add --no-cache bash git && adduser -D -u 1000 -s /bin/bash agent
		"""
}
```

`dockerfile` also takes `target` (the stage), `args` (strings) and `context`. With `path`, the context is the folder of
the Dockerfile. `inline` has none.

Your Dockerfile must give:

- a user `agent` with the uid 1000 and the home `/home/agent`, or [another user that you declare](#user). You connect
  as this user;
- the system CA store of the base image, or HTTPS can fail in the sandbox;
- `root` as the last user;
- your agents. Add `#install: false` to their [library products](library.md#library).

[Tutorial](../tutorials/own-dockerfile.md).

## User

When the image has its own user, declare it. The `node` image has `node`, with the uid 1000:

```cue
package lb

name: "node-image"

sandbox: {
	image: from: "node:22"
	user: {name: "node", home: "/home/node"}
}
```

- You connect as this user. They own the files, the volumes and the SSH agent socket, and `stop` waits for their processes.
- The image must have the user: la boiste does not create it. The default of `uid` is 1000, and `gid` follows `uid`.
- `root` is refused. Without `user`, an existing image gives a `root` session, and `stop` does not wait for its
  processes.
- The [managed image](mise.md) always has `agent`. The [library products](library.md#library) write in `/home/agent`:
  with another home, write the mounts and the variables yourself.
- After a change of `user`, run `la-boiste rebuild`. The files of a volume keep their owner.

## Build

| `image.build` field | Use |
|---|---|
| `allowOutbound` | Hosts of the build. It is the whole list, plus the Alpine mirrors that the builder needs. |
| `secrets` | `NAME: from: env: "VAR"`. Read it with `RUN --mount=type=secret,id=NAME`. |
| `resources` | Default: 2 CPUs and 4G. See [resources](resources-and-storage.md#resources). |

> [!WARNING]
> Without `build.allowOutbound`, the build reaches the whole public Internet. See
> [the risks of the builder](../security/mcp-builder-volumes.md#builder).

La boiste has no field for the sign-in of a private registry: `FROM` and `image.from` take images that need none.

A base image from Docker Hub needs `registry-1.docker.io`, `auth.docker.io` and `production.cloudfront.docker.com`.

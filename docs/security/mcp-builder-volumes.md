# MCP servers, builder and volumes

## MCP

Where an [MCP server](../configuration/toolsets.md#mcp-servers) runs decides what it can reach.
**A server with no `image` runs on your Host, with all your rights.**

| Server | It reaches |
|---|---|
| With `image` | Its own MicroVM, its mounts, its own network rules |
| With `command` only | Your files, your network and the environment of the Daemon |

Every process in the sandbox can call every server, with no authentication. A prompt injection can use a Host server
against your computer. Give it an `image`, or run its command in a sandbox tool of your own.

You approve the text of a Host command, not what the program does, or a later version of it.

An HTTP server also listens on a port of your Host ([limits](limits.md)). La boiste does not read what a server
[carries](../architecture/connections.md#mcp), so a hostile server can put instructions in its answers. OAuth of MCP
servers is out of scope: la boiste does not protect the tokens that a server gets this way.

## Builder

The [builder](../architecture/builder.md) is a MicroVM that all your sandboxes share. It has its own network rules,
`build.allowOutbound`, not those of the sandbox. A Dockerfile [image](../configuration/image.md#image) with no such
list builds with an open network: assume that the build can also reach your local network and your Host.

- A build secret is available to the `RUN` step that asks for it. That step can send it to any host of the build list.
- A closed build list also gets the two Alpine mirrors that install the builder.
- One layer cache serves all sandboxes. A closed build can reuse a step that another build ran with an open network.
  `la-boiste rebuild --no-cache` runs every step again.

> [!WARNING]
> While a build runs, the builder listens on a port of `127.0.0.1`, with no TLS and no authentication. Any local process,
> of any user of the Host, can use it. Do not build on a computer that you share with people that you do not trust.

## Volumes

A volume of kind `dir` is a folder of your Host, under `~/.microsandbox/volumes/`. A Host file mounted `rw` is your
file. The agent can write anything in them. See [storage](../configuration/resources-and-storage.md#storage).

> [!WARNING]
> Do not run `git`, an editor or another tool in a volume folder from the Host. `.git/hooks`, `.git/config`, `.envrc`,
> `.vscode/tasks.json` or a mise configuration then run the code of the agent on your computer. Move your work out with
> a `git push` or a `git fetch`, and read it before you run it.

La boiste mounts one Host file at a time and refuses a folder.

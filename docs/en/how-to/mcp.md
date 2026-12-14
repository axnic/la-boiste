# Expose your MCP servers to the agent-sandbox

This page explains how to link an MCP server, already started on the host, to the vMCP that the agent-sandbox calls.

An MCP server gives tools to the agent. The vMCP is a service of the *la-boiste* that groups all your MCP servers behind a single URL: `http://vmcp:4483/mcp`.

The *la-boiste* does not start your MCP servers. It links their URL to the vMCP.

Related pages: [the vMCP](../explanation/composants/vmcp.md), [the host CLI](../reference/cli-utilisateur.md), [diagnose](diagnostiquer.md), [the state files](../reference/fichiers-d-etat.md).

These commands run on the host, never in the agent-sandbox.

## Before you start

- `mise run install` has been run: it creates `mcp.json`.
- Docker answers.
- The MCP server answers over HTTP or HTTPS.
- The server listens on `127.0.0.1`, not on `0.0.0.0`. See "Good to know" below.
- The vMCP image exists. Compose names it (`${BOISTE_VMCP_IMAGE:-boiste-vmcp:0.68.0}`). `mise run install` builds it (task `image:build`), so `mcp add` works after `install`, before the first `up`. `la-boiste up` then rebuilds all the images on every call, even without a backend. `mcp add` and `mcp remove` validate `vmcp.yaml` in a throwaway container of this image. If it is missing, the command writes `image <image> missing: run mise run image:build`.

## Link a server

1. Choose a name: lowercase letters, digits and `-`.
2. Find the URL seen by the vMCP. For a host service on `127.0.0.1:<port>`, it is `http://host.docker.internal:<port>/mcp`.
3. Run:

   ```sh
   la-boiste mcp add <name> <url>
   ```

What does the command do?

1. It checks the name and the URL.
2. It generates `vmcp.yaml`.
3. It validates `vmcp.yaml` in a throwaway container (without network).
4. It writes `vmcp.yaml`, then `mcp.json`.
5. It asks the supervisor to recreate the vMCP.

The supervisor recreates the vMCP right away if there is no SSH session. Otherwise, it waits for the last session to close. When the recreation happens, it cuts the MCP connections that are still open. The clients reconnect.

With no running supervisor, nothing is sent. The next `la-boiste up` recreates the vMCP.

The command refuses:

- a name already present in `mcp.json`;
- an invalid name;
- a URL with credentials (`user:pass@`);
- a URL with a parameter whose name is sensitive (`token`, `key`, `secret`, `password`, ...);
- a scheme other than `http` or `https`.

When a command is refused, nothing is written.

## Check

```sh
la-boiste mcp list
la-boiste status
```

`mcp list` gives one line per entry and a summary: `N MCP reachable, M failing.` A newly linked backend can be KO for a few seconds. Run `la-boiste status` again a little later.

## Remove a server

```sh
la-boiste mcp remove <name>
```

The supervisor recreates the vMCP. When the last server is removed:

- `vmcp.yaml` is renamed to `vmcp.yaml.bak`;
- the supervisor stops the `vmcp` service;
- with no running supervisor, nothing is stopped.

The command prints `<name> removed. No MCP server is linked: the vMCP runs its built-in backend.`

To rename a server or change its URL, remove it, then link it again:

```sh
la-boiste mcp remove <name>
la-boiste mcp add <new-name> <url>
```

## A stdio server

A stdio server is a program that talks on its input and output, with no URL. The *la-boiste* does not link it. `la-boiste mcp list` flags it as ignored.

To link it, first expose it over HTTP with a tool that you run yourself, then link the resulting URL. The *la-boiste* code provides no command for this.

Example with `mcp-proxy`, which exposes a stdio server over HTTP. Example to validate: the options come from `mcp-proxy --help`, not from a test with the *la-boiste*.

```sh
mcp-proxy --host 127.0.0.1 --port 8080 -- uvx mcp-server-fetch
```

`--host 127.0.0.1` keeps the server on the host loopback, `--port` sets the port, and what follows `--` is the stdio command. Then link the URL seen by the vMCP:

```sh
la-boiste mcp add fetch http://host.docker.internal:8080/mcp
```

The URL path (`/mcp` or `/sse`) depends on the `mcp-proxy` transport: to validate.

## Good to know

- Only entries with a `url` are linked. Entries with `command` are ignored. Headers (`headers`) are refused.
- The vMCP has no authentication (`incomingAuth: anonymous`). Any process in the agent-sandbox can call it.
- The agent-sandbox therefore has the rights of all the linked servers. Link only what you accept to entrust to it.
- The *la-boiste* enforces no rights policy (read-only, for example). It is set on the MCP server side.
- The agent-sandbox guard refuses the host address `host.docker.internal`. It acts on this address only. A service bound to `0.0.0.0` stays reachable through the local network address. Keep the servers on `127.0.0.1`.
- If a server asks for a login (an expired session, for example), renew it on the host. The *la-boiste* does not detect it.

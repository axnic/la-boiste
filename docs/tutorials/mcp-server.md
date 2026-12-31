# MCP server

Give the agent the GitHub MCP server. It runs in its own MicroVM and holds the token; the sandbox does not.

## Save a token

Make a read-only, fine-grained token for your repositories, and save it on the Host. Paste it, press Enter, then Ctrl-D:

```sh
mkdir -p ~/.config/la-boiste
install -m 600 /dev/null ~/.config/la-boiste/github-mcp-token
cat > ~/.config/la-boiste/github-mcp-token
```

## Declare the server

Add at the end of `Boistefile.cue`:

```cue
toolset: mcp: servers: github: {
	image: from: "ghcr.io/github/github-mcp-server:v0.20.1"
	allowOutbound: "api.github.com:443": true
	secrets: GITHUB_PERSONAL_ACCESS_TOKEN: {
		from: file: "~/.config/la-boiste/github-mcp-token"
		sendTo: "api.github.com": true
	}
}
```

The server talks on standard input and output. For HTTP servers, secrets from a command and local images, see
[MCP servers](../configuration/toolsets.md#mcp-servers) and the [example](../../examples/mcp-servers/Boistefile.cue).

## Connect your agent

```sh
la-boiste start
la-boiste ssh
```

In the sandbox, declare the server once. The volume of Claude keeps it after a rebuild:

```sh
claude mcp add --scope user github -- lbguest mcp connect github
claude mcp list
```

With another agent:

```sh
codex mcp add github -- lbguest mcp connect github
gemini mcp add --scope user github lbguest mcp connect github
```

`claude mcp list` shows `github` as connected. `lbguest mcp list` shows the servers of the Boistefile.

Each agent session starts its own process of a server, in one MicroVM. Check what a server can do before you add it:
[MCP security](../security/mcp-builder-volumes.md#mcp).

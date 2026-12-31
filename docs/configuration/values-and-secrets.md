# Values and secrets

`env` puts a value in the sandbox. `secrets` keeps the value on the Host.

| You need | Use | The sandbox holds |
|---|---|---|
| A setting, or a value that a program must read itself | `env` | The value. The agent can read it. |
| A token that goes to a server in an HTTP header | `secrets` | A placeholder. |

```cue
sandbox: {
	env: {
		LOG_LEVEL: "info"
		REGION: from: env: "AWS_REGION"
	}
	secrets: API_TOKEN: {
		from: command: "pass show api-token"
		sendTo: "api.example.com": true
	}
	allowOutbound: "api.example.com:443": true
}
```

## Sources

`from` takes one source. The file holds the name of the source, never the value.

| Source | Value |
|---|---|
| `env: "NAME"` | A variable of the Host. Set it in the terminal that runs `start`. |
| `command: "..."` | The output of a command that `/bin/sh` runs on the Host. |
| `file: "~/..."` | The content of a file of the Host. The path starts with `~/`, `/`, or `./` for the file folder. |

`start` asks you to [approve](../security/README.md#approval) each new or changed command. An `env` source is lost
when the Host restarts; a `command` or `file` source is not.

## Secrets

The program in the sandbox reads `$API_TOKEN` and gets the placeholder `LB_PH_API_TOKEN`. msb puts the real value in
the [HTTP headers](../security/secrets.md#secrets) of the requests to the `sendTo` hosts.

- `sendTo` takes domains, without port. It does not open the network: allow each host in `allowOutbound` too.
- A secret does not work outside an HTTP header, for example for `git` over SSH.
- A name is in `env` or in `secrets`, not in both.
- A tool that checks the format of a key can refuse the placeholder.

MCP servers with an image have their own `env` and `secrets`: see [`toolset.mcp`](toolsets.md#mcp-servers). For a
token of a Git forge, follow [Private repository](../tutorials/private-repository.md).

> [!WARNING]
> The sandbox reads its values when it is created. After you change a token, run `la-boiste rebuild`. You lose
> [the files outside the volumes](../architecture/lifecycle.md#what-is-kept).

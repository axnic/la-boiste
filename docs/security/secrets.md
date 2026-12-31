# Secrets and keys

## Secrets

A value in [`secrets`](../configuration/values-and-secrets.md) stays on the Host. The sandbox gets a placeholder.

1. la boiste reads the value on the Host and gives it to [msb](../architecture/README.md#msb).
2. The variable in the MicroVM holds `LB_PH_<NAME>`.
3. The program sends the placeholder in an HTTP header.
4. msb puts the real value in the header, only for a host in `sendTo`. It blocks a request to another host.

On macOS, msb keeps each value in your login keychain. The copy of the configuration that `start` saves holds no value.

The placeholder hides the value. It does not limit its use:

- The agent can do at the `sendTo` host all that the token allows. Give each token the fewest rights.
- A host that sends a header back gives the real value to the sandbox. Revoke a key that leaked this way.
- It works in HTTP headers only. In a query string or a body, the placeholder leaves as it is.

| What you declare | What the MicroVM can read |
|---|---|
| `secrets` | A placeholder |
| `env`, from any source | The value |
| A Host file in `mounts` | The file, and with `rw` it can change it on the Host |

A key that only an MCP server needs goes in the `secrets` of that server. The sandbox then has no placeholder for it,
but it can still call the tools of the server.

> [!WARNING]
> The sign-in token of an agent CLI (Claude Code, Codex and others) is a file in the volume of the agent. The agent can
> read it and send it to any allowed host. If it leaks, revoke it in your account.

An API key in `secrets` keeps the value out of the sandbox, but a CLI can refuse a placeholder
([to validate](to-validate.md#secrets)). Other open points are in [limits](limits.md).

## Keys

SSH private keys and registry credentials never enter the sandbox. The sandbox asks the Host to use them.

### SSH agent filter

With a declared key, the sandbox reaches your SSH agent through a filter. It shows the declared keys only, and refuses
to add, remove or lock a key. See [sign commits](../tutorials/sign-commits.md) and
[`sshAgent`](../configuration/at-each-start.md#start-files). With no declared key, the sandbox has no SSH agent.

> [!WARNING]
> The filter signs any data with a declared key, not only commits. While the sandbox runs, the agent can log in to every
> server that knows this key, if a rule lets SSH reach it. Use a key that you make for la boiste.

### Registry proxy

The [registry proxy](../architecture/connections.md#registry-proxy) runs when the sandbox has a container engine, or
when you declare [`registries`](../configuration/toolsets.md#registries). It adds your credential on the Host.

| The sandbox can | Limit |
|---|---|
| Pull from any public registry, outside your network rules | Registry API paths only, private addresses refused |
| Pull from a declared registry | All that the credential can read |
| Push | Only to the repositories in `push`, by any process that can use the container engine |

The requests of a pull can carry data to a registry that an attacker controls. No field closes the public registries.
The proxy token is in the configuration of the container engine, and the `docker` group can read it.

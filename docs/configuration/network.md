# Network

The sandbox reaches only what `allowOutbound` allows. Without a rule,
[nothing leaves](../security/network.md#network).
To find the name that a request needs, follow [Allow a domain](../tutorials/allow-a-domain.md). To open a server of the
sandbox from your computer, you need no rule: use [`port-forward`](../cli/README.md#access).

## Rules

A rule is `target[:port][/udp]`, set to `true`. The target is a domain, an IPv4 address or a CIDR block.

```cue
sandbox: allowOutbound: {
	"api.example.com:443":      true
	"*.example.org:443":        true
	"git.example.com:22":       true
	"192.168.1.20:5432":        true
	"10.8.0.0/16":              true
	"time.example.com:123/udp": true
}
```

- A domain does not include its subdomains. Which names a `*.` rule matches
  [is not proven](../security/to-validate.md).
- A rule without `/udp` is TCP. An IP or CIDR rule without a port opens all ports.
- A rule accepts `true`, `false` or `null`: see [sets](README.md#sets). A `false` rule wins over every `true` rule and
  over a profile.
- The products of the [library](library.md#library) add their own rules.

`#OnPort` opens one port on a list of hosts. `#OnPorts` takes several ports in `#ports`.

```cue
import "la-boiste.dev/boiste"

sandbox: allowOutbound: (boiste.#OnPort & {#port: 443, #hosts: ["api.example.com", "cdn.example.com"]}).out
```

> [!WARNING]
> A change of the rules of the sandbox makes `start` create a new sandbox: you lose
> [the files outside the volumes](../architecture/lifecycle.md#what-is-kept).

## Levels

| Field | Applies to |
|---|---|
| `allowOutbound` | The sandbox and every MCP server with an image. |
| `sandbox.allowOutbound` | The sandbox. |
| `toolset.mcp.allowOutbound` | Every MCP server with an image. |
| `toolset.mcp.servers.<name>.allowOutbound` | One server. |

When two levels write the same rule, the level nearest to the machine decides. `"example.com:443"` and `"example.com"`
are two different rules. The build does not use these levels: see [`image`](image.md#image).

## Profiles

A profile opens a group of addresses. Write it like a rule, for example `"@public": true`.

| Key | Opens |
|---|---|
| `"@public"` | Every public address and name. The local network and the Host stay closed. |
| `"@private"` | The local network. [Its behavior is not proven](../security/to-validate.md). |

> [!WARNING]
> With `"@public"`, the agent can send data to any server.

## Strict mode

In [strict mode](../security/network.md#strict-mode), a domain rule works only for HTTPS and HTTP. `strict` is a field
of `sandbox` and of each MCP server.

| `strict` | Result |
|---|---|
| Not set | On. Off for the whole machine when a domain rule has `/udp` or a port other than 443. |
| `true` | On. Those rules do not work. |
| `false` | Off. |

## Local servers

A server on your own computer is never reachable: run it in the sandbox. For another machine of your network, use a rule
with its address, such as `"192.168.1.20:5432": true`.

A name that has a private address (local network or VPN) does not resolve by default. To accept it:

```cue
sandbox: {
	allowOutbound: "git.corp.example.com:443": true
	allowPrivateDomains: true
}
```

The owner of the DNS of a declared name can then point it at any server of your network. For HTTPS on port 443, the
server needs a certificate from a public CA.

## HTTP proxy

La boiste does not work behind an HTTP proxy of a company: it needs a direct Internet connection, for the builds and for
the sandbox. No field sets such a proxy.

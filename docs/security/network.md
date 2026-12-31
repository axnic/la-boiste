# Network security

## Network

The sandbox and each MCP server in a MicroVM are closed by default: nothing leaves without an outbound rule.
msb applies the rules outside the MicroVM. [Allow a domain](../tutorials/allow-a-domain.md), or see
[the fields](../configuration/network.md).

| Subject | Behavior |
|---|---|
| HTTPS | msb decrypts it on port 443, to check the name. msb sees the content. Its CA is in the MicroVM. |
| Other ports | TLS is not decrypted or inspected. |
| DNS | msb answers for declared names only, unless `"@public"` is set. |
| Your computer | Closed. No rule opens it. |
| Your local network | Closed, until an IP or CIDR rule, `"@private"` or `allowPrivateDomains` opens it. |
| `"@public"` | Every public host is open. The list no longer protects against data leaving. |

A client that pins a certificate can fail, because of the decryption.

With `allowPrivateDomains: true`, a declared name can resolve to your local network, and the owner of its DNS chooses
the address. `la-boiste check` warns about each rule or field that opens the local network. Read these warnings in a
file that you did not write.

> [!WARNING]
> An allowed host receives everything that the agent sends to it. A rule cannot select an account or a path. Many hosts
> accept data for any account, so an attacker can send your code to an account of their own.

| Hosts that accept data for any account | What an attacker can use |
|---|---|
| `github.com`, `gitlab.com` and other forges | Push, gists, issues |
| `registry.npmjs.org` and other package registries with open publication | Publication of a package |
| `api.anthropic.com`, `api.openai.com` and other model APIs | File upload, conversations |
| Wildcards on a cloud, such as `*.amazonaws.com` | Storage and APIs of any customer |

A [library](../configuration/library.md#library) `#use` adds its hosts to your rules. Read the result with
`la-boiste plan`. Keep a host out of the list of the sandbox when only the build needs it.

[Other paths](limits.md) leave the sandbox outside these rules.

## Strict mode

In strict mode, a domain rule applies only where msb can read the name: HTTPS on port 443, and HTTP.

| Setting | Result |
|---|---|
| `strict` not set | Strict, unless a domain rule has a port other than 443 (`:80` included) or `/udp`. |
| `strict: true` | Strict. These rules then do not work. |
| `strict: false` | Not strict. |

> [!WARNING]
> Without strict mode, a domain rule applies to the addresses of the domain, for every protocol. On ports other than
> 80 and 443, another name on the same address passes too. HTTP and HTTPS still check the name. The setting applies
> to the whole machine that has the rule, not to one rule.

SSH, databases and other protocols that are not HTTP need a domain rule with strict mode off, or an IP rule, which works
in both modes. `la-boiste check` names the rules that turn strict mode off. Set the field with
[the network fields](../configuration/network.md).

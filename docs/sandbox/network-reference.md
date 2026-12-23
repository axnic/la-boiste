# Network reference

This document lists the network flows of a sandbox, the rules that apply to each flow, and the errors that a client sees. The reasons for this design are in [About the network of a sandbox](network.md). The terms are in the [Glossary](../glossary.md).

All facts are for an Apple Silicon Host and msb 0.8.5.

## Flows

| Flow | From | To | Path | Control |
|---|---|---|---|---|
| Egress | Sandbox | Internet | msb network filter | Egress allow list, DNS proxy, TLS interception |
| Egress | MCP Toolset | Internet | msb network filter | Egress allow list of the MCP Toolset |
| SSH | ADE | Sandbox | SSH client, `ProxyCommand` `la-boiste connect`, [msb SSH stream](../glossary.md#ssh-stream) | SSH authentication |
| Port forwarding | Host | Sandbox | SSH port forwarding of the ADE | SSH authentication |
| Provisioning and stop | Daemon | Sandbox | Control path of msb: command execution and file write | Daemon only |
| Registry | Container engine of the sandbox | Registries | Guest relay, vsock channel, registry proxy | Proxy rules, push globs |
| SSH agent signing | SSH and git clients of the sandbox | Host SSH agent | Guest relay, vsock channel, SSH agent filter | Declared keys only, signature of any data |
| MCP | Agent | MCP Toolset | One URL, guest relay, vsock channel, MCP aggregator of the Daemon | The declared MCP servers only |
| Sandbox to Host network | Sandbox | Host | None | No route |
| Sandbox to MicroVM | Sandbox | Other MicroVM | None | No route |

## Egress of the sandbox

### Rules

| Rule | Value |
|---|---|
| Default | Deny |
| Unit of the allow list | A rule: `target[:port][/udp]`. The target is a domain, an IP address or a CIDR block. |
| Rule with no port | All ports open |
| Protocol | No `/udp` means TCP. `/udp` means UDP. |
| Wildcard | The schema accepts `*.domain`. The CLI gives it to msb as `.domain`. Not verified: which hosts a wildcard rule matches. The helper `copilot` depends on it (`*.githubcopilot.com:443`). This page owns this rule. |
| Change of the list | msb applies the list when it creates the sandbox. `la-boiste start` creates a new sandbox with the new rules (see [Change of the configuration](../cli/commands.md#change-of-the-configuration)). `stop` then `start` with an unchanged file keeps the old sandbox. |
| Subdomains | A domain with no `*.` does not cover its subdomains. |
| Allow list of the sandbox | The union of the root `allowOutbound` and `sandbox.allowOutbound` |
| Private address or CIDR block | Opens the local network. `plan` marks it. The ranges are `0.0.0.0/8`, `10.0.0.0/8`, `127.0.0.0/8`, `169.254.0.0/16`, `172.16.0.0/12` and `192.168.0.0/16`. A domain that ends in `.local`, `.internal`, `.lan`, `.home.arpa`, `.localhost` or `.localdomain` has the same mark. |
| Place of the filter | msb, on the Host side of the MicroVM |
| DNS | The DNS proxy of msb answers only the declared names. |
| Undeclared name | Not forwarded to the upstream resolver. |
| Random subdomain of a declared name | Not forwarded to the upstream resolver. |
| TLS interception | On when the configuration declares at least one domain. The sandbox trusts a CA of msb. |
| CA of msb on the Host | Seen on the test Host: `ca.crt` and `ca.key` in `~/.microsandbox/sandbox-tls/<id>/`, mode 0600, in a folder with mode 0700. Each process of the Host user can read them. msb does not document this place. Not verified: which process of msb reads the key, and when msb makes a new CA. |
| HTTPS to an allowed domain without TLS interception | Reset by msb 0.8.5. Seen again in an MCP server MicroVM with no secret. TLS interception on port 443 fixed it. |
| Denied connection | Reset. msb sends no HTTP 403 page. |
| Record of denied requests on the Host | None. msb exposes no such record. |
| Changes made as root in the sandbox | No effect on the filter, for example a change of `/etc/resolv.conf` or `/etc/hosts`. |
| IPv6 | Unknown |
| TCP that is not HTTP | Unknown |

### Errors that a client sees

The table gives the result of `curl` in the sandbox. Each case had the same result as the agent user and as root.

| Request | Result |
|---|---|
| HTTPS to a declared domain | Normal answer |
| HTTPS to an undeclared domain | `Could not resolve host` (curl exit 6) |
| DNS query for an undeclared name | No address |
| DNS query to a public resolver, UDP 53 | No address |
| HTTPS to an IP address | TLS reset (curl exit 35) |
| Secret placeholder sent to a host that is not declared for that secret | Connection reset with la boiste. With msb alone, msb answers HTTP 403 with the code `secret_policy_denied`. See the [Secrets reference](secrets.md#secret-placeholders). |
| HTTPS from a tool that does not trust the CA of msb | Certificate error in the tool |

### Blocked paths

| Path | User | Result |
|---|---|---|
| Plain HTTP to an IP address | root | `Empty reply from server` (curl exit 52) |
| IP address of a declared domain, with `Host` of an undeclared domain | root | `Empty reply from server` (curl exit 52) |
| HTTPS domain fronting: TLS name of a declared domain, `Host` of an undeclared domain | agent user, root | `Unexpected TLS EOF` (curl exit 56), no answer |
| Undeclared domain in `/etc/hosts`, with the IP address of a declared domain | root | TLS reset (curl exit 35) |
| Public resolver in `/etc/resolv.conf` | root | The undeclared name does not resolve. |
| UDP outside DNS (NTP to a public IP address) | root | No answer |
| QUIC (HTTP/3) to a public IP address | root | `Failed to connect` (curl exit 55) |
| Host address, private addresses, `169.254.169.254` | root | No peer reached |

## Inbound flows

### SSH

| Item | Value |
|---|---|
| Client | The SSH client of the ADE, or `la-boiste ssh` |
| Configuration | The SSH configuration in the state directory |
| User | `agent` |
| Transport | `ProxyCommand` `la-boiste connect`, then the msb SSH stream into the sandbox |
| Port on the Host | No port open outside the Host. msb binds one SSH port for each sandbox on `127.0.0.1`. Any local process can reach this port. |
| Authentication | By key, in the `authorized_keys` file of msb (`~/.microsandbox/ssh/authorized_keys`) |
| Dead Daemon | `la-boiste connect` starts the Daemon again, then opens the stream. |
| Host key | New for each new sandbox. The client accepts the new key (`accept-new`). See the [Daemon reference](../daemon/reference.md#state-directory). |
| Files outside the state directory | The CLI does not edit `~/.ssh`. |

`connect` is an internal command. The user does not type it. See [CLI commands](../cli/commands.md#internal-commands).

### Port forwarding

| Item | Value |
|---|---|
| Owner | The ADE |
| Mechanism | SSH local port forwarding, from the Host to a port of the sandbox |
| Feature of la boiste | None |
| Remote forwarding, from the sandbox to the Host | Unknown |

### Actions of the Daemon

| Item | Value |
|---|---|
| Path | Control path of msb: execute a command, write a file |
| Network | Not used |
| Actions | Provisioning after each start, stop sequence |

The list of the actions is in the [Daemon reference](../daemon/reference.md#provisioning).

## Flows with Toolsets

All flows with Toolsets use the vsock channel. The services, the guest relays and the limit of connections for each route are in the [Daemon reference](../daemon/reference.md#services).

| Event | Effect on the flows |
|---|---|
| A guest relay is dead | The service fails. Nothing leaks. |
| The Daemon is dead | The open connections stay blocked until a new Daemon starts. The new Daemon restarts the guest relays and closes the old connections. |
| A route has 256 active connections | The route refuses the next connection at once. |

### Registry proxy

The container engine of the sandbox uses the registry proxy as its HTTPS proxy. The containers and the `RUN` steps of a build do not get the proxy. Their traffic follows the egress allow list.

| Request | Answer |
|---|---|
| No proxy token, or a wrong token | 407 |
| Method other than `CONNECT` (plain HTTP) | 403 |
| `CONNECT` to a port other than 443, for a registry that is not configured | 403 |
| `CONNECT` to any public host on port 443 | Tunnel. This is the default: the proxy is open to every public registry. |
| `GET /v2/` | 200, with no authentication challenge. The client needs no `docker login`. |
| Path outside manifests, blobs, tags and referrers | 404 |
| `DELETE` | 403, always |
| Push to a registry that is not configured | 403 `DENIED` |
| Push outside the declared repository globs | 403 `DENIED` |
| Registry that is not configured, at an address that is not public | 403. The proxy checks the address after name resolution. |
| Redirect or token server on another host | Allowed only with `https` and a public address |

Other rules:

- The proxy takes the host from the `CONNECT` request. It ignores the `Host` header.
- The proxy sends to the registry only the headers `Accept`, `Content-Type`, `Content-Range` and `Range`. The `Authorization` header of the sandbox never goes to the registry.
- The sandbox does not get the upload URL or the token of the registry. It gets an opaque upload ID.
- The proxy is a channel outside the egress allow list. The proxy limits it to the paths of the registry API. A registry API path to an undeclared domain gets a tunnel and an inner answer 502. [About the security model](../security-model.md) explains this choice and its cost.

The credentials of the proxy are in the [Secrets reference](secrets.md#registry-credentials).

### SSH agent signing

| Item | Value |
|---|---|
| Sandbox side | A Unix socket. `SSH_AUTH_SOCK` of the agent user points to it. |
| Keys listed | The declared keys only |
| Operations | Signing of any data with a declared key. The filter does not check the data, so a declared key can also authenticate an SSH connection. The filter refuses the other requests. |
| Private key | Stays in the Host SSH agent |

The rules of the filter are in the [Daemon reference](../daemon/reference.md#ssh-agent-filter).

A git push to a real forge goes through the egress of the sandbox, over SSH or HTTPS. Git over SSH is not verified: the egress filter works on HTTP and TLS, so it can block SSH to the forge.

### MCP

| Item | Value |
|---|---|
| Sandbox side | One URL for all servers: `http://127.0.0.1:4483/mcp` |
| Daemon side | The MCP aggregator. It reaches a stdio server through the msb SDK, and an HTTP server on the port of its MicroVM. |
| Authentication of the URL | None. Each process in the sandbox can call each tool. |
| Port of an HTTP MCP server | Published on `127.0.0.1` of the Host, on a free port that the Daemon chooses. Each local process can call the server with no authentication. The server must listen on `0.0.0.0` in its MicroVM, not on `127.0.0.1`. An HTTP server with no `port` is a configuration error. |
| Direct connection from the sandbox to the MCP Toolset | Fails |
| Egress of the MCP Toolset | The union of the root `allowOutbound`, `toolset.mcp.allowOutbound` and the list of the server, through msb, with the same DNS rules as the sandbox |
| Access of the MCP Toolset to the Host | Refused for every address and port that the configuration does not declare |

## Unknown

This table gives only the network items. The global items are in [Known limits](../security-model.md#known-limits).

| Item | State |
|---|---|
| CA of msb in the containers of the sandbox | Unknown |
| Remote SSH port forwarding | Unknown |
| IP, CIDR, UDP and SSH rules | Unknown |
| A domain that resolves to a private address | Unknown. `plan` cannot mark it. |
| A domain rule with a port other than 443, over TLS | Unknown |

## See also

- [About the network of a sandbox](network.md)
- [How to allow a domain](how-to-allow-a-domain.md)
- [Secrets reference](secrets.md)
- [Daemon reference](../daemon/reference.md)

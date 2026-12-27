# Network reference

This document lists the network flows of a sandbox, the rules that apply to each flow, and the errors that a client sees. The reasons for this design are in [About the network of a sandbox](network.md). The terms are in the [Glossary](../glossary.md).

All facts are for an Apple Silicon Host and msb 0.8.5.

> **In short.** Egress is deny by default. A rule is a domain or an IP, with an optional port. msb checks the domain name in DNS, TLS and HTTP, outside the sandbox. HTTPS to a declared domain on port 443 works. The usual ways around the filter fail, and no IPv6 egress was seen. A domain rule on a port other than 443, or on UDP, turns the [strict mode](#strict-mode) of the filter off. A denied connection is a reset or an unresolved name, with no record on the Host. The Toolsets (registry proxy, SSH agent filter, MCP service) use one vsock channel, not the network. The channels outside the allow list are in [Channels that are not in `allowOutbound`](../security-model.md#channels-that-are-not-in-allowoutbound).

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
| MCP | Agent | MCP server | `lbguest` or a guest relay, vsock channel, MCP service of the Daemon | The declared MCP servers only |
| Sandbox to Host network | Sandbox | Host | None | No route |
| Sandbox to MicroVM | Sandbox | Other MicroVM | None | No route |

## Egress of the sandbox

### Rules

| Rule | Value |
|---|---|
| Default | Deny |
| Unit of the allow list | A rule: `target[:port][/udp]`. The target is a domain, an IP address or a CIDR block. |
| Rule with no port | An IP or CIDR rule opens all ports. A domain rule does not turn [strict mode](#strict-mode) off: with strict mode on, only TLS and HTTP pass. With strict mode off, it opens all ports of the resolved addresses (not known). This page owns this rule. |
| Protocol | No `/udp` means TCP. `/udp` means UDP. |
| Wildcard | The schema accepts `*.domain`. The CLI gives it to msb as `.domain`. Not known: which hosts a wildcard rule matches. The helper `copilot` depends on it (`*.githubcopilot.com:443`). This page owns this rule. |
| Change of the list | msb applies the list when it creates the main MicroVM. `la-boiste start` creates a new main MicroVM with the new rules (see [Change of the configuration](../cli/commands.md#change-of-the-configuration)). `stop` then `start` with an unchanged file keeps the old main MicroVM. |
| Rule of a product | The `#use` of a product of the library opens its own hosts in `allowOutbound`, on port 443 only. To remove one, set it to `null`: `"claude.ai:443": null`. To deny it, set it to `false` (see [Values of a rule](#values-of-a-rule)). Two products can open the same host. Git over SSH (port 22) is not a default: see `#ssh` in [Forges](../boiste-library.md#forges). |
| Subdomains | A domain with no `*.` does not cover its subdomains. |
| Profile | The keys `"@public"` and `"@private"` of an `allowOutbound` set (root, sandbox, MCP toolset or MCP server) open a group of addresses (a profile). See [Profile](#profile). |
| Values of a rule | `true` allows, `false` denies, `null` erases. See [Values of a rule](#values-of-a-rule). |
| Order of the rules | msb checks the deny rules first, then the allow rules, then the profile keys (`@public`, `@private`). The first match wins. A deny rule wins over every allow rule and over a profile. This page owns this order. |
| Allow list of the sandbox | The rules of the root `allowOutbound` and of `sandbox.allowOutbound`. For one rule (the same text, like `"h.example.com:443"`), the level nearest to the machine that writes it decides: `false` in `sandbox` denies a rule that the root opens, `null` erases it, and `true` in `sandbox` allows a rule that the root denies. An MCP server follows the same order: root, `toolset.mcp.allowOutbound`, then its own `allowOutbound`. A rule with another port or another text is another rule. The `sendTo` check uses the same decision. The set of `image.build.allowOutbound` has rules only: it accepts no `@` key. |
| Private address or CIDR block | Opens the local network. `plan` marks it, and `check` gives a warning (see [check](../cli/commands.md#check)). The ranges are `0.0.0.0/8`, `10.0.0.0/8`, `100.64.0.0/10` (shared address space, used by Tailscale), `127.0.0.0/8`, `169.254.0.0/16`, `172.16.0.0/12` and `192.168.0.0/16`. A domain that ends in `.local`, `.internal`, `.lan`, `.home.arpa`, `.localhost`, `.localdomain` or `.ts.net` has the same mark. This page owns this list. |
| Place of the filter | msb, on the Host side of the MicroVM |
| DNS | The DNS proxy of msb answers only the declared names, unless `"@public"` is set (then every name resolves). |
| Name of a server with an IP rule | An IP rule declares no name, so the DNS proxy does not answer for the name of the server: connect by address. For `libpq`, `hostaddr=<ip>` with `host=<name>` keeps the check of the certificate name. Not known. |
| Undeclared name | Not forwarded to the upstream resolver. Verified in an MCP server MicroVM and in the image of a sandbox (see [Verification status](../verification.md#network)). |
| Random subdomain of a declared name | Not forwarded to the upstream resolver. Verified in an MCP server MicroVM and in the image of a sandbox. |
| TLS interception | On when the allow list has at least one rule, an IP rule included. The sandbox trusts a CA of msb. |
| CA of msb on the Host | Seen on the test Host: `ca.crt` and `ca.key` in `~/.microsandbox/sandbox-tls/<id>/`, mode 0600, in a folder with mode 0700. Each process of the Host user can read them. msb does not document this place. Not known: which process of msb reads the key, and when msb makes a new CA. |
| HTTPS to an allowed domain without TLS interception | Reset by msb 0.8.5. Seen again in an MCP server MicroVM with no secret. TLS interception on port 443 fixed it. |
| Denied connection | Reset. msb sends no HTTP 403 page. |
| Record of denied requests on the Host | None, except a placeholder sent to a wrong host (msb logs it: see [Violation action](secrets.md#limits)), and the registry proxy, which writes a log line for each `CONNECT` host and each refusal (`internal/toolset/registry/proxy/connect.go`). |
| Changes made as root in the sandbox | No effect on the filter, for example a change of `/etc/resolv.conf` or `/etc/hosts`. |
| IPv6 | No egress seen (manual run, 2026-12-23). The interface `eth0` of the sandbox has a link-local address only (`fe80::…` in `/proc/net/if_inet6`), and `net.ipv6.conf.all.disable_ipv6` is `0`. `curl -6` to a public IPv6 literal (`https://[2606:4700:4700::1111]/`) failed with curl exit 7. `curl -6 https://github.com` failed with curl exit 6 (no address). The schema refuses IPv6 rules: `check` says `IPv6 rules are not supported`. Not known on Linux, or on a Host with an IPv6 network. |
| Strict mode | A field `strict` on the sandbox and on each MCP server. It sets the strict mode of msb. See [Strict mode](#strict-mode). |
| DNS rebind protection | Set to true for every closed network. See [DNS](../security-model.md#the-network-filter-outside-the-sandbox). |
| TCP that is not HTTP or TLS, to a domain rule | Works when strict mode is off (verified 2026-12-23, msb 0.8.5): see [Strict mode](#strict-mode). |
| IP and CIDR rules, UDP rules | Work in both modes (verified 2026-12-23, msb 0.8.5). |
| TLS on a port other than 443 | msb does not intercept it: the client sees the real certificate (verified 2026-12-23, msb 0.8.5). |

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
| HTTPS from a tool that does not trust the CA of msb | Certificate error in the tool. `curl` of the managed image trusts it. `pip` trusts it. `uv` needs `SSL_CERT_FILE`, which msb sets. A session of `la-boiste ssh` may not have it: see [Environment variables](reference.md#environment-variables). |

### Blocked paths

The results below were tested once with a prototype, not with `la-boiste` (see [Verification status](../verification.md#network)).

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

## Choose a rule

| The server | Write | How the filter checks it |
|---|---|---|
| HTTPS on port 443 | `"api.example.com:443": true` | TLS interception: msb reads the name of each request. Another name on the same address is refused. |
| Another port (SSH, a database) | `"git.example.com:22": true` | No interception. [Strict mode](#strict-mode) goes off by itself for this machine. msb checks the address, not the name. |
| A name with a private address, on any port | The same rule, and `allowPrivateDomains: true` | The same checks. See [Private domains](#private-domains). |
| No name | `"192.168.1.20:5432": true` | msb checks the address. Every name behind it is open. |

With the TLS interception, the server needs a certificate of a public CA: la boiste has no option for a private CA. A program that has its own list of CAs, or that pins a certificate, refuses the CA of msb. The Host is not reachable with any rule.

## Private domains

A name can have an address of the local network or of a VPN. By default, msb refuses this answer (protection against DNS rebinding), and the name does not resolve. The field `allowPrivateDomains` of the sandbox, or of an MCP server with an image, accepts it:

```cue
sandbox: {
    allowOutbound: "n8n.corp.example:443": true
    allowPrivateDomains: true
}
```

Verified on 2026-12-27 (msb 0.8.7) with two servers in `10.0.0.0/8`, HTTPS on port 443:

| Rule | By name | Another name on the same address | Another private address |
|---|---|---|---|
| The name | Does not resolve | Refused | Refused |
| The name, and `allowPrivateDomains: true` | Works | Refused | Refused |
| The address | Does not resolve. It works if the program gives the address and the name. | Works | Refused |
| `"@public": true`, protection off, no rule for the name | Refused | Refused | Refused |

So prefer the name and `allowPrivateDomains: true` to an address. The cost: the owner of the DNS of a declared name can point it at a server of your local network. Declare only names that you trust. `plan` shows `allow_private_domains = true`, and `check` gives a warning. A change creates the main MicroVM again.

## Strict mode

The strict mode of msb (`--net-strict`) requires "inspectable request authority for hostname allows". msb reads the name of a request in TLS (SNI) and in HTTP (`Host`) only. This section owns the facts of the mode.

### Behaviour

| Mode | What a domain rule does |
|---|---|
| Strict on | The rule applies to a request whose name msb can read: TLS and HTTP. A rule with a TCP port other than 443, or with `/udp`, does not work (SSH, IMAPS, telnet, NTP). For port 80, see the table below. |
| Strict off | The rule applies to the addresses that the domain resolved to, for every protocol. Another name that shares an address with the domain (CDN, shared hosting) passes too, on ports other than 80 and 443. |

The mode applies to the whole machine (the sandbox, or one MCP server), not to one rule.

| Protocol | Rule | Strict on | Strict off |
|---|---|---|---|
| HTTPS, port 443 | Domain, with no port or on 443 | Works | Works |
| HTTP, port 80 | Domain on port 80: the CLI then turns strict mode off | msb checks the name in the `Host` header | msb checks the name in the `Host` header |
| TCP other than 443 (SSH, telnet) | Domain with a port | Does not work | Works |
| TLS other than 443 (IMAPS) | Domain with a port | Does not work | Works |
| UDP (NTP) | Domain with `/udp` | Does not work | Works |
| Any | IP address or CIDR block | Works | Works |

### The field `strict`

| Value | Result |
|---|---|
| Not set (auto) | Strict is on. It is off only when at least one rule of the machine needs it off: a domain rule with `/udp`, or with a port other than 443. |
| `true` | Strict is on. A rule that needs it off does not work. |
| `false` | Strict is off. |

The security cost of strict off (verified 2026-12-23, msb 0.8.5, `msb run`, rule `allow@github.com:tcp:22`, `ssh git@<target>` with `BatchMode`): a domain rule on a port other than 443 acts as an allow of the address that msb resolved for the name, on that port. With strict on, SSH by name, by the resolved address and to another GitHub address (`140.82.121.3`) all ended with "Connection closed". With strict off, SSH by name and by the resolved address got "Permission denied (publickey)" (the server answered), and another address got "Connection closed". Any service on the resolved address and port is reachable, with no check of the name. On port 443 with TLS interception, the name is still checked: `curl --resolve gist.github.com:443:<address>` (other name, same address) got a 403 with strict on and off. On port 80 with HTTP, msb checks the name in the `Host` header in both modes (verified 2026-12-23, msb 0.8.5, rule `example.com:tcp:80`): `curl --resolve example.org:80:<ip>` and a `Host: iana.org` header to the same Cloudflare address got "Empty reply from server" with strict on and off, and the same request from the Host got 200. So the name is checked on port 80 and on port 443 with strict off. A shared address on another port, with a real domain, is not known: the other Cloudflare ports did not answer, even from the Host. An IP rule opens the same address and port, so prefer the domain rule. To keep strict on for another reason, use an IP or a CIDR rule. The address can change, and then the rule is out of date.

msb applies the mode when it creates the main MicroVM. la boiste adds the mode to the hash of the main MicroVM when it is off. A change of the mode thus creates the main MicroVM again at the next `start`, and `start` asks you to validate it.

### See it in check and plan

- `check` gives one warning for each machine with rules that need strict off. With `strict: true`, the warning lists the rules that do not work. See [check](../cli/commands.md#check).
- `plan` marks each such rule, and shows `strict_hostnames = false` for a machine where strict is off. It shows nothing when strict is on. See [plan](../cli/commands.md#plan).

### Test results

Verified 2026-12-23, msb 0.8.5, Apple Silicon Host. The sandbox was built from the working tree, in auto mode, with the rules `github.com:22`, `chat.shazow.net:22`, `towel.blinkenlights.nl:23`, `imap.gmail.com:993` and `time.cloudflare.com:123/udp`, and the 443 rules of GitHub.

| Test | Rule | Strict off (auto) | Strict on |
|---|---|---|---|
| HTTPS `api.github.com` | Yes | HTTP 200 | HTTP 200 |
| HTTPS `example.org` | No | Refused (curl exit 6) | Refused |
| SSH to `chat.shazow.net:22` and `git@github.com:22` | Yes | The server answers and the handshake starts (`Permission denied (publickey)`: the sandbox has no key) | `Connection established`, then `Connection closed by remote host` (`kex_exchange_identification`) |
| PostgreSQL `hh-pgsql-public.ebi.ac.uk:5432` (`SSLRequest`) | Yes (domain rule) | The server answers `N` | The connection is closed |
| SSH to `gitlab.com` | No | `Could not resolve hostname` | Same |
| Telnet `towel.blinkenlights.nl:23` | Yes | The stream arrives | No data |
| Port 80 on the same host | No | No data | No data |
| IMAPS `imap.gmail.com:993` | Yes | Works, with the real certificate of Google | Fails like SSH |
| IMAPS `imap.mail.yahoo.com:993` | No | Refused | Refused |
| NTP `time.cloudflare.com:123/udp` | Yes | Reply of 48 bytes | No reply |
| NTP `time.google.com` | No | Name not resolved | Name not resolved |
| SSH, `allow@104.131.112.139:tcp:22` (IP rule) | Yes | Works | Works |
| NTP, `allow@162.159.200.123:udp:123` (IP rule) | Yes | Works | Works |

The strict-on failure also happens with the bare msb CLI (`msb run <image> --no-net --net-rule "allow@chat.shazow.net:tcp:22"`), so it is a behaviour of msb, not of la boiste. `--no-dns-rebind-protection` changes nothing for it.

Git over SSH: the authentication and the push work with the declared key (see [How to sign commits](how-to-sign-commits.md#push-the-commit)). PostgreSQL (port 5432, `SSLRequest` message to `hh-pgsql-public.ebi.ac.uk`) is verified 2026-12-23, msb 0.8.5: with a domain rule, the server answers `N` with strict off and the connection is closed with strict on. `N` means that this server has no TLS: PostgreSQL with TLS is not known. An IP rule (`193.62.192.243:tcp:5432`) gets the answer with strict on. A full SQL login is not known. Only `#ssh: true` of a forge helper adds port 22 (strict mode off). The helper alone opens HTTPS only. HTTPS with a token is the documented and easiest path for `git`.

### Values of a rule

| Value | Meaning |
|---|---|
| `true` | Allow the rule. |
| `false` | Deny the rule. In the sandbox it is a real deny rule: it wins over every allow rule and over a profile. A `false` rule does not satisfy a `sendTo` host. In a build, it is not a deny rule (see below). |
| `null` | Erase the rule that a wider level wrote (root, MCP toolset or library). The rule is then not in the list. |

The level nearest to the machine decides for each key. The library hosts accept `null` and `false`: `null` removes the host, and `false` denies it. In a build (`#mise.buildOutbound` or `image.build.allowOutbound`), `false` is not a deny rule: it only leaves the host out of the list. A wildcard, a CIDR or an Alpine mirror can still reach the host. This page owns these values.

### Profile

A profile is a group of addresses. It is a key of the set, with a name that starts with `@`: `"@public"` and `"@private"`. A profile key takes the same values as a rule (`true`, `false`, `null`), and the same levels decide (the level nearest to the machine wins; `null` erases). So the two groups are keys of the same set as the rules, not a separate field: one set, one syntax, one way to deny or to erase. The rules refine a profile: `{"@public": true, "evil.example.org": false}`. A set of a build (`image.build.allowOutbound`, `buildOutbound`) accepts no `@` key.

| Key | Opens | Does not open |
|---|---|---|
| `"@public": true` | Every public address and, through the DNS gateway of the MicroVM, every DNS name (the DNS proxy then answers any name). | The local network, loopback, link-local addresses, cloud metadata and the Host. |
| `"@private": true` | The local network. Not known: the behavior was not tested. | Not known. |

The key `"@public"` maps to the `public` group of msb 0.8.5, with an allow rule to the DNS gateway of msb (`host`, port 53, UDP and TCP). Without the DNS rule, every name gives NXDOMAIN. A profile does not turn [strict mode](#strict-mode) off. A `sendTo` host counts as open with `"@public": true`, unless a deny rule covers it. With this profile the allow list protects nothing against exfiltration: see [Known limits](../security-model.md#known-limits). `check` and `plan` mark it: see [check](../cli/commands.md#check) and [plan](../cli/commands.md#plan).

Verified 2026-12-24, msb 0.8.5 SDK, Alpine 3.21, on a real MicroVM with the msb layer of la boiste, TLS interception on, no `secrets`. Only the msb layer ran, not the full sandbox of la boiste.

| Test with `"@public": true` | Result |
|---|---|
| Name that no rule declares (`www.wikipedia.org`) | Resolved |
| HTTPS to `example.org`, HTTP to `example.com` | Work |
| `192.168.1.1`, `10.0.0.1`, `host.microsandbox.internal` | Refused |
| TCP to `1.1.1.1` port 22 | Closed (not a result of the filter) |
| Only the `public` group rule, no DNS rule | Every name gave NXDOMAIN |

Verified 2026-12-27, msb 0.8.7, a sandbox of la boiste with `"@public": true`: HTTPS, HTTP, `git clone` over HTTPS and SSH by name to hosts with no rule work. The router, the Host and `169.254.169.254` are refused. A secret reaches its `sendTo` host, and a request with its placeholder to another host fails (curl exit 56). An MCP server in its own MicroVM, with no rule, stays closed.

Not known: `"@private": true`, UDP outside DNS, IPv6, and an MCP server with a profile. See [Verification status](../verification.md#network).

## Inbound flows

### SSH

| Item | Value |
|---|---|
| Client | The SSH client of the ADE, or `la-boiste ssh` |
| Configuration | The SSH configuration in the state directory |
| User | `agent` |
| Transport | `ProxyCommand` `la-boiste connect`, then the msb SSH stream into the sandbox |
| Port on the Host | None for SSH: see [No route to the Host](../security-model.md#no-route-to-the-host). |
| Authentication | By key, in the `authorized_keys` file of msb (`~/.microsandbox/ssh/authorized_keys`) |
| Dead Daemon | `la-boiste connect` starts the Daemon again, then opens the stream. |
| Host key | One for each sandbox, kept after a rebuild. The client accepts it at the first connection (`accept-new`). See the [Daemon reference](../daemon/reference.md#state-directory). |
| Files outside the state directory | The CLI does not edit `~/.ssh`. |

`connect` is an internal command. The user does not type it. See [CLI commands](../cli/commands.md#internal-commands).

### Port forwarding

| Item | Value |
|---|---|
| Owner | The ADE |
| Mechanism | SSH local port forwarding, from the Host to a port of the sandbox |
| Feature of la boiste | None. Without an ADE, pass `-L` to `la-boiste ssh`: see [`ssh`](../cli/commands.md#ssh). |
| Remote forwarding, from the sandbox to the Host | Does not work. See [Unknown](#unknown). |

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

A git push to a real forge goes through the egress of the sandbox. Use HTTPS. SSH to a forge reaches the server when strict mode is off (see [Strict mode](#strict-mode)), and the authentication and the push over SSH work with the key of `git.sign` through the SSH agent filter (see [How to sign commits](how-to-sign-commits.md#push-the-commit)).

### MCP

| Item | Value |
|---|---|
| Sandbox side | `lbguest mcp connect <name>` (stdio), or `http://127.0.0.1:<port><path>` (HTTP). See [Daemon reference](../daemon/reference.md#mcp-service). |
| Daemon side | The MCP service. It carries the bytes and does not read them. |
| Authentication | None. Each process in the sandbox can call each server. |
| Port of an HTTP server in a MicroVM | Published on `127.0.0.1` of the Host, on a free port that the Daemon chooses. Each local process can call the server with no authentication. The server must listen on `0.0.0.0` in its MicroVM. An HTTP server with no `port` is a configuration error. |
| Direct connection from the sandbox to the MCP Toolset | Fails |
| Egress of a server in a MicroVM | The union of the root `allowOutbound`, `toolset.mcp.allowOutbound` and the list of the server, through msb, with the same DNS rules as the sandbox |
| Access of a server in a MicroVM to the Host | Refused for every address and port that the configuration does not declare |
| Network of a Host server | Not filtered by la boiste: it uses the network of the Host. |

## Unknown

This table gives only the network items. The global items are in [Known limits](../security-model.md#known-limits).

| Item | State |
|---|---|
| CA of msb in the containers of the sandbox | Unknown |
| Remote SSH port forwarding (`ssh -R`) | Does not work: the msb SSH server answers "remote port forwarding failed" (verified 2026-12-23, msb 0.8.5). Only `-L` works. |
| TCP protocols that are not HTTP, to a domain rule | A full SQL session from a la boiste sandbox is not known. The tested protocols are in [Test results](#test-results). |
| A `sendTo` secret to a name with a private address | Unknown |

## See also

- [About the network of a sandbox](network.md)
- [How to allow a domain](how-to-allow-a-domain.md)
- [Secrets reference](secrets.md)
- [Daemon reference](../daemon/reference.md)

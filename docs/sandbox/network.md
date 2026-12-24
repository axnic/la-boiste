# About the network of a sandbox

This document explains why the network of a sandbox has its current shape. It answers one question: how can an agent do real work, but reach only what the user declared?

> **In short.** The network of a sandbox is deny by default. msb filters it outside the MicroVM, where a root agent cannot change it ([Verification](../verification.md#network)). The filter works on names: a DNS proxy that answers only the declared names (see [Rules](network-reference.md#rules) for `"@public"`), and TLS interception that checks the name of each HTTPS connection. So HTTPS to declared domains works, and the usual ways around the filter fail. The cost is that msb reads the HTTPS traffic. The sandbox cannot reach the Host: the services of the Host come over one vsock channel. The exact rules are in the [Network reference](network-reference.md).

The terms are in the [Glossary](../glossary.md). The general view of the components is in [About the components and how they communicate](../architecture.md). The exact rules and errors are in the [Network reference](network-reference.md).

## The problem

An agent needs the network. It downloads packages, calls the API of its model, pulls container images and pushes commits. But the agent runs code that can be wrong or hostile. A prompt injection can tell it to send the source code to a server of the attacker.

Thus the network must do two contradictory things. It must let the agent work. It must also stop the agent when it goes to a place that the user did not declare.

A second problem is the Host. The Host runs services that the user forgot: a database on a local port, a development server, a cloud metadata endpoint. A sandbox with a route to the Host can reach all of them.

## Three kinds of flows

The flows of a sandbox are in three groups. Each group has its own path and its own control.

![The three kinds of flows: inbound SSH from the ADE, provisioning and stop from the Daemon, and outbound traffic from the sandbox and the MCP servers through the msb network filter to declared domains.](../assets/diagrams/three-kinds-of-flows.svg)

- **Outbound flows** go from the sandbox to the Internet. msb filters them outside the sandbox.
- **Inbound flows** go from the Host into the sandbox. The ADE uses SSH. The Daemon uses the control path of msb.
- **Flows with Toolsets** go from the sandbox to the Daemon, over the vsock channel. The Daemon then reaches the registries or the MCP Toolsets.

## Outbound flows: deny by default, filter outside

The default answer is "no". The user declares the rules that the sandbox can reach. msb refuses every other destination.

A rule is `target[:port][/udp]`. The target is a domain, an IP address or a CIDR block. A rule can have no port: this is an explicit choice (see [Rules](network-reference.md#rules)). The allow list of the sandbox is the union of the root `allowOutbound` and `sandbox.allowOutbound`. A level adds rules, denies a rule (`false`) or erases one (`null`). The key `"@public"` can open every public address. The values and the groups are in [Rules](network-reference.md#rules).

The filter is outside the sandbox. The agent can be root in its sandbox, for example through the docker group. A root user can change the routes, `/etc/hosts`, `/etc/resolv.conf` and the firewall of the sandbox. A filter in the sandbox is thus not a boundary. msb applies the filter on the Host side, where the agent has no access.

### Why domains first

A user thinks in names: `api.github.com`, `registry.npmjs.org`. The IP addresses behind these names change, and one address can serve many names through a CDN. A list of IP addresses is wrong on the day that the user writes it. It also opens every other site that shares the same CDN address.

msb filters on names with two parts that work together:

- **A DNS proxy.** It answers only for the declared names, unless `"@public"` is set. It does not forward other names to an upstream resolver (verified in an MCP server MicroVM and in the image of a sandbox: see [Rules](network-reference.md#rules)). So DNS is not a channel to send data out.
- **TLS interception.** msb reads the TLS name of each HTTPS connection and checks it against the list.

A filter on DNS alone is weak. An agent can connect to an IP address directly, or put a false entry in `/etc/hosts`. The check of the TLS name closes these paths. A filter on the TLS name alone is weak too, because DNS then leaks names. The two parts together hold. The tests tried the usual ways around the filter, as the agent user and as root, and all of them failed (tested once with a prototype, not with `la-boiste`). The [Network reference](network-reference.md#blocked-paths) lists each case.

### IP addresses and the local network

Some targets have no name, for example a cluster on the local network. So a rule can also hold an IP address or a CIDR block. A private address or block, or `"@private": true`, opens the local network. `plan` marks each such rule, and `check` gives a warning for it (see [check](../cli/commands.md#check)). The ranges and the domain suffixes are in the [Network reference](network-reference.md#rules). A domain that resolves to a private address has no mark, because `plan` does not resolve names.

IP, CIDR and UDP rules worked (seen 2026-12-23, msb 0.8.5, no command recorded). Private addresses: not known.

### Protocols that are not HTTP

For a protocol that is not HTTP or TLS, msb has no name to check in the connection. msb reads a name only in TLS (SNI) and in HTTP (`Host`). So a domain rule on another port or on UDP works only when the strict mode of the filter is off: see [Strict mode](network-reference.md#strict-mode), with the protocols that were tested. msb intercepts TLS on port 443 only. A TLS protocol on another port, for example IMAPS, is not intercepted and not inspected. `check` gives a warning for a rule that turns strict mode off (see [check](../cli/commands.md#check)).

For a remote database, use a domain rule on its port (strict mode off, `check` warns) or an IP rule (strict mode on; then [connect by address](network-reference.md#rules)). A full SQL session is not known. To need no rule, run the database in the sandbox. `ssh -R` does not work (see [Network reference](network-reference.md#unknown)), so a service of the Host stays out of reach. To test a rule, see [How to allow a domain](how-to-allow-a-domain.md#open-a-port-that-is-not-https-ssh-imaps-udp). A database password cannot be a secret placeholder (HTTP headers only: see [Behavior](secrets.md#behavior)). Put it in `env` or in a file mount. The agent can read it, so use an account with few rights. A session of `la-boiste ssh` may not have the `env` variables: see [Environment variables](reference.md#environment-variables). An example file with a database is [preset 3 of the agent guide](../agent-guide.md#preset-3-python-with-uv-postgresql-over-tcp).

To run a database or another TCP service in the sandbox, use for example a container (see [Engine storage](reference.md#engine-storage)). By default, the engine keeps its storage in the memory of the sandbox, and a stop loses it. To keep the database, declare a `disk` volume on the path of the engine (see [Engine storage](reference.md#engine-storage)).

### The cost of TLS interception

msb decrypts the HTTPS traffic of the sandbox. The sandbox trusts a CA of msb. Thus msb, a component on the Host, sees the requests and the headers in clear text.

One HTTPS request on port 443 takes this path:

1. The DNS proxy of msb answers only the declared names (unless `"@public"` is set).
2. TLS ends in msb. The client trusts the CA of msb, for example through `SSL_CERT_FILE` and `REQUESTS_CA_BUNDLE` (see [Environment variables](reference.md#environment-variables)).
3. msb checks the name in the SNI and in the `Host` header.
4. msb opens a new TLS session to the server and checks its certificate. The trust store that msb uses for this check is not known.

The project accepts this cost for three reasons. msb is already in the trusted base, because it runs the MicroVM. With msb 0.8.5, the interception is the only way to filter HTTPS on names: without it, msb resets HTTPS to an allowed domain. And the secret substitution needs it anyway: msb can put a real secret value in a header only if it can read the header. The [Secrets reference](secrets.md) describes this mechanism.

### Why a denied connection is reset

msb can answer a denied request with an HTTP 403 page. la boiste turns this off, so a denied connection is reset.

An HTTP 403 page looks like an answer of the real server. A tool can store it, parse it, or retry with other credentials. A reset is not ambiguous: the connection failed. The cost is a poorer message for a human. [How to allow a domain](how-to-allow-a-domain.md#diagnose-a-denied-request) shows how to read the errors.

## Inbound flows: no port open outside the Host

No port of the sandbox is open outside the Host. The ADE still needs a shell, and the Daemon still needs to configure the sandbox. Each one uses a path that does not open the network.

### SSH from the ADE

The ADE connects with a normal SSH client. The SSH configuration in the state directory names a `ProxyCommand`. That command is `la-boiste connect`, an internal command of the CLI. It opens the SSH stream of msb into the sandbox.

This design has three effects:

- La boiste publishes no SSH port: the SSH client reaches the sandbox through a stream of msb (see [No route to the Host](../security-model.md#no-route-to-the-host)). msb authenticates the client with a key in its own `authorized_keys` file.
- Each SSH connection is also a health check. If the Daemon is dead, `la-boiste connect` can start it again before it opens the stream (see [Daemon reference](../daemon/reference.md#process)).
- The ADE needs only standard SSH. It does not need a plugin for la boiste.

Each environment has one SSH host key, and each new sandbox gets it. The [Daemon reference](../daemon/reference.md#state-directory) describes how the Daemon handles the `host_key` and `known_hosts` files.

### Port forwarding

la boiste does not forward ports itself. The ADE does it, with the port forwarding of SSH. SSH already knows how to forward ports, with authentication, and the ADE already uses SSH. A second mechanism would add a second listener and a second set of rules. Without an ADE, use SSH directly: see [How to connect an ADE](how-to-connect-an-ade.md#reach-a-server-in-the-sandbox-without-an-ade).

### Actions of the Daemon

The Daemon configures the sandbox after each start and stops its processes at a stop. It uses the control path of msb, which runs a command or writes a file in the MicroVM. It does not use the network or SSH. The details are in the [Daemon reference](../daemon/reference.md#provisioning).

## Flows with Toolsets: one vsock channel

A Toolset is a service that the agent uses but that is not in the sandbox. The sandbox reaches the Toolsets only through the vsock channel to the Daemon. Inside the sandbox, a guest relay maps a local port or a local socket to a vsock port. A service that the Daemon does not relay does not exist for the sandbox. [About the components and how they communicate](../architecture.md#why-one-vsock-channel-and-no-route-to-the-host) explains why the channel replaces a network route.

### The registry proxy

The container engine of the sandbox pulls and pushes images through the registry proxy, in the Daemon. The proxy adds the registry credentials on the Host, so the sandbox never holds them.

The proxy is open to every public registry by default. Thus it is a channel outside the egress allow list. [About the security model](../security-model.md) explains this choice and its cost. The [Network reference](network-reference.md#registry-proxy) gives the rules of the proxy.

The containers and the `RUN` steps of an image build do not use the proxy. Their traffic follows the egress allow list.

### The MCP Toolsets

Each MCP server runs in its own MicroVM. The agent calls one URL in the sandbox. A guest relay and the vsock channel carry the call to the MCP aggregator of the Daemon. The aggregator reaches a stdio server through the msb SDK, and an HTTP server on the port of its MicroVM. The sandbox has no network path to the MCP Toolset. The MCP Toolset reaches the Internet through msb. Its allow list is the union of the root `allowOutbound`, `toolset.mcp.allowOutbound` and the list of the server.

## Alternatives, and why not

**A TCP rule to a port of the Host.** An early test gave the sandbox one network rule: TCP to the port of the registry proxy on the Host. It worked, but it kept a network path from the sandbox to the Host. The vsock channel removes this path completely.

**The outbound proxy of msb.** msb can send all traffic through an HTTP proxy. With msb 0.8.5, it sends `CONNECT` with the IP address and not the name. The registry proxy needs the name to select the registry and its credential. The test failed, so la boiste does not use this option.

**A network between MicroVMs.** msb 0.8.5 has no object that links two MicroVMs with a rule. The aggregator in the Daemon is the only path. This limit is an advantage: the Daemon controls each path.

**A filter inside the sandbox.** Simple to build, but a root agent can remove it. This is not a boundary.

## See also

- [Network reference](network-reference.md): the flows, the rules, the errors and the unknown cases.
- [How to allow a domain](how-to-allow-a-domain.md): declare a domain and diagnose a denied request.
- [Secrets reference](secrets.md): where each secret lives.
- [How to sign commits from the sandbox](how-to-sign-commits.md): the SSH agent filter in use.
- [About the Daemon](../daemon/about.md): the process that carries the vsock channel.

---
titre: About the security model
statut: draft
date: 2026-12-20
auteur: Alexandre
---

# About the security model

This document explains what la boiste protects, against which threat, and where the protection stops. The parts and their communication are in [About the components and how they communicate](architecture.md). The terms are in the [Glossary](glossary.md).

## The threat

An AI coding agent runs commands that nobody reads before they run. The agent can make a mistake. A file, a web page or a dependency can also give it hostile instructions. So la boiste treats the code in the sandbox as untrusted.

La boiste does not try to make the agent safe. It limits what the agent can reach. The agent does its work with all the rights of the sandbox. The damage that it can do stays in the sandbox, and in the access that the user declared.

The assets on the Host are these:

- The files of the user.
- The services that listen on the Host or on the local network.
- The secrets: API tokens, registry credentials and SSH private keys.

## Three boundaries

### The MicroVM

The sandbox runs in a MicroVM with its own kernel. A container shares the kernel of the Host. A MicroVM does not. A process that is root in the sandbox is root in the MicroVM only.

This choice is important because the agent can be root. The agent user is in the group `docker`, and in the sandbox this group gives root access. La boiste accepts this. The agent needs a container engine for real work. The MicroVM is the boundary, not the user rights in the sandbox. The rights are in [Sandbox reference](sandbox/reference.md).

### The network filter outside the sandbox

A filter in the sandbox has no value against a root user. So msb filters the network outside the sandbox. The network is deny by default. The sandbox reaches only the domains in the egress allow list.

msb checks the name of the domain in the TLS connection and in the HTTP request. Its DNS proxy answers only for the declared names. For this check, msb decrypts the HTTPS traffic of the sandbox. A CA of msb is in the sandbox. This is a cost: msb sees the HTTPS traffic in clear text.

The tests tried the usual ways around a domain filter. These attempts all failed: a direct IP address, a changed resolver, a changed `/etc/hosts`, a forged `Host` header, domain fronting, UDP outside DNS, and QUIC. The list of each test and its result is in [Network reference](sandbox/network-reference.md). The mechanism is in [About the network of a sandbox](sandbox/network.md).

### No route to the Host

The sandbox has no network route to the Host. It has one vsock channel to the Daemon. The Daemon decides which services are at the other end. Each service is an explicit choice. A service on the Host that the Daemon does not relay does not exist for the sandbox.

The tests tried to reach the gateway, the Host name of msb, private addresses and the cloud metadata address. No attempt reached a peer. The sandbox also did not reach the MicroVM of an MCP Toolset.

In the other direction, no port is open outside the Host. But one loopback port exists: msb binds the SSH port of each sandbox on `127.0.0.1` of the Host. Each local process can reach this port. msb accepts only the keys in its file `~/.microsandbox/ssh/authorized_keys`.

## Secrets stay on the Host

A secret that enters the sandbox can leak. So la boiste keeps each secret out of the sandbox, in one of three ways.

| Secret | Where the real value stays | What the sandbox gets |
|---|---|---|
| API token for a declared domain | Host | A secret placeholder. msb puts the real value in the HTTP headers to the declared host only. Tested only for an MCP Toolset, not for an agent in the sandbox. |
| Registry credentials | Host, in the registry proxy | A token of the registry proxy, for this sandbox only. |
| SSH private key | Host SSH agent | Signatures, through the SSH agent filter, for the declared keys only. |

With these ways, an attacker in the sandbox can use a secret while the environment runs. The attacker can ask for a signature, or send a request with the token to the declared host. But the attacker cannot take the secret away. When the environment stops, the access stops.

The secret placeholders are not a general protection for the tokens of the agents yet. The tests used them for an MCP Toolset only. The detail of each source is in [Secrets reference](sandbox/secrets.md).

## The open registry proxy

By default, the registry proxy serves every public registry. This is a product choice, not a defect.

A container engine pulls images from many registries. A closed proxy makes the user declare each registry before each new image. This friction is high, and the risk of a pull is low.

The cost is a second channel out of the sandbox, outside the egress allow list. This channel accepts only the registry API paths. Push goes only to the declared repositories. But an attacker in the sandbox can pull from a public registry that the attacker controls, and the requests can carry data. The rules of the proxy are in [Network reference](sandbox/network-reference.md#registry-proxy).

## Accepted choices and limits

Each limit below is a choice or a known gap. None is a defect that la boiste hides.

- **Root in the sandbox.** The agent can be root through the group `docker`. It can read the token of the registry proxy. The MicroVM is the boundary.
- **TLS interception.** msb decrypts the HTTPS of the sandbox. The effect on a client that pins a certificate is not tested.
- **Signatures while the environment runs.** A compromised sandbox can ask the SSH agent filter for signatures with a declared key. It cannot get the private key.
- **Git push over SSH.** A push to a real forge over SSH is not tested. The egress filter is for HTTP and TLS, so it can block SSH to the forge.
- **New host key at each sandbox.** Each new sandbox has a new SSH host key. The detail is in [Daemon reference](daemon/reference.md).
- **OAuth of MCP servers.** This is out of the scope of la boiste. See [Secrets reference](sandbox/secrets.md#oauth-of-mcp-servers).
- **State of msb on the Host.** The CLI writes only in the state directory. msb keeps its own state in `~/.microsandbox`: images, volumes, snapshots and the disk of the builder. A full clean-up of the Host also needs msb.
- **Tests.** The tests ran once, on one Mac, with msb 0.8.5. The results have no statistics. The full list of the items that are not tested is in [Platforms](platforms.md#not-tested).

## What la boiste does not do

La boiste does not check what the agent writes in the project. It does not read the content of the requests to a declared domain. A declared domain is trusted for everything that the sandbox sends to it.

So the allow list is the main decision of the user. Each domain in the list is a place where the agent can send data. A short list is a small risk.

## See also

- [About the network of a sandbox](sandbox/network.md)
- [Secrets reference](sandbox/secrets.md)
- [How to allow a domain](sandbox/how-to-allow-a-domain.md)
- [How to sign commits from the sandbox](sandbox/how-to-sign-commits.md)
- [About the technical choices](technical-choices.md)

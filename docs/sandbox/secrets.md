---
titre: Secrets reference
statut: draft
date: 2026-12-20
auteur: Alexandre
---

# Secrets reference

This document lists the secrets of an environment, the place where each secret lives, and the limits of each mechanism. The terms are in the [Glossary](../glossary.md). The sources of a secret value (environment, command, store) are in [CLI and the Host](../cli/host-integration.md#secret-sources).

All facts come from tests on one Mac with Apple Silicon and msb 0.8.5. Each test ran once. The results have no statistics.

## Summary

| Secret | Real value lives in | The MicroVM holds | Used by |
|---|---|---|---|
| Registry credential | The Daemon, on the Host | Nothing | Registry proxy |
| Proxy token | The state directory, and the configuration of the container engine in the sandbox | The token | Container engine |
| CA key of the registry proxy | The state directory | The CA certificate only | Registry proxy |
| SSH private key | The Host SSH agent | Nothing | SSH agent filter |
| API token of an MCP server | The Host, then msb | A secret placeholder | msb secret substitution |
| File credential of an MCP server | A Host file | A read-only mount of the file | MCP server |
| OAuth secret of an MCP server | The MCP Toolset MicroVM | The secret | Out of scope |

## Registry credentials

| Item | Value |
|---|---|
| Place | Memory of the Daemon |
| In the sandbox | Never. Tests scanned the files of the sandbox, the client errors, the proxy answers and the proxy log. |
| Use | The registry proxy adds the credential to the requests to the configured registry. |
| Renewal | After a 401 answer, for the command and store sources |
| Missing value at start | The Daemon skips the registry and writes a warning in its log. Pulls and pushes to that registry fail. |

The network rules of the proxy are in the [Network reference](network-reference.md#registry-proxy).

## Proxy token and CA

| Item | Value |
|---|---|
| Proxy token | One for each sandbox |
| Proxy token in the sandbox | In the configuration of the container engine. A user of the docker group can read it. |
| CA key | Stays in the state directory, mode 0600 |
| CA certificate | Written in the trust store of the sandbox |
| Containers and `RUN` steps | Do not get the proxy token |
| Access to the state directory | Mode 0700. A process of the same Host user can read the token and use the Host socket. |

The proxy token does not stop a process in the sandbox. Any process that can use the container engine can push to the declared repositories.

## SSH private keys

| Item | Value |
|---|---|
| Place | The Host SSH agent |
| In the sandbox | Never. A test scanned the sandbox for the private key and did not find it. |
| Access from the sandbox | Signing requests with the declared keys, through the SSH agent filter |
| Effect of a compromised sandbox | The attacker can ask for signatures while the environment runs. The attacker cannot copy the key. |

The rules of the filter are in the [Daemon reference](../daemon/reference.md#ssh-agent-filter).

## Secret placeholders

msb replaces a secret placeholder with the real value on the way out of a MicroVM. The tests used this mechanism only for the API token of an MCP server, in an MCP Toolset. They did not test it for an agent in the sandbox. Do not use this section as a guarantee for the tokens of an agent.

### Behavior

| Item | Value |
|---|---|
| Value in the MicroVM | The placeholder, in an environment variable |
| Value on the Host | The real value, held by msb |
| Substitution | In the HTTP headers of requests to the declared host only |
| Placeholder in a query string or a body | Sent unchanged. The real value does not leave. |
| Requirement | TLS interception, so that msb can read the headers |
| Placeholder sent to an undeclared host | msb refuses the request with HTTP 403 and the code `secret_policy_denied`. The other host gets nothing. |
| Redirect to another host | The second request gets the same 403. |
| Plain HTTP with the placeholder | The same 403 |
| HTTPS with a certificate that msb does not trust | Connection reset. No real value leaves. |
| Real value in the state of msb on the Host | Not found. The scan covered the database, the run files, the sandboxes, the TLS files and the volumes of msb. It did not cover the binaries, the libraries, the cache and the SSH files. |
| Real value in the logs of msb | Not found. The logs show the variable name and the placeholder. |

### Constraints

- The placeholder must be safe in a URL. A client that encodes a `$` as `%24` breaks the substitution.
- The real value of a secret from the environment source is gone after a reboot of the Host. A process that starts without that environment has no value. The store source can prevent this, but it is not tested for msb secrets.

### Limits

| Limit | Effect |
|---|---|
| Reflection | If the declared host sends the `Authorization` header back in its answer, the MicroVM reads the real value. |
| Violation action | msb has three actions: block, block and log, block and stop the MicroVM. The action that la boiste uses is not decided. |
| Untested | A wildcard in the declared hosts, `Authorization: Basic`, HTTP/2 |

## File credentials of an MCP server

An MCP server can need a credential file, for example a kubeconfig token. msb mounts the Host file in the MCP Toolset MicroVM.

| Item | Value |
|---|---|
| Mode | Read-only, also for root |
| Change on the Host, same file | Visible at once, with no restart |
| Change on the Host by rename, single-file mount | Visible at once |
| Change on the Host by rename, directory mount | The file is missing for about 5 s, until a directory listing |
| Single-file mount | Shows only its file |
| Owner in the MicroVM | Root by default. A Host file with mode 0600 is then not readable by another user. The owner can be set. |
| Absolute symlink in a mounted directory | Shows its target, a Host path, in the MicroVM |

Mount each credential file alone. A directory mount can miss a file after a rename.

## OAuth of MCP servers

The OAuth secrets of an MCP server live in the MCP Toolset MicroVM. This is a technical limit: they are out of the scope of la boiste, and la boiste does not protect them. If you do not want to use OAuth, use an MCP server that you configure in another way. An example is an API token in a secret placeholder.

## Unknown

This table gives only the secret items. Secret placeholders for an agent in the sandbox and the other global items are in [Platforms](../platforms.md#not-tested).

| Item | State |
|---|---|
| Secret placeholders after a snapshot restore | Not documented by msb |
| Store source for msb secrets | Not tested |
| Places of the Host that the scan did not cover | Not tested |

## See also

- [CLI and the Host](../cli/host-integration.md#secret-sources): the secret sources.
- [Network reference](network-reference.md)
- [About the network of a sandbox](network.md#the-cost-of-tls-interception): why msb reads the HTTPS traffic.
- [About the components and how they communicate](../architecture.md#why-credentials-and-keys-stay-on-the-host)

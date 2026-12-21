---
titre: Secrets reference
statut: draft
date: 2026-12-20
auteur: Alexandre
---

# Secrets reference

This document lists the secrets of an environment, the place where each secret lives, and the limits of each mechanism. The terms are in the [Glossary](../glossary.md). The sources of a value (`env`, `command`, `file`) are in [CLI and the Host](../cli/host-integration.md#value-sources).

All facts come from tests on one Mac with Apple Silicon and msb 0.8.5. Each test ran once. The results have no statistics. The product tests (`mise run test:mcp-vm`) found no real value in the frozen copy, the Daemon log, the state of msb, the `/proc` of the MicroVM and its files.

## Summary

| Secret | Real value lives in | The MicroVM holds | Used by |
|---|---|---|---|
| Registry credential | The Daemon, on the Host | Nothing | Registry proxy |
| Proxy token | The state directory, and the configuration of the container engine in the sandbox | The token | Container engine |
| CA key of the registry proxy | The state directory | The CA certificate only | Registry proxy |
| SSH private key | The Host SSH agent | Nothing | SSH agent filter |
| Value in `secrets`, for the sandbox or an MCP server | The Host, then msb | A secret placeholder | msb secret substitution, to the hosts in `sendTo` |
| Value in `env` | The Host, then the MicroVM | The value | Each process in the MicroVM, the agent included |
| Host file | A Host file | A mount of the file, `ro` by default or `rw` | Each process in the MicroVM |
| OAuth secret of an MCP server | The MCP Toolset MicroVM | The secret | Out of scope |

## Registry credentials

| Item | Value |
|---|---|
| Place | Memory of the Daemon |
| In the sandbox | Never. Tests scanned the files of the sandbox, the client errors, the proxy answers and the proxy log. |
| Use | The registry proxy adds the credential to the requests to the configured registry. |
| Renewal | After a 401 answer, for the `command` source |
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

## `env` and `secrets`

| Field | What the MicroVM holds | Who gets the real value |
|---|---|---|
| `env` | The value | Each process in the MicroVM, the agent included |
| `secrets` | An msb placeholder | The hosts in `sendTo`, in HTTP headers only |

A value in `env` can be a secret or not. The user decides. A name cannot be in `env` and in `secrets` of the same MicroVM. `sendTo` does not open the network: the host must also be in an allow list. Give each token the fewest rights that the task needs.

## Secret placeholders

msb replaces a secret placeholder with the real value on the way out of a MicroVM. The tests used this mechanism for the API token of an MCP server, in an MCP Toolset. [Experiment 10](../../experimentations/10-sandbox-secrets/RESULT.md) tested it for a simulated agent in the sandbox. [Experiment 11](../../experimentations/11-mcp-aggregator/RESULT.md) checked that a stdio server process that the msb SDK starts gets the placeholder, not the real value. A real agent session is not tested.

### Behavior

| Item | Value |
|---|---|
| Value in the MicroVM | The placeholder, in an environment variable. La boiste sets the placeholder `LB_PH_<NAME>`, for example `LB_PH_API_TOKEN`. The default placeholder of msb starts with `$` (`$MSB_<NAME>`), and la boiste does not use it. |
| Value in an `msb ssh` session | The same placeholder. The secret works from the session. |
| Value for root in the sandbox | The placeholder. Root found no real value in the environment, the command lines or the files of the MicroVM. |
| Value on the Host | The real value, held by msb |
| Substitution | In the HTTP headers of requests to the declared host only. Tested: `Authorization: Bearer`, a custom header (`x-api-key`), and `Authorization: Basic`, where msb replaced the placeholder inside the base64 text. |
| Shaped placeholder | A placeholder with the prefix and the length of a real key worked, for example `sk-ant-api03-` and 40 `X`. |
| Placeholder in a query string or a body | Sent unchanged. The real value does not leave. |
| Requirement | TLS interception, so that msb can read the headers |
| Placeholder sent to an undeclared host | In the experiments, msb refused the request with HTTP 403 and the code `secret_policy_denied`. With the network configuration of la boiste (`HTTPConfig{}`), the sandbox gets a connection reset and no 403. The other host gets nothing. |
| Redirect to another host | Refused (403 in the experiments, a reset with la boiste). |
| Plain HTTP with the placeholder | Refused in the same way |
| HTTPS with a certificate that msb does not trust | Connection reset. No real value leaves. |
| Real value in the state of msb on the Host | Not found. The scan covered the database, the run files, the sandboxes, the TLS files and the volumes of msb. It did not cover the binaries, the libraries, the cache and the SSH files. |
| Real value in the logs of msb | Not found. The logs show the variable name and the placeholder. |

### Constraints

- The placeholder must be safe in a URL. A client that encodes a `$` as `%24` breaks the substitution. The placeholder `LB_PH_<NAME>` holds no `$`.
- The placeholder works only in HTTP headers. A use of the secret that is not HTTP, for example `git` over SSH or a signature, gets the placeholder and fails.
- A tool that checks the format of a key sees the placeholder. A shaped placeholder can pass such a check. The check of a real tool is not tested.
- `Authorization: Basic` is the header that `git` builds over HTTPS. `git` itself did not run in the test.
- The real value of a secret from the `env` source is gone after a reboot of the Host. A process that starts without that environment has no value. A `command` or `file` source avoids this.

### Limits

| Limit | Effect |
|---|---|
| Reflection | If the declared host sends the `Authorization` header back in its answer, the MicroVM reads the real value. A test with an echo host showed the real value in the answer. |
| Query string | The placeholder stays in a query string. The real value goes in headers only. |
| Local HTTPS endpoint in `sendTo` | Not testable. msb needs port 443 and la-boiste has no option for an upstream CA. |
| Use at the allowed host | The placeholder hides the value. It does not limit the requests. The agent can use the secret at the allowed host. |
| Violation action | msb has three actions: block, block and log, block and stop the MicroVM. The action that la boiste uses is not decided. |
| Untested | A wildcard in the declared hosts, HTTP/2, a real agent session |

## Host files

A MicroVM can need a credential file, for example a kubeconfig token for an MCP server. A mount of kind `file` gives one Host file to one MicroVM: the sandbox or an MCP server. The CLI has no special rule for any path, `.ssh` included.

| Item | Value |
|---|---|
| Mode | `ro` by default, read-only also for root. With `rw`, the MicroVM can change the file on the Host. A test on 2026-12-20 showed that both modes work. |
| Change on the Host, same file | Visible at once, with no restart |
| Change on the Host by rename, single-file mount | Visible at once |
| Change on the Host by rename, directory mount | The file is missing for about 5 s, until a directory listing |
| Single-file mount | Shows only its file |
| Owner in the MicroVM | Root by default. A Host file with mode 0600 is then not readable by another user. msb can set the owner, but the schema has no owner field. |
| Absolute symlink in a mounted directory | Shows its target, a Host path, in the MicroVM |

Mount each credential file alone. A directory mount can miss a file after a rename.

## OAuth of MCP servers

The OAuth secrets of an MCP server live in the MCP Toolset MicroVM. This is a technical limit: they are out of the scope of la boiste, and la boiste does not protect them. If you do not want to use OAuth, use an MCP server that you configure in another way. An example is an API token in a secret placeholder.

## Unknown

This table gives only the secret items. A real agent session and the other global items are in [Platforms](../platforms.md#not-tested).

| Item | State |
|---|---|
| Secret placeholders after a snapshot restore | Not documented by msb |
| Owner of a mounted file, for a user that is not `root` | The schema has no owner field. |
| Places of the Host that the scan did not cover | Not tested |

## See also

- [CLI and the Host](../cli/host-integration.md#value-sources): the value sources.
- [Network reference](network-reference.md)
- [About the network of a sandbox](network.md#the-cost-of-tls-interception): why msb reads the HTTPS traffic.
- [About the components and how they communicate](../architecture.md#why-credentials-and-keys-stay-on-the-host)

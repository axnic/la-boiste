# Secrets reference

This document lists the secrets of a sandbox, the place where each secret lives, and the limits of each mechanism. The terms are in the [Glossary](../glossary.md). The sources of a value (`env`, `command`, `file`) are in [CLI and the Host](../cli/host-integration.md#value-sources).

All facts are for an Apple Silicon Host and msb 0.8.5. The product tests found no real value in the frozen copy, the Daemon log, the state of msb, the `/proc` of the MicroVM or its files. They did not search the cache, the binaries and the SSH files of msb (see [Unknown](#unknown)). msb keeps the real values in the login keychain of the Host (see [Keychain item of msb](#keychain-item-of-msb)).

> **In short.** A value in `secrets` enters the MicroVM as a placeholder, `LB_PH_<NAME>`. msb puts the real value in the HTTP headers of requests to the hosts in `sendTo` only. Root in the sandbox finds no real value. The agent can still use the secret at the declared host, and a host that sends a header back gives the real value to the MicroVM. A value in the `env` field, a Host file and the sign-in token of an agent CLI are readable in the MicroVM. The `env` source of a secret (`from: env:`) is different: the secret stays a placeholder. Registry credentials and SSH private keys stay on the Host. The fields are in [The `secrets` field](#the-secrets-field).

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
| Sign-in of an agent CLI (OAuth token of Claude Code, Codex and others) | The files of the volume of the agent, in the sandbox, and in the folder of that volume on the Host | The token, readable | The agent CLI, and each process in the sandbox |

### Keychain item of msb

msb writes generic password items in the login keychain of the Host: service `dev.microsandbox.managed-secret`, account `msb-managed/<uuid>/<uuid>/<uuid>`. msb 0.8.5 does not document them. Verified with msb 0.8.5 ([experiment 14](../experimentations/14-keychain-item/RESULT.md)):

| Case | Items |
|---|---|
| A Boistefile with no `secrets` | No item and no dialog |
| `start` that creates the main MicroVM | One item for each secret. It holds the value of that secret. |
| `stop`, then `start` of the same sandbox | No item added or changed |
| `start` that replaces the main MicroVM | The old items are deleted, with no dialog. |
| `msb remove` | One dialog for each item. **Allow** deletes the item. **Deny** keeps it, and the command still prints `Removed` with exit code 0. See [Remove the keychain items](how-to-remove-a-sandbox.md#remove-the-keychain-items-that-stay). |

Not known: `la-boiste remove`, and a change of the value of a secret with no other change.

macOS can ask for the keychain password for `la-boiste` and an item. Click **Always Allow**, once for each version of la boiste (cause given by the maintainer, not known: each new binary has a new code signature). The prompt after a new binary is not known.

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
| Access to the state directory | Mode 0700. A process of the same Host user can read the token and use the [Host socket](../glossary.md#host-socket). |

The proxy token does not stop a process in the sandbox. Any process that can use the container engine can push to the declared repositories.

## SSH private keys

| Item | Value |
|---|---|
| Place | The Host SSH agent |
| In the sandbox | Never |
| Access from the sandbox | Signing requests with the declared keys, through the SSH agent filter. The filter signs any data, so a declared key can also authenticate an SSH connection. |
| Effect of a compromised sandbox | The attacker can ask for signatures while the sandbox runs, and log in where the key is registered. The attacker cannot copy the key. |

The rules of the filter are in the [Daemon reference](../daemon/reference.md#ssh-agent-filter).

## `env` and `secrets`

| Field | What the MicroVM holds | Who gets the real value |
|---|---|---|
| `env` | The value | Each process in the MicroVM, the agent included |
| `secrets` | An msb placeholder | The hosts in `sendTo`, in HTTP headers only |

A value in `env` can be a secret or not. The user decides. Give each token the fewest rights that the task needs.

### The `secrets` field

`secrets` is a field of `sandbox` and of each MCP server with an image (`toolset.mcp.servers.<name>`). A Host server takes `env` only. Each key is the name of the variable in the MicroVM. The schema is `#Secrets` in [`schema.cue`](../../internal/config/schema.cue).

| Field | Required | Value |
|---|---|---|
| The key | Yes | A variable name: a letter or `_`, then letters, digits or `_`. A name cannot be in `env` and in `secrets` of the same MicroVM. |
| `from` | Yes | One source: `env`, `command` or `file`. See [Value sources](../cli/host-integration.md#value-sources). |
| `sendTo` | Yes | A set of at least one domain. An empty set is an error. A port or an IP address is an error. `*.domain` is accepted: what it matches is not known. |

Rules:

- `sendTo` does not open the network. Each host of `sendTo` must also be in the allow list of the same MicroVM, on any port. Else the configuration is refused: `check` fails on the Secrets line with `a sendTo host must also be open in allowOutbound: no rule opens <host>`.
- `check` gives a warning for a `sendTo` host with no HTTPS rule (port 443, TCP).
- `plan` shows each secret by name, source and `send_to`, never its value.

A key that only an MCP server uses goes in the `secrets` of that server (`toolset.mcp.servers.<name>.secrets`). Then the sandbox holds no placeholder of the key: the agent uses the key only through the tools of the server. Each process in the sandbox can call these tools: the MCP servers have no authentication (see [Channels](../security-model.md#channels-that-are-not-in-allowoutbound)). A key in `sandbox.secrets` is a placeholder in the sandbox: the agent can send any request with it to the hosts in `sendTo`.

```cue
sandbox: secrets: GH_TOKEN: {
	from: file: "~/.config/la-boiste/github-token"
	sendTo: {"github.com": true}
}
```

A key for an API of your own has the same form. Its host is in `sendTo` and in the allow list:

```cue
sandbox: {
	allowOutbound: "api.example.com:443": true
	secrets: API_KEY: {
		from: file: "~/.config/la-boiste/api-key"
		sendTo: {"api.example.com": true}
	}
}
```

A program reads the placeholder from the environment (for example `process.env.API_KEY`) and sends it in a header. msb replaces it in the header. Not known: that a session of `la-boiste ssh` has the variable. Check it with `echo $API_KEY` first (see [Environment variables](reference.md#environment-variables)). In the sandbox:

```sh
curl -sS -H "Authorization: Bearer $API_KEY" https://api.example.com/<path>
```

## Secret placeholders

msb replaces a secret placeholder with the real value on the way out of a MicroVM: the sandbox or an MCP Toolset. A stdio server process that the msb SDK starts gets the placeholder, not the real value.

### Behavior

| Item | Value |
|---|---|
| Value in the MicroVM | The placeholder, in an environment variable. La boiste sets the placeholder `LB_PH_<NAME>`, for example `LB_PH_API_TOKEN`. The default placeholder of msb starts with `$` (`$MSB_<NAME>`), and la boiste does not use it. |
| Value in an `msb ssh` session | The same placeholder in a process that inherits the environment of the MicroVM. For a session of `la-boiste ssh`, see [Environment variables](reference.md#environment-variables): not known. |
| Value for root in the sandbox | The placeholder. Root finds no real value in the environment, the command lines or the files of the MicroVM. |
| Value on the Host | The real value, held by msb |
| Substitution | In the HTTP headers of requests to the declared host only: for example `Authorization: Bearer`, a custom header (`x-api-key`), and `Authorization: Basic`, where msb replaces the placeholder inside the base64 text. |
| Shaped placeholder | msb accepts a placeholder of another shape, for example `sk-ant-api03-` and 40 `X`, but la boiste always sets `LB_PH_<NAME>` and has no field for it. |
| Placeholder in a query string or a body | Sent unchanged. The real value does not leave. |
| Requirement | TLS interception, so that msb can read the headers |
| Placeholder sent to an undeclared host | With msb alone, msb refuses the request with HTTP 403 and the code `secret_policy_denied`. With the network configuration of la boiste (`HTTPConfig{}`), the sandbox gets a connection reset and no 403. An MCP server MicroVM keeps the HTTP 403 of msb: la boiste turns on the answer of msb for it (from the code, not known on a MicroVM). The other host gets nothing. |
| Redirect to another host | Refused (403 with msb alone, a reset with la boiste). |
| Plain HTTP with the placeholder | Refused in the same way |
| HTTPS with a certificate that msb does not trust | Connection reset. No real value leaves. |
| Real value in the state of msb on the Host | None in the database, the run files, the sandboxes, the TLS files and the volumes of msb. |
| Real value in the logs of msb | None. The logs show the variable name and the placeholder. |

### Constraints

- The placeholder must be safe in a URL. A client that encodes a `$` as `%24` breaks the substitution. The placeholder `LB_PH_<NAME>` holds no `$`.
- The placeholder works only in HTTP headers. A use of the secret that is not HTTP, for example `git` over SSH or a signature, gets the placeholder and fails.
- A tool that checks the format of a key sees the placeholder, and can refuse it (see [Behavior](#behavior)).
- `Authorization: Basic` is the header that `git` builds over HTTPS.
- The real value of a secret from the `env` source is gone after a reboot of the Host. A process that starts without that environment has no value. A `command` or `file` source avoids this.

### Limits

| Limit | Effect |
|---|---|
| Reflection | If the declared host sends a request header back in its answer, the MicroVM reads the real value. La boiste gives msb no list of header names, so msb replaces the placeholder in every header, not only `Authorization`. An attacker can put the placeholder in any header that the host echoes. To check one URL of a host, run in the sandbox `curl -sS -i -H "X-Lb-Check: $NAME" https://<host>/<path> \| grep -i x-lb-check`, where `NAME` is the name of the secret. A line in the output shows that the host sends the header back. The command uses `curl` of the managed image. It checks one URL only. Not known on a MicroVM. |
| Query string | The placeholder stays in a query string. The real value goes in headers only. |
| Local HTTPS endpoint in `sendTo` | Not possible. msb needs port 443 and la-boiste has no option for an upstream CA. |
| Use at the allowed host | The placeholder hides the value. It does not limit the requests. The agent can use the secret at the allowed host. |
| Violation action | msb has three actions: block, block and log, block and stop the MicroVM. La boiste sets block and log, the default of msb 0.8.5, so that a new version of msb cannot change it. With the network configuration of la boiste, the sandbox then gets a connection reset (see [Behavior](#behavior)). The reset was seen with the default of msb 0.8.5. A unit test checks the setting. msb logs a refused placeholder: two WARN lines, read with `msb logs <vm> --source all --debug`, seen in an MCP server MicroVM ([experiment 05](../experimentations/05-mcp-secrets/RESULT.md)). Not known in a sandbox of `la-boiste`. |
| HTTP/2 | Not known. msb does not document the substitution in HTTP/2, or which HTTP versions its TLS interception offers. The expected failure is a request that keeps the placeholder, and the server refuses it. The real value is in msb only, and msb adds it only for a host in `sendTo`: a real value sent to another host would need a defect of msb. To exclude HTTP/2 for a test, use `curl --http1.1`. |
| Unknown | A wildcard in the declared hosts |

## Host files

A MicroVM can need a credential file, for example a kubeconfig token for an MCP server. A mount of kind `file` gives one Host file to one MicroVM: the sandbox or an MCP server. The CLI has no special rule for any path, `.ssh` included.

| Item | Value |
|---|---|
| Mode | `ro` by default, read-only also for root. With `rw`, the MicroVM can change the file on the Host. Both modes work on msb 0.8.5. |
| Change on the Host, same file | Visible at once, with no restart |
| Change on the Host by rename, single-file mount | Visible at once |
| Single-file mount | Shows only its file |
| Owner in the MicroVM | Root by default. A Host file with mode 0600 is then not readable by another user. msb can set the owner, but the schema has no owner field. |

Mount each credential file alone. `check` refuses a folder: see [Volumes and Host files](../security-model.md#volumes-and-host-files).

## Sign-in of an agent CLI

An agent CLI signs in with an OAuth flow: you open a URL in the browser of the Host, and the CLI keeps a token. `agentic.<harness>.#use` keeps this token in the volume of the harness, for example `/home/agent/.claude`, so that it survives a rebuild. La boiste does not hide this token.

| Item | Value |
|---|---|
| Place | The files of the volume of the agent. A `dir` volume is also a folder of the Host, in the state of msb. |
| Who can read it | The agent and each process in the sandbox |
| Risk | An agent that follows hostile instructions can send the token to an allowed host. The hosts of the harness accept data for any account (class A in [About the security model](../security-model.md#hosts-of-the-helpers-that-any-third-party-can-use)). |
| Revocation | In the account of the provider. A new sign-in replaces the token. |

An alternative is an API key in `secrets`, if the agent CLI reads its key from a variable. The sandbox then holds a placeholder only. Not known: la boiste did not test an agent CLI with a placeholder, and an agent CLI can refuse a key that does not look like a real key. A [shaped placeholder](#behavior) can pass such a check.

| Agent CLI | Sign-in without a browser in the sandbox | API key mode | Status |
|---|---|---|---|
| Claude Code | `claude auth login` shows a URL. Open it on the Host and paste the code. See [How to sign in to Claude Code](how-to-sign-in-to-claude-code.md). | Declare `ANTHROPIC_API_KEY` in `secrets` with `sendTo: {"api.anthropic.com": true}`. The documentation of Claude Code gives these hosts: `api.anthropic.com` for the API requests, the feature flags and the telemetry; `claude.ai` and `platform.claude.com` for the sign-in of an account. Its first-run check tests `api.anthropic.com` and `platform.claude.com`. | The sign-in with the pasted code was seen, with no command recorded. The API key mode with `api.anthropic.com` only is not known. |
| Codex | `codex login --device-auth` (device code; turn it on first in the security settings of ChatGPT). Or forward the callback port: `la-boiste ssh <name> -L 1455:localhost:1455`, then `codex login` in that session, and open the printed URL on the Host. | `printenv OPENAI_API_KEY \| codex login --with-api-key`. Codex keeps its credentials in `auth.json`, in its volume. In API key mode, `auth.json` holds the key that `codex login` reads, in the field `OPENAI_API_KEY`. With a key in `secrets`, this is the placeholder (from the [source of Codex](https://github.com/openai/codex/blob/main/codex-rs/login/src/auth/manager.rs), read on 2026-12-23). | Not known. The commands come from the [authentication page of Codex](https://learn.chatgpt.com/docs/auth), read on 2026-12-23. |

Sources: [Network access requirements of Claude Code](https://code.claude.com/docs/en/network-config#network-access-requirements), read on 2026-12-23.

## OAuth of MCP servers

The OAuth secrets of an MCP server live in the MCP Toolset MicroVM. This is a technical limit: they are out of the scope of la boiste, and la boiste does not protect them. If you do not want to use OAuth, use an MCP server that you configure in another way. An example is an API token in a secret placeholder. `toolset.mcp` runs local servers only, so a hosted server is not part of it. A hosted server that you declare in the agent CLI, with its domain in `allowOutbound`: not known.

## Unknown

This table gives only the secret items. The global items are in [Known limits](../security-model.md#known-limits).

| Item | State |
|---|---|
| Secret placeholders after a snapshot restore | Not documented by msb |
| Owner of a mounted file, for a user that is not `root` | The schema has no owner field. |
| The real value in the binaries, the libraries, the cache and the SSH files of msb | Unknown |

## See also

- [CLI and the Host](../cli/host-integration.md#value-sources): the value sources.
- [Network reference](network-reference.md)
- [About the network of a sandbox](network.md#the-cost-of-tls-interception): why msb reads the HTTPS traffic.
- [About the components and how they communicate](../architecture.md#why-credentials-and-keys-stay-on-the-host)

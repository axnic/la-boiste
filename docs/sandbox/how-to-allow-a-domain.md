# How to allow a domain

This guide shows how to let the sandbox reach a new domain, and how to find the cause when a request fails. At the end, the tool in the sandbox reaches the domain, and every other domain stays blocked.

The reasons for the network design are in [About the network of a sandbox](network.md). The full list of rules and errors is in the [Network reference](network-reference.md).

## What you need

- You have an environment that runs.
- You can open a session in the sandbox with `la-boiste ssh`.

## Decide if you need a domain

Some flows do not use the egress allow list. Do not declare a domain for them.

- **Container images.** The container engine pulls through the registry proxy, not through the egress allow list. See the [Network reference](network-reference.md#registry-proxy). A `RUN` step of a build and a running container do not use the proxy. Declare the domains that they reach.
- **MCP servers.** The agent calls an MCP server through the MCP service of the Daemon. Declare the domains of a server with an image in its own `allowOutbound`, or in `toolset.mcp.allowOutbound` for all servers. Not on the sandbox. La boiste does not filter the network of a Host server.
- **Services of the Host.** The sandbox has no route to the Host. A domain in the allow list does not change this.
- **A database or another TCP service that is not HTTP.** SSH and telnet to a domain rule work when strict mode is off (see [Open a port that is not HTTPS](#open-a-port-that-is-not-https-ssh-imaps-udp)). The `SSLRequest` of PostgreSQL worked with strict mode off (see [Strict mode](network-reference.md#strict-mode)). A full SQL login is not known. You can also run the service in the sandbox, for example in a container. See [Protocols that are not HTTP](network.md#protocols-that-are-not-http).

## Find the exact names

A tool often uses more names than its main domain. For example, a package manager can download files from a CDN with another name.

1. Read the documentation of the tool for the list of its domains.
2. Run the tool in the sandbox and read its errors. Each `Could not resolve host` error gives one missing name.

Package registries that a tool uses in the sandbox, when it runs:

| Registry | Hosts |
|---|---|
| PyPI (`pip`, `uv`) | `pypi.org`, `files.pythonhosted.org` |
| npm | `registry.npmjs.org` |
| Hugging Face (`huggingface_hub`) | `huggingface.co`. The file downloads use other hosts: not known. |

`uv` with no `--python` needs more hosts at run time, and `UV_PYTHON_DOWNLOADS=never` avoids it. See [Languages](../boiste-library.md#languages).

Declare each name. A declared domain does not cover its subdomains: the DNS proxy does not answer a subdomain that is not declared. The behavior of wildcard names is not known.

## Declare the domain

1. Choose the level of the rule. A level adds rules. For the rule that closes one, see [Rules](network-reference.md#rules).

   | Level | Field | Applies to |
   |---|---|---|
   | Root | `allowOutbound` | The sandbox and each MCP server |
   | Sandbox | `sandbox.allowOutbound` | The sandbox |
   | MCP servers | `toolset.mcp.allowOutbound`, or `allowOutbound` of one server | The MCP servers, or one server |

   The build has its own list, `build.allowOutbound`. The root list does not apply to a build.

2. Add the rule to the list, in `Boistefile.cue`. A rule is `target[:port][/udp]`. What a rule with no port opens is in [Rules](network-reference.md#rules). To open one port, add it:

   ```cue
   sandbox: allowOutbound: {"pypi.org:443": true, "files.pythonhosted.org:443": true}
   ```

   The products that you use (`agentic.claude.#use`, `scm.github.#use`) open their own hosts: do not repeat them. To remove one of them, set it to `null`, for example `"claude.ai:443": null`. To deny it, set it to `false` (see [Values of a rule](network-reference.md#values-of-a-rule)).

   The helper `boiste.#OnPort` limits a list of hosts to one port (see the [reference of the boiste library](../boiste-library.md#onport)):

   ```cue
   sandbox: allowOutbound: (boiste.#OnPort & {#port: 443, #hosts: ["files.pythonhosted.org"]}).out
   ```

   A private IP address, a CIDR block or `"@private": true` opens the local network. `plan` marks it, and `check` gives a warning (see [check](../cli/commands.md#check)). IP, CIDR and UDP rules worked (seen 2026-12-23, msb 0.8.5, no command recorded). For a server of the local network that has a name, write its name and `allowPrivateDomains: true`: see [Private domains](network-reference.md#private-domains).

3. Check the configuration:

   ```text
   la-boiste check
   ```

4. Read the plan. Make sure that the plan shows the new rule in the effective allow list:

   ```text
   la-boiste plan
   ```

5. Apply the change with `start`. msb applies the allow list when it creates the sandbox, so `start` creates a new sandbox. It does not build the images again. Until then, `status` reports a stale sandbox and the old rules stay:

   ```text
   la-boiste start
   ```

   A recreated sandbox keeps only the declared volumes. See [How to change an environment](../cli/how-to-change-an-environment.md) before you apply the change.

## Open a port that is not HTTPS (SSH, IMAPS, UDP)

A domain rule on a port other than 443, or with `/udp`, needs the strict mode of the filter off. See [Strict mode](network-reference.md#strict-mode). Choose one way.

- **Domain rule (recommended).** In auto mode, strict mode goes off for this machine. A name that shares an address with the domain then passes too, on ports other than 80 and 443. HTTP and HTTPS still check the name.

  ```cue
  allowOutbound: {"chat.shazow.net:22": true}
  ```

  `check` shows the cause:

  ```text
  sandbox: strict is off, because of these rules: chat.shazow.net:22. A domain rule then applies to the addresses of the domain, and a name that shares an address with it passes too, on ports other than 80 and 443. HTTP and HTTPS still check the name. This is the expected way for SSH or a database (https://github.com/axnic/la-boiste/blob/main/docs/sandbox/network-reference.md#strict-mode)
  ```

- **IP or CIDR rule.** Strict mode stays on. The address can change, and then the rule is out of date. The name of the server [does not resolve](network-reference.md#rules).

  ```cue
  allowOutbound: {"104.131.112.139:22": true}
  ```

To refuse every rule that needs strict mode off, set `strict: true` on the sandbox. `check` then lists the rules that do not work, and its result line counts them (see [check](../cli/commands.md#check)).

The image has no `nc` and no `openssl`. To test a protocol, use `curl telnet://<host>:<port>`, `curl imaps://<host>:993`, or `ssh <host>`. A TCP connection that opens proves nothing: with strict mode on, it can open, then close before the first data.

## Check the result

Open a session in the sandbox:

```text
la-boiste ssh
```

Send a request to the new domain, then to a domain that you did not declare:

```text
curl -sS -o /dev/null -w '%{http_code}\n' https://<new domain>/
curl -sS -o /dev/null -w '%{http_code}\n' https://<undeclared domain>/
```

The first request returns an HTTP status from the real server. The second request fails with `Could not resolve host`.

## Diagnose a denied request

msb keeps no record of denied requests on the Host, except a placeholder sent to a wrong host (see [Violation action](secrets.md#limits)). `la-boiste logs` does not show them. A denied request is a connection error in the tool, not an HTTP status. Read the error in the sandbox:

1. Run the request again with `curl -v` in the sandbox. Read each host in the output, for example a redirect to a CDN.
2. Find the error in the [Network reference](network-reference.md#errors-that-a-client-sees). `Could not resolve host` means that the name is not declared: declare it, then run `la-boiste start`. If the name is declared with a port, make sure that the port is the one that the tool uses.
3. If the name is in the plan and the request still fails, run `la-boiste status`. If it reports a stale sandbox, run `la-boiste start`: a change applies only when `start` creates the new sandbox.

## Related

- [Network reference](network-reference.md): the rules, the errors and the blocked paths.
- [About the network of a sandbox](network.md): why the filter works on names.
- [How to change an environment](../cli/how-to-change-an-environment.md): which command applies a change.
- [CLI commands](../cli/commands.md)
- [How to troubleshoot la boiste](../cli/troubleshooting.md)

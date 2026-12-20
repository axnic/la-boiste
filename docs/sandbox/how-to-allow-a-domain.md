---
titre: How to allow a domain
statut: draft
date: 2026-12-20
auteur: Alexandre
---

# How to allow a domain

This guide shows how to let the sandbox reach a new domain, and how to find the cause when a request fails. At the end, the tool in the sandbox reaches the domain, and every other domain stays blocked.

> **Limit:** A new domain needs a rebuild. la boiste gives the allow list to msb when it creates the sandbox. A change of the allow list while the sandbox runs is not tested. See [Platforms](../platforms.md#not-tested).

The reasons for the network design are in [About the network of a sandbox](network.md). The full list of rules and errors is in the [Network reference](network-reference.md).

## What you need

- You have an environment that runs.
- You can open a session in the sandbox with `la-boiste ssh`.

## Decide if you need a domain

Some flows do not use the egress allow list. Do not declare a domain for them.

- **Container images.** The container engine pulls through the registry proxy, not through the egress allow list. See the [Network reference](network-reference.md#registry-proxy). A `RUN` step of a build and a running container do not use the proxy. Declare the domains that they reach.
- **MCP servers.** The agent calls an MCP server through the Daemon. Declare the domains of the MCP server on its MCP Toolset, not on the sandbox.
- **Services of the Host.** The sandbox has no route to the Host. A domain in the allow list does not change this.

## Find the exact names

A tool often uses more names than its main domain. For example, a package manager can download files from a CDN with another name.

1. Read the documentation of the tool for the list of its domains.
2. Run the tool in the sandbox and read its errors. Each `Could not resolve host` error gives one missing name.

Declare each name. A declared domain does not cover its subdomains: the DNS proxy did not answer a random subdomain of a declared domain in the tests. The support of wildcard names is not tested.

## Declare the domain

1. Add the domain to the allowed domains, in the configuration of the environment.
2. Check the configuration:

   ```text
   la-boiste check
   ```

3. Read the plan. Make sure that the plan shows the new domain:

   ```text
   la-boiste plan
   ```

4. Apply the change with a rebuild. la boiste gives the allow list to msb when it creates the sandbox:

   ```text
   la-boiste rebuild
   ```

   A rebuild keeps only the declared volumes. See [How to change an environment](../cli/how-to-change-an-environment.md) before you rebuild.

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

msb keeps no record of denied requests on the Host, and `la-boiste logs` does not show them. A denied request is a connection error in the tool, not an HTTP status. Read the error in the sandbox:

1. Run the request again with `curl -v` in the sandbox. Read each host in the output, for example a redirect to a CDN.
2. Find the error in the [Network reference](network-reference.md#errors-that-a-client-sees). `Could not resolve host` means that the name is not declared: declare it, then rebuild.
3. If the name is in the plan and the request still fails, make sure that you did the rebuild. A change without a rebuild does not apply.

## Related

- [Network reference](network-reference.md): the rules, the errors and the blocked paths.
- [About the network of a sandbox](network.md): why the filter works on names.
- [How to change an environment](../cli/how-to-change-an-environment.md): which command applies a change.
- [CLI commands](../cli/commands.md)
- [How to troubleshoot la boiste](../cli/troubleshooting.md)

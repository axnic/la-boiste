---
titre: POC - MCP aggregator for servers in micro-VMs
statut: run 3 done, 15 PASS, 0 FAIL
date: 2026-12-20
auteur: Alexandre
---

# POC - MCP aggregator for servers in micro-VMs

> [!NOTE] \
> Run 3 gave 15 PASS and 0 FAIL. One aggregator on the Mac served the tools of two servers on one URL, with the names `<server>_<tool>` (A3, A4). One server used stdio and one used HTTP, each in its own MicroVM. The stdio path used `ExecStream` of the msb SDK, with no `socat` in the image (A1). A dead server lost its tools, and a call to it gave a tool error that named it. Its tools came back in the same session of the client, with `notifications/tools/list_changed` (A5 to A8). A call over the time limit gave an error that named the server (A10). A stdio process held the placeholder of a secret, not the real value (A9).
> The same URL gave the resources and the templates of both servers with the URI `boiste://<server>/<original URI>`, and a read gave the original text (A11, A12). Only the subscribed client got `resources/updated` (A13). The resources of a dead server left and came back (A14).
> Limit: no real agent ran. A client of the MCP Go SDK stood for it. The client sessions on the URL used the protocol `2025-11-25`, and the backend sessions used `2026-07-28`. A client session in `2026-07-28` on the URL is not tested. See [RESULT.md](RESULT.md).
> The design and the tests are in [DESIGN.md](DESIGN.md).

## 1. Context and goal

In la boiste, each MCP server runs in its own MicroVM. The agent must see all the tools of all the servers through one URL. The [configuration spec](../../docs/specs/2026-12-20-configuration-and-cli-design.md#mcp-aggregator) gives this job to an aggregator: one MCP server, in Go, with the official MCP Go SDK. It shows the tools of each server with the name `<server>_<tool>`.

The aggregator must reach two kinds of servers ([spec, Servers](../../docs/specs/2026-12-20-configuration-and-cli-design.md#servers)):

- stdio: the aggregator runs the command in the MicroVM and uses its input and output through the msb SDK.
- HTTP: the aggregator connects to the port of the MicroVM.

[Experiment 04](../04-host-channel/RESULT.md) (T6) carried stdio through `socat` in the MCP image. An image of another person can have no `socat`. The spec asks to prove the path through the msb SDK, with no relay in the image.

The spec gives rules for the [failure of a server](../../docs/specs/2026-12-20-configuration-and-cli-design.md#failure-of-a-server). They are a proposal. Its [Experiment 2](../../docs/specs/2026-12-20-configuration-and-cli-design.md#experiment-2-the-aggregator) asks for a test before the code of the aggregator. This experiment does it.

The spec also gives rules for the [features of the servers](../../docs/specs/2026-12-20-configuration-and-cli-design.md#features-of-the-servers) other than tools. They are a proposal too. Its [Experiment 3](../../docs/specs/2026-12-20-configuration-and-cli-design.md#experiment-3-the-full-aggregator) tests all of them, in `experimentations/12-mcp-aggregator-full`. This experiment tests the rules for resources, resource templates and subscriptions before it, with the same rig.

The question: can one Go process serve the tools and the resources of a stdio server and of an HTTP server on one URL? Each server is in its own MicroVM. Can the session of the agent stay alive when a server dies and comes back?

The author has five goals:

1. The agent sees the tools of both servers, with their prefixes, on one URL, and calls them.
2. stdio works through the msb SDK, with no `socat` and no shell relay in the image.
3. A dead server does not stop the aggregator or the other server. Its tools come back with no new session of the agent.
4. The agent lists, reads and subscribes to the resources of the servers through the same URL. They go with a dead server and come back with it.
5. The result tells what the rules of the spec for the aggregator must be.

The steps of Experiment 2 map to the tests as follows:

| Step of Experiment 2 | Test | Coverage |
|---|---|---|
| One real agent connects to the URL | A3 | A test client with the MCP Go SDK, not a real agent. A real agent is a manual step ([section 4.5](#45-manual-check-with-a-real-agent-not-done)). |
| The agent calls one tool of each server | A4 | The test client |
| Kill the stdio server | A5 | The process in the VM, not the VM |
| Restart it | A6 | The same session of the test client |
| Repeat with the HTTP server | A7, A8 | The process in the VM, not the VM |
| Give a secret to the stdio server | A9 | The placeholder part only. [Experiment 10](../10-sandbox-secrets/RESULT.md) (S1) proved the real value at the declared host. |
| stdio through the msb SDK, not `socat` | A1 | The image has no `socat`. |

The steps of Experiment 3 that this experiment covers:

| Step of Experiment 3 | Test | Coverage |
|---|---|---|
| List the resources and the templates. Read one resource through its prefixed URI. | A11, A12 | The lists of both servers. The reads are on `everything` only. |
| Subscribe to a resource that changes. | A13 | Two clients: one subscribes, one does not. |
| Kill each server, then restart it. | A14 | `everything` only, and the resources only. A7 and A8 cover the tools. |

## 2. Decision recap

The author keeps these choices for the experiment:

- The aggregator is a prototype in the test program, on the Mac. It is not in the Daemon.
- It gives tools, resources and resource templates. It passes the subscriptions to resources. It gives no prompts and no other feature of the servers.
- A resource gets the URI `boiste://<server>/` followed by its original URI, with no encoding, as in the spec. Templates use the same rule.
- The stdio server is `@modelcontextprotocol/server-memory`. The HTTP server is `@modelcontextprotocol/server-everything` in `streamableHttp` mode. Both come from npm, in the image `node:24-alpine`.
- The aggregator talks to the stdio server through `Sandbox.ExecStream` of the msb SDK, with a stdin pipe. No `socat`, no shell relay. It starts the HTTP server with `ExecStream` too, with no stdin, so it sees the exit of each server process.
- A client of the MCP Go SDK, with one long session, stands for the agent.

Validation table. The tests are in [DESIGN.md](DESIGN.md#7-test-scenarios). The statuses are from one run: see [RESULT.md](RESULT.md).

| Requirement of the author | Tests | Status |
|---|---|---|
| The aggregator speaks MCP to a stdio server through the msb SDK, with no `socat` in the image | A1 | PASS |
| The aggregator speaks MCP to an HTTP server in a MicroVM through a published port | A2 | PASS |
| One URL shows the tools of both servers, with prefixes, with no duplicate | A3 | PASS |
| A call to one tool of each server gives the correct result | A4 | PASS |
| A dead stdio server: its tools go, a call names the server, the other server works | A5 | PASS |
| The stdio server comes back, with its tools, in the same session | A6 | PASS |
| A dead HTTP server: same as A5 | A7 | PASS |
| The HTTP server comes back, with its tools, in the same session | A8 | PASS |
| A stdio process that msb starts gets the placeholder of a secret, and the VM holds no real value | A9 | PASS |
| A call longer than the time limit gives an error that names the server, and the session stays alive | A10 | PASS |
| One URL lists the resources and the templates of both servers, each with the prefix `boiste://<server>/` | A11 | PASS |
| A read through a prefixed URI gives the text of the original resource, for a static resource and for a template | A12 | PASS |
| A subscribed session gets `resources/updated` with the prefixed URI. The other session does not get it | A13 | PASS |
| A dead server loses its resources. They come back after the restart, and a read works | A14 | PASS |
| No test value, no home path and no tmp path in the results | A15, task `leak-scan` | PASS |

All tests must pass. A5 to A8 have a third outcome: PARTIAL if the client gets no `notifications/tools/list_changed`. A13 has a third outcome too: PARTIAL if the protocol version of the run makes the subscription impossible with this SDK or this server. In run 3, all tests passed.

## 3. Scope and limits of the tests

- No real agent runs in the series: no Claude Code, no other agent CLI. A client of the MCP Go SDK stands for the agent. [Section 4.5](#45-manual-check-with-a-real-agent-not-done) gives the manual step. It is not done.
- Tools and resources only. Prompts, completions, logging, sampling, roots and elicitation are not tested. The aggregator does not pass them. [Experiment 3](../../docs/specs/2026-12-20-configuration-and-cli-design.md#experiment-3-the-full-aggregator) of the spec tests them, in `experimentations/12-mcp-aggregator-full`.
- `memory` gives one resource and no template. The reads, the subscription and the restart use the resources of `everything` only. A read through the stdio path is not tested.
- Open point for the spec: the aggregator must support the two eras of the MCP protocol, on the front and on each backend. Before `2026-07-28`, a client subscribes with `resources/subscribe`. From `2026-07-28`, it uses a `subscriptions/listen` stream. The spec does not say it. The facts are in [DESIGN.md](DESIGN.md#6-technical-constraints-and-known-limits). In run 3, the aggregator joined the two eras: `2026-07-28` with the backends and `2025-11-25` with the clients. The tests do not cover a client session in `2026-07-28` on the URL.
- One aggregator process on the Mac, in the test program. It is not in the Daemon. The path of the spec from the agent in the sandbox (guest relay, `vsock`) is not tested here. [Experiment 04](../04-host-channel/RESULT.md) tested the `vsock` channel.
- The kill tests kill the server process in the VM. A stop or a crash of the VM itself is not tested.
- `memory` dies once and `everything` dies twice (A7, A14). Only short restart delays run. A long outage, with a delay that grows, is not tested.
- The aggregator does not subscribe again after a restart. The spec does not design it. A14 records what the subscribed client gets.
- The port of the URL is a free port that the test picks. Only the manual step uses the port `4483` of the spec.
- The URL has no authentication. The spec does not decide on it. It is not tested.
- The size limit on each answer ([spec](../../docs/specs/2026-12-20-configuration-and-cli-design.md#failure-of-a-server)) is not tested. A10 tests only the time limit.
- The aggregator does not pass a `list_changed` from a backend server to the client, for tools or for resources. The tests cover only a change that the aggregator makes.
- A server that does not start at `start` (the warning of the spec) is not tested.
- The real value of the secret at the declared host is not tested again. [Experiment 10](../10-sandbox-secrets/RESULT.md) (S1) proved it for the same mechanism. A9 tests only what the stdio process sees.
- The aggregator does not judge the content of tool descriptions, tool results or resources. A hostile server is not tested.
- Two servers only, one of each kind. The aggregator has one backend session for each server, and all clients share it. A second client session connects only in A13, for the subscription. Isolation of the clients on a shared server is not tested.
- An unsubscribe, and the end of a subscribed session with no unsubscribe, are not tested.
- Linux is not run. `microsandbox` only.
- The test values are random for each run and start with `lbsec-`. They are not real secrets.
- The result is for one Mac, `microsandbox` 0.8.5 and the MCP Go SDK v1.8.0.

## 4. Rerun

### 4.1 Requirements

- A Mac Apple Silicon (aarch64).
- `mise`, which installs Go from `mise.toml`.
- `microsandbox` 0.8.5 installed. The install steps are in the [README of experiment 01](../01-sandbox-vm/README.md).
- Access to Docker Hub for the image `node:24-alpine`. Docker Hub limits anonymous pulls.
- Access to `registry.npmjs.org` from the VMs. The VMs install the two servers with `npm` at the start.

### 4.2 Run

The code is a Go module, `la-boiste/experimentations/mcpagg`. Its program directory is `mcpagg/`. The `mise` tasks are in `mise.toml` of this directory. Run them from this directory. The first time, run `mise trust` on the `mise.toml` files.

| Task | Effect |
|---|---|
| `mise run` | Removes `results/mcpagg/`, runs the `mcpagg` series, then `leak-scan`, then `cleanup`. |
| `mise run serve` | Starts the two VMs and the aggregator on `http://127.0.0.1:4483/mcp`, and waits for Ctrl+C. For the manual step only. |
| `mise run leak-scan` | Scans `results/mcpagg/` for test values, `/var/folders/` and the home directory. Fails if it finds one. |
| `mise run cleanup` | Removes the VMs `lb-ag-*` and the files `$TMPDIR/lb-ag-*`. |
| `mise run lint` | Runs `gofmt` and `go vet`. No VM. |

The results go to `results/mcpagg/`. The program does not remove the files of an earlier run, so the task `mise run` removes the directory first. The exact flags, the result files, the statuses and the exit codes are in the [SDK README](../00-experimentations-sdk/README.md).

Run one experiment program at a time. The VM names do not change (`lb-ag-stdio` and `lb-ag-http`). The tests share the two VMs and the aggregator, and they run in the order of the IDs. If a test fails, the tests that depend on it are SKIP. The value of the secret is random in each run. The results must not contain it (A15 and `leak-scan`).

### 4.3 Clean up

The program removes what it creates, also after a failed test. It makes no temporary file on the Mac. After a crash or Ctrl+C, run this task:

```text
mise run cleanup
```

It removes the VMs `lb-ag-*` and the files `$TMPDIR/lb-ag-*`, if they exist. It does not touch other `lb-*` VMs.

Manual way:

```text
msb ls                                  # sandboxes: look for names that start with lb-ag-
msb rm -f <name> [<name>...]            # stop and remove a sandbox
```

### 4.4 Troubleshooting

| Problem | Cause | Action |
|---|---|---|
| A VM `lb-ag-*` already exists | An earlier run stopped before its clean-up. | Run `mise run cleanup`. Or run `msb ls`, then `msb rm -f <name>`. |
| Pull error or HTTP 429 from Docker Hub | Rate limit on anonymous pulls. | Wait, then run again. |
| `npm install` fails in the VM | No access to `registry.npmjs.org`. Or the VM has no TLS interception on port 443: then the TLS connection is reset (`ECONNRESET`). | Check the access from the Mac. Check the network configuration in [DESIGN.md](DESIGN.md#5-sandbox-configuration). See [RESULT.md](RESULT.md#2-findings-before-the-series). |
| A2 fails with `connection refused` | The HTTP server listens on `127.0.0.1` of the VM. | The server needs `HOST=0.0.0.0`. See [DESIGN.md](DESIGN.md#43-http-backend). |
| `mise run serve`: the port `4483` is in use | Another process uses the port. | Stop the other process. |
| `leak-scan` fails | A result file holds a test value or a host path. | Read the file list that the task prints. Do not publish the results. |

### 4.5 Manual check with a real agent (not done)

This step is not in the series. It needs a human. Run it in a separate terminal, not in the session of an agent.

1. Run `mise run serve`. Wait for the line that gives the URL.
2. In a second terminal, declare the URL in Claude Code:

   ```text
   claude mcp add --transport http la-boiste http://127.0.0.1:4483/mcp
   ```

3. Start `claude`. Ask it to list its tools. Then ask it to call `memory_read_graph` and `everything_echo`.
4. Record if the tools of both servers show, and if both calls work.
5. Remove the entry with `claude mcp remove la-boiste`. Stop `serve` with Ctrl+C.

PASS if the agent lists the tools of both servers and both calls work.

## Appendix A. Glossary

| Term | Meaning |
|---|---|
| micro-VM, MicroVM, VM | A light virtual machine that runs a Linux guest. |
| host | The machine of the user. Here, the Mac. |
| MCP | Model Context Protocol. A protocol that gives tools and resources to an agent. |
| aggregator | One MCP server that shows the tools and the resources of all the MCP servers of an environment. |
| backend | An MCP server that the aggregator connects to. Here: `memory` and `everything`. |
| stdio server | An MCP server that speaks MCP on its standard input and output. |
| HTTP server | An MCP server that speaks MCP over streamable HTTP. |
| prefix | The server name and `_` before the name of a tool, as in `memory_read_graph`. For a resource: `boiste://<server>/` before its URI. |
| resource | A content that a server gives with a URI, for example `demo://resource/static/document/architecture.md`. A client reads it with `resources/read`. |
| resource template | A URI with variables, for example `demo://resource/dynamic/text/{resourceId}`. A value for each variable gives the URI of a resource. |
| subscription | A request of a client to get `notifications/resources/updated` when one resource changes. |
| protocol version | The version of MCP that the client and the server agree on at the start of a session, for example `2026-07-28`. |
| session | One MCP connection between a client and a server, from `initialize` to its end. |
| `list_changed` | The notification `notifications/tools/list_changed` or `notifications/resources/list_changed`. A server sends it when its list of tools or of resources changes. |
| test client | The MCP client of the Go SDK that stands for the agent. |
| agent | The coding agent. Here, the test client stands for it. |
| secret | An env var of the VM with a real value on the host and a placeholder in the VM. |
| placeholder | A text that stands for the real value in the VM. The network proxy replaces it. |
| control | A case that must succeed, or a planted value that a scan must find. It proves that a check can fail. |

## Appendix B. References

- [RESULT.md](RESULT.md): run, results and conclusion.
- [DESIGN.md](DESIGN.md): requirements, architecture, tests and protocols.
- [Experiment SDK](../00-experimentations-sdk/README.md): flags, result files, statuses and exit codes.
- [Configuration spec](../../docs/specs/2026-12-20-configuration-and-cli-design.md): MCP aggregator, features of the servers, Experiments 2 and 3.
- [Experiment 04](../04-host-channel/RESULT.md): stdio through `socat`, the `vsock` channel.
- [Experiment 05](../05-mcp-secrets/README.md): the placeholder mechanism for an MCP server.
- [Experiment 10](../10-sandbox-secrets/RESULT.md): the real value of a secret at the allowed host (S1).
- MCP Go SDK: https://github.com/modelcontextprotocol/go-sdk
- MCP reference servers: https://github.com/modelcontextprotocol/servers
- microsandbox: https://github.com/superradcompany/microsandbox

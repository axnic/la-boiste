---
titre: POC - Full MCP aggregator, with one backend session for each client
statut: final run done, 19 PASS, 1 PARTIAL, 0 FAIL
date: 2026-12-21
auteur: Alexandre
---

# POC - Full MCP aggregator, with one backend session for each client

> [!NOTE] \
> The final run gave 19 PASS, 1 PARTIAL and 0 FAIL. Each client session got its own backend sessions, with the capabilities of its client (F3). A server could not send a request that its client did not declare. The backend session of client B did not get the tools that make these requests (F10). Prompts, completions, logging, progress and cancellation worked through the URL, with the prefix of the server (F4 to F8). Each request of a server reached the client that owned the backend session (F9). In `shared`, the aggregator refused the requests of a client with no capability (F11). Client B did not see the memory entity of client A in `perClient`, and saw it in `shared` (F14). The end of a session stopped its stdio processes (F15, F16). A dead server lost its items in each session and got them back (F17, F18).
> PARTIAL: a client session on the URL cannot use `2026-07-28`. The stateful HTTP handler of the Go SDK cannot serve it (F19).
> Limit: no real agent ran. Clients of the MCP Go SDK stood for the agents. See [RESULT.md](RESULT.md).
> The design and the tests are in [DESIGN.md](DESIGN.md).

## 1. Context and goal

In la boiste, each MCP server runs in its own MicroVM. The agent sees all the servers through one URL. The [configuration spec](../../docs/specs/2026-12-20-configuration-and-cli-design.md#mcp-aggregator) gives this job to an aggregator in Go, with the official MCP Go SDK. The aggregator carries all MCP features, not only tools.

[Experiment 11](../11-mcp-aggregator/RESULT.md) tested a prototype of the aggregator. It tested the tools, the resources, the resource templates and the subscriptions. It tested the death and the restart of a server and the time limit of a call. All clients shared one backend session for each server. So its results apply only to the mode `shared` of the spec.

The spec has rules that no test covers yet. They are a proposal:

- [Sessions](../../docs/specs/2026-12-20-configuration-and-cli-design.md#sessions): the default mode `perClient` opens one backend session to each server for each client session. The backend session gets the capabilities of its client.
- [Features of the servers](../../docs/specs/2026-12-20-configuration-and-cli-design.md#features-of-the-servers): prompts, completions, logging, progress, cancellation, ping and `list_changed`.
- [Requests of a server](../../docs/specs/2026-12-20-configuration-and-cli-design.md#requests-of-a-server): sampling, roots and elicitation, in `perClient` and in `shared`.

Its [Experiment 3](../../docs/specs/2026-12-20-configuration-and-cli-design.md#experiment-3-the-full-aggregator) asks for a test of these rules before the code of the features other than tools. This experiment does it. It copies the aggregator of experiment 11 and adds the missing parts.

The question: can one Go process give each client its own sessions to the servers, with all the MCP features? Can it send each request of a server to the correct client, and stop the processes of a client when its session ends?

The author has six goals:

1. Each client session gets its own backend sessions, with its own capabilities. A client does not see the state of another client.
2. Prompts, completions, logging, progress and cancellation work through the URL, with the prefix of the server.
3. A request of a server (sampling, roots, elicitation) reaches the client that owns the backend session. A server cannot send a request that its client cannot answer.
4. The end of a client session stops its stdio processes. The tests measure the cost of N sessions.
5. A dead server loses its tools, prompts and resources in each session. They come back in the same sessions.
6. The result tells what the rules of the spec for sessions and features must be.

The steps of Experiment 3 map to the tests as follows:

| Step of Experiment 3 | Test | Coverage |
|---|---|---|
| List the resources and the templates. Read one resource. | None | Done in [experiment 11](../11-mcp-aggregator/RESULT.md) (A11, A12), with `shared`. F12 reads a resource in `perClient`. |
| Subscribe to a resource that changes. | F12 | Two clients, each with its own backend session. Experiment 11 (A13) covered `shared`. |
| Get a prompt with arguments. | F4 | `everything` over HTTP |
| Ask for the completion of a prompt argument and of a template argument. | F5 | `everything` over HTTP |
| Set the log level, then make the server write log messages. | F6 | Messages in a call and messages outside a call |
| Call a long tool with a progress token, then cancel the call. | F7, F8 | Two clients with the same token in F7 |
| From the client that declares the capabilities, make the server send a sampling, a roots and an elicitation request during a call. | F9 | `perClient`, stdio and HTTP |
| Do the last step from the client that declares no capability. | F10, F11 | F10 for `perClient`, F11 for `shared` |
| Connect the two clients at the same time. Each calls tools, reads resources and subscribes. | F7, F12 | Calls at the same time. The requests of the calls are in F9 to F11. |
| With the memory server in `perClient`, client A creates an entity. Client B reads the graph. | F14 | With one memory file for each process ([DESIGN.md](DESIGN.md#6-technical-constraints-and-known-limits)) |
| Do the last step with the memory server in `shared`. | F14 | A second memory server, `memshared` |
| In `perClient`, record the capabilities that each backend session gets at its initialization. | F3 | Clients A and B |
| End the session of one client. | F15 | Client C |
| Open N client sessions, then end them. | F16 | N = 5 |
| Kill each server, then restart it. | F17, F18 | HTTP and stdio, the tools, prompts and resources |

Two tests are outside the table. F13 tests a `list_changed` that a server sends. F19 tests a client session in `2026-07-28` on the URL. Experiment 11 left this point open.

## 2. Decision recap

The author keeps these choices for the experiment:

- The aggregator is a prototype in the test program, on the Mac. It is not in the Daemon. It starts from the code of experiment 11, copied into the module of this experiment.
- The aggregator has five servers in two MicroVMs:

| Server | Package | Kind | Mode | VM |
|---|---|---|---|---|
| `everything` | `@modelcontextprotocol/server-everything@2.5.0` | HTTP | `perClient` | `lb-af-http` |
| `evstdio` | `@modelcontextprotocol/server-everything@2.5.0` | stdio | `perClient` | `lb-af-stdio` |
| `evshared` | `@modelcontextprotocol/server-everything@2.5.0` | stdio | `shared` | `lb-af-stdio` |
| `memory` | `@modelcontextprotocol/server-memory@2.2.4` | stdio | `perClient` | `lb-af-stdio` |
| `memshared` | `@modelcontextprotocol/server-memory@2.2.4` | stdio | `shared` | `lb-af-stdio` |

- The backend sessions use the protocol `2025-11-25`. The reason is in [DESIGN.md](DESIGN.md#6-technical-constraints-and-known-limits).
- Each `memory` process gets its own memory file. The reason is in [DESIGN.md](DESIGN.md#6-technical-constraints-and-known-limits).
- Two clients of the MCP Go SDK stand for two agents. Client A declares sampling, roots and elicitation. Client B declares no capability.
- The VM names start with `lb-af-`. So this experiment and experiment 11 (`lb-ag-`) can run at the same time.

Validation table. The tests are in [DESIGN.md](DESIGN.md#7-test-scenarios). The statuses are from one run: see [RESULT.md](RESULT.md).

| Requirement of the author | Tests | Status |
|---|---|---|
| The tests record the features of `server-everything` 2.5.0 for each kind of client, as the reference of the tests | F1 | PASS |
| The tests record the behavior of `server-everything` in `2026-07-28` with a client that declares no capability | F2 | PASS |
| Each backend session of a `perClient` server has the capabilities of its client, and only those. Each client sees the tools of its own sessions | F3 | PASS |
| A prompt has the name `<server>_<prompt>`, and the server gets its arguments with no change | F4 | PASS |
| A completion goes to the server of the prompt or of the template, with the prefix removed | F5 | PASS |
| A log message goes to the client of its backend session, with the server name before the logger name. `logging/setLevel` goes only to the backend sessions of its client | F6 | PASS |
| A client gets the progress of its own call, with its own token, also when two clients use the same token | F7 | PASS |
| The cancel of a client reaches the server, and the server stops | F8 | PASS |
| A sampling, a roots and an elicitation request of a server reach the client that owns the backend session, and the answer reaches the server | F9 | PASS |
| In `perClient`, a server cannot send a request that its client does not declare | F10 | PASS |
| In `shared`, a request goes to the client of the call in progress. The aggregator refuses a request that this client does not declare | F11 | PASS |
| Two clients at the same time get only their own answers and their own updates | F12 | PASS |
| A `list_changed` of a backend session reaches only its client | F13 | PASS |
| In `perClient`, client B does not see the entity of client A. In `shared`, it sees it | F14 | PASS |
| The end of a client session ends its backend sessions and its stdio processes. The other clients still work | F15 | PASS |
| With N sessions, the VM has N more stdio processes for each `perClient` server. The count goes back after the end of the sessions. The test records the memory of the aggregator | F16 | PASS |
| A dead HTTP server loses its tools, prompts and resources in each session, with `list_changed`. They come back in the same sessions | F17 | PASS |
| The same for a stdio server in `perClient`, with one new process for each session | F18 | PASS |
| A client session in `2026-07-28` on the URL works. If not, the test records the cause of the refusal | F19 | PARTIAL |
| No home path and no tmp path in the results | F20, task `leak-scan` | PASS |

All tests must pass. In the final run, F19 was PARTIAL and all other tests passed. F19 has a third outcome: PARTIAL if the session on the URL cannot use `2026-07-28`. F17 and F18 have a third outcome too: PARTIAL if a session gets no `list_changed` for one list.

## 3. Scope and limits of the tests

- No real agent runs in the series. Two clients of the MCP Go SDK stand for the agents. [Section 4.5](#45-manual-check-with-a-real-agent-not-done) gives the manual step. It is not done.
- The resources, the templates and the read are not tested again in `shared`. [Experiment 11](../11-mcp-aggregator/RESULT.md) tested them.
- The backend sessions use only `2025-11-25`. An aggregator with backend sessions in `2026-07-28` is not tested. F2 records only what the server does in this version, with no aggregator.
- A client session in `2026-07-28` on the URL is not tested, because the URL cannot serve it (F19). So a subscription with a `subscriptions/listen` stream on the URL is not tested.
- The URL has no authentication. The spec does not decide on it. It is not tested.
- A limit on the number of sessions for each server is open in the spec. It is not tested. F16 opens only 5 sessions.
- A client that goes away with no end of session (a crash, a lost connection) is not tested. F15 ends the session with the normal close of the SDK.
- In `shared`, two calls in progress from two clients at the same time are not tested for the requests of a server ([DESIGN.md](DESIGN.md#41-aggregator)).
- Logging in `shared` is an observation only (F6). The spec does not say which clients get the messages.
- Some features of `server-everything` are not tested: URL elicitation, the elicitation in more than one step and sampling with tools. The tasks and the events extensions and the async request tools are not tested too.
- A tool name in the text of a prompt or a resource does not get the prefix. F4 records it. It is not a pass criterion.
- The size limit of an answer, a stop or a crash of a VM, and a long outage are not tested. [Experiment 11](../11-mcp-aggregator/README.md#3-scope-and-limits-of-the-tests) has the same limits.
- The aggregator does not subscribe again after a restart. The spec does not design it.
- One aggregator process on the Mac, in the test program. The path of the spec from the agent in the sandbox (guest relay, `vsock`) is not tested.
- The VMs have no secret. [Experiment 11](../11-mcp-aggregator/RESULT.md) (A9) tested the placeholder of a stdio process.
- The aggregator does not judge the content of prompts, log messages, or sampling and elicitation requests. A hostile server is not tested.
- Linux is not run. `microsandbox` only.
- The result is for one Mac, `microsandbox` 0.8.5 and the MCP Go SDK v1.8.0.

## 4. Rerun

### 4.1 Requirements

- A Mac Apple Silicon (aarch64).
- `mise`, which installs Go from `mise.toml`.
- `microsandbox` 0.8.5 installed. The install steps are in the [README of experiment 01](../01-sandbox-vm/README.md).
- Access to Docker Hub for the image `node:24-alpine`. Docker Hub limits anonymous pulls.
- Access to `registry.npmjs.org` from the VMs. The VMs install the servers with `npm` at the start.

### 4.2 Run

The code is a Go module, `la-boiste/experimentations/mcpaggfull`. Its program directory is `mcpaggfull/`. The `mise` tasks are in `mise.toml` of this directory. Run them from this directory. The first time, run `mise trust` on the `mise.toml` files.

| Task | Effect |
|---|---|
| `mise run` | Removes `results/mcpaggfull/`, runs the `mcpaggfull` series, then `leak-scan`, then `cleanup`. |
| `mise run serve` | Starts the two VMs and the aggregator on `http://127.0.0.1:4483/mcp`, and waits for Ctrl+C. For the manual step only. |
| `mise run leak-scan` | Scans `results/mcpaggfull/` for test values, `/var/folders/` and the home directory. Fails if it finds one. |
| `mise run cleanup` | Removes the VMs `lb-af-*` and the files `$TMPDIR/lb-af-*`. |
| `mise run lint` | Runs `gofmt` and `go vet`. No VM. |

The results go to `results/mcpaggfull/`. The exact flags, the result files, the statuses and the exit codes are in the [SDK README](../00-experimentations-sdk/README.md).

The tests share the two VMs, the aggregator and the sessions of clients A and B. They run in the order of the IDs. If a test fails, the tests that depend on it are SKIP.

The VM names (`lb-af-stdio` and `lb-af-http`) differ from the names of experiment 11 (`lb-ag-*`). So the two series can run at the same time. Do not run two series of this experiment at the same time.

### 4.3 Clean up

The program removes what it creates, also after a failed test. It makes no temporary file on the Mac. After a crash or Ctrl+C, run this task:

```text
mise run cleanup
```

It removes the VMs `lb-af-*` and the files `$TMPDIR/lb-af-*`, if they exist. It does not touch other `lb-*` VMs.

Manual way:

```text
msb ls                                  # sandboxes: look for names that start with lb-af-
msb rm -f <name> [<name>...]            # stop and remove a sandbox
```

### 4.4 Troubleshooting

| Problem | Cause | Action |
|---|---|---|
| A VM `lb-af-*` already exists | An earlier run stopped before its clean-up. | Run `mise run cleanup`. Or run `msb ls`, then `msb rm -f <name>`. |
| Pull error or HTTP 429 from Docker Hub | Rate limit on anonymous pulls. | Wait, then run again. |
| `npm install` fails in the VM | No access to `registry.npmjs.org`. Or the VM has no TLS interception on port 443. | Check the access from the Mac. Check the network configuration in [DESIGN.md](DESIGN.md#5-sandbox-configuration). |
| F16 fails, and a server process ends with no kill | The memory of `lb-af-stdio` is too small for all the Node processes. | Read the memory of the VM in the log of F16. See [DESIGN.md](DESIGN.md#6-technical-constraints-and-known-limits). |
| `mise run serve`: the port `4483` is in use | Another process uses the port, for example `serve` of experiment 11. | Stop the other process. |
| `leak-scan` fails | A result file holds a test value or a host path. | Read the file list that the task prints. Do not publish the results. |

### 4.5 Manual check with a real agent (not done)

This step is not in the series. It needs a human. Run it in a separate terminal, not in the session of an agent.

1. Run `mise run serve`. Wait for the line that gives the URL.
2. In a second terminal, declare the URL in Claude Code:

   ```text
   claude mcp add --transport http la-boiste http://127.0.0.1:4483/mcp
   ```

3. Start `claude`. Ask it to list its tools. Then ask it to call `evstdio_echo` and `memory_read_graph`.
4. Run `/mcp` in `claude`. Record which prompts and resources of the servers it shows.
5. Start a second `claude` in a third terminal, at the same time. Ask the first one to create an entity with `memory_create_entities`. Ask the second one to call `memory_read_graph`.
6. In the terminal of `serve`, record the number of backend sessions that the aggregator logs.
7. Remove the entry with `claude mcp remove la-boiste`. Stop `serve` with Ctrl+C.

PASS if both agents list the tools of all servers and the calls work. The second agent must not see the entity of the first one.

## Appendix A. Glossary

| Term | Meaning |
|---|---|
| micro-VM, MicroVM, VM | A light virtual machine that runs a Linux guest. |
| host | The machine of the user. Here, the Mac. |
| MCP | Model Context Protocol. A protocol that gives tools, prompts and resources to an agent. |
| aggregator | One MCP server that shows the features of all the MCP servers of an environment. |
| backend | An MCP server that the aggregator connects to. |
| client session | One MCP session between a client (the agent) and the aggregator. |
| backend session | One MCP session between the aggregator and a backend. |
| `perClient` | The mode of a server with one backend session for each client session. |
| `shared` | The mode of a server with one backend session for all client sessions. |
| capability | A feature that a client or a server declares at the start of a session, for example `sampling`. |
| prefix | The server name and `_` before the name of a tool or a prompt, as in `everything_echo`. For a resource: `boiste://<server>/` before its URI. |
| prompt | A message template that a server gives. A client gets it with `prompts/get` and its arguments. |
| completion | A list of values that a server proposes for one argument of a prompt or of a resource template. |
| log message | A notification `notifications/message` with a level, a logger name and data. |
| progress token | A value that a client puts in a call. The server sends `notifications/progress` with this value. |
| cancellation | The notification `notifications/cancelled`. It stops a call in progress. |
| sampling | A request of a server to the client, to get text from the model. |
| roots | The list of directories or URIs that a client gives to a server. |
| elicitation | A request of a server to the client, to get data from the user. |
| protocol version | The version of MCP that the client and the server agree on, for example `2025-11-25`. |
| era | The protocol versions before `2026-07-28`, or from `2026-07-28`. The two eras have different rules for sessions and requests. |
| `list_changed` | A notification that a list of tools, prompts or resources changed. |
| test client | A client of the MCP Go SDK that stands for an agent. |
| control | A case that must succeed, or a planted value that a scan must find. It proves that a check can fail. |

## Appendix B. References

- [RESULT.md](RESULT.md): run, results and conclusion.
- [DESIGN.md](DESIGN.md): requirements, architecture, tests and protocols.
- [Experiment SDK](../00-experimentations-sdk/README.md): flags, result files, statuses and exit codes.
- [Configuration spec](../../docs/specs/2026-12-20-configuration-and-cli-design.md): MCP aggregator, sessions, features and requests of the servers, Experiment 3.
- [Experiment 11](../11-mcp-aggregator/README.md): the first prototype of the aggregator, with tools, resources and one shared backend session.
- MCP Go SDK: https://github.com/modelcontextprotocol/go-sdk
- MCP reference servers: https://github.com/modelcontextprotocol/servers
- microsandbox: https://github.com/superradcompany/microsandbox

---
titre: POC - Results of the MCP aggregator
statut: run 3 done, 15 PASS, 0 FAIL
date: 2026-12-20
auteur: Alexandre
---

# POC - Results of the MCP aggregator

> [!NOTE] \
> Run 3 gave 15 PASS, 0 FAIL, 0 PARTIAL and 0 SKIP experimentations. The task `leak-scan` found no test value and no home or tmp path in the results.
> One aggregator on the Mac served 32 tools of two servers on one URL (A3). It got 9 `memory_*` tools from a stdio server and 23 `everything_*` tools from an HTTP server, each in its own MicroVM. The stdio path used `ExecStream` of the msb SDK, and the image had no `socat` (A1). When a server died, its tools left the list, and the client got `list_changed` 50 ms and 55 ms after the kill (A5, A7). A call to the dead server gave the tool error `server <name> is not available`. The tools came back in the same session (A6, A8). A call over the limit of 5 s gave `server everything: context deadline exceeded` after 5003 ms (A10). The stdio process held the placeholder of the secret, not the real value (A9).
> The URL gave 9 resources and 5 templates, each with the prefix `boiste://<server>/` (A11). A read through a prefixed URI gave the same text as a direct read (A12). Only the subscribed client got `notifications/resources/updated`, with the prefixed URI (A13). The resources of a dead server left the list and came back after the restart (A14).
> Findings: `server-memory` has one resource, against the design ([section 3](#3-findings-of-the-run)). The aggregator joined two protocol versions: `2026-07-28` with the servers and `2025-11-25` with the clients. A client session in `2026-07-28` on the URL is not tested.
> No real agent ran. This step stays manual.
> The goal and the limits of the tests are in [README.md](README.md). The tests are in [DESIGN.md](DESIGN.md).

## 1. Context of the run

This file gives run 3, on one Mac Apple Silicon. Run 1 had 11 tests: A1 to A10 and the no-leak test, then A11. It gave 11 PASS. Run 2 added the tests of resources, A11 to A14, and gave 15 PASS. Run 3 came after corrections of the checks of A13 and A14 and of the logs ([section 3](#3-findings-of-the-run)). Its results replace the results of runs 1 and 2. The files in `results/mcpagg/` are the source of all numbers. The results have no statistics.

| Item | Value |
|---|---|
| Date | 2026-12-20 |
| Host | Mac Apple Silicon (arm64) |
| Runs | 1, with `mise run`: the removal of `results/mcpagg/`, the series, then `leak-scan`, then `cleanup` |
| Duration | 29.7 s for the 15 experimentations (`run.txt`). The duration of the whole `mise run` task is not recorded. |
| Go | 1.27.5 |
| `microsandbox` | 0.8.5 (CLI `msb` and Go SDK) |
| MCP Go SDK | v1.8.0 |
| Image of the VMs | `node:24-alpine` |
| MCP servers | `@modelcontextprotocol/server-memory` 2.2.4, `@modelcontextprotocol/server-everything` 2.5.0 |
| MCP protocol version | `2026-07-28` for the direct sessions on both servers (A1, A2) and for the backend sessions of the aggregator (A3, A6, A8, A14). `2025-11-25` for the client sessions on the URL of the aggregator (A13). |

The task `leak-scan` printed: `no test value and no home or tmp path in results/mcpagg`. After the run, the cleanup left no VM `lb-ag-*`. The task removed the results directory before the run.

## 2. Findings before the series

The first version of the code found this problem. It is not a step of the series.

- **An allowed domain over HTTPS needs TLS interception.** The first network configuration had `DefaultEgress: deny` and one domain rule for `registry.npmjs.org`, with no TLS configuration. In the VM with no secret, `npm` failed with `ECONNRESET` ("socket disconnected before secure TLS connection"). The VM with a secret worked. A secret turns on the TLS interception of `msb`.
- A separate test program, outside the series, tried four network configurations in a VM with no secret:

| Network configuration | `npm install` |
|---|---|
| Domain rule only | Failed |
| Domain rule and a published port | Failed |
| Domain rule and TLS interception on port 443 (`TLSConfig.InterceptedPorts: [443]`) | Worked |
| No network configuration | Worked |

- So the series gives both VMs TLS interception on port 443 ([DESIGN.md](DESIGN.md#5-sandbox-configuration)).
- The first version of the code also retried `npm install` up to 3 times, because of this failure. The retry stays in the code. In run 3, each install worked at the first try.

## 3. Findings of the run

- **`server-memory` 2.2.4 has one resource.** The first version of the design said that it declares no capability `resources`. The run gave the resource `memory://knowledge-graph`, and no template. Through the URL, it is `boiste://memory/memory://knowledge-graph` (A11). The design is now correct.
- **`server-everything` 2.5.0 has a fifth template**: `demo://resource/minted/{id}/{name}`. The list of the design had four templates. The design is now correct.
- **The aggregator joins two protocol versions.** The Go SDK client used `2026-07-28` in its direct sessions on the two servers (A1, A2). The backend sessions of the aggregator used `2026-07-28` too (A3, A6, A8, A14). The sessions of the same client on the URL of the aggregator used `2025-11-25` (A13). So client A subscribed with `resources/subscribe`. By the rule of the SDK ([DESIGN.md](DESIGN.md#6-technical-constraints-and-known-limits)), the aggregator subscribed on `everything` with a `subscriptions/listen` stream. The log does not name the method. The update crossed the two eras (A13). The cause of the older version on the URL is not known.
- **The program does not remove the old results.** In run 2, a file of run 1 (`A11_no-leak-in-results`) stayed in `results/mcpagg/` until the author removed the directory by hand. Now the task `mise run` removes the directory before the series ([README.md](README.md#42-run)).
- **Corrections before run 3.** Run 2 showed some gaps between the code and [DESIGN.md](DESIGN.md#8-protocols). The code now has these corrections: A13 fails if client B gets an update. The kill of A14 has the control `pgrep`, and its read compares the text with A12. The logs of the aggregator and of the backends go to the log of the running test. In run 2, they went to the log of A1 and were lost.

## 4. Counts

15 PASS, 0 PARTIAL, 0 SKIP, 0 FAIL.

## 5. Status of each experimentation

| ID | Name | Domain | Status | Duration (ms) |
|---|---|---|---|---:|
| A1 | stdio-via-sdk | stdio | PASS | 9946 |
| A2 | http-backend | http | PASS | 1465 |
| A3 | one-url | agg | PASS | 623 |
| A4 | call-each | agg | PASS | 20 |
| A5 | kill-stdio | agg | PASS | 387 |
| A6 | restart-stdio | agg | PASS | 1032 |
| A7 | kill-http | agg | PASS | 382 |
| A8 | restart-http | agg | PASS | 1274 |
| A9 | secret-to-stdio-process | secret | PASS | 786 |
| A10 | call-limit | agg | PASS | 5029 |
| A11 | resources-list | res | PASS | 28 |
| A12 | resources-read | res | PASS | 30 |
| A13 | resources-subscribe | res | PASS | 3008 |
| A14 | resources-restart | res | PASS | 5536 |
| A15 | no-leak-in-results | secret | PASS | 105 |

The duration of A1 includes the start of the two VMs and the two `npm install` runs (9815 ms). The durations of A13 and A14 include waits of 3 s for the updates.

## 6. Key measures

| Measure | Value |
|---|---:|
| VM creation, `lb-ag-stdio` and `lb-ag-http` (ms) | 433, 349 |
| `npm install`, `lb-ag-stdio` and `lb-ag-http` (ms) | 4846, 4035 |
| Tools of `memory` (A1) | 9 |
| Tools of `everything` (A2) | 23 |
| Tools on the URL of the aggregator (A3) | 32 |
| Wait for the HTTP port after the start (A2, ms) | 447 |
| Start of the aggregator, both backends up (A3, ms) | 615 |
| `list_changed` after the kill of `memory` (A5, ms) | 50 |
| `list_changed` after the kill of `everything` (A7, ms) | 55 |
| `list_changed` after the release of `memory` (A6, ms) | 849 |
| Tools of `memory` back after the release (A6, ms) | 1022 |
| `list_changed` after the release of `everything` (A8, ms) | 1133 |
| Tools of `everything` back after the release (A8, ms) | 1233 |
| Time to the answer of a call over the limit (A10, ms) | 5003 |
| Default placeholder in `lb-ag-stdio` | `$MSB_API_TOKEN` |
| Size of the dump of the process env and command lines (A9, bytes) | 3395 |
| Resources and templates on the URL (A11) | 9, 5 |
| Resources and templates of the direct session on `everything` (A11) | 8, 5 |
| Text of the static resource and of the template instance (A12, characters) | 2032, 63 |
| `resources/updated` on client A after the trigger (A13, ms) | 5 |
| Resources `list_changed` after the second kill of `everything` (A14, ms) | 55 |
| Resources `list_changed` after the release (A14, ms) | 2421 |
| Resources of `everything` back after the release (A14, ms) | 2431 |
| Restart delay after the death, A5, A7 and A14 (s) | 1, 1, 2 |

How to read the times of A5 to A8 and A14:

- In A5 and A7, `T0` is just before the kill step. The kill step takes about 370 ms. It checks that the process lives and runs `kill -9`. Then it waits 300 ms and checks that the process is dead. The aggregator saw the death about 37 ms and 45 ms after `T0`. The test saw the `dead` state only after the kill step (373 ms and 375 ms).
- In A6 and A8, `T0` is the release of the hold. The first restart delay of 1 s starts at the death, not at the release. The release came about 0.3 s after the death. So the times of A6 and A8 hold the rest of this delay and the start of the server. From the times in the log, `list_changed` came about 1.2 s (`memory`) and 1.5 s (`everything`) after the death. These two values are not measured directly.
- In A14, `T0` is just before the kill, and the release came about 0.05 s after the death. `everything` was up for about 9 s before this second death. So the aggregator logged a delay of 2 s, not 1 s, by the rule of [DESIGN.md](DESIGN.md#41-aggregator). The server started again 2 s after the death and was up 0.46 s later.

## 7. Results of each test

### A1 - stdio-via-sdk

- `which socat` failed in `lb-ag-stdio`. The control `which node` worked.
- `ExecStream` started `mcp-server-memory` with PID 224. `initialize` over the exec pipes gave the server `memory-server` 2.2.4 and the protocol `2026-07-28`.
- `tools/list` gave 9 tools: `add_observations`, `create_entities`, `create_relations`, `delete_entities`, `delete_observations`, `delete_relations`, `open_nodes`, `read_graph`, `search_nodes`.
- The server wrote a warning on stderr: its memory file is inside a `node_modules` directory, so a reinstall of the package can remove it.

### A2 - http-backend

- The server wrote `MCP Streamable HTTP Server listening on 0.0.0.0:3001`. The port answered 447 ms after the start.
- `initialize` on the published port gave the server `mcp-servers/everything` 2.5.0 and the protocol `2026-07-28`.
- `tools/list` gave 23 tools, `echo`, `get-env`, `trigger-long-running-operation` and `trigger-resource-update` included. The full list is in `A2_http-backend.txt`.

### A3 - one-url

- The aggregator started on a free port of `127.0.0.1`. Both backends were up after 615 ms, each with the protocol `2026-07-28`.
- The test client opened one session. `tools/list` gave 32 tools: 9 `memory_*` and 23 `everything_*`. Each name had its prefix. No name repeated.

### A4 - call-each

- `memory_create_entities` created `lb-ag-entity`. `memory_read_graph` returned it with its observation `lb-ag-obs`.
- `everything_echo` returned the planted message.

### A5 - kill-stdio

- `kill -9` in the VM ended the `memory` process. The control `kill -0` worked before the kill and failed after.
- The client got `list_changed` 50 ms after `T0`.
- The list held no `memory_*` tool and the 23 `everything_*` tools.
- A call to `memory_read_graph` gave a tool error (`isError: true`), not a protocol error: `server memory is not available`. The middleware of the aggregator gave this answer.
- `everything_echo` worked. The session ID did not change.

### A6 - restart-stdio

- The aggregator started `mcp-server-memory` again. The 9 `memory_*` tools were back 1022 ms after the release. The client got `list_changed` 849 ms after the release.
- The session ID did not change. The client did not open a new session.
- The new PID was 249. The PID before the kill was 235.
- `memory_read_graph` worked, and the graph still held `lb-ag-entity`. The server writes its graph to a file in the VM, so the graph survived the restart of the process.

### A7 - kill-http

- `pkill -9 -f mcp-server-everything` ended the server. The control `pgrep` found the process before the kill and none after.
- The client got `list_changed` 55 ms after `T0`.
- The list held no `everything_*` tool and the 9 `memory_*` tools.
- A call to `everything_echo` gave the tool error `server everything is not available`.
- `memory_read_graph` worked. The session ID did not change.

### A8 - restart-http

- The aggregator started the HTTP server again. The 23 `everything_*` tools were back 1233 ms after the release. The client got `list_changed` 1133 ms after the release.
- The session ID did not change. `everything_echo` returned a new planted message.

### A9 - secret-to-stdio-process

- `lb-ag-stdio` held the default placeholder `$MSB_API_TOKEN`, not the real value.
- `mcp-server-everything stdio`, started by `ExecStream` with `GET_ENV_INCLUDE_SECRETS=1`, returned its env with `get-env`. The env held the placeholder and not the real value. The control `GET_ENV_INCLUDE_SECRETS` was `1`.
- The env of the `memory` process that the aggregator started in A6 held `API_TOKEN=$MSB_API_TOKEN`.
- The dump of the env and command lines of all processes had 3395 bytes. The scan on the host found the planted control first. It did not find the real value or its base64 form.

### A10 - call-limit

- `everything_trigger-long-running-operation` with a duration of 10 s gave a tool error after 5003 ms: `server everything: context deadline exceeded`.
- `everything_echo` worked after it, in the same session.

### A11 - resources-list

- Through the URL, the test client got 9 resources and 5 templates. Each URI had the prefix `boiste://everything/` or `boiste://memory/`. No URI repeated.
- The 9 resources: `boiste://memory/memory://knowledge-graph`, `boiste://everything/demo://resource/collection/summer-specials`, and the 7 documents `boiste://everything/demo://resource/static/document/<file>` (`architecture.md`, `extension.md`, `features.md`, `how-it-works.md`, `instructions.md`, `startup.md`, `structure.md`).
- The 5 templates, all of `everything`: `demo://resource/collection/by-category/{category}`, `demo://resource/collection/item/{itemId}`, `demo://resource/dynamic/blob/{resourceId}`, `demo://resource/dynamic/text/{resourceId}` and `demo://resource/minted/{id}/{name}`, each after `boiste://everything/`.
- The direct session on `everything` gave 8 resources and 5 templates. With the prefix removed, the `boiste://everything/` part of the lists of the URL was equal to the direct lists.
- The step `capabilities` does not read the capabilities from the log of the aggregator. It logs only a constant sentence with the expected result.

### A12 - resources-read

- The read of `boiste://everything/demo://resource/static/document/architecture.md` gave 2032 characters. The text was equal to the text of the direct read of the original URI. Each `contents[].uri` was the prefixed URI.
- The read of `boiste://everything/demo://resource/dynamic/text/7` gave 63 characters, equal to the direct read, with the prefixed URI in `contents[].uri`. The text itself is not in the results.
- The read of the unknown URI `boiste://everything/demo://resource/static/document/lb-ag-none.md` gave the error `Resource not found`. This text does not name the server. The error code is not in the results.

### A13 - resources-subscribe

- Client A (the session of A3) and client B (a new session) both used the protocol `2025-11-25` on the URL.
- Client A subscribed to `boiste://everything/demo://resource/static/document/architecture.md` with no error. In this protocol version, the SDK sends `resources/subscribe`. The aggregator logged that the backend subscribed to `demo://resource/static/document/architecture.md`.
- The backend session of `everything` used `2026-07-28` (A8). In this version, the SDK subscribes with a `subscriptions/listen` stream. The log does not name the method.
- `everything_trigger-resource-update` with the original URI worked. The aggregator logged `resources/updated` from the backend for the original URI.
- Client A got `notifications/resources/updated` 5 ms after the trigger, with the prefixed URI. Client B got none in 3 s. The update of A is the control for the check of B.

### A14 - resources-restart

- The control `pgrep` found the process before the kill and none after. The test saw the `dead` state. The client got the resources `list_changed` 55 ms after `T0`.
- The lists held no URI with the prefix `boiste://everything/`.
- The read of the static URI gave the error `server everything is not available`. The middleware of the aggregator gave this answer.
- After the release, the resources were back with the counts of A11 after 2431 ms. The new backend session used `2026-07-28`. The client got the resources `list_changed` 2421 ms after the release.
- A read of the static URI worked. Its text was equal to the text of A12.
- Observation: after the restart, a new trigger for the subscribed URI gave no update to client A in 3 s. The aggregator does not subscribe again after a restart, and the spec does not design it.

### A15 - no-leak-in-results

- The scan found the planted control first.
- It found no test value and no base64 form of one in the files of `results/mcpagg/` that existed at that time.
- The SDK writes its own result file and the summary after A15. The task `leak-scan` covers all files after the run, in clear text and not in base64. It found no test value and no home or tmp path.

## 8. Limits of this run

- One run of each version, no statistics.
- One Mac, `microsandbox` 0.8.5, MCP Go SDK v1.8.0. Linux is not run.
- The manual step of [README.md](README.md#45-manual-check-with-a-real-agent-not-done) is not done. The command `mise run serve` did not run.
- The finding of [section 2](#2-findings-before-the-series) comes from a separate test program. It is not a step of the series.
- One check differs from [DESIGN.md](DESIGN.md#8-protocols): A11 does not read the capabilities in the log of the aggregator.
- The client sessions on the URL used `2025-11-25`. A client session in `2026-07-28` on the URL, with its `subscriptions/listen` stream, is not tested.
- The limits of the tests by design are in [README.md](README.md#3-scope-and-limits-of-the-tests).

## 9. Points to watch

- **An allowed domain over HTTPS can need TLS interception** ([section 2](#2-findings-before-the-series)). This affects the network design of the sandbox and of the MCP servers in the spec. A sandbox with an allow list and no secret can fail on HTTPS. The cause in `msb` is not known.
- **The state of a server stays in its VM.** `memory` kept its graph after a restart of its process (A6). A restart of the VM is not tested.
- **The memory file of `server-memory` is in `node_modules` by default** (A1). A reinstall of the package can remove it. `MEMORY_FILE_PATH` on a volume avoids this.
- **The aggregator must answer for a removed tool or resource.** After `RemoveTools` or `RemoveResources`, the SDK does not know the item. The aggregator uses its own middleware to give an error that names the server (A5, A7, A14). The answer of the SDK with no middleware is not tested.
- **The error for an unknown resource does not name the server** (A12): `Resource not found`. It comes from the SDK of the front.
- **A call over the limit ends with the text of the Go context** (A10): `context deadline exceeded`. The text names the server, but not the limit.
- **A subscription does not survive a restart of the server** (A14). A client must subscribe again, and it gets no signal that it must do so.
- **The protocol version differs between the URL and the servers** ([section 3](#3-findings-of-the-run)). The aggregator must work with the two eras of subscriptions, on each side.

## 10. Conclusion

In run 3, 15 of 15 experimentations passed. All 15 requirements of the [README](README.md#2-decision-recap) held. The tests showed that:

- One aggregator in Go, with the MCP Go SDK, serves the tools of a stdio server and of an HTTP server on one URL. Each server is in its own MicroVM. The names are `<server>_<tool>`, with no duplicate (A3, A4).
- stdio works through `ExecStream` of the msb SDK, with no `socat` and no shell relay in the image (A1).
- A dead server does not stop the aggregator or the other server. Its tools leave the list, and a call gives a tool error that names the server (A5, A7).
- The aggregator restarts the server after a delay. Its tools come back in the same session. The client gets `list_changed` for each change, over streamable HTTP with the standalone SSE stream (A5 to A8).
- A call over the time limit gives a tool error that names the server. The session stays alive (A10).
- A process that `ExecStream` starts gets the placeholder of a secret, not the real value (A9).
- The same URL gives the resources and the templates of both servers with the URI `boiste://<server>/<original URI>`, with no encoding. A read through this URI gives the text of the original resource (A11, A12).
- A subscription through the aggregator works from a client in the `2025-11-25` era to a server in the `2026-07-28` era. The update reaches only the subscribed session, with the prefixed URI (A13).
- The resources of a dead server leave the list, with `list_changed`, and a read gives an error that names the server. They come back after the restart (A14).

For the spec ([MCP aggregator](../../docs/specs/2026-12-20-configuration-and-cli-design.md#mcp-aggregator), [Features of the servers](../../docs/specs/2026-12-20-configuration-and-cli-design.md#features-of-the-servers) and [Failure of a server](../../docs/specs/2026-12-20-configuration-and-cli-design.md#failure-of-a-server)):

- The proposal holds for the tested parts. These parts are the names `<server>_<tool>`, the removal of the tools at the death and the restart with a delay. They also include the time limit, the tool error that names the server and the same session of the agent.
- The rules for resources, resource templates and subscriptions hold in the tested parts. These parts are the prefix, the read, the subscription from a `2025-11-25` client to a `2026-07-28` server, and the removal and return at a restart.
- The aggregator must support the two eras of subscriptions: `resources/subscribe` before `2026-07-28` and `subscriptions/listen` from `2026-07-28`. The tests cover a `2025-11-25` client with a `2026-07-28` server. They do not cover a `2026-07-28` client on the URL.
- The stdio row of the table [Servers](../../docs/specs/2026-12-20-configuration-and-cli-design.md#servers) ("through the msb SDK") works. This experiment answers the open point "Aggregator, stdio through the msb SDK".
- The step "Give a secret to the stdio server" passed for the placeholder. The real value at the declared host comes from [experiment 10](../10-sandbox-secrets/RESULT.md) (S1).
- The finding of [section 2](#2-findings-before-the-series) is a point to check in the network design of the spec. An allowed domain over HTTPS can need TLS interception.

One run on one Mac is not a measured proof. The data does not cover a real agent CLI or a stop or crash of the VM. It does not cover a long outage with a delay that grows. It does not cover two clients that work at the same time, except the subscription of A13, or the size limit of an answer. It does not cover the authentication of the URL or the aggregator in the Daemon. It does not cover a client session in `2026-07-28` on the URL, or prompts and the other features of the servers.

Next steps (not decisions):

- Do the manual check with a real agent: `mise run serve`, then declare `http://127.0.0.1:4483/mcp` in Claude Code ([README.md](README.md#45-manual-check-with-a-real-agent-not-done)).
- Find why the sessions on the URL use `2025-11-25`. Test a client session in `2026-07-28` on the URL, with a subscription.
- Find the cause of the TLS reset with a domain rule and no interception, and test it with a host other than `registry.npmjs.org`.
- Test a stop of the VM, a long outage and two clients at the same time.
- Add and test a size limit for each answer.
- Test the other features of the servers in [Experiment 3](../../docs/specs/2026-12-20-configuration-and-cli-design.md#experiment-3-the-full-aggregator) of the spec.

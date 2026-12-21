---
titre: POC - Results of the full MCP aggregator
statut: final run done, 19 PASS, 1 PARTIAL, 0 FAIL
date: 2026-12-21
auteur: Alexandre
---

# POC - Results of the full MCP aggregator

> [!NOTE] \
> The final run gave 19 PASS, 1 PARTIAL, 0 FAIL and 0 SKIP experimentations. The task `leak-scan` found no test value and no home or tmp path in the results.
> Each client session got its own backend sessions. Each backend session declared the capabilities of its client and only those (F3). Client A, with sampling, roots and elicitation, saw 78 tools. Client B, with no capability, saw 70: its backend sessions did not get the 4 tools of each `server-everything` that make these requests (F3, F10). Each request of a server reached client A, and each answer reached the server (F9). In `shared`, the aggregator refused the requests of the calls of client B (F11).
> Prompts, completions, log messages and progress went to the correct server and to the correct client (F4 to F7). A cancel stopped the server (F8). Client B did not see the entity of client A in `perClient`, and saw it in `shared` (F14). Five more sessions added 5 processes for each `perClient` stdio server, and the count went back in 18 ms after the end (F16). A dead server lost its tools, prompts and resources in each session, with `list_changed`, and got them back (F17, F18).
> PARTIAL: a client session that asks for `2026-07-28` on the URL gets `2025-11-25` (F19).
> Findings: two defects of the aggregator, corrected before the final run. Two processes of `server-memory` with the default file share one graph. `server-memory` does not accept `logging/setLevel`. See [section 3](#3-findings-of-the-run).
> No real agent ran. This step stays manual.
> The goal and the limits of the tests are in [README.md](README.md). The tests are in [DESIGN.md](DESIGN.md).

## 1. Context of the run

This file gives the final run, on one Mac Apple Silicon. Earlier runs found two defects in the aggregator. The author corrected them before the final run ([section 3](#3-findings-of-the-run)). The files in `results/mcpaggfull/` are the source of all numbers. The results have no statistics.

| Item | Value |
|---|---|
| Date | 2026-12-21 |
| Host | Mac Apple Silicon (arm64) |
| Runs | 1, with `mise run`: the removal of `results/mcpaggfull/`, the series, then `leak-scan`, then `cleanup` |
| Duration | 60.9 s for the 20 experimentations (`run.txt`). The whole `mise run` task took about 62 s. |
| Go | 1.27.5 |
| `microsandbox` | 0.8.5 (CLI `msb` and Go SDK) |
| MCP Go SDK | v1.8.0 |
| Image of the VMs | `node:24-alpine` |
| MCP servers | `@modelcontextprotocol/server-memory` 2.2.4, `@modelcontextprotocol/server-everything` 2.5.0 |
| MCP protocol version | `2025-11-25` for all client sessions on the URL and all backend sessions. `2026-07-28` for the direct session of F2 only. |

The task `leak-scan` found no test value and no home or tmp path. After the run, the cleanup left no VM `lb-af-*`.

## 2. Findings before the series

None. The network configuration of [experiment 11](../11-mcp-aggregator/RESULT.md#2-findings-before-the-series) worked. Each `npm install` worked at the first try.

## 3. Findings of the run

- **Defect, corrected: the last progress came after the result (F7).** The server can send its last `notifications/progress` after the result of the call. The aggregator removed the map entry of the token at the end of the call. So it logged this progress as late and did not send it. A client got 3 of its 4 progress notifications. Now the aggregator keeps the entry 2 s after the end of the call ([DESIGN.md](DESIGN.md#41-aggregator)). In the final run, each client got 4.
- **Defect, corrected: a `list_changed` of a server removed the tools for a short time (F13).** At a `list_changed` from a backend session, the aggregator removed the items of this server, then added them again. During this time, the tool list of client A went from 78 to 58 tools. Now the aggregator adds the items again first, and the same names replace the old items. Then it removes only the names that are not in the new lists. In the final run, the lists did not change.
- **A client session on the URL cannot use `2026-07-28` (F19).** Client D asked for `2026-07-28` and got `2025-11-25`. The stateful HTTP handler of the Go SDK cannot serve `2026-07-28` ([DESIGN.md](DESIGN.md#6-technical-constraints-and-known-limits)). This explains the version of the client sessions in [experiment 11](../11-mcp-aggregator/RESULT.md#3-findings-of-the-run). It is a known limit, so F19 is PARTIAL. All the other features worked in this session.
- **The backend sessions use `2025-11-25`.** The aggregator forces this version. The log shows `protocol=2025-11-25` for each backend session (F3).
- **In `2026-07-28`, `server-everything` gives the request tools to each client (F2).** A direct session with no capability got 23 tools. Compared with the client with no capability of F1, it had 9 more tools: `get-roots-list`, `simulate-research-query`, `trigger-elicitation-request`, `trigger-elicitation-request-async`, `trigger-event`, `trigger-multi-step-elicitation`, `trigger-sampling-request`, `trigger-sampling-request-async` and `trigger-url-elicitation`. It did not have `toggle-simulated-logging` and `toggle-subscriber-updates`. A call to `trigger-sampling-request` gave a protocol error: `Cannot request input 'sampling' (sampling/createMessage): the request's client capabilities do not declare the required capability: rejected by transport: Bad Request`. So in this version, the server refuses the request at the time of the call. Before `2026-07-28`, the client does not get the tool.
- **Two processes of `server-memory` with the default file share one graph (F14).** Two direct processes in `lb-af-stdio` with no `MEMORY_FILE_PATH`: the second process saw the entity of the first one. So one process for each client does not isolate the clients of a server that keeps its state in a file. The aggregator of this experiment gives each `memory` process its own file with a test hook.
- **`server-memory` does not accept `logging/setLevel` (F6).** Its answer was `Method not found`, for `memory` and for `memshared`. The aggregator sent the level to each backend session, also to a server with no logging. The error did not stop the other backend sessions. Fixed after this run: the aggregator now sends the level only to a server that declares `logging`. A new run (19 PASS, 1 PARTIAL) shows no `setLevel` for `memory` and `memshared`.
- **A request of a `shared` server outside a call fails (F3).** About 0.15 s after the connection of the clients, `evshared` asked for the roots with no call in progress. The aggregator refused it with `no call in progress`. The server wrote `Failed to request roots from client` on its stderr. `server-everything` asks for the roots after `initialize` when the client declares `roots`.
- **The aggregator logs no `roots/list` for each request (F9).** The backend client of A answers `roots/list` from its copy of the roots of A. Client A got 0 `roots/list` requests in the calls of F9. The evidence of the routing of the roots is the result of `get-roots-list` and the log `roots changed`.
- **`server-everything` sends 4 tools `list_changed` after `initialize`** in each session of a client with capabilities (F3). It registers the tools that need a capability at this time. The aggregator lists the items again for each one.
- **`server-everything` in `2025-11-25` gives 4 templates** (F1). The direct session in `2026-07-28` of experiment 11 gave 5. The cause is not checked.

## 4. Counts

19 PASS, 1 PARTIAL, 0 SKIP, 0 FAIL.

## 5. Status of each experimentation

| ID | Name | Domain | Status | Duration (ms) |
|---|---|---|---|---:|
| F1 | direct-features | direct | PASS | 9928 |
| F2 | direct-2026-era | direct | PASS | 1032 |
| F3 | sessions-per-client | session | PASS | 1415 |
| F4 | prompts | prompt | PASS | 35 |
| F5 | completions | completion | PASS | 6 |
| F6 | logging | logging | PASS | 14610 |
| F7 | progress | progress | PASS | 4034 |
| F8 | cancellation | progress | PASS | 5717 |
| F9 | requests-with-capability | request | PASS | 1088 |
| F10 | requests-without-capability | request | PASS | 11 |
| F11 | requests-shared | request | PASS | 33 |
| F12 | two-clients | session | PASS | 6037 |
| F13 | server-list-changed | session | PASS | 2043 |
| F14 | memory-isolation | session | PASS | 488 |
| F15 | end-of-session | session | PASS | 773 |
| F16 | n-sessions | session | PASS | 2481 |
| F17 | kill-restart-http | failure | PASS | 5268 |
| F18 | kill-restart-stdio | failure | PASS | 5102 |
| F19 | protocol-2026-on-url | protocol | PARTIAL | 682 |
| F20 | no-leak-in-results | leak | PASS | 136 |

The duration of F1 includes the start of the two VMs and the two `npm install` runs (9888 ms). The durations of F6, F8, F12 and F17 include waits.

## 6. Key measures

| Measure | Value |
|---|---:|
| VM creation, `lb-af-stdio` and `lb-af-http` (ms) | 608, 394 |
| `npm install`, `lb-af-stdio` and `lb-af-http` (ms) | 4842, 3505 |
| Tools of `server-everything`, client with and with no capabilities (F1) | 20, 16 |
| Prompts, resources and templates of `server-everything` (F1) | 4, 8, 4 |
| Tools of `server-everything` in `2026-07-28`, no capability (F2) | 23 |
| Start of the aggregator, the `shared` servers and `everything` up (F3, ms) | 603 |
| Full tool list of client A after the connection (F3, ms) | 758 |
| Tools on the URL, client A and client B | 78, 70 |
| `memory` and `everything stdio` processes with A and B (F3) | 3, 3 |
| Log messages in the call: A at `warning`, B at `error` (F6) | 5, 4 |
| Progress notifications of A and of B, same token (F7) | 4, 4 |
| End of the call after the cancel (F8, ms) | 0 |
| Progress notifications of the cancelled call (F8) | 1 |
| Stdio processes of client C ended after its close (F15, ms) | 241 |
| Full tool list of each of the 5 sessions (F16, ms) | 453, 450, 443, 439, 448 |
| Counts back after the close of the 5 sessions (F16, ms) | 18 |
| `HeapInuse` of the test program: before, with 5 sessions, after (F16, KiB) | 12400, 26152, 15256 |
| Goroutines: before, with 5 sessions, after (F16) | 74, 189, 79 |
| Used memory of `lb-af-stdio` (`free -m`): before, with 5 sessions, after (F16, MiB) | 176, 541, 295 |
| Lists of `everything` back after the release (F17, ms) | 840 |
| Lists of `evstdio` back after the release (F18, ms) | 633 |

How to read the measures of F16:

- The test program holds the aggregator, the rig and all the test clients. So `HeapInuse` is not the memory of the aggregator alone. The growth with 5 sessions is 13752 KiB, about 2.7 MiB for each session.
- The memory of the VM grew by 365 MiB for 5 sessions: about 73 MiB for each session, with 2 Node processes. After the close, it was 119 MiB over the value before, with the processes ended. The cause is not checked.
- `lb-af-stdio` has 982 MiB. With 5 more sessions, it had 8 `memory` and 8 `everything stdio` processes, and 425 MiB stayed available. No process ended with no kill.

## 7. Results of each test

### F1 - direct-features

- The two VMs started, and each `npm install` worked at the first try.
- Both direct sessions used `2025-11-25`.
- The client with capabilities got 20 tools. The client with no capability got 16. The 4 more tools were `get-roots-list`, `trigger-elicitation-request`, `trigger-multi-step-elicitation` and `trigger-sampling-request`. Both lists had `toggle-simulated-logging` and `toggle-subscriber-updates`. No list had `trigger-url-elicitation`. The lists match [DESIGN.md](DESIGN.md#6-technical-constraints-and-known-limits).
- The prompts were `args-prompt`, `completable-prompt`, `resource-prompt` and `simple-prompt`. `args-prompt` has `city` (required) and `state` (optional).
- The server gave 8 resources and 4 templates.

### F2 - direct-2026-era

- The direct session with no capability used `2026-07-28`.
- The tools and the error of the call are in [section 3](#3-findings-of-the-run).

### F3 - sessions-per-client

- The aggregator started the `shared` backend sessions of `evshared` and `memshared`, and the HTTP process of `everything`, in 603 ms.
- Clients A and B each opened a session with `2025-11-25`.
- The log of the aggregator shows 8 backend sessions. The 3 backend sessions of A declared `sampling,roots,elicitation`. The 3 backend sessions of B declared `none`. The 2 `shared` backend sessions declared all three.
- The tools of A on `everything` and `evstdio` matched the list of F1 with capabilities. The tools of B matched the list with no capability. Both had the same `evshared_*`, `memory_*` and `memshared_*` tools. No name repeated.
- `lb-af-stdio` had 3 `memory` processes and 3 `everything stdio` processes. The PIDs of the processes of A and B came from the test hooks of the aggregator, and each process lived.
- The ping worked.

### F4 - prompts

- Client A got 12 prompts: the 4 prompts of F1 for each of `everything`, `evstdio` and `evshared`. `memory` and `memshared` have no prompts. The arguments of `everything_args-prompt` were equal to the arguments of F1.
- `everything_args-prompt` and `evstdio_args-prompt` gave the text of F1.
- `everything_resource-prompt` returned an embedded resource with the URI `demo://resource/dynamic/text/3`, with no prefix. This is an observation.
- The unknown prompt gave the error `unknown prompt "everything_lb-af-none"`.

### F5 - completions

- The completions of `department`, of `name` with the context `Sales`, and of `resourceId` gave the values of [DESIGN.md](DESIGN.md#6-technical-constraints-and-known-limits). The value `x` gave no value.
- The log shows the server `everything` and the reference with no prefix for each completion: `completable-prompt` and `demo://resource/dynamic/text/{resourceId}`.
- The unknown server gave the error `no server for reference "lb-af-none_completable-prompt"`.

### F6 - logging

- The aggregator sent the level `warning` of A to the 3 backend sessions of A. It sent the level `error` of B to the 3 backend sessions of B. It sent both levels to the 2 `shared` backend sessions. `memory` and `memshared` answered `Method not found` ([section 3](#3-findings-of-the-run)).
- A got 5 messages from `everything_trigger-log-messages`, from `warning` to `emergency`, each with the logger `everything/everything`. B got none.
- B got 4 messages from `evstdio_trigger-log-messages`, from `error` to `emergency`, with the logger `evstdio/everything`. A got no new message.
- Outside a call, with the level `debug`, A got 3 messages in 11 s: `info`, `notice` and `info`. Their logger was `everything`, because the simulated messages have no logger name. B got none.
- Observation, `shared`: A got 8 messages from `evshared_trigger-log-messages`, and B got 4. The last level sent to `evshared` was `debug`, so the server sent all 8. The aggregator sent them to each front session. The front SDK then kept only the messages at or above the level of each session.

### F7 - progress

- A and B called the long tool at the same time, with the token `lb-af-progress`. The aggregator used the backend tokens `lb-af-pt-1` for B and `lb-af-pt-2` for A.
- Each client got 4 progress notifications with its token, and no more.

### F8 - cancellation

- A cancelled the call at its first progress. The call ended at once with `context canceled`.
- The aggregator logged the cancel of the backend call `trigger-long-running-operation`.
- In 4 s, the aggregator logged no late progress. A got 1 progress notification for the call. With no cancel, the server sends 4.
- `everything_echo` worked after it.

### F9 - requests-with-capability

- For `everything` and `evstdio`, A got one sampling request and one elicitation request. The results held the answers of A. B got no request.
- `get-roots-list` gave the root of A. A got 0 `roots/list` requests ([section 3](#3-findings-of-the-run)).
- After A added a second root, the aggregator logged `roots changed count=2`. `get-roots-list` then gave both roots, on both servers.
- The log shows each sampling and elicitation request with the session ID of A.

### F10 - requests-without-capability

- The tool list of B had none of the 6 tools. The list of A had them.
- Each call of B gave a protocol error from the front: `unknown tool "<name>"`.
- B got no request. The log shows no request of a server on a backend session of B.

### F11 - requests-shared

- A and B both had the 3 request tools of `evshared`.
- The sampling, roots and elicitation requests of the calls of A reached A. The results held the answers of A.
- Each call of B gave a tool error, for example `Fulfilling input required by 'tools/call' failed: server evshared: the client has no sampling capability`. Each text named `evshared`. The log shows one refusal for each call, with the session ID of B and the missing capability.
- A got no request during the calls of B.

### F12 - two-clients

- The echo of each client held only its own message. The reads gave the text of the URI of each client.
- The aggregator sent `resources/subscribe` on the backend session of each client.
- Each client got the update of its own URI. B got no update when A triggered the URI of B. The subscriptions belong to the backend session of each client.

### F13 - server-list-changed

- After the three calls of `everything_trigger-list-changed`, A got one tools, one prompts and one resources `list_changed`. B got none.
- The lists of A after the calls were equal to the lists before.

### F14 - memory-isolation

- In `perClient`, B did not see the entity of A. A saw it.
- In `shared`, B saw the entity that A created in `memshared`.
- The default file is in [section 3](#3-findings-of-the-run).

### F15 - end-of-session

- Client C got the PIDs 311 (`memory`) and 307 (`evstdio`). The counts went from 3 to 4.
- After the close of C, both processes ended in 241 ms. The counts went back to 3.
- The log shows 3 ends of backend sessions of C: `everything`, `evstdio` and `memory`. The count of backend sessions went back to the value before C.
- A still worked. The session IDs of A and B did not change.

### F16 - n-sessions

- Each of the 5 sessions got its full tool list after 439 to 453 ms.
- After each session, both counts grew by 1, from 4 to 8.
- After the close of the 5 sessions, the counts were back to 3 in 18 ms.
- The memory values are in [section 6](#6-key-measures). `evstdio_echo` of A worked after the close.

### F17 - kill-restart-http

- `pkill -9` ended the HTTP process. The control `pgrep` found it before the kill and none after. Both backend sessions of `everything` died.
- A and B each got one tools, one prompts and one resources `list_changed` after the death. Their lists were the lists before the kill, with no item of `everything`.
- The call, the prompt and the completion on `everything` each gave the error `server everything is not available`. `evstdio_echo` worked.
- After the release, the aggregator started the HTTP process again and opened the backend sessions of A and B. It sent the level of each client again. The lists were back after 840 ms. A and B each got the three `list_changed` again.
- The session IDs did not change, and `everything_echo` worked.

### F18 - kill-restart-stdio

- `kill -9` ended the `evstdio` processes of A (PID 235) and B (PID 243). The `evshared` process still lived.
- A and B each got the three `list_changed` after the death. The call, the prompt and the completion gave `server evstdio is not available`. `everything_echo` worked.
- After the release, each session got a new process: PID 490 for A and 489 for B. The count of `everything stdio` processes was back to 3. The lists were back after 633 ms, and each client got the three `list_changed` again.
- The session IDs did not change, and `evstdio_echo` worked.

### F19 - protocol-2026-on-url

- Client D asked for `2026-07-28` and the session used `2025-11-25`. The SDK client logged no error.
- D got its full tool list, the prompts and an echo.
- The step `protocol` is PARTIAL. The step `subscribe` did not run.

### F20 - no-leak-in-results

- The scan found the planted control and the planted home path first.
- It found no test value and no home or tmp path in the files that existed at that time.
- The task `leak-scan` covered all files after the run and found nothing.

## 8. Limits of this run

- One final run, no statistics.
- One Mac, `microsandbox` 0.8.5, MCP Go SDK v1.8.0. Linux is not run.
- The manual step of [README.md](README.md#45-manual-check-with-a-real-agent-not-done) is not done. The command `mise run serve` did not run.
- The memory of the aggregator alone is not measured. The value of F16 is for the whole test program.
- The limits of the tests by design are in [README.md](README.md#3-scope-and-limits-of-the-tests).

## 9. Points to watch

- **`perClient` isolates the processes, not the storage of a server** (F14). A server that keeps its state in a file of its MicroVM shares this state between the processes. The spec has no setting for a storage path for each session.
- **The protocol `2026-07-28` has no sessions** (F19). `perClient` needs a client session to anchor the backend sessions. On the URL, a stateful handler serves only `2025-11-25`. The spec must say how `perClient` works with `2026-07-28` clients.
- **The capability rule depends on the protocol era of the server** (F2, F10). Before `2026-07-28`, the server does not offer the tool. In `2026-07-28`, it offers the tool and refuses the request at the time of the call.
- **A `shared` server can ask for a request outside a call** (F3). The aggregator refuses it. `server-everything` only writes an error on its stderr.
- **The aggregator sends `logging/setLevel` only to a server that declares `logging`** (F6). `server-memory` answered `Method not found` before the fix.
- **Each `perClient` session costs about 73 MiB in the VM** for one `memory` and one `everything stdio` process (F16). A limit on the number of sessions stays open.
- **A tool name or a URI in a prompt keeps its original form** (F4).
- **A `list_changed` must not remove items before it adds them** ([section 3](#3-findings-of-the-run)). The first version of the aggregator made the tools go away for a short time.

## 10. Conclusion

In the final run, 19 of 20 experimentations passed, and F19 was PARTIAL. The requirements of the [README](README.md#2-decision-recap) held, except a client session in `2026-07-28` on the URL. The tests showed that:

- One aggregator in Go gives each client session its own backend sessions, each with the capabilities of its client (F3).
- Prompts, completions, logging, progress and cancellation work through the URL, with the prefix of the server, for the correct client (F4 to F8).
- A request of a server reaches the client that owns the backend session. In `perClient`, a server cannot send a request that its client does not declare. In `shared`, the aggregator refuses it (F9 to F11).
- Two clients get only their own answers, updates and `list_changed` (F7, F12, F13).
- The end of a session stops its stdio processes, also for 5 sessions (F15, F16).
- A dead server loses its items in each session and gets them back, with `list_changed`, in the same sessions (F17, F18).

For the spec ([Sessions](../../docs/specs/2026-12-20-configuration-and-cli-design.md#sessions), [Features of the servers](../../docs/specs/2026-12-20-configuration-and-cli-design.md#features-of-the-servers) and [Requests of a server](../../docs/specs/2026-12-20-configuration-and-cli-design.md#requests-of-a-server)):

- The rules for `perClient` and `shared` hold in the tested parts, with clients and backend sessions in `2025-11-25`.
- The rules for prompts, completions, logging, progress, cancellation, ping and `list_changed` hold.
- The rules for sampling, roots and elicitation hold in `perClient`. In `shared`, the routing to the client of the call holds for one client at a time.
- `perClient` does not isolate a server that keeps its state in a file (F14).
- A client session in `2026-07-28` on the URL stays open. With the Go SDK, it needs a stateless handler, and a stateless handler has no session for `perClient`.

One run on one Mac is not a measured proof. The data does not cover a real agent CLI, a client that goes away with no close, or more than 7 client sessions. It does not cover two clients with calls in progress to one `shared` server at the same time. It does not cover the authentication of the URL or the aggregator in the Daemon.

Next steps (not decisions):

- Do the manual check with a real agent ([README.md](README.md#45-manual-check-with-a-real-agent-not-done)).
- Decide how `perClient` works with a client in `2026-07-28`, and test a stateless front.
- Decide how a server with a state in a file gets a path for each session.
- Send `logging/setLevel` only to a server that declares `logging`.
- Test a client that goes away with no close, and a limit on the number of sessions.

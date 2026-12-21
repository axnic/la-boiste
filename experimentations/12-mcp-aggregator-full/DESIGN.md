# POC - Design and test protocols of the full MCP aggregator

This document gives the design, the tests and the steps of each experimentation. It gives no result and no measure. The goal, the limits of the tests, the way to rerun and the glossary are in [README.md](README.md). The run, the results and the conclusion are in [RESULT.md](RESULT.md).

## 1. Question

Can one Go process give each client session its own sessions to the MCP servers, with the capabilities of this client? Do prompts, completions, logging, progress, cancellation, sampling, roots and elicitation go to the correct server and to the correct client? What does the VM pay for each client session?

The reason for the experimentation is in [README.md](README.md#1-context-and-goal).

## 2. Requirements and approach

The requirements of the author:

1. The tests record the prompts, the tools and the capabilities of `server-everything` 2.5.0 for a client with capabilities and for a client with none. These lists are the reference of the tests (F1).
2. The tests record what `server-everything` does in `2026-07-28` for a client that declares no capability (F2).
3. Each backend session of a `perClient` server has the capabilities of its client, and only those. The tool list of each client follows the capabilities of its own backend sessions. The aggregator answers a ping (F3).
4. A prompt has the name `<server>_<prompt>`. `prompts/get` gives the server the arguments with no change (F4).
5. `completion/complete` goes to the server of the prompt or of the template, with the prefix removed (F5).
6. A log message of a backend session goes to its client only. The logger name has the server name as a prefix. `logging/setLevel` goes to the backend sessions of its client only (F6).
7. A client gets the progress of its call with its own token. Two clients with the same token get only their own progress (F7).
8. The cancel of a client reaches the server, and the server stops its work (F8).
9. In `perClient`, a sampling, a roots and an elicitation request of a server reach the client that owns the backend session. The answer reaches the server (F9).
10. In `perClient`, a server cannot send a request that its client does not declare (F10).
11. In `shared`, a request of a server goes to the client of the call in progress. The aggregator refuses the request if this client does not declare the capability (F11).
12. Two clients at the same time get only their own answers and their own `resources/updated` (F12).
13. A `list_changed` from a backend session reaches only the client of this session (F13).
14. In `perClient`, a client does not see the entity of another client in `memory`. In `shared`, it sees it (F14).
15. The end of a client session ends its backend sessions and kills its stdio processes. The other clients still work (F15).
16. With N client sessions, each `perClient` stdio server has N more processes in its VM. The count goes back at the end. The tests record the memory of the aggregator and of the VM (F16).
17. A dead server loses its tools, prompts and resources in each client session, with `list_changed`. They come back in the same client sessions after the restart (F17, F18).
18. The tests record if a client session on the URL can use `2026-07-28` (F19).
19. The results hold no home path, no tmp path and no test value (F20 and the task `leak-scan`).

The approach:

- Two VMs, from the image `node:24-alpine`. Each VM installs its servers with `npm` at the start.
- VM `lb-af-stdio` runs the stdio servers `evstdio`, `evshared`, `memory` and `memshared`. The aggregator starts each process with `ExecStream`, as in [experiment 11](../11-mcp-aggregator/DESIGN.md#42-stdio-backend-through-the-msb-sdk).
- VM `lb-af-http` runs `mcp-server-everything streamableHttp` on the guest port 3001. `msb` publishes this port on `127.0.0.1` of the Mac. One process serves all the backend sessions of `everything`.
- The aggregator is a package of the test program. It serves one URL, `http://127.0.0.1:<port>/mcp` (streamable HTTP).
- Two clients of the MCP Go SDK stand for two agents. Client A declares sampling, roots and elicitation. Client B declares no capability. Both open one session at F3 and keep it until F19.
- More clients join for a short time: client C (F15), five clients (F16) and client D (F19).
- F1 and F2 open direct sessions on the published port of `lb-af-http`. Their lists are the reference for the lists through the aggregator.

## 3. Architecture

```mermaid
flowchart LR
    subgraph host["Mac"]
        CA["client A<br/>sampling, roots, elicitation"]
        CB["client B<br/>no capability"]
        D["direct clients<br/>(F1, F2)"]
        subgraph AG["aggregator 127.0.0.1:port/mcp"]
            FA["front server<br/>of session A"]
            FB["front server<br/>of session B"]
            SH["shared backend sessions<br/>evshared, memshared"]
        end
        R["mcpaggfull<br/>(rig and tests)"]
        CA -->|"streamable HTTP"| FA
        CB -->|"streamable HTTP"| FB
        R -->|"SDK: VMs, kill, count"| V1
        R -->|"SDK: VMs, kill"| V2
    end
    subgraph V1["lb-af-stdio"]
        PA["evstdio A, memory A"]
        PB["evstdio B, memory B"]
        PS["evshared, memshared"]
    end
    subgraph V2["lb-af-http"]
        E["mcp-server-everything<br/>streamableHttp :3001"]
    end
    FA -->|"ExecStream, own processes"| PA
    FB -->|"ExecStream, own processes"| PB
    FA --> SH
    FB --> SH
    SH -->|"ExecStream, one process each"| PS
    FA -->|"own MCP session"| E
    FB -->|"own MCP session"| E
    D -->|"HTTP 127.0.0.1:published port"| E
```

The aggregator, the rig and the test clients are in one process on the Mac. The test clients use only the URL. The direct clients use only the published port. They do not use the code of the aggregator.

## 4. Pieces

### 4.1 Aggregator

The aggregator is in `internal/aggregator`. It starts from the code of experiment 11 and uses the MCP Go SDK v1.8.0. The rules of [experiment 11](../11-mcp-aggregator/DESIGN.md#41-aggregator) apply, except where this table changes them.

| Item | Value |
|---|---|
| Servers | Each server has a name, a kind (stdio or HTTP), a command and a mode: `perClient` (default) or `shared`. The servers are in [README.md](README.md#2-decision-recap). |
| Front | One `mcp.Server` for each client session. The HTTP handler gives a new server to each request with no `Mcp-Session-Id`. Capabilities: `tools`, `prompts` and `resources`, each with `listChanged`. `resources` also has `subscribe`. Also `completions` and `logging`. The handler is stateful, as in experiment 11. |
| Start of a client session | The `InitializedHandler` of the front server reads the capabilities of the client from its `initialize` request. For each `perClient` server, the aggregator opens a backend session. Then it adds the tools, prompts, resources and templates of each backend session to the front server of this client. It adds the items of the `shared` backend sessions too. It logs each backend session that it opens. |
| Backend client | One `mcp.Client` for each backend session. The aggregator sets `ClientOptions.Capabilities` explicitly, so the SDK does not add its default `roots`. A `perClient` backend client declares the sampling, roots and elicitation capabilities of its client, and only those. It sets the matching handlers only for these. A `shared` backend client declares all three. |
| Protocol of a backend session | `2025-11-25`, set with `ClientSessionOptions.ProtocolVersion`. The reason is in [section 6](#6-technical-constraints-and-known-limits). The aggregator logs the protocol version of each backend session. |
| Capabilities log | At each backend `initialize`, the aggregator logs the server, the client session ID and the capabilities that it sends. F3 reads this log. |
| stdio in `perClient` | One process for each backend session, with `ExecStream` and a stdin pipe. The aggregator replaces the text `{session}` in the arguments with a short ID of the backend session. This is a test hook for the memory file ([section 6](#6-technical-constraints-and-known-limits)). It is not a feature of the spec. |
| HTTP in `perClient` | One process for the server. A supervisor goroutine starts it with `ExecStream` and no stdin, as in experiment 11. Each client session opens its own MCP session on the published port. |
| `shared` | One backend session for all clients, started with the aggregator, as in experiment 11. |
| End of a client session | When the front session ends (`ServerSession.Wait` returns), the aggregator closes its backend sessions. It kills their stdio processes with `ExecHandle.Kill`. The HTTP backend session ends with the close of the SDK client. The aggregator logs each step. |
| Tool names | `<server>_<tool>`, as in experiment 11. |
| Prompts | `<server>_<prompt>`, added with `Server.AddPrompt`. The arguments and the other fields do not change. The handler calls `prompts/get` on the backend session of this client with the original name and the arguments unchanged. It passes the result unchanged. A tool name or a URI in the text of the result does not change. |
| Completions | The front has a `CompletionHandler`. For a reference `ref/prompt`, the text before the first `_` of the name is the server. For a reference `ref/resource`, the prefix `boiste://<server>/` gives the server. The aggregator removes the prefix and calls `completion/complete` on the backend session of this client. It passes the argument and the context unchanged. An unknown server gives an error that names the reference. The aggregator logs the server of each completion. |
| Logging | A receiving middleware sees each `logging/setLevel` of a client. The front SDK keeps the level of the front session. The aggregator sends the same level to each `perClient` backend session of this client and to each `shared` backend session. The `LoggingMessageHandler` of a backend client calls `ServerSession.Log` on the front session of its client. A `shared` backend sends its messages to all front sessions. After a restart, the aggregator sends the level of the client to the new backend session again. The logger name is `<server>/<logger>`, or `<server>` if the server gives no logger name. |
| Progress | If a call of a client has a progress token, the aggregator makes a new token for the backend call: `lb-af-pt-<n>`. It maps this token to the front session and the token of the client. The `ProgressNotificationHandler` of the backend client finds the map entry. It calls `ServerSession.NotifyProgress` with the token of the client. The aggregator removes the entry 2 s after the end of the call, because the last progress can come after the result. A progress with no entry is a late progress. The aggregator logs it and does not send it. |
| Cancellation | At `notifications/cancelled`, the front SDK cancels the context of the handler. The aggregator calls the backend with this context. So the backend SDK client sends `notifications/cancelled` to the server. The aggregator logs the cancel of each backend call. |
| Requests in `perClient` | The `CreateMessageHandler` and the `ElicitationHandler` of the backend client call `CreateMessage` and `Elicit` on the front session that owns the backend session. Roots: at the start of a backend session, the aggregator calls `ListRoots` on the front session. It puts a copy of the roots in the backend client (`Client.AddRoots`). The SDK answers `roots/list` from this copy. At a `roots/list_changed` of the client, the aggregator lists the roots again and changes the copy. So the SDK sends `roots/list_changed` to the backend. The aggregator logs each request of a server and the client session that gets it. |
| Requests in `shared` | The aggregator keeps the front sessions with a call in progress to each `shared` backend. A request of the server goes to the client of the call in progress. A receiving middleware of the backend client sends `roots/list` to this client too. The aggregator refuses the request in three cases, with an error that names the server. The cases are: no call in progress, calls of more than one client in progress, or a client with no such capability. It logs each refusal. The case of more than one client is a limit of the prototype, not a rule of the spec. |
| `list_changed` from a server | The backend client has a `ToolListChangedHandler`, a `PromptListChangedHandler` and a `ResourceListChangedHandler`. On each one, the aggregator lists the items again. It adds them again to the front server of its client first, so an item with the same name replaces the old one. Then it removes only the names that are not in the new lists. So no item is missing for a short time. For a `shared` backend, it changes the items in all front servers. The front SDK sends the `list_changed` to the client. |
| Subscriptions | In `perClient`, the `SubscribeHandler` sends `resources/subscribe` to the backend session of this client. It keeps no count. In `shared`, the counts of experiment 11 apply. The `ResourceUpdatedHandler` of a `perClient` backend client calls `ResourceUpdated` on the front server of its client only. |
| Death and restart | Each backend session has its own supervisor, with the delays of experiment 11. A stdio backend session dies with its process. An HTTP process has one supervisor. Its death ends all the backend sessions of this server, and its restart starts them all again. The aggregator removes the tools, prompts, resources and templates of a dead backend session from the front server of its client. It adds them again after the restart. The hold of experiment 11 is for each server: it holds all the backend sessions of the server. |
| Call to a dead server | The middleware of experiment 11 also catches `prompts/get` and `completion/complete`. It gives the error `server <name> is not available`. |
| Time limit | 5 s for each call, as in experiment 11. |
| Ping | The front SDK answers `ping`. |
| Test hooks | The tests read the client session IDs and the count of backend sessions from the aggregator. They also read the PIDs of the stdio processes, for each client session and each server. They are not features of the spec. |

### 4.2 Test clients

The test client is in `mcpaggfull/client.go`. It is an `mcp.Client` of the MCP Go SDK with `mcp.StreamableClientTransport`. The standalone SSE stream is on. The client records each request and each notification that it gets, with its time:

- `notifications/tools/list_changed`, `notifications/prompts/list_changed` and `notifications/resources/list_changed`.
- `notifications/resources/updated`, with the URI.
- `notifications/message`, with the level, the logger name and the data.
- `notifications/progress`, with the token, the progress and the total.
- `sampling/createMessage`, `elicitation/create` and `roots/list`, with the parameters.

The two kinds of client:

| Client | Options | Answers |
|---|---|---|
| A (and the direct client "with capabilities") | `Capabilities` not set, so the SDK declares `roots` with `listChanged`. A `CreateMessageHandler` and an `ElicitationHandler`. One root: `file:///lb-af/root-a`. | Sampling: the role `assistant`, the model `lb-af-model`, the text `lb-af-sample-<hex>`. Elicitation: the action `accept` with the content `{"name": "lb-af-name-<hex>"}`. |
| B, C, the five clients of F16 (and the direct client "with no capability") | `Capabilities: &mcp.ClientCapabilities{}`. No handler. | None |

The values `<hex>` are random in each run. They are not secrets.

The direct clients of F1 and F2 and client D of F19 use the same code, with a protocol version in `ClientSessionOptions`.

### 4.3 Rig

The rig is in `internal/stack`. The tests and `cmd/serve` use it. In the series, it runs once, in the first step of F1 (`start-vms`). It does these steps:

1. It picks a free port on `127.0.0.1` for the published port of `lb-af-http`.
2. It removes the VMs `lb-af-stdio` and `lb-af-http` if an earlier run left them.
3. It starts the two VMs with the configuration of [section 5](#5-sandbox-configuration), one after the other. It tries a failed creation again, 3 times at most.
4. It runs `npm install -g` in each VM, with the versions of [section 5](#5-sandbox-configuration). It tries a failed install again, 3 times at most. It logs the duration.
5. It starts `mcp-server-everything streamableHttp` in `lb-af-http` for F1 and F2. It stops this process at the end of F2.

The aggregator starts in F3, on `127.0.0.1:0` (a free port).

`cmd/serve` uses the same rig and starts the aggregator on `127.0.0.1:4483`.

## 5. Sandbox configuration

The experiment uses no CUE template. The rig gives the SDK options directly.

| Item | `lb-af-stdio` | `lb-af-http` |
|---|---|---|
| Image | `node:24-alpine`, anonymous pull | `node:24-alpine`, anonymous pull |
| Memory | 1 GiB | 1 GiB |
| Maximum life | 30 min | 30 min |
| Packages (`npm install -g`) | `@modelcontextprotocol/server-memory@2.2.4`, `@modelcontextprotocol/server-everything@2.5.0` | `@modelcontextprotocol/server-everything@2.5.0` |
| Network | `DefaultEgress: deny`. One egress rule allows the domain `registry.npmjs.org`. `TLSConfig.InterceptedPorts: [443]`. | The same. |
| Published port | None | `WithPortBindings`: `127.0.0.1:<free port>` to guest port 3001 |
| Secret | None | None |

The server commands:

| Server | Command | Stdin |
|---|---|---|
| `everything` | `env HOST=0.0.0.0 PORT=3001 mcp-server-everything streamableHttp` | None |
| `evstdio` | `mcp-server-everything stdio` | Pipe |
| `evshared` | `mcp-server-everything stdio` | Pipe |
| `memory` | `env MEMORY_FILE_PATH=/tmp/lb-af-memory-{session}.jsonl mcp-server-memory` | Pipe |
| `memshared` | `env MEMORY_FILE_PATH=/tmp/lb-af-memshared.jsonl mcp-server-memory` | Pipe |

The commands use `env`, not a shell. The TLS interception on port 443 is necessary for `npm` ([experiment 11](../11-mcp-aggregator/RESULT.md#2-findings-before-the-series)).

## 6. Technical constraints and known limits

The facts on `server-everything` 2.5.0 and `server-memory` 2.2.4 come from the source of the npm packages. The facts on the MCP Go SDK v1.8.0 come from its source.

- **The two eras of the protocol.** From `2026-07-28`, MCP has no `initialize` and no session. Each request carries the capabilities of the client and the log level in its `_meta`. `logging/setLevel` and `resources/subscribe` do not exist. A server does not send a request to the client. It returns an "input required" result in the answer of `tools/call`, `prompts/get` or `resources/read` (multi round trip, SEP-2322). The client then calls again with the answers.
- **The Go SDK client asks for `2026-07-28` first.** `Client.Connect` sends `server/discover`. It falls back to `initialize` with `2025-11-25` if the server refuses. `ClientSessionOptions.ProtocolVersion` sets the version that the client asks for.
- **A stateful Go SDK server cannot serve `2026-07-28` over HTTP.** The source of `StreamableHTTPHandler` says it: the new protocol works only with `StreamableHTTPOptions.Stateless`. A stateful handler refuses `server/discover` in this version, so the client falls back to `2025-11-25`. This explains the version of the client sessions in experiment 11. A stateless handler has no session, so it cannot hold the backend sessions of a client. F19 records the behavior.
- **So the backend sessions use `2025-11-25`.** The rules of the spec for `perClient` use `initialize` with the capabilities of the client, `logging/setLevel` and `resources/subscribe`. These exist only in the era before `2026-07-28`. In experiment 11, the backend sessions used `2026-07-28`.
- **The Go SDK converts a multi round trip for an old client.** For a session before `2026-07-28`, the server middleware of the SDK sends a real `sampling/createMessage`, `elicitation/create` or `roots/list` request to the client. Then it calls the handler again with the answer. A Go SDK server cannot send these requests in a session in `2026-07-28`. The TypeScript server `server-everything` uses multi round trip results in both eras too. Its source says so for sampling and roots.
- **`server-everything` 2.5.0 gives different tools to each client.**
  - All clients: `echo`, `get-annotated-message`, `get-env`, `get-header-params`, `get-resource-links`, `get-resource-reference`, `get-structured-content`, `get-sum`, `get-tiny-image`, `gzip-file-as-resource`, `trigger-list-changed`, `trigger-log-messages`, `trigger-long-running-operation`, `trigger-resource-update`.
  - A client before `2026-07-28` also gets `toggle-simulated-logging` and `toggle-subscriber-updates`.
  - A client before `2026-07-28` gets `get-roots-list` only if it declares `roots`. It gets `trigger-elicitation-request` and `trigger-multi-step-elicitation` only if it declares form elicitation. It gets `trigger-url-elicitation` only if it declares URL elicitation. It gets `trigger-sampling-request` only if it declares `sampling`.
  - A client in `2026-07-28` gets all the tools that need a capability, and also `simulate-research-query`, `trigger-sampling-request-async`, `trigger-elicitation-request-async` and `trigger-event`. The server refuses a request that the client does not declare, with the error code `-32021`.
- **So, in `perClient`, a server cannot send a request that its client does not declare.** Before `2026-07-28`, the backend session of client B does not get the tool. Through the aggregator, client B does not see it.
- **The tools that make requests**, with their arguments:
  - `trigger-sampling-request`: `prompt` (string), `maxTokens` (number, default 100). The request has the system prompt `You are a helpful test server.` and the text `Resource trigger-sampling-request context: <prompt>`. The result holds `LLM sampling result:` and the answer of the client.
  - `get-roots-list`: no argument. The result lists the name and the URI of each root.
  - `trigger-elicitation-request`: no argument. The form has 13 fields. The form requires only `name`. With the action `accept`, the result holds the line `- Name: <name>`.
- **Logging.** The server declares `logging` in both eras. `trigger-log-messages` (no argument) sends one message at each of the 8 levels during the call: `debug`, `info`, `notice`, `warning`, `error`, `critical`, `alert`, `emergency`. The logger name is `everything`. The data is `<level>-level message`. The server sends only the messages at or above the level of the session. `toggle-simulated-logging` (before `2026-07-28` only) starts or stops a timer. The timer sends one message with a random level every 5 s, outside a call.
- **The Go SDK sends no log message to a session with no level.** `ServerSession.Log` drops the message if the client did not set a level. This is true on the front of the aggregator too.
- **Progress and cancellation.** `trigger-long-running-operation` takes `duration` (s, default 10) and `steps` (default 5). It sends `notifications/progress` after each step if the call has a progress token. At a cancel, it stops and sends no more progress. A duration of 10 s is over the time limit of the aggregator, so the tests use 4 s.
- **Prompts of `server-everything`:** `simple-prompt` (no argument), `args-prompt` (`city` required, `state` optional, text `What's weather in <city>, <state>?`), `completable-prompt` (`department` and `name`, with completions), `resource-prompt` (`resourceType`: `Text` or `Blob`, `resourceId`: a positive integer). `resource-prompt` returns an embedded resource with its original URI `demo://resource/dynamic/text/<id>`.
- **Completions of `server-everything`:**
  - `completable-prompt`, argument `department`: the values of `Engineering`, `Sales`, `Marketing` and `Support` that start with the text.
  - `completable-prompt`, argument `name`: three names for each department in the context. `Sales` gives `David`, `Eve` and `Frank`.
  - The templates `demo://resource/dynamic/text/{resourceId}` and `demo://resource/dynamic/blob/{resourceId}`, argument `resourceId`: the text if it is a positive integer, else nothing.
- **`trigger-list-changed`** takes `list`: `tools`, `prompts` or `resources`. Before `2026-07-28`, it sends `notifications/<list>/list_changed` to its session. The list does not change.
- **State of `server-everything` for each session.** The HTTP server makes one server instance for each session before `2026-07-28`. The subscriptions, the log level and the simulated logging belong to this instance. `trigger-resource-update` notifies only the subscriptions of its own instance.
- **`server-memory` reads its file at each call.** Each tool call loads the graph from the memory file. With no `MEMORY_FILE_PATH`, the file is `memory.jsonl` in the directory of the package. So two processes in the same VM share one graph. One process for each client does not isolate the clients. The aggregator gives each `memory` process its own file with the hook `{session}`. F14 also records the default case, with no aggregator.
- **`server-memory` 2.2.4 has no prompts and no completions.** It has 9 tools and the resource `memory://knowledge-graph` ([experiment 11](../11-mcp-aggregator/RESULT.md#a1---stdio-via-sdk)).
- **The Go SDK client declares `roots` by default.** A client with `Capabilities` not set declares `roots` with `listChanged`. A client with no capability must set `Capabilities` to an empty value. The backend clients of the aggregator do it too.
- **The tools of a session come after `initialize`.** The aggregator opens the backend sessions in the `InitializedHandler`. A client that calls `tools/list` at once can get a short list. The tests wait for the full list.
- **Memory of `lb-af-stdio`.** In F16, the VM runs about 16 Node processes. It is not known if 1 GiB is sufficient. F16 logs the memory of the VM. If a process ends with no kill, increase the memory and record it in `RESULT.md`.
- `ExecHandle.Close` does not kill the process. The aggregator calls `Kill` to stop a backend.
- The rig kills a process with `kill -9`. The aggregator does not get a signal or a message before the death.

## 7. Test scenarios

| ID | Name | Domain | Test | Expected result |
|---|---|---|---|---|
| F1 | direct-features | direct | Start the VMs. Open a direct session in `2025-11-25` on `everything` with a client with capabilities, and one with no capability. List the tools, prompts, resources and templates. Get `args-prompt`. | The tool lists match the rules of [section 6](#6-technical-constraints-and-known-limits). The four prompts are there. |
| F2 | direct-2026-era | direct | Open a direct session in `2026-07-28` with no capability. List the tools. Call `trigger-sampling-request`. | Observation: the tool list and the error of the call. |
| F3 | sessions-per-client | session | Start the aggregator. Connect clients A and B. Read the capabilities of each backend session in the log. List the tools of each client. Count the processes. Ping. | Each backend session has the capabilities of its client. The lists of A and B differ as in F1. Two processes for each `perClient` stdio server, one for each `shared` server. |
| F4 | prompts | prompt | List the prompts. Get `everything_args-prompt` and `evstdio_args-prompt` with arguments. Get `everything_resource-prompt`. Get an unknown prompt. | Each name has its prefix. The text equals the direct text of F1. The unknown prompt gives an error. |
| F5 | completions | completion | Complete an argument of `everything_completable-prompt`, with and with no context. Complete `resourceId` of a prefixed template. Complete for an unknown server. | The values of [section 6](#6-technical-constraints-and-known-limits). The aggregator logs the server `everything`. The unknown server gives an error. |
| F6 | logging | logging | A and B set different levels. Each calls `trigger-log-messages`. A starts the simulated logging. | Each client gets only its messages, at or above its level, with the logger `<server>/everything`. B gets no message of A. |
| F7 | progress | progress | A and B call `everything_trigger-long-running-operation` at the same time, with the same progress token. | Each gets 4 progress notifications with the token, and no more. |
| F8 | cancellation | progress | A calls the long tool with a token, then cancels it after the first progress. | The call ends with an error. No late progress at the aggregator. The session works. |
| F9 | requests-with-capability | request | A calls the tools of sampling, roots and elicitation on `everything` and `evstdio`. A changes its roots and calls `get-roots-list` again. | A gets each request and its answer reaches the server. B gets no request. The new root reaches the server. |
| F10 | requests-without-capability | request | B calls the same tools on `everything` and `evstdio`. | Each call gives an error (unknown tool). No request of a server goes to B. |
| F11 | requests-shared | request | A calls the request tools of `evshared`. B calls them too. | The requests of A's calls reach A. The aggregator refuses the requests of B's calls. B gets an error. |
| F12 | two-clients | session | A and B call `echo`, read a resource and subscribe at the same time, to different URIs. Each triggers an update. | Each gets only its echo and its update. A trigger of A does not reach the subscription of B. |
| F13 | server-list-changed | session | A calls `everything_trigger-list-changed` for each list. | A gets the three `list_changed`. B gets none. |
| F14 | memory-isolation | session | A creates an entity in `memory`, B reads its graph. The same with `memshared`. Two direct `memory` processes with the default file. | `perClient`: B does not see the entity. `shared`: B sees it. Default file: observation. |
| F15 | end-of-session | session | Client C connects, then closes. | Its stdio processes end. Its backend sessions end. A still works. |
| F16 | n-sessions | session | Open 5 more client sessions one after the other, then close them. Count the processes and read the memory after each step. | The count of each `perClient` stdio server grows by 1 for each session and goes back at the end. The test records the memory. |
| F17 | kill-restart-http | failure | Hold the restart of `everything`, kill it, check, release. | A and B lose the tools, prompts and resources of `everything`, with `list_changed`. They come back in the same sessions. |
| F18 | kill-restart-stdio | failure | The same for `evstdio`: kill the processes of A and B. | The same as F17. Each session has a new process. |
| F19 | protocol-2026-on-url | protocol | Client D asks for `2026-07-28` on the URL. | Observation of the version. PASS if `2026-07-28` and the features work. PARTIAL if the version falls back. |
| F20 | no-leak-in-results | leak | A scan of `results/` in the program, with a planted control. The task `leak-scan` scans all files after the program. | No test value, no home path and no tmp path. |

## 8. Protocols

The protocols follow the order of the IDs. Each step name is in backticks and equals the step name in the code. A control is a case that must succeed, or a planted value that a scan must find. The cleanup of [section 10.2](#102-fixtures) runs once, after F20.

The tests share the VMs, the aggregator and the sessions of clients A and B. A test that needs a state that an earlier test did not make is SKIP:

| Test | Needs |
|---|---|
| F2 | The VMs and the HTTP process (F1) |
| F3 | The tool lists of F1 |
| F4 | The sessions of A and B (F3), and the prompt text of F1 |
| F5 to F14 | The sessions of A and B (F3) |
| F15, F16 | The aggregator, the session of A and the counts of F3 |
| F17 | The sessions of A and B (F3) |
| F18 | The sessions of A and B, `everything` up (F17), and the counts of F3 |
| F19 | The aggregator (F3) |

A "wait for X" step checks X every 200 ms. For F17 and F18, `T0` is a time of reference. Each time is in ms since `T0`.

### 8.1 F1 - direct-features

1. `start-vms`: the rig of [section 4.3](#43-rig).
2. `connect`: open two direct sessions on `http://127.0.0.1:<published port>/mcp` with the protocol `2025-11-25`. One client has capabilities, one has none ([section 4.2](#42-test-clients)). Log the protocol version and the capabilities of the server for each one.
3. `tools`: list the tools of each session. Log the names. The list of the client with no capability must hold the tools for all clients and the two old tools of [section 6](#6-technical-constraints-and-known-limits). It must hold no tool that needs a capability. The list of the other client must also hold `get-roots-list`, `trigger-sampling-request`, `trigger-elicitation-request` and `trigger-multi-step-elicitation`, and not `trigger-url-elicitation`. Keep the two lists for F3.
4. `prompts`: list the prompts. The list must hold `simple-prompt`, `args-prompt`, `completable-prompt` and `resource-prompt`. Get `args-prompt` with `city: lb-af-city`, `state: lb-af-state`. The text must be `What's weather in lb-af-city, lb-af-state?`. Keep it for F4.
5. `resources`: list the resources and the templates. Log the counts.

PASS if steps 1 to 5 hold.

### 8.2 F2 - direct-2026-era

This test is an observation of the server, with no aggregator.

1. `connect`: open a direct session with no capability and with no protocol version in `ClientSessionOptions`. Log the protocol version. It must be `2026-07-28`. If not, the test is SKIP with the reason.
2. `tools`: list the tools. Log the count and the difference with the list of F1 for the client with no capability.
3. `call-sampling`: call `trigger-sampling-request` with `prompt: lb-af-prompt`. Log the kind of answer (result, tool error or protocol error) and the text.

At its end, the test kills the HTTP process and waits 1 s. PASS if steps 1 to 3 run. The logs are the result.

### 8.3 F3 - sessions-per-client

1. `start-aggregator`: start the aggregator on a free port. It starts `everything`, `evshared` and `memshared`. Wait until all three are `up`, for 90 s at most.
2. `connect`: connect client A, then client B, on the URL. Log the session IDs and the protocol versions. Wait until each client has a tool list that holds the prefixes of the five servers, for 30 s at most. Log the time.
3. `backend-capabilities`: read the capabilities log of the aggregator ([section 4.1](#41-aggregator)). The backend sessions of A on `everything`, `evstdio` and `memory` must declare `sampling`, `roots` and `elicitation`. The backend sessions of B must declare none of them. The `shared` backend sessions must declare all three. Log each line.
4. `tool-lists`: list the tools of A and of B. For `everything` and `evstdio`, the tools of A with the prefix removed must equal the list of F1 with capabilities. The tools of B must equal the list of F1 with no capability. Both clients must have the same `evshared_*`, `memory_*` and `memshared_*` tools. No name must repeat.
5. `processes`: in `lb-af-stdio`, count the processes with `pgrep -f mcp-server-memory` and `pgrep -f "mcp-server-everything stdio"`. Each count must be 3: one for A, one for B and one `shared`. The aggregator gives the PID of the process of each client on `memory` and on `evstdio`. Each of these processes must live (`kill -0`). Keep the counts for F15 to F18.
6. `ping`: A pings the aggregator. It must work.

PASS if steps 1 to 6 hold.

### 8.4 F4 - prompts

1. `list`: A lists the prompts. Each name must start with `everything_`, `evstdio_` or `evshared_`. No `memory_` or `memshared_` prompt. The `everything_*` prompts, with the prefix removed, must equal the list of F1. Log the arguments of `everything_args-prompt`. They must equal the arguments of F1.
2. `get-args`: A gets `everything_args-prompt` with `city: lb-af-city` and `state: lb-af-state`. The text must equal the text of F1. Then the same with `evstdio_args-prompt`.
3. `get-resource`: A gets `everything_resource-prompt` with `resourceType: Text` and `resourceId: 3`. Log the URI of the embedded resource. This is an observation: the URI does not get the prefix.
4. `unknown`: A gets `everything_lb-af-none`. The answer must be an error. Log it.

PASS if steps 1, 2 and 4 hold.

### 8.5 F5 - completions

1. `prompt-arg`: A asks for the completion of `ref/prompt` `everything_completable-prompt`, argument `department`, value `Eng`. The values must be `["Engineering"]`.
2. `prompt-context`: the same with the argument `name`, value empty, and the context `department: Sales`. The values must be `David`, `Eve` and `Frank`.
3. `template-arg`: A asks for the completion of `ref/resource` `boiste://everything/demo://resource/dynamic/text/{resourceId}`, argument `resourceId`. The value `7` must give `["7"]`. The value `x` must give no value (control).
4. `routing`: the log of the aggregator must show the server `everything` and the original reference for each completion of steps 1 to 3.
5. `unknown`: A asks for the completion of `ref/prompt` `lb-af-none_completable-prompt`. The answer must be an error. Log it.

PASS if steps 1 to 5 hold.

### 8.6 F6 - logging

1. `set-level`: A sets the level `warning`. B sets the level `error`. The log of the aggregator must show the level `warning` for each `perClient` backend session of A, and `error` for each one of B. It must also show both levels for the `shared` backend sessions.
2. `in-call-a`: A calls `everything_trigger-log-messages`. Wait 1 s. A must get 5 messages (`warning` and the levels above). Each logger name must be `everything/everything`. B must get none (control of isolation).
3. `in-call-b`: B calls `evstdio_trigger-log-messages`. Wait 1 s. B must get 4 messages (`error` and the levels above), with the logger `evstdio/everything`. A must get no new message.
4. `outside-call`: A sets the level `debug`. A calls `everything_toggle-simulated-logging`. Wait 11 s. A calls the tool again to stop the timer. A must get one message or more with the logger `everything/<logger>` or `everything`. Log the logger names. B must get none.
5. `shared`: A calls `evshared_trigger-log-messages`. Wait 1 s. Log the messages of A and of B. This is an observation.

PASS if steps 1 to 4 hold.

### 8.7 F7 - progress

1. `two-calls`: at the same time, A and B call `everything_trigger-long-running-operation` with `duration: 4` and `steps: 4`. Both use the progress token `lb-af-progress`. Each call must work.
2. `own-progress`: A must have 4 progress notifications with the token `lb-af-progress`, with the progress 1 to 4 and the total 4. The same for B. A count of 8 on one client is a FAIL.
3. `token-map`: the log of the aggregator must show two backend tokens, different from `lb-af-progress` and from each other.

PASS if steps 1 to 3 hold.

### 8.8 F8 - cancellation

1. `cancel`: A calls `everything_trigger-long-running-operation` with `duration: 4`, `steps: 4` and a progress token. At the first progress, A cancels the context of the call. The call must end with an error in less than 1 s after the cancel. Log the time and the error.
2. `backend-cancelled`: the log of the aggregator must show the cancel of the backend call.
3. `server-stopped`: wait 4 s. The aggregator must log no late progress. Log the count of progress notifications that A got for the call. Without the cancel, the server sends 4.
4. `session-alive`: A calls `everything_echo`. It must work.

PASS if steps 1 to 4 hold.

### 8.9 F9 - requests-with-capability

Each step runs for `everything`, then for `evstdio`. `<s>` is the server.

1. `sampling`: A calls `<s>_trigger-sampling-request` with `prompt: lb-af-prompt` and `maxTokens: 50`. A must get one `sampling/createMessage`. Its text must hold `lb-af-prompt`. The result of the call must hold the answer text of A. B must get no request.
2. `roots`: A calls `<s>_get-roots-list`. The result must hold `file:///lb-af/root-a`. Log the count of `roots/list` requests that A got.
3. `elicitation`: A calls `<s>_trigger-elicitation-request`. A must get one `elicitation/create` with `name` in the required fields. The result must hold `- Name: ` and the answer name of A.
4. `roots-changed`: A adds the root `file:///lb-af/root-a2`. Wait 1 s. A calls `<s>_get-roots-list`. The result must hold both roots.
5. `routing`: the log of the aggregator must show each sampling and elicitation request with the session ID of A. For the roots, the evidence is the result of steps 2 and 4 and the log `roots changed` of the session of A. The aggregator does not log each `roots/list`, because the SDK answers it from the copy.

PASS if steps 1 to 5 hold for both servers.

### 8.10 F10 - requests-without-capability

1. `no-tools`: the tool list of B must not hold `<s>_trigger-sampling-request`, `<s>_get-roots-list` or `<s>_trigger-elicitation-request`, for `everything` and `evstdio`. Control: the list of A holds them.
2. `call-anyway`: B calls each of these six tools. Each answer must be an error. Log the kind and the text.
3. `no-request`: B must have got no request. The log of the aggregator must show no request of a server on a backend session of B.

PASS if steps 1 to 3 hold.

### 8.11 F11 - requests-shared

1. `shared-tools`: A and B must both have `evshared_trigger-sampling-request`, `evshared_get-roots-list` and `evshared_trigger-elicitation-request`.
2. `a-routed`: A calls the three tools as in F9, steps 1 to 3. Each request must reach A, and each result must hold the answer of A. For `get-roots-list`, the result must hold the roots of A.
3. `b-refused`: B calls the three tools, one after the other. Each answer must be an error. Log the kind and the text, and if the text names `evshared`. The log of the aggregator must show one refusal for each call, with the server `evshared`, the session ID of B and the missing capability. During this step, A must get no request.

PASS if steps 1 to 3 hold. If the text of the error of B names the server, it is an observation, not a pass criterion.

### 8.12 F12 - two-clients

The URI of A is `boiste://everything/demo://resource/static/document/architecture.md`. The URI of B is `boiste://everything/demo://resource/static/document/features.md`.

1. `echo`: at the same time, A calls `everything_echo` and `evstdio_echo` with `lb-af-echo-a-<hex>`, and B with `lb-af-echo-b-<hex>`. Each result must hold the message of its client only.
2. `read`: at the same time, A reads its URI and B reads its URI. Each answer must be the text of its URI, with the prefixed URI in `contents[].uri`.
3. `subscribe`: A subscribes to its URI. B subscribes to its URI. The log of the aggregator must show `resources/subscribe` on the backend session of each client.
4. `own-update`: A calls `everything_trigger-resource-update` with the original URI of A. B calls it with the original URI of B. Wait 3 s. A must get one `notifications/resources/updated` with its prefixed URI. The same for B.
5. `other-trigger`: A calls `everything_trigger-resource-update` with the original URI of B. Wait 3 s. B must get no new update. Its own update of step 4 is the control.

PASS if steps 1 to 5 hold.

### 8.13 F13 - server-list-changed

Before step 1, the test reads the tools, prompts and resources of A. If this read fails, the step `snapshot` fails.

1. `trigger`: `T0` is now. A calls `everything_trigger-list-changed` with `list: tools`, then `prompts`, then `resources`. Wait 2 s.
2. `a-got`: A must get one tools `list_changed`, one prompts `list_changed` and one resources `list_changed` after `T0`. Log the times.
3. `b-not`: B must get no `list_changed` after `T0`.
4. `lists-same`: the tools, prompts and resources of A must equal the lists before step 1.

PASS if steps 1 to 4 hold.

### 8.14 F14 - memory-isolation

1. `per-client`: A calls `memory_create_entities` with one entity: the name `lb-af-entity-a`, the type `test`, one observation `lb-af-obs-a`. A calls `memory_read_graph`: it must hold the entity (control). B calls `memory_read_graph`: it must not hold `lb-af-entity-a`.
2. `shared`: A calls `memshared_create_entities` with the entity `lb-af-entity-s`. B calls `memshared_read_graph`: it must hold `lb-af-entity-s`.
3. `default-file`: start two `mcp-server-memory` processes in `lb-af-stdio` with `ExecStream`, with no `MEMORY_FILE_PATH`. Connect a direct client to each, over the exec pipes. The first one creates the entity `lb-af-entity-d`. The second one reads its graph. Log if it holds the entity. Stop both processes. This is an observation of [section 6](#6-technical-constraints-and-known-limits).

PASS if steps 1 and 2 hold.

### 8.15 F15 - end-of-session

1. `connect`: client C connects and waits for its full tool list. The aggregator must give two PIDs for C, one for `memory` and one for `evstdio`. Both must live (`kill -0`). The counts of F3 must each grow by 1.
2. C closes its session. `T0` is the close. This is not a named step.
3. `processes-end`: wait until `kill -0` fails for both PIDs, for 5 s at most. Log the time. The counts must equal the counts of F3.
4. `backend-sessions-end`: the count of backend sessions of the aggregator must equal the count before step 1. The log of the aggregator must show 3 ends of backend sessions of C: one for each `perClient` server (`everything`, `evstdio`, `memory`). The `shared` backend sessions do not belong to C.
5. `others-work`: A calls `memory_read_graph` and `everything_echo`. Both must work. The session IDs of A and B must not change.

PASS if steps 1 to 5 hold.

### 8.16 F16 - n-sessions

N is 5.

1. `baseline`: run the Go garbage collector, then read `HeapInuse` and the count of goroutines of the test program. Read the memory of `lb-af-stdio` with `free -m`. Count the processes as in F3. Log all values.
2. `open`: open N client sessions with no capability, one after the other. After each session: wait for its full tool list and log the time. Count the processes. Each count must be the count of step 1 plus the number of open sessions. Read the memory values of step 1 again.
3. `close`: close the N sessions. Wait until each count equals the count of step 1, for 10 s at most. Log the time.
4. `after`: read the memory values of step 1 again.
5. `others-work`: A calls `evstdio_echo`. It must work.

PASS if steps 2, 3 and 5 hold. The memory values are records, not pass criteria.

### 8.17 F17 - kill-restart-http

Before step 1, the test reads the tools, prompts, resources and templates of A and of B. If this read fails, the step `snapshot` fails. Then the rig holds the restart of `everything`. `T0` is the time just before step 1.

1. `kill`: in `lb-af-http`, `pgrep -f mcp-server-everything` must find a process (control). Run `pkill -9 -f mcp-server-everything`. Wait 300 ms. `pgrep` must find none.
2. `see-dead`: wait for the `dead` state of `everything`, for 10 s at most. Then wait 2 s. Log, for A and for B, the time of each `list_changed` (tools, prompts, resources) after `T0`, or its absence.
3. `lists`: for A and for B, list the tools, the prompts, the resources and the templates. Each list must equal the list before step 1, with no item of `everything`.
4. `call-dead`: A calls `everything_echo`, gets `everything_args-prompt` and completes `everything_completable-prompt`. Each answer must be an error with `everything` in its text.
5. `other-works`: A calls `evstdio_echo`. It must work.
6. Release the hold. `T1` is the time of the release.
7. `back`: wait until the lists of A and B equal the lists before step 1, for 30 s at most. Log the time. Then wait 2 s. Log, for A and B, the time of each `list_changed` after `T1`, or its absence.
8. `same-sessions`: the session IDs of A and B must not change. A calls `everything_echo`. It must work.

PASS if steps 1 to 5, 7 and 8 hold and each client got the three `list_changed` at the death and at the restart. PARTIAL if these steps hold and one `list_changed` is missing.

### 8.18 F18 - kill-restart-stdio

Before step 1, the test reads the lists as in F17. The rig holds the restart of `evstdio`. `T0` is the time just before step 1.

1. `kill`: the aggregator gives the PIDs of `evstdio` for A and for B. `kill -0` must work on both (control). Run `kill -9` on both. Wait 300 ms. `kill -0` must fail on both. The `evshared` process must still live.
2. `see-dead`, `lists`, `call-dead`, `other-works`: the steps 2 to 5 of F17, with `evstdio` for the dead server and `everything` for the other server.
3. Release the hold. `T1` is the time of the release.
4. `back`: step 7 of F17, for `evstdio`. The aggregator must give two new PIDs, different from the PIDs of step 1. The count of `mcp-server-everything stdio` processes must equal the count of F3.
5. `same-sessions`: step 8 of F17, with `evstdio_echo`.

PASS and PARTIAL as in F17.

### 8.19 F19 - protocol-2026-on-url

1. `connect`: client D connects on the URL with `ClientSessionOptions.ProtocolVersion: 2026-07-28` and no capability. Log the protocol version of the session.
2. `features`: D waits for its full tool list, lists the prompts and calls `everything_echo`. Each must work.
3. `protocol`: if the version is not `2026-07-28`, this step is PARTIAL, with the reason of [section 6](#6-technical-constraints-and-known-limits). The test ends here.
4. `subscribe`: D subscribes to the URI of A in F12. The SDK opens a `subscriptions/listen` stream. D calls `everything_trigger-resource-update` with the original URI. Wait 3 s. Log the count of `notifications/resources/updated` that D got. This is an observation.

The test closes the session of D at its end. PASS if the version is `2026-07-28` and step 2 holds. PARTIAL if the version is not `2026-07-28` and step 2 holds. FAIL if step 1 or step 2 fails.

### 8.20 F20 - no-leak-in-results

This test runs last, inside the program. It runs before the SDK writes its own result file and the summary. The task `leak-scan` covers these files.

1. `scan-finds-control`: write a planted value `lbsec-control-<20 hex>` in a file in the results directory. The scan must find it. If not, the scan is not valid. The test removes the file. Then it does the same with a path in the home directory.
2. `scan-results`: scan all files in the results directory for the pattern of the task `leak-scan`. No file must hold one.

PASS if step 1 finds the controls and step 2 finds nothing.

The mise task `leak-scan` runs after the program, on all files of `results/mcpaggfull/`. It searches for the pattern `lbsec-<kind>-<20 hex>`, `/var/folders/`, `/private/var/folders/` and the home directory of the user. The task fails (exit 1) if it finds one pattern. The values of the clients (`lb-af-*`) are not secrets, so the scan does not look for them.

## 9. Code layout

The programs use the experiment SDK in [../00-experimentations-sdk/](../00-experimentations-sdk/README.md). The Go module is `la-boiste/experimentations/mcpaggfull`. It uses the `microsandbox` Go SDK 0.8.5 and the MCP Go SDK v1.8.0. The code of `internal/` starts as a copy of `internal/` of [experiment 11](../11-mcp-aggregator/DESIGN.md#9-code-layout). The VM prefix is `lb-af-`.

```text
12-mcp-aggregator-full/
├── mcpaggfull/        the experiment program
│   ├── main.go        entry point
│   ├── common.go      shared state, process counts, scan and mask
│   ├── client.go      the test clients A, B and the others
│   ├── tests1.go      F1 to F5
│   ├── tests2.go      F6 to F12
│   └── tests3.go      F13 to F20
├── cmd/
│   └── serve/         the VMs and the aggregator on port 4483, for the manual step
├── internal/
│   ├── aggregator/    the aggregator prototype: front sessions, backend sessions, processes
│   ├── stack/         the rig: the VMs, the npm install, the servers, the start of the aggregator
│   └── vm/            microsandbox helper
├── .mise/tasks/
│   ├── cleanup        remove the VMs and temp files of the series
│   └── leak-scan      scan results/ after the run
├── mise.toml          Go version and tasks
├── DESIGN.md          this file: design and test protocols
├── README.md          goal, limits of the tests, rerun, glossary
├── RESULT.md          run, results and conclusion
└── results/           files of the run
```

The `mise.toml` has the tasks of [README.md](README.md#42-run). The default task runs `rm -rf results/mcpaggfull`, then the task `program mcpaggfull`, then `leak-scan`, and `cleanup` after them. The task `cleanup` removes the VMs `lb-af-*` and the tmp dirs `$TMPDIR/lb-af-*` only.

## 10. Result rules and fixtures

### 10.1 Result rules

The states and the rules of [experiment 03](../03-registry-proxy/DESIGN.md#111-result-rules) apply. The SDK gives the statuses: see the [SDK README](../00-experimentations-sdk/README.md#statuses). An experimentation takes the worst status of its steps.

Rules of this series:

1. A check that cannot detect a failure is not a check. A control is a case that must succeed, or a planted value that a scan must find.
2. A check that a client gets nothing is valid only if a control shows that the same client gets the item in a similar case.
3. `mask` hides the tmp dir and the home dir from the logs. F20 and `leak-scan` check the result files.
4. The values of the clients are random in each run and start with `lb-af-`.
5. The tests share the VMs, the aggregator and the sessions of A and B. A test that needs a state that an earlier test did not make is SKIP ([section 8](#8-protocols)).
6. Remove what the experimentation creates, also after an error.

### 10.2 Fixtures

| Item | Content |
|---|---|
| VMs | `lb-af-stdio` and `lb-af-http`, from [section 5](#5-sandbox-configuration). One of each for the whole series. |
| Aggregator | One, on a free port of `127.0.0.1`. From F3 to F19. |
| Client A | Capabilities sampling, roots and elicitation. One session, from F3 to F19. |
| Client B | No capability. One session, from F3 to F19. |
| Other clients | C in F15, five clients in F16, D in F19. Each with no capability. |
| Direct clients | Two sessions in `2025-11-25` in F1, one session in `2026-07-28` in F2, on the published port of `lb-af-http`. Two exec sessions on `mcp-server-memory` in F14. |
| Client values | `lb-af-sample-<hex>`, `lb-af-name-<hex>`, `lb-af-echo-a-<hex>`, `lb-af-echo-b-<hex>`, the roots `file:///lb-af/root-a` and `file:///lb-af/root-a2`, the progress token `lb-af-progress`. |
| Resource URIs | `boiste://everything/demo://resource/static/document/architecture.md`, `boiste://everything/demo://resource/static/document/features.md`, and the template `boiste://everything/demo://resource/dynamic/text/{resourceId}`. |
| Planted controls | A random `lbsec-control-` value and the home directory, for the scan of F20. |
| Memory files | `/tmp/lb-af-memory-<session>.jsonl` and `/tmp/lb-af-memshared.jsonl` in `lb-af-stdio`. The default file of the package in F14. |
| Cleanup | The teardown of F20 closes the sessions of A and B, stops the aggregator, kills the server processes and removes the VMs. The task `cleanup` removes the VMs `lb-af-*` and the tmp dirs `$TMPDIR/lb-af-*` after the program. |

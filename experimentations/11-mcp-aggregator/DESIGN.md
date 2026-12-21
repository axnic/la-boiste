# POC - Design and test protocols of the MCP aggregator

This document gives the design, the tests and the steps of each experimentation. It gives no result and no measure. The goal, the limits of the tests, the way to rerun and the glossary are in [README.md](README.md). The run, the results and the conclusion are in [RESULT.md](RESULT.md).

## 1. Question

Can one Go process serve the tools and the resources of a stdio server and of an HTTP server on one URL? Each server is in its own MicroVM. What does a client with one long session see when a server dies and when it comes back?

The reason for the experimentation is in [README.md](README.md#1-context-and-goal).

## 2. Requirements and approach

The requirements of the author:

1. The aggregator speaks MCP to a stdio server through `Sandbox.ExecStream` of the msb SDK. The image has no `socat` (A1).
2. The aggregator speaks MCP to an HTTP server in a MicroVM through a published port (A2).
3. One URL shows the tools of both servers, each with the prefix `<server>_`, with no duplicate (A3).
4. A call to one tool of each server gives the correct result (A4).
5. A dead server does not stop the aggregator or the other server. Its tools go from the list. A call to one of its tools gives an error that names the server (A5, A7).
6. The aggregator restarts a dead server with a growing delay. Its tools come back in the same session of the client (A6, A8).
7. A stdio process that msb starts gets the placeholder of a secret. The VM holds no real value (A9).
8. A call longer than the time limit gives an error that names the server. The session stays alive (A10).
9. One URL lists the resources and the resource templates of each server that declares the capability `resources`. Each URI has the prefix `boiste://<server>/` (A11).
10. A read through a prefixed URI gives the content of the original resource, with the prefixed URI in the answer (A12).
11. A session that subscribes to a prefixed URI gets `notifications/resources/updated` with this URI. A session that does not subscribe does not get it (A13).
12. A dead server loses its resources and templates. A read gives an error that names the server. They come back after the restart (A14).
13. The results hold no test value (A15 and the task `leak-scan`).

The approach:

- Two VMs, from the image `node:24-alpine`. Each VM installs its servers with `npm` at the start.
- VM `lb-ag-stdio` runs `mcp-server-memory`. The aggregator starts it with `ExecStream` and speaks MCP on its stdin and stdout.
- VM `lb-ag-http` runs `mcp-server-everything streamableHttp` on the guest port 3001. `msb` publishes this port on `127.0.0.1` of the Mac. The aggregator starts the process with `ExecStream` too, with no stdin, and it is an MCP client of the published port.
- The aggregator is a package of the test program. It serves one MCP server on `http://127.0.0.1:<port>/mcp` (streamable HTTP).
- A client of the MCP Go SDK stands for the agent. It opens one session at A3 and keeps it until A14. A second client session joins in A13 only.
- A11 and A12 also open a direct session on the published port of `lb-ag-http`. The resources of this session are the reference for the resources through the aggregator.
- The rig kills a server process from a second exec in the VM. So the aggregator sees a crash that it did not cause.

## 3. Architecture

```mermaid
flowchart LR
    subgraph host["Mac"]
        C["test client<br/>(stands for the agent)<br/>one long session"]
        B["second client<br/>(A13)"]
        D["direct client<br/>(A11, A12)"]
        A["aggregator<br/>127.0.0.1:port/mcp"]
        R["mcpagg<br/>(rig and tests)"]
        C -->|"streamable HTTP"| A
        B -->|"streamable HTTP"| A
        R -->|"SDK: VMs, kill, scan"| V1
        R -->|"SDK: VMs, kill"| V2
    end
    subgraph V1["lb-ag-stdio"]
        M["mcp-server-memory"]
    end
    subgraph V2["lb-ag-http"]
        E["mcp-server-everything<br/>streamableHttp :3001"]
    end
    A -->|"msb SDK: ExecStream<br/>stdin and stdout"| M
    A -->|"msb SDK: ExecStream (start, exit)<br/>HTTP 127.0.0.1:published port"| E
    D -->|"HTTP 127.0.0.1:published port"| E
```

The aggregator, the rig and the test clients are in one process on the Mac. The test client and the second client use only the URL. The direct client uses only the published port. They do not use the code of the aggregator.

## 4. Pieces

### 4.1 Aggregator

The aggregator is in `internal/aggregator`. It uses the MCP Go SDK `github.com/modelcontextprotocol/go-sdk` v1.8.0.

| Item | Value |
|---|---|
| Front | One `mcp.Server`, served by `mcp.NewStreamableHTTPHandler` on `127.0.0.1:<port>/mcp`. Capability `tools`, with `listChanged`. Capability `resources`, with `listChanged` and `subscribe`. |
| Backends | One `mcp.Client` session for each server: `memory` (stdio) and `everything` (HTTP). One supervisor goroutine for each backend. |
| Tool names | `<server>_<tool>`. The first `_` separates the two parts. Example: `memory_create_entities`, `everything_get-env`. |
| Register | After `initialize` of a backend, the aggregator calls `tools/list` and adds each tool with `Server.AddTool`, with the input schema of the backend. |
| Call | The handler of a tool calls `tools/call` on its backend with the name of the backend. It passes the arguments and the result unchanged. A URI in the arguments or in the result is not changed. |
| Resource URIs | `boiste://<server>/` followed by the original URI, with no encoding. The prefix ends at the first `/` after `boiste://`. Example: `demo://resource/dynamic/text/{resourceId}` becomes `boiste://everything/demo://resource/dynamic/text/{resourceId}`. |
| Register resources | Only for a backend that declares the capability `resources` in its `initialize` answer. The aggregator reads all pages of `resources/list` and `resources/templates/list`. It adds each resource with `Server.AddResource` and each template with `Server.AddResourceTemplate`, with the prefixed URI. The other fields do not change. The SDK refuses a URI that is not valid. The aggregator then skips this URI and logs it. It logs the counts of each backend. |
| Read | The handler of a resource or a template removes the prefix and calls `resources/read` on its backend with the original URI. In each item of `contents`, it puts the prefixed URI back in `uri`. It passes the other fields unchanged. A URI that matches no resource and no template gets the error of the SDK, and does not go to a backend. |
| Subscribe | The front has a `SubscribeHandler` and an `UnsubscribeHandler`. The aggregator counts the subscribed sessions of each prefixed URI. The first subscriber makes the aggregator call `Subscribe` on the backend with the original URI. The last unsubscribe makes it call `Unsubscribe`. An error of the backend goes back to the client. |
| Updated | The backend client has a `ResourceUpdatedHandler`. For an update of an original URI, the aggregator calls `Server.ResourceUpdated` with the prefixed URI. The SDK sends `notifications/resources/updated` only to the sessions that subscribed to this URI. |
| Time limit | 5 s for each call. After the limit, the aggregator cancels the call to the backend and returns a tool error (`isError: true`) with the text `server <name>: <error>`. |
| Death | The backend is dead when its client session ends. The session ends when the exec of the server process ends ([section 4.2](#42-stdio-backend-through-the-msb-sdk), [section 4.3](#43-http-backend)). A start that fails is a death too. The aggregator then removes the tools of the backend with `Server.RemoveTools`, its resources with `Server.RemoveResources` and its templates with `Server.RemoveResourceTemplates`. It keeps the counts of subscribers. It does not subscribe again after a restart. |
| Call to a dead server | A receiving middleware catches `tools/call` for a name with the prefix of a backend that is not `up` (`starting` or `dead`). It returns a tool error with the text `server <name> is not available`. It also catches `resources/read`, `resources/subscribe` and `resources/unsubscribe` for a URI with the prefix `boiste://<name>/` of such a backend. It returns a protocol error with the same text. |
| Restart | After a death, the aggregator waits a delay, then starts the server again and registers its tools, resources and templates again. The delay is 1 s, then 2 s, 4 s, and so on, up to 30 s. It goes back to 1 s after a backend that was up for more than 30 s. |
| `list_changed` | The SDK sends `notifications/tools/list_changed` to each session after `AddTool` and `RemoveTools`. It sends `notifications/resources/list_changed` after the calls that add or remove resources and templates. The aggregator sends no notification itself. |
| Restart hold | A test hook. The rig can hold the restart of one server, and release it. The supervisor checks the hold after the delay, before the start. A5 and A7 use it, so the list without the tools of the dead server is stable. It is not a feature of the aggregator. |

The aggregator logs each change of state of a backend: `starting`, `up`, `dead`, `restart in <delay>`. With `up`, it logs the protocol version of the backend session and the capabilities that the backend declares.

### 4.2 stdio backend through the msb SDK

The aggregator starts the stdio server with this call:

```text
Sandbox.ExecStream(ctx, "mcp-server-memory", nil, WithExecStdinPipe())
```

It gives the SDK client an `mcp.IOTransport`:

- `Writer`: the `ExecSink` that `ExecHandle.TakeStdin()` returns.
- `Reader`: an `io.Pipe`. A goroutine calls `ExecHandle.Recv` and writes each `ExecEventStdout` chunk into the pipe.

The goroutine logs `ExecEventStderr` chunks. It records the PID from `ExecEventStarted`. On `ExecEventExited`, `ExecEventFailed` or `ExecEventDone`, it closes the pipe, so the client session ends and the aggregator marks the backend dead.

No `socat`, no shell, and no file in the image is part of this path.

The tests use the same code for a stdio process that they start themselves (A1, A9).

### 4.3 HTTP backend

The aggregator starts the HTTP server with `ExecStream` and `WithExecStdinNull()`:

```text
env HOST=0.0.0.0 PORT=3001 mcp-server-everything streamableHttp
```

The server listens on `127.0.0.1` when `HOST` is not set. So `HOST=0.0.0.0` is necessary for the published port. The command uses `env`, not a shell.

The aggregator does not read the stdout of the server. A goroutine calls `ExecHandle.Recv`, logs the stderr chunks and records the PID, as in [section 4.2](#42-stdio-backend-through-the-msb-sdk). So the exit event of the process comes to `Recv`.

The aggregator waits for the port. It tries `initialize` on `http://127.0.0.1:<published port>/mcp` every 200 ms, for 30 s at most, with 3 s for each try. It uses `mcp.StreamableClientTransport` with no standalone SSE stream. When the exec ends, the aggregator closes the client session, so the backend is dead. A restart runs `ExecStream` again in the same VM.

### 4.4 Test client

The test client is in `mcpagg/client.go`. It is an `mcp.Client` of the MCP Go SDK, with `mcp.StreamableClientTransport` on the URL of the aggregator. The standalone SSE stream is on (SDK default), so the client can get notifications outside a request. Its `ToolListChangedHandler` and its `ResourceListChangedHandler` record the time of each `list_changed`. Its `ResourceUpdatedHandler` records the time and the URI of each `notifications/resources/updated`. The second client of A13 and the direct client of A11 use the same code.

A1, A2 and A9 use the same client code on the backend transports of [section 4.2](#42-stdio-backend-through-the-msb-sdk) and [section 4.3](#43-http-backend).

### 4.5 Rig

The rig is in `internal/stack`. The tests and `cmd/serve` use it. In the series, it runs once, in the first step of A1 (`start-vms`). It does these steps:

1. It picks a free port on `127.0.0.1` for the published port of `lb-ag-http`.
2. It makes a random value `lbsec-secret-<hex>`. This is the real value of the secret of A9.
3. It removes the VMs `lb-ag-stdio` and `lb-ag-http` if an earlier run left them.
4. It starts the two VMs with the configuration of [section 5](#5-sandbox-configuration), one after the other. It tries a failed creation again, 3 times at most.
5. It runs `npm install -g` in each VM, with the versions of [section 5](#5-sandbox-configuration). It tries a failed install again, 3 times at most. It logs the duration.
6. It reads `$API_TOKEN` in `lb-ag-stdio`. This is the placeholder that the VM holds.

The real value goes to the SDK as an argument. The program does not set it in its own environment.

The aggregator starts in A3, on `127.0.0.1:0` (a free port). A1 and A2 do not use it.

`cmd/serve` uses the same rig, with the constant value `lbsec-serve-not-a-secret` for the secret, and starts the aggregator on `127.0.0.1:4483`.

## 5. Sandbox configuration

The experiment uses no CUE template. The rig gives the SDK options directly.

| Item | `lb-ag-stdio` | `lb-ag-http` |
|---|---|---|
| Image | `node:24-alpine`, anonymous pull | `node:24-alpine`, anonymous pull |
| Memory | 1 GiB | 1 GiB |
| Maximum life | 30 min | 30 min |
| Packages (`npm install -g`) | `@modelcontextprotocol/server-memory@2.2.4`, `@modelcontextprotocol/server-everything@2.5.0` | `@modelcontextprotocol/server-everything@2.5.0` |
| Network | `DefaultEgress: deny`. One egress rule allows the domain `registry.npmjs.org`. `TLSConfig.InterceptedPorts: [443]`. | The same. |
| Published port | None | `WithPortBindings`: `127.0.0.1:<free port>` to guest port 3001 |
| Secret | `API_TOKEN`: `Secret.Env` with `Allow: ["host.microsandbox.internal"]` and the default placeholder | None |
| Server process | `mcp-server-memory`, by `ExecStream` with a stdin pipe | `mcp-server-everything streamableHttp`, by `ExecStream` with no stdin |

`lb-ag-stdio` has `server-everything` for A9 only. Its stdio mode has the tool `get-env`.

The TLS interception on port 443 is necessary for `npm`: with the domain rule only, the TLS connection to `registry.npmjs.org` failed. See [RESULT.md](RESULT.md#2-findings-before-the-series).

## 6. Technical constraints and known limits

- `server-memory` writes its graph to a file. With no `MEMORY_FILE_PATH`, the file is `memory.jsonl` in the directory of the package, in the VM. A process restart does not remove the file. A6 records if the graph survives.
- `server-everything` masks the value of an env var with `TOKEN` in its name as `<redacted>`. `GET_ENV_INCLUDE_SECRETS=1` removes the mask. A9 sets it with `env`, not a shell.
- `server-everything` adds some tools only when the client declares a capability (roots, sampling, elicitation). The aggregator declares none. The count of A2 depends on this.
- `server-everything` closes an HTTP session that is idle for 30 min. The series is shorter.
- `server-memory` 2.2.4 declares the capability `resources`. It has one resource, `memory://knowledge-graph`, and no template. The first version of this design said that it has no resources. Run 2 showed the resource. `server-everything` declares the capability too.
- The resources of `server-everything` 2.5.0, from its source:
  - Static resources `demo://resource/static/document/<file>`, one for each file of its `docs` directory: `architecture.md`, `extension.md`, `features.md`, `how-it-works.md`, `instructions.md`, `startup.md`, `structure.md`.
  - The static resource `demo://resource/collection/summer-specials`.
  - The templates `demo://resource/dynamic/text/{resourceId}`, `demo://resource/dynamic/blob/{resourceId}`, `demo://resource/collection/by-category/{category}`, `demo://resource/collection/item/{itemId}` and `demo://resource/minted/{id}/{name}`.
- The tool `trigger-resource-update` of `server-everything` takes the argument `uri`. It sends `notifications/resources/updated` for this URI to the subscribed sessions. The aggregator does not change the argument, so the test gives the original URI. The source marks the tool `toggle-subscriber-updates` as deprecated. The tests do not use it.
- The MCP protocol has two eras for subscriptions. Before `2026-07-28`, a client sends `resources/subscribe`, and the server sends notifications when it wants. The comments of `server-everything` 2.5.0 say that `2026-07-28` removes `resources/subscribe` and these notifications. A `subscriptions/listen` stream replaces them. The first run negotiated `2026-07-28` with both backends ([RESULT.md](RESULT.md#a1---stdio-via-sdk)).
- The MCP Go SDK v1.8.0 has the two eras, from its source. `ClientSession.Subscribe` sends `resources/subscribe` in a session before `2026-07-28`. From `2026-07-28`, it opens a `subscriptions/listen` stream for the URI. On the server side, the SDK sends both to the `SubscribeHandler`, and `Server.ResourceUpdated` notifies the sessions of both eras. A client gets `notifications/resources/list_changed` from `2026-07-28` only if it has a `ResourceListChangedHandler` at the connection. It is not known if `server-everything` 2.5.0 sends `notifications/resources/updated` on a `subscriptions/listen` stream. A13 records it.
- Tool names of `server-memory` hold `_`. Tool names of `server-everything` hold `-`. The prefix rule splits on the first `_`, so both are safe.
- `ExecHandle.Close` does not kill the process. The aggregator calls `Kill` to stop a backend.
- The rig kills a process with `kill -9`. The aggregator does not get a signal or a message before the death.
- A root process in a VM can change its own network settings. [Experiment 01](../01-sandbox-vm/RESULT.md) (T11) covers it. This experiment does not test it again.

## 7. Test scenarios

| ID | Name | Domain | Test | Expected result |
|---|---|---|---|---|
| A1 | stdio-via-sdk | stdio | Start the VMs. `which socat` in `lb-ag-stdio`. Start `mcp-server-memory` by `ExecStream`. `initialize`, then `tools/list` over the exec pipes. | No `socat` in the image. `initialize` works. The list is not empty. |
| A2 | http-backend | http | Start `mcp-server-everything streamableHttp` by `ExecStream`. `initialize`, then `tools/list` on the published port. | `initialize` works. The list is not empty. |
| A3 | one-url | agg | Start the aggregator. The test client opens a session on the URL and calls `tools/list`. | Each name has the prefix `memory_` or `everything_`. No duplicate. The count equals the count of A1 plus the count of A2. |
| A4 | call-each | agg | `memory_create_entities`, then `memory_read_graph`. `everything_echo`. | The graph holds the entity. The echo holds the planted text. |
| A5 | kill-stdio | agg | Hold the restart of `memory`. Kill `mcp-server-memory` in the VM. Record what the client sees. | The aggregator lives. The list has no `memory_*` tool and all `everything_*` tools. A call to `memory_read_graph` gives an error that names `memory`. `everything_echo` works. |
| A6 | restart-stdio | agg | Release the restart. Wait for the tools of `memory`, in the same session. | The `memory_*` tools come back in the same session. A call works. |
| A7 | kill-http | agg | The same as A5, for `everything`. | The same as A5, with the roles of the two servers swapped. |
| A8 | restart-http | agg | The same as A6, for `everything`. | The same as A6, for `everything`. |
| A9 | secret-to-stdio-process | secret | Start `mcp-server-everything stdio` by `ExecStream` in `lb-ag-stdio`. Call `get-env`. Read the env of the `memory` process. Scan the env of all processes. | Both processes hold the placeholder, not the real value. The scan finds the control and no real value. |
| A10 | call-limit | agg | `everything_trigger-long-running-operation` with a duration of 10 s, then `everything_echo`, in the same session. | The first call gives an error that names `everything` in less than 10 s. The echo works. |
| A11 | resources-list | res | The test client lists the resources and the templates through the URL. A direct session lists them on the published port of `everything`. | Each URI starts with `boiste://everything/` or `boiste://memory/`. `boiste://memory/memory://knowledge-graph` is in the list. The `boiste://everything/` part equals the lists of the direct session. |
| A12 | resources-read | res | Read one static resource and one instance of a template, through the URL and in the direct session. Read an unknown URI. | The texts are equal. `contents[].uri` is the prefixed URI. The unknown URI gives an error. |
| A13 | resources-subscribe | res | Client A subscribes to a prefixed URI. Client B does not. Call `everything_trigger-resource-update` with the original URI. | A gets `notifications/resources/updated` with the prefixed URI. B gets none. PARTIAL if the protocol version makes the subscription impossible. |
| A14 | resources-restart | res | Hold the restart of `everything`. Kill it. Read and list. Release the restart. | No `boiste://everything/` URI after the kill, and a read gives an error that names `everything`. The resources come back with the same counts, and a read works. |
| A15 | no-leak-in-results | secret | A scan of `results/` in the program, with a planted control. The task `leak-scan` scans all files after the program. | No test value and no base64 form of it. No home or tmp path. |

## 8. Protocols

The protocols follow the order of the IDs. Each step name is in backticks and equals the step name in the code. A control is a case that must succeed, or a planted value that a scan must find. All test values are random in each run and start with `lbsec-`. The cleanup of [section 10.2](#102-fixtures) runs once, after A15.

The tests share the VMs, the aggregator and the session of the client. A test that needs a state that an earlier test did not make is SKIP:

| Test | Needs |
|---|---|
| A2 | The VMs (A1) |
| A3 | The tool counts of A1 and A2 |
| A4, A5 | The client session (A3) |
| A6 | The PID of the killed process (A5) |
| A7 | The client session, and `memory` up (A6) |
| A8 | `everything` dead (A7) |
| A9 | The aggregator, and `memory` up (A6) |
| A10 | The client session, and `everything` up (A8) |
| A11 | The client session, and `everything` up (A8) |
| A12 | The lists and the direct session (A11) |
| A13 | The client session, and the static URI of A12 |
| A14 | The counts of A11 and the text of A12 |

For A5 to A8 and A14, `T0` is a time of reference. Each time below is in ms since `T0`. The rule for PARTIAL is for each death and each restart: a test is PARTIAL if its own event gives no `list_changed`.

### 8.1 A1 - stdio-via-sdk

1. `start-vms`: the rig of [section 4.5](#45-rig).
2. `no-socat`: run `which socat` in `lb-ag-stdio`. It must fail. Control: `which node` must work.
3. `start-and-initialize`: start `mcp-server-memory` as in [section 4.2](#42-stdio-backend-through-the-msb-sdk). The client of [section 4.4](#44-test-client) connects over the exec pipes. Log the server name, its version, the protocol version and the PID.
4. `tools-list`: call `tools/list`. Log the count and the names. The list must not be empty.
5. `stop`: close the session and kill the process.

PASS if steps 1 to 4 hold.

### 8.2 A2 - http-backend

1. `start-and-initialize`: start the server as in [section 4.3](#43-http-backend), and wait for the port. The client connects to `http://127.0.0.1:<published port>/mcp`. Log the server name, its version, the protocol version, the wait time and the PID.
2. `tools-list`: call `tools/list`. Log the count and the names. The list must not be empty.
3. `stop`: close the session, kill the process and wait 1 s.

PASS if steps 1 and 2 hold.

### 8.3 A3 - one-url

1. `start-aggregator`: start the aggregator on a free port. It starts both backends. Wait until both are `up`, for 90 s at most.
2. `connect`: the test client opens a session on the URL. Log the session ID.
3. `list`: call `tools/list`. Each name must start with `memory_` or `everything_`. No name must repeat. The count of `memory_*` must equal the count of A1. The count of `everything_*` must equal the count of A2.

PASS if steps 1 to 3 hold.

### 8.4 A4 - call-each

1. `memory-write`: call `memory_create_entities` with one entity: the name `lb-ag-entity`, the type `test`, one observation `lb-ag-obs`.
2. `memory-read`: call `memory_read_graph`. The result must hold `lb-ag-entity` and `lb-ag-obs`.
3. `echo`: call `everything_echo` with the message `lb-ag-echo-<hex>`. The result must hold this message.

PASS if steps 1 to 3 hold and no result is a tool error.

### 8.5 A5 - kill-stdio

Before step 1, the rig holds the restart of `memory`. `T0` is the time just before step 1.

1. `kill`: in `lb-ag-stdio`, check `kill -0 <PID>` with the PID of the process that the aggregator started (control). Run `kill -9 <PID>`. Wait 300 ms. `kill -0 <PID>` must fail.
2. `see-dead`: wait for the `dead` state, for 10 s at most. Log the time. Then wait for a `list_changed` after `T0`, for 2 s at most. Log its time, or its absence.
3. `list`: call `tools/list`. It must hold no `memory_*` tool and all `everything_*` tools of A3.
4. `call-dead`: call `memory_read_graph`. Log the kind of answer (tool error or protocol error) and its text. The answer must be an error. With the name of the tool removed from its start, the text must hold `memory`.
5. `other-works`: call `everything_echo`. It must work.
6. `aggregator-alive`: the session ID of the client is the one of A3.

PASS if steps 1 to 6 hold and the client got `list_changed`. PARTIAL if steps 1 to 6 hold and the client got no `list_changed`.

### 8.6 A6 - restart-stdio

`T0` is the release of the hold of `memory`. The first restart delay of 1 s starts at the death, so it can end before or after `T0`.

1. `tools-back`: call `tools/list` every 200 ms, for 30 s at most, in the same session. The count of `memory_*` tools must equal the count of A3. Log the time. Then wait for a `list_changed` after `T0`, for 2 s at most. Log its time, or its absence.
2. `same-session`: the session ID of the client is the one of A3.
3. `call-works`: call `memory_read_graph`. It must not be an error. Log the new PID and the PID of A5. They must differ. Log if the graph still holds `lb-ag-entity`. This is an observation, not a pass criterion.

PASS if steps 1 to 3 hold and the client got `list_changed`. PARTIAL if steps 1 to 3 hold and the client got no `list_changed`.

### 8.7 A7 - kill-http

Before step 1, the rig holds the restart of `everything`. `T0` is the time just before step 1.

1. `kill`: in `lb-ag-http`, `pgrep -f mcp-server-everything` must find a process (control). Run `pkill -9 -f mcp-server-everything`. Wait 300 ms. `pgrep` must find none.
2. `see-dead`, `list`, `call-dead`, `other-works`, `aggregator-alive`: the steps 2 to 6 of A5, with `everything` for the dead server and `memory` for the other server. `call-dead` calls `everything_echo`. `other-works` calls `memory_read_graph`.

PASS and PARTIAL as in A5.

### 8.8 A8 - restart-http

`T0` is the release of the hold of `everything`.

1. `tools-back`, `same-session`: the steps 1 and 2 of A6, for `everything`.
2. `call-works`: call `everything_echo` with a new message. The result must hold it.

PASS and PARTIAL as in A6.

### 8.9 A9 - secret-to-stdio-process

The real value at the allowed host is not tested here. [Experiment 10](../10-sandbox-secrets/RESULT.md) (S1) proved it.

1. `vm-holds-placeholder`: the value of `$API_TOKEN` that the rig read must not be empty and must not equal the real value. Log the value.
2. `get-env`: start `env GET_ENV_INCLUDE_SECRETS=1 mcp-server-everything stdio` by `ExecStream` with a stdin pipe. Connect the client of [section 4.4](#44-test-client). Call `get-env`. Control: the result must hold `GET_ENV_INCLUDE_SECRETS` with the value `1`. The result must hold the placeholder and must not hold the real value. Then stop the process.
3. `memory-process-env`: read `API_TOKEN` in `/proc/<PID>/environ` of the `memory` process that the aggregator started in A6. The value must equal the placeholder.
4. `no-real-value-in-env`: start a process `env LBCTL=<planted value> sleep 120` in the VM. The planted value is `lbsec-control-...`. As root, the VM sends a dump of `/proc/*/environ` and `/proc/*/cmdline`. The scan runs on the host, on this dump. It must find the planted value first. If not, the scan is not valid. Then it searches for the real value and its base64 form. The needles never go into the VM.

PASS if steps 1 to 4 hold. A full scan of the files of a VM is in [experiment 10](../10-sandbox-secrets/DESIGN.md#85-s5---root-view) (S5). It is not done again here.

### 8.10 A10 - call-limit

1. `long-call`: call `everything_trigger-long-running-operation` with `duration: 10` and `steps: 5`. Log the time to the answer and the answer. The answer must be an error (tool error or protocol error), and its text must hold `everything`. The time must be less than 10 s.
2. `session-alive`: call `everything_echo` in the same session. It must work. The session ID is the one of A3.

PASS if steps 1 and 2 hold.

### 8.11 A11 - resources-list

1. `capabilities`: log the capabilities that each backend declares, from the log of the aggregator. Both backends must declare `resources`.
2. `list`: the test client reads all pages of `resources/list` and of `resources/templates/list` through the URL. Log the counts and the URIs. Each URI must start with `boiste://everything/` or `boiste://memory/`. The list must hold `boiste://memory/memory://knowledge-graph`. No URI must repeat.
3. `direct-list`: open a direct session on `http://127.0.0.1:<published port>/mcp` with the client of [section 4.4](#44-test-client). Read all pages of the same two lists. Log the counts. Take the URIs of step 2 that start with `boiste://everything/`, and remove the prefix. These resources must equal the direct resources, and these templates must equal the direct templates. Then close the direct session.

PASS if steps 1 to 3 hold.

### 8.12 A12 - resources-read

The static URI is the first URI of A11 with the prefix `boiste://everything/demo://resource/static/document/`. The template URI is `boiste://everything/demo://resource/dynamic/text/7`.

1. `open-direct`: open a direct session on the published port, as in A11. The test closes it at its end.
2. `read-static`: read the static URI through the URL. Read its original URI in the direct session. Each answer must have one item or more in `contents`. The texts must be equal. Each `contents[].uri` of the first answer must equal the static URI. Log the URI and the length of the text.
3. `read-template`: the same as step 2, with the template URI. Log the text.
4. `read-unknown`: read `boiste://everything/demo://resource/static/document/lb-ag-none.md` through the URL. The answer must be an error. Log its code and its text.

PASS if steps 1 to 4 hold.

### 8.13 A13 - resources-subscribe

Client A is the test client of A3. Client B is a new client of [section 4.4](#44-test-client) on the URL. The URI is the static URI of A12.

1. `protocol`: connect client B. Log the protocol version of the session of A, of the session of B and of the backend session of `everything`. Log the method that the SDK uses for each one, from the rule of [section 6](#6-technical-constraints-and-known-limits): `resources/subscribe` or `subscriptions/listen`.
2. A subscribes to the URI. This is not a named step: the test logs the answer, or the error and the status PARTIAL `subscribe`. The aggregator must log one subscriber for the URI and the answer of the backend to `Subscribe` with the original URI.
3. `trigger`: A calls `everything_trigger-resource-update` with the original URI as `uri`. The result must not be a tool error.
4. `updated`: wait 3 s. Log each `notifications/resources/updated` of A and of B, with its time and its URI. A must get one with the URI of step 2. B must get none. The check of B is valid only if A got one (control).

The test closes the session of B at its end. A stays subscribed for A14.

PASS if steps 1 to 4 hold. PARTIAL if step 2 or step 4 fails because of the protocol version. Two causes are possible. The backend or the SDK refuses the method of this era. Or the backend sends no update on the stream of this era. Log the reason. FAIL if B gets an update, or if A gets a URI with no prefix.

### 8.14 A14 - resources-restart

This test kills `everything` again, so A7 and A8 do not change. Before step 1, the rig holds the restart of `everything`. `T0` is the time just before step 1.

1. `kill`: step 1 of A7, with its control. Then wait for the `dead` state, for 10 s at most.
2. `resources-gone`: read all pages of the two lists through the URL. No URI must start with `boiste://everything/`. Log if A got `notifications/resources/list_changed` after `T0`, and its time.
3. `read-dead`: read the static URI of A12. The answer must be an error. With the URI removed from its text, the text must hold `everything`. Log the code and the text.
4. Release the hold. `T1` is the time of the release.
5. `resources-back`: read the two lists every 200 ms, for 30 s at most. The counts must equal the counts of A11. Log the time. Then wait for a `notifications/resources/list_changed` after `T1`, for 2 s at most. Log its time, or its absence.
6. `read-works`: read the static URI. The text must equal the text of A12.
7. If A13 step 2 worked, call `everything_trigger-resource-update` with the original URI and wait 3 s. Log if A got `notifications/resources/updated`. The spec does not design a subscription after a restart, so the expected answer is no. This is an observation, not a pass criterion.

PASS if steps 1, 2, 3, 5 and 6 hold. Steps 4 and 7 are not named steps. The `list_changed` of steps 2 and 5 is an observation, not a pass criterion.

### 8.15 A15 - no-leak-in-results

This test runs last, inside the program. It runs before the SDK writes its own result file and the summary. The task `leak-scan` covers these files.

1. `scan-finds-control`: write a planted value `lbsec-control-...` in a file in the results directory. The scan must find it. If not, the scan is not valid. Then the test removes the file.
2. `scan-results`: scan all files in the results directory for the real value of the secret and for its base64 form. No file must hold one.

PASS if step 1 finds the control and step 2 finds nothing.

The mise task `leak-scan` runs after the program, on all files of `results/mcpagg/`. It searches for the pattern `lbsec-<kind>-<20 hex>` (a test value, not a masked value `<lbsec-kind>`), `/var/folders/`, `/private/var/folders/` and the home directory of the user. The task fails (exit 1) if one pattern is found. It looks for a test value in clear text only, not in base64.

## 9. Code layout

The programs use the experiment SDK in [../00-experimentations-sdk/](../00-experimentations-sdk/README.md). The Go module is `la-boiste/experimentations/mcpagg`. It uses the `microsandbox` Go SDK 0.8.5 and the MCP Go SDK v1.8.0.

```text
11-mcp-aggregator/
├── mcpagg/            the experiment program
│   ├── main.go        entry point
│   ├── common.go      shared state, the VM scan and mask
│   ├── client.go      the test client
│   └── tests.go       A1 to A15
├── cmd/
│   └── serve/         the VMs and the aggregator on port 4483, for the manual step
├── internal/
│   ├── aggregator/    the aggregator prototype, the stdio and HTTP backends
│   ├── stack/         the rig: the VMs, the npm install, the start of the aggregator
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

## 10. Result rules and fixtures

### 10.1 Result rules

The states and the rules of [experiment 03](../03-registry-proxy/DESIGN.md#111-result-rules) apply. The SDK gives the statuses: see the [SDK README](../00-experimentations-sdk/README.md#statuses). An experimentation takes the worst status of its steps.

Rules of this series:

1. A check that cannot detect a failure is not a check. A control is a case that must succeed, or a planted value that a scan must find.
2. A scan of the VM looks for a planted control first. The needles stay on the host.
3. `mask` hides these items from the logs: the secret value, the tmp dir, the home dir. A15 and `leak-scan` check the result files.
4. The test values are random in each run and start with `lbsec-`.
5. The tests share the VMs, the aggregator and the session of the client. A test that needs a state that an earlier test did not make is SKIP ([section 8](#8-protocols)).
6. Remove what the experimentation creates, also after an error.

### 10.2 Fixtures

| Item | Content |
|---|---|
| VMs | `lb-ag-stdio` and `lb-ag-http`, from [section 5](#5-sandbox-configuration). One of each for the whole series. |
| Aggregator | One, on a free port of `127.0.0.1`. From A3 to A14. |
| Test client | One session, from A3 to A14. |
| Second client | One session, in A13 only. |
| Direct client | One session on the published port of `lb-ag-http`, in A11 and A12. |
| Secret value | One random `lbsec-secret-` value for the series. |
| Planted controls | Random `lbsec-control-` values for the scans of A9 and A15. |
| Resource URIs | The static URI of A12, its original URI, and the template URI `boiste://everything/demo://resource/dynamic/text/7`. |
| Cleanup | The teardown of A15 closes the session of the client, stops the aggregator, kills the server processes and removes the VMs. The task `cleanup` removes the VMs `lb-ag-*` and the tmp dirs `$TMPDIR/lb-ag-*` after the program. |

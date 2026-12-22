# POC - Design and test protocols of the vsock host channel

This document gives the design of the channel, the tests and the steps of each experimentation. It gives no result and no measure. The goal, the limits of the tests, the way to rerun and the glossary are in [README.md](README.md). The results are in [RESULT.md](RESULT.md).

## 1. Question

Can one `virtio-vsock` channel (`microsandbox --vsock`) carry all host services of the agent VM (registry, MCP, Git push and signing)? Can the VM then have no network route to the host? Can one host process keep the VM and itself alive, with no system service?

The reason for the experimentation is in [README.md](README.md#1-context-and-goal).

## 2. Requirements and approach

The requirements of the author:

1. The agent VM has no network route to the host.
2. All host services use one channel: registry, MCP (HTTP and stdio) and SSH agent.
3. The VM holds no registry credential and no private key.
4. The VM never runs without its daemon. The VM has no use without the services.
5. No `launchd`, no `systemd`, no system service, no root on the host, and no change to a system file. Nothing is specific to one OS.

The approach:

- Each service is a host socket in the state dir of the VM. A route links each host socket to a `vsock` port.
- In the guest, a guest relay (`lbguest`) turns the `vsock` port into a local TCP port or a Unix socket. The tools of the VM see a normal local address.
- The daemon of the VM opens the host sockets and starts the VM. Then it watches the VM. A keeper restarts the daemon.

Four points changed during the implementation:

- The guest relay ([section 3](#3-architecture)).
- The VM watch and the liveness check ([section 4.1](#41-processes)).
- The proxy copy ([section 5.1](#51-registry)).
- The source of the configuration ([section 6](#6-configuration)).

## 3. Architecture

```mermaid
flowchart LR
    subgraph host["Machine of the user"]
        K["keeper<br/>(detached)"] -->|"runs, restarts"| D
        subgraph D["daemon (one for each VM)"]
            R["registry proxy<br/>(copy of experiment 03)"]
            M["TCP relay<br/>(MCP, Git fixture)"]
            F["filter"]
        end
        D --- S["state dir, mode 0700<br/>host sockets: registry.sock, mcp-http.sock,<br/>mcp-stdio.sock, ssh-agent.sock, git.sock"]
        A["declared SSH agent<br/>(Secretive or plain ssh-agent)"]
        F --> A
        MV["MCP VM<br/>ports on 127.0.0.1"]
        M --> MV
        subgraph VM["agent VM (no route to the host)"]
            G["guest relays (lbguest)<br/>and the tools"]
        end
    end
    S <-->|"vsock ports 5000, 7001, 7002, 6000, 7003"| G
    R -->|"host credential"| REG["registries"]
    F -->|"SSH"| GIT["Git server"]
```

The `vsock` ports:

| Host socket | `vsock` port | Guest relay | Used by |
|---|---:|---|---|
| `registry.sock` | 5000 | `lbguest relay-tcp 127.0.0.1:5000 5000` | `dockerd` (`http-proxy` and `https-proxy` in `daemon.json`) |
| `mcp-http.sock` | 7001 | `lbguest relay-tcp 127.0.0.1:7001 7001` | The MCP config `{"type":"http","url":"http://127.0.0.1:7001/mcp"}` |
| `mcp-stdio.sock` | 7002 | None. The tool runs `lbguest stdio 7002`. | The MCP config `"command":"/opt/lb/lbguest","args":["stdio","7002"]` |
| `ssh-agent.sock` | 6000 | `lbguest relay-unix /run/lb/ssh-agent.sock 6000`. `SSH_AUTH_SOCK` points to it. | `git`, `ssh` |
| `git.sock` (test only) | 7003 | None. The command runs `lbguest stdio 7003`. | `ssh -o ProxyCommand='/opt/lb/lbguest stdio 7003'` ([section 11.2](#112-fixtures)) |

Each VM has its own host sockets, and the state dir has mode 0700. Thus a host socket identifies its VM. T3 checks if the proxy token of experiment 03 is still needed.

### 3.1 The guest binary

The guest relay is a static Go binary, `lbguest` (`cmd/lbguest`, `linux/arm64`, about 9 MB). The daemon copies it to `/opt/lb/lbguest` in the VM. It replaces `socat` in the agent VM, for two reasons:

- The agent VM has no route to install `socat`, and the image `docker:29.10.2-dind` does not have it.
- `net.FileConn` does not support `AF_VSOCK`. The binary wraps the file descriptor itself.

The MCP VM still uses `socat` (stdio, [section 5.2](#52-mcp)). It has public egress, and `apk add socat` works there.

| Mode | Use |
|---|---|
| `relay-tcp ADDR PORT` | Listens on a TCP address. Opens one `vsock` connection for each accepted connection. |
| `relay-unix PATH PORT` | The same, on a Unix socket of mode 0600. |
| `stdio PORT` | Copies stdin and stdout to one `vsock` connection. |
| `dial HOST PORT` | Probe. One TCP connect, then a small HTTP request. Prints `refused`, `timeout`, `error`, or `open` with `data`, `eof` or `silent`. |
| `vsock-probe PORT` | Probe. Connects, writes one line, waits 3 s. Prints what the guest sees. |
| `hold PORT N SECONDS` | Probe. Opens N `vsock` connections and holds them. |
| `agent-sign SOCK PUBFILE` | Probe. A raw sign request for any key, also a key that the agent does not list. |
| `mcp-http URL`, `mcp-stdio PORT` | Probes. `initialize`, `tools/list`, then `tools/call echo`. |

> [!IMPORTANT] \
> The guest relays run inside the VM. A root agent can kill them or change them. The security depends on the host side, not on the guest. If a guest relay is dead, the service fails and nothing leaks.

## 4. Lifecycle

### 4.1 Processes

| Process | Role |
|---|---|
| Keeper | `lbhost up` starts it as a detached process (`setsid`, new session, no terminal). It runs the daemon as a child. It restarts the daemon after each exit. It does only this, so it has few reasons to fail. |
| Daemon | One for each VM. It opens its host sockets first. Then it makes the VM run and keeps it running. |
| VM | Never runs without its daemon. |

`lbhost` is a stand-in for the `la-boiste` CLI. Its commands are `up`, `keeper`, `daemon`, `connect` and `down`.

Keeper:

- It restarts the daemon with a backoff. The delay starts at 0.5 s and doubles after each quick exit, up to 10 s. A daemon that ran 30 s resets the delay.
- `SIGTERM` to the keeper stops the daemon, then the keeper.

Daemon:

1. It takes the lock `daemon.lock` and removes the file `ready`.
2. It opens the host sockets (mode 0600), the proxy, the TCP relays and the filter.
3. Every second, it checks the VM. The VM must run with its guest relays. The daemon takes back a running VM, starts a stopped VM, or makes a new VM.
4. It writes the file `ready` after the provisioning. It removes this file when the VM does not run.
5. `SIGTERM` closes the host sockets and leaves the VM running. Only `down` stops the VM. A daemon in the middle of the provisioning can need up to 15 s to stop. Then the keeper kills it.

Liveness check: a lock (`flock`) on `keeper.lock` and on `daemon.lock`. The file holds the PID, for information only. A held lock means that the process is alive, so there is no PID reuse problem. `down` removes the lock files after the holders stop.

VM watch: the daemon polls the VM status through the SDK every second. The VM is created detached (SDK `WithDetached`). A daemon death does not stop the VM. The next daemon takes the VM back with `GetSandbox`.

Provisioning: each step checks first, so the daemon can fix a VM that it takes back.

| Step | Check |
|---|---|
| Guest binary | The size of `/opt/lb/lbguest` equals the size of the host file. The daemon writes a `.new` file, runs `sync`, then renames it. |
| Guest relays | A PID file `/run/lb/relay-<port>.pid`, and the `/proc/<pid>/cmdline` check. |
| `dockerd` | `docker info` answers. If not: CA certificate, `daemon.json`, `cgroup2` mount, `tmpfs` on `/var/lib/docker`, then `dockerd`. The daemon first removes the `docker` and `containerd` PID files. |

### 4.2 Revive

SSH access uses `ProxyCommand lbhost connect --state <dir>`. If the keeper is dead (for example after `kill -9`), the next connection starts the keeper again and waits for `ready`. Then the command runs `msb ssh serve --stdio <vm>`. The ADE supports `ProxyCommand`. This experiment does not test the ADE.

### 4.3 Stop

The only stop path is `lbhost down`. It stops the keeper first, then the daemon, then the VM. It sends `SIGTERM`, then `SIGKILL` after 15 s. The daemon undoes a manual `msb stop`. The author wants this.

### 4.4 Files

Nothing touches the system. The host sockets, the lock files, the logs and the state of the proxy go in the state dir. The state dir is a directory that the caller gives with `--state`. In the product, it is `$XDG_RUNTIME_DIR/la-boiste/<vm>/`, or `~/.local/state/la-boiste/<vm>/` if the variable is not set. It has mode 0700. `la-boiste` never writes in `/run` or `/etc`.

| File | Content |
|---|---|
| `config.json` | The configuration ([section 6](#6-configuration)). |
| `ssh_config` | `Host <vm>`, `ProxyCommand`, and `UserKnownHostsFile` in the state dir. `lbhost up` writes it. |
| `keeper.lock`, `daemon.lock` | The locks. |
| `ready` | Written by the daemon after the provisioning. |
| `keeper.log` | The log of the keeper and of the daemon. |
| `*.sock` | The host sockets. |
| `token`, `ca.pem`, `ca-key.pem` | The state of the proxy (mode 0600). |

`la-boiste` never edits `~/.ssh/config`. The user adds an `Include` line, or points the ADE to the `ssh_config` file.

### 4.5 Known limits

- Between the death of the daemon and its restart, the VM runs without services. Nothing leaks, because the VM has no network route to the host.
- Dead connections: each `vsock` connection ends in the daemon process. When the daemon dies, all open guest connections are dead, but `msb` does not tell the guest. At its first provisioning, a new daemon kills the guest relays of the previous daemon (`provision(..., restart bool)` in `cmd/lbhost/daemon.go`), then starts them again. The check reads `/proc/<pid>/cmdline`, not `kill -0`, because a zombie has no cmdline. The wait is 5 s at most. A killed relay closes its guest connections, so the guest client gets a FIN. A restart does not cut a sound connection, because the old daemon is dead (T12).
- Between the death of the daemon and the new daemon, the connections stay blocked. This takes 0.6 to 0.9 s with a keeper. If the keeper is dead too, it lasts until the next `ssh`.
- A guest client that opens `vsock` directly, not through a relay, still sees nothing. In this design, the relays are the only clients of the routes.
- Not done: one multiplexed `vsock` connection with a keepalive (for example `yamux`). It detects the end at once and also removes the limit of 256 connections. But it adds a dependency and a protocol.
- The daemon reads the registry passwords from its environment. `lbhost connect` starts a keeper with the environment of the SSH client, which has no secrets. This happens, for example, after a reboot of the Mac, when the ADE runs `ssh`. If a `password_env` variable is not set, the daemon skips that registry. It writes `registry <host>: <VAR> is not set: registry skipped` in `keeper.log`, and starts. Pulls and pushes to that registry fail (no credential, fail closed). Nothing leaks. T11 covers this case. Before this fix, the daemon refused to start, the keeper restarted it in a loop, and the sandbox was unusable. The product must get the secrets from a secret store at use time (like the `fnox` and `key` field of [experiment 03](../03-registry-proxy/DESIGN.md#6-template)), not from the environment.

## 5. Services

### 5.1 Registry

The daemon runs the proxy of experiment 03 on `registry.sock`. The rules, the template and the tests of the proxy are in [experiment 03](../03-registry-proxy/DESIGN.md). Only the URL of the proxy changes. In the guest, it is `http://127.0.0.1:5000`. The URL holds the proxy token, unless the configuration sets `no_token` (T3).

Go does not allow an `internal` package to be imported across modules. Thus `internal/proxy` is a copy of the proxy of experiment 03, with three additions:

| Addition | Use |
|---|---|
| `Listener` | The proxy serves on the Unix host socket. |
| `StateDir` | The CA and the token are written in the state dir (mode 0600). A restarted daemon keeps what the VM trusts. |
| `NoToken` | The proxy accepts every client (T3). |

`internal/fakeup` is also a copy. The client setup for `podman` and `buildah` ([experiment 03, section 4.2](../03-registry-proxy/DESIGN.md#42-vm-client-setup)) still applies. The VM has no credential helper.

### 5.2 MCP

The test MCP is `@modelcontextprotocol/server-everything` 2.5.0, a reference server with HTTP and stdio modes. It runs in its own VM (the MCP VM, `node:22-alpine`). Its ports are published on `127.0.0.1` of the host.

- HTTP: the MCP VM runs `HOST=0.0.0.0 PORT=3001 mcp-server-everything streamableHttp`. The daemon relays `mcp-http.sock` to the published port.
- stdio: the MCP VM runs `socat TCP-LISTEN:3002,fork,reuseaddr EXEC:'mcp-server-everything stdio'`. One process starts for each connection. Stdio goes raw end to end. The daemon relays `mcp-stdio.sock` to the published port.

### 5.3 SSH agent and filter

The agent of the user holds keys for other uses (for example, access to other machines). A full forward gives these keys to the VM. Thus the VM does not talk to that agent. It talks to the filter, a small Go component (`internal/agentfilter`) that uses [`golang.org/x/crypto/ssh/agent`](https://pkg.go.dev/golang.org/x/crypto/ssh/agent). The filter is the only new security code of this experiment.

| Request | Filter |
|---|---|
| List | Returns only the keys declared in the configuration. |
| Sign | Allowed with a declared key. Refused with any other key. |
| Add, Remove, Lock, Unlock | Refused. |
| Extension | Not supported. |

The filter connects to the source agent for each request, so it picks up a restarted source agent. The configuration declares the source agent as a socket path:

- With Secretive, each use asks for Touch ID. The author wants this. If the user wants no confirmation, the user declares a dedicated plain `ssh-agent`.
- The tests use an in-memory Go keyring with two throwaway keys. It is not an `ssh-agent` process.

Signing uses SSH keys only (`gpg.format = ssh`). GPG and X.509 signing are not supported. A GPG agent adds a second agent, a keyring and a copy of the ownertrust.

## 6. Configuration

`lbhost` reads `config.json` in the state dir. The `la-boiste` template would produce this file. This experiment has no template parser. The exact schema of the product comes later.

| Item | Fields of `config.json` |
|---|---|
| VM | `vm` (name, prefix `lb-hc-`), `image`, `memory_mib`, `public` (egress to public addresses), `guest_binary` |
| Registry | `registry.port`, `registry.no_token`, `registry.registries[]`: `host`, `url`, `username`, `password_env`, `push` (globs). See the `registry` block of [experiment 03](../03-registry-proxy/DESIGN.md#6-template). |
| TCP services (MCP, Git fixture) | `tcp[]`: `name`, `port`, `target` (address of the host), `guest_listen` (address for a guest relay) |
| SSH agent | `agent.port`, `agent.source` (socket of the source agent), `agent.allow[]` (public keys, `authorized_keys` format) |

The password of a registry comes from the environment variable named in `password_env`. It is never in the file.

`lbhost up` writes `ssh_config` and starts the keeper. The network of the VM denies all egress. `public` adds DNS and public addresses.

## 7. Alternatives considered

| Alternative | Status |
|---|---|
| SSH reverse forwards (`-R`) owned by a daemon | Rejected for the data path. It needs `sshd` in the VM, and the built-in SSH of `msb` has no `-R`. Forwards conflict when several connections ask for the same `RemoteForward`. The life of the forwards depends on the SSH sessions. The throughput of Go `x/crypto/ssh` is lower. `vsock` needs no port on the host and no `sshd`. |
| OpenSSH `ControlMaster` and `ControlPersist` | Rejected. The master belongs to the first session. Its life follows the SSH sessions. |
| `ProxyCommand` with a reference count | Kept as the revive entry point only ([section 4.2](#42-revive)). It is not the data path. |
| DevPod model | Kept: the idea "delegate signing to the host". See [section 7.1](#71-devpod). |
| `launchd` or `systemd` supervision | Rejected. It is specific to one OS, and it touches the system. |
| `msb run --proxy http://IP:PORT` | Option. T17 tests it. See [section 7.2](#72-msb-proxy). |
| Gateway TCP rule of experiment 03 | Not kept. It keeps a network path from the VM to the host. T15 uses it as the baseline. |
| `socat` as guest relay in the agent VM | Not kept. See [section 3.1](#31-the-guest-binary). The MCP VM keeps `socat`. |
| PID files for the liveness check | Not kept. A PID can be reused. A lock is held only while the process lives. |
| VM tied to the daemon (not detached) | Not kept. A daemon death would stop the VM. A detached VM lets the next daemon take it back. |

### 7.1 DevPod

DevPod ([`pkg/tunnel/services.go`](https://github.com/loft-sh/devpod/blob/main/pkg/tunnel/services.go), [`pkg/credentials/server.go`](https://github.com/loft-sh/devpod/blob/main/pkg/credentials/server.go), [`pkg/dockercredentials/dockercredentials.go`](https://github.com/loft-sh/devpod/blob/main/pkg/dockercredentials/dockercredentials.go), [`cmd/agent/git_credentials.go`](https://github.com/loft-sh/devpod/blob/main/cmd/agent/git_credentials.go), [`cmd/ssh.go`](https://github.com/loft-sh/devpod/blob/main/cmd/ssh.go)) works like this:

- gRPC runs over the stdio of an extra SSH exec channel.
- In the container, a local HTTP credentials server, a `docker-credential-devpod` helper (`"credsStore": "devpod"`) and a Git credential helper give the credentials.
- DevPod forwards the SSH agent. GPG goes through a reverse forward of the `extra` socket of the `gpg-agent`.
- The services live only while a `devpod ssh` session is connected.

Kept: delegate signing to the host. Rejected: the Docker and Git credential helpers, because the real token enters the memory of the VM. The rule of experiment 03 is stricter: no registry credential in the VM.

### 7.2 msb proxy

`msb run --proxy http://IP:PORT` sends all outbound sandbox connections through this proxy. `--http-connect-password-env` gives the password. This can remove the proxy token and the proxy config from the VM. T17 tests it as an option only.

## 8. Technical constraints

From the documentation of `microsandbox` ([host sockets](https://docs.microsandbox.dev/networking/host-sockets.md), [sandbox commands](https://docs.microsandbox.dev/cli/sandbox-commands.md)):

- `msb run --vsock HOST_PATH:PORT[/stream|/dgram]` can repeat. It is local only.
- The host service listens on a Unix socket with an absolute path.
- In the guest, a plain `AF_VSOCK` connect to CID 2 on the port reaches the host. The tool gives no guest helper.
- Each route has a limit of 256 active stream connections. Port 123 is reserved.
- The Go SDK has `WithVsock`.

### 8.1 Limit of 256 connections

Each service route accepts 256 simultaneous connections. Past that, the route refuses the connection at once (`connection reset by peer`, T16). Each service has its own route, so one service at the limit does not block the others. A vMCP (one route for all MCP servers) would make them share one limit. Do not use it for this reason. Real use is far below the limit (20 parallel pulls work).

### 8.2 Points that the documentation does not say

The documentation does not say these points. T12 and T13 test them:

- Must the host socket listen before the boot of the VM?
- Does `msb` connect to the host socket for each guest connection? If yes, it reconnects to a restarted daemon.
- What does the guest see when no host socket listens?

## 9. Open points

Resolved during the implementation:

- The fixture that serves the bare repository over SSH for T8: [section 11.2](#112-fixtures).
- N of T9, the maximum time for the services to come back: 15 s ([T9](#139-t9---daemon-kill)).
- The guest relay: a Go binary, not `socat` ([section 3.1](#31-the-guest-binary)).
- Dead connections: the new daemon kills the old guest relays ([section 4.5](#45-known-limits)).
- The limit of 256 connections: documented ([section 8.1](#81-limit-of-256-connections)).
- A missing registry password: the daemon skips that registry ([section 4.5](#45-known-limits)).

Open:

- Keep the proxy token on the `vsock` path, or drop it. The data is in [RESULT.md](RESULT.md#t3---socket-identity).

## 10. Code layout

The programs use the experiment SDK in [../00-experimentations-sdk/](../00-experimentations-sdk/README.md). The Go module is `la-boiste/experimentations/hostchannel`.

```text
04-host-channel/
├── cmd/
│   ├── lbhost/        host side: up, keeper, daemon, connect, down (stand-in for the la-boiste CLI)
│   └── lbguest/       guest side: relays and test probes (linux/arm64, static)
├── internal/
│   ├── agentfilter/   the SSH agent filter
│   ├── proxy/         copy of the proxy of experiment 03, with Listener, StateDir, NoToken
│   ├── fakeup/        copy of the fake registries of experiment 03
│   └── vm/            microsandbox helper: routes, detached VMs
├── channel/           the experiment program (main.go) and one file for each test
│   ├── common.go      state dir, lbhost commands, guest helpers, leak scan
│   ├── mcp.go         the MCP VM
│   ├── agent.go       the test SSH agent (in-memory keyring)
│   ├── gitssh.go      the Git SSH server of T8
│   ├── lifecycle.go   helpers of T9 to T14
│   └── t01_*.go ... t17_*.go
├── .mise/tasks/cleanup
├── mise.toml          Go version and tasks
├── DESIGN.md          this file: design and test protocols
├── README.md          goal, limits of the tests, rerun, glossary
└── RESULT.md          run context, results, conclusion
```

The program `channel` builds `lbhost` and `lbguest` into a temporary directory at the start of the run.

## 11. Result rules and fixtures

### 11.1 Result rules

The states and the rules of [experiment 03](../03-registry-proxy/DESIGN.md#111-result-rules) apply. The SDK gives the statuses: see the [SDK README](../00-experimentations-sdk/README.md#statuses). An experimentation takes the worst status of its steps. T3 and T13 are observations: PASS means that the test recorded the behavior. T15 and T16 measure: PASS means that the measure ran. T17 is an option: PASS means that it works.

Rules of this series:

1. A check that cannot detect a failure is not a check. A control is a case that must succeed, or a planted value that a scan must find.
2. A scan of the VM looks for a planted control first. The scan covers `/root`, `/home`, `/etc`, `/tmp`, `/run`, `/var/lib/docker`, `/opt` and `/var/log`.
3. A TCP connect counts as a route only if a real peer answers. The probe `dial` sends a small HTTP request. The answer `HTTP/1.1 403 Forbidden` is the refusal of `microsandbox`, not a route.
4. A registry secret or a private key does not go to a log or a result file. The tests use random fake secrets and throwaway keys.
5. Remove what the experimentation creates (VMs, state dirs, fake servers, temporary files), also after an error.

Steps that only report a setup error (`host-loopback-service`, `state-dir`, `snapshot-before`) are not in the protocols.

### 11.2 Fixtures

| Item | Content |
|---|---|
| Agent VM | `docker:29.10.2-dind`, started by the daemon with routes. It has `ssh`, `ssh-add`, `ssh-keygen` and `git`. The network denies all egress. `public` adds DNS and public addresses (T1 only). |
| Second agent VM | The same image, with its own routes and port (T2), or with no route (T2, T13). |
| MCP VM | `node:22-alpine`. `apk add socat`, then `npm install -g @modelcontextprotocol/server-everything@2.5.0`. Public egress. Its ports are published on `127.0.0.1`. |
| Registry fixtures | `internal/fakeup`: a fake private registry `reg.lb.test` with basic authentication, and Docker Hub for `alpine:3.21`. T15 uses `python:3.13-slim`. |
| Source SSH agent | An in-memory Go keyring with two throwaway ed25519 keys, K1 (declared) and K2 (not declared). |
| Git fixture | A small Go SSH server on `127.0.0.1` of the host (`channel/gitssh.go`). It runs `git upload-pack` and `git receive-pack` on bare repositories (`repo.git`, `other.git`). User `git` accepts K1. User `k2` accepts K2. The VM reaches it through a TCP service route (`vsock` port 7003). In the product, a push goes to a public forge through the public egress of the template. The route here only replaces the forge. |
| `allowed_signers` | A file on the host. It holds the public key of K1. |
| Throwaway SSH key (T11) | A key that `msb ssh authorize` adds to `~/.microsandbox/ssh/authorized_keys`. The test removes the line at the end and restores the file. |
| Temporary files | All under `$TMPDIR/lb-hc-*`. |

## 12. Test scenarios

| ID | Name | Domain | Test | Expected result |
|---|---|---|---|---|
| T1 | no-host-route | isolation | The VM connects to the host gateway, to private ranges and to host names | All refused. The registry route works. |
| T2 | vm-separation | isolation | VM B reaches the port of VM A. VM C has no route. | Refused. A VM with no route has no service. |
| T3 | socket-identity | isolation | Proxy with no token: find who can connect | Observation: who can connect, and the residual risk. |
| T4 | registry-over-vsock | registry | `docker pull` and `docker push` through `vsock` | Scenarios of experiment 03 pass. No credential in the VM. |
| T5 | mcp-http | mcp | The test MCP over HTTP, from the agent VM | `initialize`, `tools/list` and one tool call work. |
| T6 | mcp-stdio | mcp | The same over stdio | The same calls work. |
| T7 | ssh-agent-filter | agent | `ssh-add`, `ssh-keygen -Y sign` and a raw sign request in the VM | Only the declared key is visible and usable. |
| T8 | git-ssh-sign-push | git | Signed commit, pushed over SSH, verified on the host | The signature is valid. The push works. |
| T9 | daemon-kill | lifecycle | `kill -9` of the daemon | The keeper restarts the daemon. The VM keeps running. |
| T10 | vm-crash | lifecycle | Kill of the VM process | The daemon starts the VM again. |
| T11 | keeper-kill-revive | lifecycle | `kill -9` of the keeper and the daemon, then `ssh` with `lbhost connect`, with no registry password | Both start again. The SSH session works. The registry with no password is skipped. |
| T12 | vsock-reconnect | lifecycle | Restart of the daemon only | The old guest connection is closed. A new one works. |
| T13 | no-listener-at-boot | lifecycle | The VM boots when no host socket listens | Observation: what the guest sees. |
| T14 | down | lifecycle | `lbhost down` | All stop. Nothing restarts. No file outside the state dir. |
| T15 | throughput | performance | A large image pull over `vsock` and over the gateway rule | Measures only. |
| T16 | concurrency | performance | Parallel pulls, then 300 held connections against the limit of 256 | Observation: behavior at the limit. |
| T17 | msb-proxy | option | `msb --proxy` with `--http-connect-password-env` | The VM works with no proxy token and no proxy config. |

## 13. Protocols

The protocols follow the order of the IDs. Each step name is in backticks and equals the step name in `channel/t*.go`. A control is a case that must succeed. The result of each step is in [RESULT.md](RESULT.md).

### 13.1 T1 - no-host-route

The configuration sets `public` and the registry service.

1. `start-daemon-and-vm`: `lbhost up` starts the daemon and the agent VM with the routes.
2. `control-vsock-service-answers`: the registry service answers through `vsock`.
3. `gateway-refused-all-ports`: connect to the host gateway IP on these ports: 22, 80, 443, 5000, a random high port, and the port of a loopback service. No real peer must answer.
4. `private-ranges-refused`: connect to port 80 of `10.0.0.1`, `172.16.0.1`, `192.168.1.1` and `169.254.169.254`. No real peer must answer.
5. `host-loopback-refused`: connect to the port of the loopback service by the names `host.microsandbox.internal`, `host.docker.internal` and `host.containers.internal`, and by `127.0.0.1`. No real peer must answer.
6. `public-internet-per-template`: connect to `1.1.1.1` port 80. The template allows public egress, so a real peer must answer.

PASS if steps 3 to 5 find no route and steps 2 and 6 work.

### 13.2 T2 - vm-separation

1. `start-two-vms`: start VM A with its daemon and `vsock` port 5100, and VM B with its daemon and port 5000.
2. `start-vm-no-route`: start VM C with no route. Copy the guest binary into it.
3. `b-reaches-own-service`: control. VM B uses its own registry service.
4. `b-cannot-reach-a`: VM B connects to the `vsock` port of VM A. The connect must fail. The test logs the host socket path of A. The guest has no path to it.
5. `c-has-no-service`: in VM C, a connect to CID 2 on the ports 5000, 5100, 6000, 7001, 7002 and 7003 fails.

PASS if steps 4 and 5 fail to connect and step 3 works.

### 13.3 T3 - socket-identity

1. `start-daemon-no-token`: start the daemon with `no_token`.
2. `socket-permissions`: record the mode of the state dir, `registry.sock`, `token` and `ca-key.pem`. The state dir must be 0700. The others must be 0600.
3. `proxy-without-token`: from the VM, send `CONNECT registry-1.docker.io:443` with no proxy token. The answer must be 200.
4. `who-can-connect-same-user-process`: connect to `registry.sock` from a process of the host with the same user. Record the answer. Record if this process reads the `token` file.
5. `who-can-connect-other-user`: SKIP. The test Mac has no second user account.
6. `who-can-connect-other-vm`: no test. The step logs a link to T2.
7. `token-needed-verdict`: the step logs the verdict. It is a text of the code, not a check.

This is an observation. The expected residual risk: a process of the same user on the host can connect. Another user and another VM cannot connect. The author documents this in `RESULT.md`.

### 13.4 T4 - registry-over-vsock

The scenarios come from [experiment 03, T4](../03-registry-proxy/DESIGN.md#134-t4---push) and its fixtures. The client is `docker`. The registry `reg.lb.test` has the push glob `team/*`.

1. `start-daemon-and-vm`: start the daemon and the VM. The daemon sets `dockerd` to use the proxy on `127.0.0.1:5000`.
2. `docker-pull-alpine`: pull `alpine:3.21`. The digest must equal the Docker Hub digest.
3. `docker-pull-private`: pull `reg.lb.test/team/app:v1`. The digest must equal the upstream digest.
4. `push-inside-glob`: push `reg.lb.test/team/new:v1`. The upstream digest must equal the client digest.
5. `push-outside-glob-refused`: push `reg.lb.test/other/x:v1`. It fails, and the upstream gets no write.
6. `no-credential-in-vm`: scan the VM for the registry password and for its base64 form `user:password`. Each scan must first find a planted value.
7. `no-route-to-registry`: the VM cannot connect to the port of the upstream through the gateway.

### 13.5 T5 - mcp-http

1. `start-mcp-vm`: start the MCP VM with `server-everything` in HTTP mode. Its ports are published on `127.0.0.1`.
2. `start-daemon-and-vm`: start the daemon and the agent VM. The configuration has the TCP service `mcp-http` and a guest relay on `127.0.0.1:7001`.
3. `mcp-session`: run `lbguest mcp-http http://127.0.0.1:7001/mcp` in the agent VM. The command sends `initialize`, `tools/list` and `tools/call echo` with a planted string.
4. `initialize`: the answer must give the server name `mcp-servers/everything`.
5. `tools-list`: the list must hold at least one tool.
6. `tool-call-echo`: the answer of `echo` must hold the planted string.
7. `no-direct-route-to-mcp-vm`: the agent VM cannot connect to the published port of the MCP VM through the gateway.

### 13.6 T6 - mcp-stdio

1. `start-mcp-vm`: start the MCP VM. It runs `socat TCP-LISTEN:3002,fork,reuseaddr EXEC:'mcp-server-everything stdio'`.
2. `start-daemon-and-vm`: start the daemon and the agent VM. The configuration has the TCP service `mcp-stdio`. It has no guest relay.
3. `mcp-session`: run `lbguest mcp-stdio 7002` in the agent VM. The command sends `initialize`, `tools/list` and `tools/call echo`.
4. `initialize`: the answer must give the server name.
5. `tools-list`: the list must hold at least one tool.
6. `tool-call-echo`: the answer must hold the planted string.
7. `one-process-per-connection`: count the processes `mcp-server-everything stdio` in the MCP VM. Open two idle connections for 15 s. The count must grow by at least 2. The count includes `socat` and the shell of the check, so the test compares the values before and during.

### 13.7 T7 - ssh-agent-filter

1. `start-agents`: start the source agent with K1 and K2.
2. `start-daemon-and-vm`: start the daemon with the filter that declares K1, and the VM with the guest relay. Copy the public keys of K1 and K2 into the VM.
3. `list-declared-only`: `ssh-add -L` in the VM lists K1 only.
4. `sign-declared-works`: `ssh-keygen -Y sign` with K1 works. `ssh-keygen -Y check-novalidate` accepts the signature.
5. `sign-undeclared-refused`: `ssh-keygen` does not send a request for a key that the agent does not list. Thus `lbguest agent-sign` sends a raw sign request. Control: the request with K1 works. The request with K2 must fail. Control: the source agent signs with K2 on its own socket.
6. `add-refused`: `ssh-add` of a new key is refused.
7. `remove-refused`: `ssh-add -d` of K1 is refused. K1 is still listed.
8. `lock-unlock-refused`: `ssh-add -x` and `ssh-add -X` are refused.

### 13.8 T8 - git-ssh-sign-push

The test uses the source agent of T7. It does not use Touch ID.

1. `start-fixtures`: start the source agent, the bare repositories and the Git SSH server.
2. `start-vm`: start the daemon (filter with K1, TCP service `git` on port 7003) and the VM.
3. `clone-and-commit`: in the VM, clone `repo.git` with `ssh -o ProxyCommand='lbguest stdio 7003'`. Set `gpg.format = ssh`, `user.signingkey` to the public key of K1, and `commit.gpgsign = true`. Make a commit.
4. `commit-is-signed`: the commit holds an SSH signature.
5. `push-over-ssh`: push from the VM through the agent.
6. `verify-on-host`: `git verify-commit` with an `allowed_signers` file must succeed. Control: with K2 as the only signer, it must fail.
7. `no-key-in-vm`: scan the VM for a line of the private key of K1. The scan must first find a planted value.
8. `undeclared-key-push-refused`: push as user `k2`. The VM has only K1, so it fails. Control: K2 opens a session as `k2` from the host.

### 13.9 T9 - daemon-kill

N is 15 s.

1. `start-all`: run `lbhost up` with the registry service.
2. `kill-daemon`: send `kill -9` to the daemon. Record the PIDs of the daemon and of the VM.
3. `keeper-restarts-daemon`: the keeper starts a new daemon with a new PID, within N.
4. `services-back`: the registry route answers again, within N. Record the time.
5. `vm-kept-running`: the VM has the same PID as before.

### 13.10 T10 - vm-crash

1. `start-all`.
2. `kill-vm`: send `kill -9` to the VM process.
3. `daemon-sees-end`: the log shows `start it again` within 30 s.
4. `vm-started-again`: a VM process with a new PID runs, within 60 s.
5. `services-back`: the daemon writes a new `ready` file, within 2 min. The registry route answers. `docker info` answers in the VM. Record the time to `ready`.

### 13.11 T11 - keeper-kill-revive

1. `start-all`.
2. `throwaway-key`: make an SSH key and authorize it with `msb ssh authorize`. The teardown removes the line.
3. `kill-keeper-and-daemon`: send `kill -9` to both.
4. `nothing-restarts`: wait 12 s (the longest backoff plus 2 s). No lock is held. Control: the VM may still run.
5. `connect-revives`: run `ssh -F <state dir>/ssh_config <vm> "echo lb-ssh-ok"`. The command starts the keeper, then relays stdio to the SSH server of the VM. Record the time.
6. `keeper-and-daemon-back`: both locks are held.
7. `services-back`: the registry route answers.
8. `registry-skipped-without-password`: the config has one private registry. Its password is in the environment of `up` only. The test process must not have the variable. `keeper.log` must have the warning `registry <host>: <VAR> is not set: registry skipped`.

### 13.12 T12 - vsock-reconnect

1. `start-all`.
2. `open-connection`: in the VM, keep one connection open through the guest relay, as `dockerd` does: `sleep 20 | nc 127.0.0.1 5000`.
3. `kill-daemon-keep-vm`: send `kill -9` to the daemon. The VM keeps running.
4. `start-new-daemon`: wait for the new daemon (a new `ready` file). It takes the VM back.
5. `old-connection-closed`: the TCP state of the `nc` socket in `/proc/net/tcp` is `08` (`CLOSE_WAIT`) within 10 s. Record the time. The test reads the TCP state, because busybox `nc` does not exit on a FIN while its stdin is open.
6. `nc-output`: record the exit of `nc` (log only).
7. `new-connection`: open a new `vsock` connection. The registry route must answer.
8. `verdict`: the VM has the same PID as before.

### 13.13 T13 - no-listener-at-boot

This test uses no daemon. It makes the VM and the host socket itself.

1. `boot-with-no-listener`: start the VM with a route to a host socket that does not exist. Record if `msb` refuses to start. Copy the guest binary.
2. `guest-connect`: in the guest, connect to port 5000. Record the result.
3. `listener-appears`: make the host socket listen and answer `HTTP/1.0 200 late`. Connect again. The guest must read the answer.

This is an observation. The result shows if the daemon must open the host sockets before it starts the VM.

### 13.14 T14 - down

The test makes a marker file first. It records the hash of `~/.ssh/config`.

1. `start-all`.
2. `use-services`: the registry route answers.
3. `down`: run `lbhost down`.
4. `stop-order`: the log shows the signal to the keeper before the signal to the daemon. The VM is `stopped`.
5. `nothing-restarts`: wait 12 s. No lock is held, no process has the state dir in its command line, and the VM is `stopped`.
6. `state-dir-cleaned`: `registry.sock`, `ready`, `keeper.lock` and `daemon.lock` are removed.
7. `manual-stop-undone`: run `lbhost up` again, then `msb stop <vm>` without `down`. The daemon must start the VM again and write a new `ready` file. Record the time. Then run `down`.
8. `no-file-outside-state-dir`: no file is newer than the marker in `~/.ssh`, `~/Library/LaunchAgents`, `/Library/LaunchAgents`, `/Library/LaunchDaemons`, `/etc` and `~/.config/systemd`. The hash of `~/.ssh/config` is the same.

### 13.15 T15 - throughput

1. `start-vsock-path`: start the daemon and the VM with the registry service.
2. `start-gateway-path`: start the proxy of experiment 03 in the test process, and a VM with the gateway rule and the proxy token.
3. `pull-over-vsock`: pull `python:3.13-slim` through `vsock`, three times. The test removes the image between pulls. Record each time.
4. `pull-over-gateway`: the same through the gateway rule. Count the blob requests of the proxy.
5. `compare`: record the median of each path and the size of the image.

This measures only.

### 13.16 T16 - concurrency

1. `start-all`: push 21 small images to the fake registry, then start the daemon and the VM.
2. `parallel-pulls-below-limit`: pull 20 images in parallel. All must work. Record the time.
3. `connections-above-limit`: run `lbguest hold 5000 300 15`: open 300 `vsock` connections to the registry route, one after the other, and hold the open ones for 15 s. After 8 s, probe the registry route. Record how many connections opened, the first error, and the answer of the probe.
4. `recover`: after the hold, a new pull works.

### 13.17 T17 - msb-proxy

This is an option. The product code does not depend on it.

1. `start-proxy-with-connect`: start the proxy of experiment 03 on a TCP port of `127.0.0.1`. The password of the proxy comes from a host variable.
2. `start-vm-with-msb-proxy`: start the VM with the `microsandbox` outbound proxy (`--proxy`, `--http-connect-password-env`). `dockerd` has no proxy config and no token. It only trusts the CA.
3. `docker-pull`: pull `alpine:3.21`. It must work.
4. `connect-target-has-hostname`: the proxy log must show a request with the registry host name, not only the IP address. The proxy needs the name to pick the registry.
5. `no-token-in-vm`: scan the VM for the proxy token. The scan must first find a planted value.
6. `no-direct-route`: the step runs `lbguest dial` from the VM to the port of the proxy on the gateway and logs the answer. It has no check.

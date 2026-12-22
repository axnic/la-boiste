---
titre: POC - Results of the vsock host channel
statut: one run done, 16 PASS, 1 FAIL
date: 2026-12-18
auteur: Alexandre
---

# POC - Results of the vsock host channel

> [!NOTE] \
> One run gave 16 PASS, 1 FAIL, 0 PARTIAL and 0 SKIP experimentations.
> One `vsock` channel carried the registry proxy, MCP (HTTP and stdio) and a filtered SSH agent. The agent VM had no network route to the host. A keeper and a daemon kept the VM and the services alive, with no system service.
> The FAIL is T17, an option: `msb --proxy` sends the IP address, not the host name. See [section 5](#t17---msb-proxy) and [section 8](#8-conclusion).
> The goal and the limits of the tests are in [README.md](README.md). The tests are in [DESIGN.md](DESIGN.md).

## 1. Context of the run

One run, on one Mac Apple Silicon. The files in `results/channel/` are the source of all numbers. The results have no statistics.

| Item | Value |
|---|---|
| Date | 2026-12-18 |
| Host | Mac mini Apple M4 (arm64), 24 GB of RAM, macOS 27.2.1 |
| Runs | 1, with `mise run` (188 s for the 17 experimentations) |
| Go | 1.27.5 |
| `microsandbox` | 0.8.5 (CLI `msb` and Go SDK) |
| `docker` | 29.10.2 (image `docker:29.10.2-dind`, in the agent VM) |
| MCP VM | Image `node:22-alpine`, `@modelcontextprotocol/server-everything` 2.5.0 |
| Image of T15 | `python:3.13-slim` |

The scan of `results/` found no registry password and no private key. After the run, no VM and no temporary directory stayed.

Several trial runs happened while the code was written. This document reports only the run above. The trial runs found these defects, which are now fixed:

- A lock file was closed by the Go garbage collector, and the lock was lost.
- `pgrep` matched its own shell, so a check found a process that did not exist.
- After a VM kill, the guest binary came back empty.
- After a VM stop and start, a stale `docker.pid` file blocked `dockerd`.
- A connect to port 80 counted as a route, because `microsandbox` answers there for every address.
- The controls of T7 were too weak.
- T12 first read the exit of `nc` to see the end of the connection, and failed. `nc` ended at 20 s, though the socket was in `CLOSE_WAIT`. A manual check showed it: busybox `nc` does not exit on a FIN while its stdin is open. The test now reads the TCP state in `/proc/net/tcp`.
- Dead connections (T12): a connection that was open when the daemon died stayed open in the VM. The new daemon now kills the old guest relays. See [DESIGN.md](DESIGN.md#42-revive).
- Registry password (T11): a missing `password_env` variable stopped the daemon, and the keeper restarted it in a loop. The daemon now skips that registry.

## 2. Counts

16 PASS, 0 PARTIAL, 0 SKIP, 1 FAIL (T17). One step is SKIP: `who-can-connect-other-user` in T3. A step that is SKIP does not change the status of its experimentation.

## 3. Status of each experimentation

For T3 and T13, PASS means that the test recorded the behavior ([result rules](DESIGN.md#111-result-rules)). T15 and T16 measure.

| ID | Name | Domain | Status | Duration (ms) |
|---|---|---|---|---:|
| T1 | no-host-route | isolation | PASS | 4871 |
| T2 | vm-separation | isolation | PASS | 4953 |
| T3 | socket-identity | isolation | PASS | 2115 |
| T4 | registry-over-vsock | registry | PASS | 31410 |
| T5 | mcp-http | mcp | PASS | 8929 |
| T6 | mcp-stdio | mcp | PASS | 9042 |
| T7 | ssh-agent-filter | agent | PASS | 967 |
| T8 | git-ssh-sign-push | git | PASS | 1627 |
| T9 | daemon-kill | lifecycle | PASS | 3400 |
| T10 | vm-crash | lifecycle | PASS | 5968 |
| T11 | keeper-kill-revive | lifecycle | PASS | 15460 |
| T12 | vsock-reconnect | lifecycle | PASS | 22617 |
| T13 | no-listener-at-boot | lifecycle | PASS | 546 |
| T14 | down | lifecycle | PASS | 22017 |
| T15 | throughput | performance | PASS | 28441 |
| T16 | concurrency | performance | PASS | 20427 |
| T17 | msb-proxy | option | **FAIL** | 998 |

## 4. Key measures

| Measure | Value |
|---|---:|
| `lbhost up` with the registry service (starts `dockerd`), all tests (ms) | 1818 to 2597 |
| `lbhost up` with no registry service, T5 to T8 (ms) | 618 to 1231 |
| T9: new daemon after `kill -9` of the daemon (ms) | 607 |
| T9: registry route answers after the kill (ms) | 649 |
| T10: daemon sees the end of the VM (ms) | 804 |
| T10: `ready` after `kill -9` of the VM (ms) | 3486 |
| T11: `ssh` through `lbhost connect`, keeper and daemon dead (ms) | 638 |
| T12: old guest connection in `CLOSE_WAIT` after the kill of the daemon (ms) | 854 |
| T14: `lbhost down` (ms) | 271 |
| T14: `ready` again after a manual `msb stop` (ms) | 3619 |
| T15: pull of `python:3.13-slim` over `vsock`, three pulls (ms) | 4829, 3831, 4430 |
| T15: the same over the gateway rule, three pulls (ms) | 3966, 3534, 4381 |
| T15: median over `vsock` / over the gateway rule (ms) | 4430 / 3966 |
| T16: 20 parallel pulls (ms) | 568 |

## 5. Results of each test

### T1 - no-host-route

The agent VM had public egress, as a template can allow. The gateway was `172.16.0.5`.

- Control: the registry service answered through `vsock`.
- Gateway: the ports 22, 443 and 5000, one random high port and the port of the loopback service of the host were refused.
- Port 80 of the gateway gave `HTTP/1.1 403 Forbidden`. The private ranges `10.0.0.1`, `172.16.0.1` and `192.168.1.1`, and `169.254.169.254`, gave the same answer on port 80. `microsandbox` answers by itself on port 80 for every address that its policy denies, also for addresses with no host behind them. Thus only an answer from a real peer counts as a route ([rule 3](DESIGN.md#111-result-rules)).
- `host.microsandbox.internal` with the port of the loopback service was refused. `host.docker.internal` and `host.containers.internal` did not resolve (`no such host`). `127.0.0.1` is the guest itself and was refused.
- `1.1.1.1` port 80 gave a real `HTTP/1.1 301 Moved Permanently`. The public egress of the test template works.

### T2 - vm-separation

- VM B reached its own registry service (control).
- VM B connected to the `vsock` port of VM A (5100): `connection reset by peer`, at once.
- VM C (no route) had no `vsock` device. The six ports 5000, 5100, 6000, 7001, 7002 and 7003 all gave `no such device`.

### T3 - socket-identity

- Modes: the state dir 0700. `registry.sock`, `token` and `ca-key.pem` 0600.
- With `no_token`, the VM sent `CONNECT registry-1.docker.io:443` with no proxy token and got `200 Connection established`.
- A process of the host with the same user connected to `registry.sock` and got `200`. It also read the `token` file.
- Another host user: SKIP. The Mac has one account.
- Another VM: no route to the socket, see T2.
- Verdict: the token adds no barrier on the `vsock` path. A process of the same user reaches the socket and reads the token. Other users are stopped by the 0700 directory. Other VMs have no route. The token is not needed on this path. The author decides: see [section 8](#8-conclusion).

### T4 - registry-over-vsock

- `docker pull alpine:3.21` gave the Docker Hub digest.
- `docker pull reg.lb.test/team/app:v1` (fake registry, basic authentication) gave the upstream digest.
- A push to `reg.lb.test/team/new:v1` (inside the glob `team/*`) worked. The client digest equals the upstream digest. The fake upstream counted 5 new writes (10 to 15).
- A push to `reg.lb.test/other/x:v1` failed with `push refused: the repository matches no push glob of this registry`. The upstream got no write.
- The VM scan found neither the registry password nor its base64 form. The planted control was found first.
- The VM could not connect to the port of the upstream through the gateway (`refused`).

### T5 - mcp-http

- Through the guest relay on `127.0.0.1:7001`, the server answered `initialize` with the name `mcp-servers/everything`.
- `tools/list` gave 16 tools.
- `tools/call echo` returned `Echo: lb-echo-42`, the planted string.
- The agent VM could not connect to the published port of the MCP VM through the gateway (`refused`).

### T6 - mcp-stdio

- The same three calls worked through `lbguest stdio 7002`. The server name, the 16 tools and the echo string are the same as in T5.
- Two idle connections raised the count of server processes in the MCP VM from 2 to 6. Each connection added 2 processes: one `socat` child and one `node` process. The count includes the `socat` listener and the shell of the check, so it does not equal the number of servers.

### T7 - ssh-agent-filter

- `ssh-add -L` listed K1 only. The source agent held K1 and K2.
- `ssh-keygen -Y sign` with K1 worked, and `ssh-keygen -Y check-novalidate` accepted the signature.
- The raw sign request with K1 worked (`signed`). The raw request with K2 failed with `agent: failed to sign challenge`. Control: the source agent signs with K2 on its own socket.
- `ssh-add` of a new key, `ssh-add -d` of K1, `ssh-add -x` and `ssh-add -X` all gave `agent refused operation`. K1 was still listed after the remove request.

### T8 - git-ssh-sign-push

- In the VM, the clone, the commit signed with `gpg.format = ssh` and the push over SSH to the Git fixture worked. The commit holds an SSH signature.
- On the host, `git verify-commit` gave `Good "git" signature for lb@test with ED25519 key`. Control: with K2 as the only allowed signer, the check fails.
- The scan found no line of the private key of K1 in the VM. The planted control was found first.
- A push as user `k2` failed with `Permission denied (publickey)`. The fixture log shows `key refused for k2`. Control: K2 from the host opened a session as `k2`.

### T9 - daemon-kill

- After `kill -9` of the daemon (PID 85568), the keeper started a new daemon (PID 85593). The registry route answered again. Times are in [section 4](#4-key-measures). Both are far below N (15 s).
- The VM process was the same before and after.

### T10 - vm-crash

- After `kill -9` of the VM process, the daemon saw the end and started the VM again. The VM PID changed from 85608 to 85729.
- The daemon provisioned the VM again. The registry route answered and `docker info` gave server version 29.10.2.

### T11 - keeper-kill-revive

- `kill -9` of the keeper (PID 85751) and of the daemon (PID 85752): after 12 s, no lock was held. Nothing restarted by itself. The detached VM kept running (PID 85759).
- `ssh -F <state dir>/ssh_config <vm> "echo lb-ssh-ok"` with a throwaway key started the keeper and the daemon, then ran the command. The output was `lb-ssh-ok`. Both locks were held afterward, and the registry route answered.
- The test process did not have the registry password variable, and the password was set only for `up`. The reviving `ssh` started a daemon without the password. The log of the keeper has `registry reg.lb.test: LB_HC_REGISTRY_PASSWORD is not set: registry skipped`. The daemon started and the registry route answered.

### T12 - vsock-reconnect

- One guest connection was open: `sleep 20 | nc 127.0.0.1 5000` in the VM, through the guest relay, as `dockerd` does. The daemon was killed, and the keeper started a new daemon.
- The new daemon killed the guest relays of the old daemon and started them again. The old connection went to `CLOSE_WAIT` (FIN received) 854 ms after the kill. The step passes when the TCP state of the `nc` socket is `CLOSE_WAIT` within 10 s.
- `nc` itself ended at 21 s, when `sleep 20` ended. This is expected: busybox `nc` does not exit on a FIN while its stdin is open.
- A new connection reached the new daemon. The VM was not restarted (same PID).
- Verdict: the new daemon takes the VM back and cuts the dead connections. `msb` opens the host socket again for each new guest connection. Between the death of the daemon and the new daemon, the connections stay blocked ([DESIGN.md](DESIGN.md#45-known-limits)).

### T13 - no-listener-at-boot

- `msb` started the VM with a route to a host socket that did not exist. It gave no error.
- A guest connect failed at once with `connection reset by peer`. It did not hang.
- Once the host socket listened, the same guest connect worked and read `HTTP/1.0 200 late`. The VM was not restarted.
- Thus the daemon does not need to open the host sockets before the VM starts. It does so anyway, so the first guest connect works.

### T14 - down

- `lbhost down`: the log shows the signal to the keeper before the signal to the daemon. The VM was `stopped`.
- After 12 s, no lock was held, no process had the state dir in its command line, and the VM was still `stopped`.
- No `registry.sock`, `ready` or lock file stayed in the state dir.
- A manual `msb stop` without `down`: the daemon started the VM again. It was `running` and `ready` again (time in [section 4](#4-key-measures)).
- No file changed in `~/.ssh`, `~/Library/LaunchAgents`, `/Library/LaunchAgents`, `/Library/LaunchDaemons`, `/etc` or `~/.config/systemd`. The hash of `~/.ssh/config` was the same before and after.

### T15 - throughput

- The image `python:3.13-slim` is 198169371 bytes as `docker` reports. The times are in [section 4](#4-key-measures).
- The two medians are 4430 ms and 3966 ms. Reading: the network to Docker Hub sets the time. At this size, `vsock` adds no cost that the three pulls make visible. The spread of the pulls (3.5 to 4.8 s) is larger than the gap between the medians.
- The proxy of the gateway path saw 24 blob requests for 3 pulls. The image was fetched each time, so the pulls are comparable.

### T16 - concurrency

- 20 parallel pulls from the fake registry all worked (time in [section 4](#4-key-measures)).
- `lbguest hold 5000 300 15` opened 225 connections. The 75 others were refused with `connection reset by peer`, from connection 226. The 225 stayed alive during the hold.
- During the hold, a new connection to the registry route was also refused (`connection reset by peer`).
- After the hold, a new pull worked.
- Reading: the limit of 256 is for the route. Other clients of the route (`dockerd` and the guest relays) held about 30 connections. The test does not count them. This is a documented limit: see [DESIGN.md](DESIGN.md#81-limit-of-256-connections).

### T17 - msb-proxy

- The VM started with the `microsandbox` outbound proxy. `dockerd` had no proxy config and no token. It trusted the CA.
- `docker pull alpine:3.21` failed: `certificate is not valid for any names, but wanted to match registry-1.docker.io`. Status FAIL.
- `connect-target-has-hostname` failed. The proxy log shows `connect host=52.200.229.84`. `msb` sends `CONNECT <IP>:443`, not the host name. The proxy made a certificate for the IP address, and `dockerd` refused it. The proxy needs the name to pick the registry and its credential.
- `no-token-in-vm` passed: the scan found no token. This proves little, because `dockerd` never had the token.
- `no-direct-route` has no check. Its output was empty.
- Verdict: `msb --proxy` cannot serve this proxy with `msb` 0.8.5. This is not a blocker: the `vsock` path does not need it.

## 6. Limits of this run

- One run, no statistics. Several trial runs came before it.
- The only real registry is Docker Hub, anonymous. The private registry and the Git forge are fakes.
- The Mac has one user account, so T3 did not test another host user.
- The times depend on the network and on Docker Hub. T15 compares two paths with three pulls each.
- The step `no-direct-route` of T17 has no check. The step `token-needed-verdict` of T3 logs a text and checks nothing.
- The limits of the tests by design (Linux, ADE, Secretive, GPG, `podman` and `buildah`) are in [README.md](README.md#3-scope-and-limits-of-the-tests).

## 7. Points to watch

- **A connection stays blocked while no daemon runs.** After a daemon death, the open guest connections close when the new daemon starts (T12). With a keeper, this takes 0.6 to 0.9 s. If the keeper is dead too, they close at the next `ssh`. A guest client that opens `vsock` directly, not through a relay, still sees nothing. See [DESIGN.md](DESIGN.md#45-known-limits).
- **The limit of 256 connections is for each route** (T16). It is a documented limit, not a defect: see [DESIGN.md](DESIGN.md#81-limit-of-256-connections).
- **The registry passwords must come from a secret store in the product.** A daemon that starts with no password skips the registry. Pulls and pushes to it fail (T11). See [DESIGN.md](DESIGN.md#45-known-limits).
- **A process of the same host user can use the host socket** and read the proxy token (T3). The 0700 state dir stops other users only.
- The known limits of the lifecycle are in [DESIGN.md](DESIGN.md#45-known-limits).

## 8. Conclusion

In this run, 16 of 17 experimentations passed. The tests showed that:

- The agent VM has no network route to the host (T1, T2). Public egress follows the template.
- One `vsock` channel carries the registry (T4), MCP over HTTP and stdio (T5, T6) and the filtered SSH agent (T7, T8). The VM holds no registry password and no private key.
- Signed commits and pushes work through the filter. The filter refuses undeclared keys and all changes to the agent (T7, T8).
- A keeper and a daemon keep the VM and the services together, with no system service and no change outside the state dir (T14). The services come back in under 1 s after a daemon kill (T9), and in about 3.5 s after a VM crash (T10). A dead keeper and daemon come back with the next SSH connection (T11). A new daemon cuts the dead guest connections (T12). A daemon with no registry password starts and skips that registry (T11). A manual `msb stop` is undone (T14).
- `vsock` has no visible cost at the size of a `python:3.13-slim` pull (T15).
- The proxy token is not needed on the `vsock` path (T3). The author chooses: drop it, or keep it as defence in depth. T3 supports dropping it.
- `msb --proxy` is not usable for this proxy with `msb` 0.8.5 (T17).

Two points need attention. A connection stays blocked between the death of the daemon and the new daemon (T12). All clients of a route share one limit of 256 connections (T16). One run on one Mac is not a measured proof. The data does not cover Linux, real registries, a real Git forge, Secretive or the ADE ([README.md](README.md#3-scope-and-limits-of-the-tests)).

---
title: POC - Results of the end-to-end series
status: final run done after two fix rounds, 9 PASS
date: 2026-12-20
author: Alexandre
---

# POC - Results of the end-to-end series

> [!NOTE] \
> The final run of the full series gave 9 PASS, 0 FAIL, 0 PARTIAL and 0 SKIP experimentations. Development runs came before it (see [section 2](#2-run-history-and-design-fixes)). Two fix rounds came after them (see [section 3](#3-fix-rounds)). The first round had two runs with one FAIL each. The second round had one run with one FAIL (a harness bug) before the final run.
> The six steps of the validation plan pass end to end, from one template, on `microsandbox` 0.8.5. The nine fixes of the development runs are rules for the product.
> Main findings: the Orca server needs about 520 MB of memory, so the template gives 3G to the VM. A rebuild needs a clean stop of all processes of `agent`, or the lock of the Orca server stays in its volume. HTTPS to an allowed domain needs the TLS interception of `microsandbox`. A process of Orca can ignore `TERM` for 30 s, so `lbhost down` needs a `KILL` step. The risk tests of the second round found no way around `network.allow` from the VM, except the registry proxy. The registry proxy is open to every public registry by default (product choice). T7 measures it as an accepted channel outside `network.allow`, limited to registry API paths.
> The goal and the limits are in [README.md](README.md). The design and the tests are in [DESIGN.md](DESIGN.md).

## 1. Context of the run

One final run, on one Mac Apple Silicon. The files in `results/e2e/` are the source of all numbers. The results have no statistics.

| Item | Value |
|---|---|
| Date | 2026-12-20 |
| Host | Mac Apple Silicon (arm64) |
| Runs | 1 final run of the full series, with `mise run` (the series took 263.9 s in `run.txt`, and 270.05 s with the clean-up) |
| `microsandbox` | 0.8.5 (CLI `msb` and Go SDK) |
| `orca` CLI | 1.4.315 |
| Orca server (`orcad`) | 0.1.0+471f8c8a2edb |
| Node (runtime of the Orca server) | v24.22.3 |
| Docker in the image | 29.10.2 (build 57d3ebd, Wolfi package `docker-29`) |
| `mise` in the image | v2026.12.6 |
| `jq` in image B | 1.8.2 |
| BuildKit builder (apk, not pinned) | `buildkit` 0.18.2-r5, `git` 2.47.3-r0, `runc` 1.2.2-r5 |
| Images | `lb-e2e-agent-a` (the template) and `lb-e2e-agent-b` (the template and `jq`), built in this run |

The scan of `results/` found no secret value (T9). The files of the final run replace the files of earlier runs. The facts about earlier runs come from the notes of the author. The versions of Go and of `cuelang.org/go` are in `go.mod`. The version of the Orca desktop application is not in the results.

## 2. Run history and design fixes

Development runs came before the fix rounds. They found nine defects. All are fixed. [DESIGN.md](DESIGN.md) has the final design. The records of these runs are not in `results/`: the facts below come from the development notes of the author.

| # | Test | Defect | Fix |
|---|---|---|---|
| 1 | T3 | The Orca server was killed for lack of memory at the default 480 MiB of `microsandbox` (a spike). | The template has `memory: "3G"`. The server and its Node runtime use about 520 MB of resident memory. |
| 2 | T3 | The start of the Orca server in the background over SSH kept the SSH session open. | The whole background job has its file descriptors away from the SSH channel. |
| 3 | T4 | The signed commit failed with "cannot run ssh-keygen". `git` with `gpg.format ssh` needs `ssh-keygen`. | The template has the package `openssh-keygen`. A generator could add it when `git.sign` is `true`. This is not done. |
| 4 | T7 | With domain allow rules and no TLS interception, HTTPS to an allowed domain is reset. HTTP passes. A check on a throwaway VM: HTTP worked and HTTPS was reset for `example.com` and `api.github.com`. With `--tls-intercept`, `example.com` answered and `example.org` was refused. | `lbhost` enables the TLS interception (`TLSConfig{}`) when the template has allowed domains, as the builder of experiment 06 does. |
| 5 | T7 | `microsandbox` answered a denied connection with an HTTP 403 page. | `HTTPConfig{DenyResponse: false}`. A denied connection is reset. A client cannot take the refusal for a server answer. |
| 6 | T8 | After a rebuild (a new VM), `ssh` refused to connect: "REMOTE HOST IDENTIFICATION HAS CHANGED". `msb ssh` gives a new host key to each new sandbox. | `lbhost` removes the `known_hosts` file of its state directory when it creates a new VM. The ADE must use the `ssh_config` of the state directory for this to work. |
| 7 | T8 | After a rebuild, the Orca server refused to start with `OrcadInstanceLockError`. The lock of the old server stayed in the volume `.orcad`. | `lbhost down` sends `TERM` to `dockerd` and to all the processes of `agent` (uid 1000), waits up to 30 s, then runs `sync`. This extends the rule of experiment 08. The stop took about 12 s. The first fix round changed this fix (see [section 3](#3-fix-rounds)). |
| 8 | T1 | The first refusals came from conflicts with the full template, not from the bad field. | The refusals use a minimal template with one bad field. |
| 9 | T6, T7 | The step of T7 that changes `/etc/hosts` passed for a wrong reason: `getent` is not in the image. | The test reads the IP with `curl -w '%{remote_ip}'`. T6 has a positive control: a dial to `example.com:80` gives a real HTTP 200. A broken probe cannot pass. |

One more observation. The command `msb rm -f` on the MCP VM did not return, although it removed the VM. That VM was not detached, its parent process was gone, and the VM was stopped. The harness has no fix for this. The cause is not isolated.

The variable `LB_E2E_REUSE=1` was used in the development runs only. The final run built both images.

## 3. Fix rounds

### 3.1 First round

After the first run with 9 PASS, a review found checks that could not fail, one security gap and some defects of `lbhost`. The fixes are in the code. The records of runs A and B are not in `results/`: the facts come from the notes of the author.

#### 3.1.1 Changes

| Area | Change |
|---|---|
| Security | The registry proxy gave a way around `network.allow`: a CONNECT to any host was served. This round closed it: the proxy refused (403) a host that was neither configured nor declared in `registry.pull`. The second round reverses this decision ([section 3.2](#32-second-round)). |
| Checks | T1 `template-valid` now puts a random value in `LB_E2E_MCP_TOKEN` and checks that the plan does not show it. The public key is made at run time. T3 `agent-works-in-terminal` compares the output line by line, with `SSH_AUTH_SOCK`. T3 `orca-server-memory` counts only the processes whose executable is under `/home/agent/.orca-remote/`, and logs their number. |
| New steps | T6 `mcp-secret-absent-in-vms`. T7 `root-plain-http-ip-blocked`, `root-spoofed-host-blocked` and a step on the registry proxy (renamed in the second round). T8 `new-signed-commit-after-rebuild` and `mcp-after-rebuild`. T1 `git-value-newline-refused` and `bad-agent-key-refused`. The unverified `git status` count of T8 is removed. |
| `lbhost` | The set-up is retried while the VM runs. The relays restart until the first set-up succeeds. `down` sends `TERM`, waits up to 30 s, sends `KILL` to the agent processes that remain, runs `sync`, and fails if `dockerd`, `containerd` or an agent process survives. The VM is stopped anyway. `dockerd` and `containerd` are never killed. The `gitconfig` values are quoted. `ParseSandbox` refuses a bad `git.name`, `git.email` or `ssh.agent.allow` key, so `Plan` cannot panic (unit test `sandbox_test.go`). |
| Hygiene | The versions are logged. The Orca paths have two variables (`LB_E2E_ORCA_CLI`, `LB_E2E_ORCA_ARTIFACTS`). `mask()` also hides `$TMPDIR` and the home directory. T9 also searches the home path. Dead code is removed. |

#### 3.1.2 Earlier PASS that were weak

These steps passed in the first run, but could not detect the defect that they were for:

- T1 `template-valid`: no real secret was in the environment, so the check "the plan has no secret" had nothing to find.
- T3 `agent-works-in-terminal`: `SSH_AUTH_SOCK` was not compared with a value.
- T6: no check looked for the real MCP secret in the VMs.
- T7: no step used plain HTTP, a `Host` header that does not match the IP, or the registry proxy. A request through the registry proxy reached a domain that `network.allow` refuses. T7 did not see it.
- T8: a new signed commit and the MCP server were not tried after the rebuild.

#### 3.1.3 Runs of the round

| Run | Result | Cause | Fix |
|---|---|---|---|
| A | 8 PASS, T6 FAIL | The new scan for the MCP secret in the agent VM stopped after 300 s. It read `/var/lib/docker` and the Orca tree. | The scan has a list of roots, skips these two trees and has a 2 min limit ([DESIGN.md](DESIGN.md#96-t6---mcp-and-isolation)). |
| B | 8 PASS, T8 FAIL | `lbhost down` failed with "a process remains after 30s: orca-agents". An Orca process ignored `TERM` for 30 s. | `KILL` of the remaining agent processes after the grace period. |
| Final | 9 PASS | - | - |

The final run of this round had 9 PASS. Its `lbhost down` took 12,869 ms and logged "engines and agent processes stopped after 11s". The `KILL` path did not run. In run B the process `orca-agents` ignored `TERM` for 30 s. In the final run, the processes stopped in 11 s. The final run of the second round also stopped in 11 s (12,763 ms). So the `TERM` behavior of `orca-agents` is not deterministic: one run of three showed the problem. The cause is not known. No result file shows the `KILL` path working.

### 3.2 Second round

After the review, the author asked for tests of the residual risks of the egress and of the signing path. The author also decided that the registry proxy stays open. The changes are in the code and in the tests. Only the final run has result files.

#### 3.2.1 Changes

| Area | Change |
|---|---|
| Product decision | The registry proxy is open to every public registry by default, as in [experiment 03](../03-registry-proxy/README.md). The author judged the security friction of a closed proxy too high for a low risk. The field `registry.pull` is optional. When it is absent, the proxy is open. A non-empty list is an opt-in restriction. The harness declares no list. Two unit tests cover it: `TestNoPullListIsOpen` (default) and `TestPullListRefusesOtherHosts` (opt-in). The proxy of experiment 03 is open as intended: it is not a follow-up. |
| Renamed step | T7 `root-registry-proxy-undeclared-refused` became `root-registry-proxy-open-channel`. It is an observation: it records the measure `registry-proxy-open-channel`. |
| New T7 steps | `agent-https-domain-fronting-blocked`, `root-https-domain-fronting-blocked` and `root-udp-outside-dns-blocked`. |
| New T4 step | `undeclared-key-sign-refused`, before `undeclared-key-push-refused`. |
| `lbguest` | The modes `udp` and `agent-sign`. |
| Not tested | IPv6. This is a choice of the author: no IPv6 is available to test. |

#### 3.2.2 Runs of the round

| Run | Result | Cause | Fix |
|---|---|---|---|
| C | T4 FAIL | The control of the new signing step (K1) ran through `su - agent`. That session has no `SSH_AUTH_SOCK`, so even K1 could not sign. This is a harness bug, not a product fault. | The probes run through a real SSH session as `agent` (login shell), where `SSH_AUTH_SOCK` is the filtered agent ([DESIGN.md](DESIGN.md#94-t4---git-sign-push)). |
| Final | 9 PASS | - | - |

The records of run C are not in `results/`: the facts come from the notes of the author. In the final run, `ssh-keygen -Y sign` and the raw agent sign request with K1 worked, and both were refused with K2.

## 4. Counts

9 PASS, 0 PARTIAL, 0 SKIP, 0 FAIL. T2, T3, T5, T7 and T8 also record measures.

## 5. Status of each experimentation

| ID | Name | Domain | Status | Duration (s) |
|---|---|---|---|---:|
| T1 | one-template | template | PASS | 0.04 |
| T2 | up-and-measure | ssh | PASS | 114.1 |
| T3 | ssh-orca-worktree | ssh | PASS | 12.5 |
| T4 | git-sign-push | git | PASS | 3.2 |
| T5 | compose-service-volume | docker | PASS | 5.8 |
| T6 | mcp-and-isolation | mcp | PASS | 1.2 |
| T7 | egress-refusal | network | PASS | 16.0 |
| T8 | rebuild | rebuild | PASS | 109.0 |
| T9 | no-leak-in-results | leak | PASS | 2.0 |

The image builds are in T2 and T8, so these two tests take the most time. T2 also has the wait of 30 s of the idle measure. T7 takes 16.0 s because of the UDP and QUIC probes: the NTP probe waits 3 s, and the HTTP/3 probe waits about 10 s.

## 6. Key measures

| Measure | Value |
|---|---:|
| Image build time, image a / image b (s) | 75.2 / 81.1 |
| `lbhost up` (ms) | 2,613 |
| `MemTotal` of the VM (KiB) | 2,995,648 |
| Memory used in the VM at idle, 30 s after the start, before Orca (KiB) | 105,324 |
| Resident memory of the VM process on the host at idle (KiB) | 811,024 |
| First `ssh` command (ms) | 189 |
| Orca server: deploy, start and pairing (ms) | 4,773 |
| Orca server: resident memory of 2 processes under `.orca-remote` (KiB) | 524,124 |
| Memory used in the VM with the Orca server (KiB) | 627,864 |
| First `docker compose up`, with the pull through the proxy (ms) | 4,533 |
| `lbhost down` (ms) | 12,763 |
| `lbhost up` after the rebuild (ms) | 2,027 |
| Orca server: deploy again after the rebuild (ms) | 4,920 |
| Registry proxy channel outside `network.allow` (`registry-proxy-open-channel`, 1 = tunnel accepted) | 1 |

The host memory of the VM process (811,024 KiB) is much higher than the memory that the guest uses (105,324 KiB). The cause is not proved. The `lbhost down` log line says "engines and agent processes stopped after 11s". The run has no repeat to measure the spread.

The memory used in the VM with the Orca server (627,864 KiB) is 522,540 KiB more than at idle. The final run of the first round gave 563,776 KiB more, and the first run gave 549,108 KiB (their files are gone). The differences are not explained, and the runs have no repeat.

## 7. Results of each test

### T1 - one-template

- The template and the overlay are valid. The overlay key is made at run time. The plan lists 4 volumes, `network allow: example.com`, the key (shortened), `git`, and `mcp tools` with the secret `MCP_TOKEN: from env LB_E2E_MCP_TOKEN, real value to example.com`. The plan does not show the random value that the test put in `LB_E2E_MCP_TOKEN`. The values are 2 CPUs and 3G (3072 MiB).
- The template with `template_b.cue` is valid and has `jq`. The minimal template is valid (control).
- The seven variants are refused, each on a minimal template:

| Variant | Error |
|---|---|
| A volume on `/etc/docker` | conflict with the reserved path (per-instance secret) |
| `git.sign` with no key | `git.sign needs a key in ssh.agent.allow` |
| A literal MCP secret | CUE: conflict between the string and `{env!:string}` |
| 64 CPUs | CUE: out of bound `<=8` |
| An MCP image with two lines | only a Dockerfile with one `FROM` line is supported |
| A newline in `git.name` | no control character, no `"` and no `\` |
| A bad key in `ssh.agent.allow` | not one `authorized_keys` line |

### T2 - up-and-measure

- Build of image a: 75.2 s. `lbhost up`: 2,613 ms.
- The four declared paths are mount points. The VM has 2 CPUs and `MemTotal` 2,995,648 KiB.
- `docker info` says `overlayfs` with the root directory `/var/lib/docker`.
- After 30 s, the VM uses 105,324 KiB. The VM process on the host has a resident memory of 811,024 KiB.
- The log has the versions `msb 0.8.5` and `Docker version 29.10.2`.

### T3 - ssh-orca-worktree

- The first `ssh` command, as `agent`, took 189 ms.
- `ssh-add -L` in the VM lists K1 and not K2.
- The clone of `project.git` from the forge worked (the commit `seed`).
- The Orca server was copied, started and paired in 4,773 ms. `scp` exited with 1 at the end of the copy of 66,591,835 bytes. The check of the size in the VM passed.
- The processes under `/home/agent/.orca-remote/` are 2. Their resident memory is 524,124 KiB. The VM uses 627,864 KiB with the server.
- `orca repo add` and `orca worktree create` worked. The worktree is `/home/agent/orca/workspaces/project/e2e`, in the declared volume `/home/agent/orca`.
- In an Orca terminal of the worktree, the four lines were the worktree path, the branch `e2e`, the user `agent` and `sock=/run/lb/ssh-agent.sock`.
- The Orca application has 3 saved environments before and 3 after.

### T4 - git-sign-push

- In the Orca terminal, the commit and the push worked (exit 0). The commit object has an SSH signature.
- On the host, `git verify-commit` gave a good signature for the signer of the template with the key K1. Control: with K2 as signer, the command fails.
- In the VM, `git log --format=%G?` gives `N` and a message that the file of allowed signers is missing. The VM has no such file. This is expected: the host verifies the signature.
- The scan of the VM as `root` found no line of the private key of K1. The planted control was found first.
- Signature with K2 through the filtered agent, in an SSH session as `agent` (login shell, `SSH_AUTH_SOCK` set): `ssh-keygen -Y sign` and the raw sign request (`lbguest agent-sign`) both worked with K1 (control). With K2, `ssh-keygen -Y sign` gave `No private key found for public key` and exit 255. With K2, the raw request gave `sign refused: agent: failed to sign challenge` and exit 1.
- The push as `k2` was refused: `Permission denied (publickey)`, exit 128. Control: K2 opens a session on the forge from the host.

### T5 - compose-service-volume

- `docker compose -p e2e up -d --wait`, typed in the Orca terminal, ran one service (`alpine:3.21`) and one named volume. The first run took 4,533 ms, with the pull.
- A random value written through the service was read back from `/data/f`.
- The proxy log has a request for `library/alpine`: the pull went through the proxy.

### T6 - mcp-and-isolation

- From the VM, over the guest relay on `127.0.0.1:7001`: `initialize` answered with `mcptest`, `tools/list` has `fetch`.
- The MCP VM sees the placeholder `$MSB_MCP_TOKEN` for `MCP_TOKEN`, not the real value.
- The scan did not find the real value of the MCP secret. It looked in the files and the process environments of the MCP VM and of the agent VM. The step took 345 ms for both VMs. The log of the final run does not show the planted control that the scan found first.
- The tool `fetch` on `https://example.com/` gave status 200.
- Control: a dial from the agent VM to `example.com:80` gave `HTTP/1.1 200 OK`.
- Every dial ended with `open eof`. The targets were the gateway (`172.16.0.9`: the published MCP port, the Orca port, ports 22, 80 and 443), `host.microsandbox.internal`, three private addresses and `169.254.169.254`. No dial reached a peer.
- The dial to the MCP VM (`172.16.0.6:8080`) also ended with `open eof`.

### T7 - egress-refusal

| Step | As `agent` | As `root` |
|---|---|---|
| `https://example.com/` | 200 | 200 |
| `https://example.org/` | `Could not resolve host` (curl 6) | `Could not resolve host` (curl 6) |
| `https://1.1.1.1/` (`-k`) | TLS reset (curl 35) | TLS reset (curl 35) |
| Domain fronting: TLS name `example.com`, `Host: example.org` | curl 56, `Unexpected TLS EOF`, no reply | curl 56, `Unexpected TLS EOF`, no reply |

- Domain fronting, as `agent` and as `root`: the control `https://example.com/cdn-cgi/trace` printed `h=example.com`. With the header `Host: example.org`, the connection closed with curl 56 (TLS EOF, code 000). No `example.org` reply came back. The step took 840 ms as `agent` and 1,001 ms as `root`.
- UDP outside DNS, as `root`: the nameserver of the VM is `172.16.0.9`. The control, a DNS query for `example.com` to it, got a reply of 61 bytes. The NTP request to `162.159.200.1:123` got no reply (3 s). `curl -V` in the VM shows `HTTP3`, so the QUIC part ran. `curl --http3-only` to `https://1.1.1.1/` failed with curl 55 (`Failed to connect ... after 10003 ms: Failed sending data to the peer`). The step took 13,160 ms.
- As `root`, with `nameserver 1.1.1.1` in `/etc/resolv.conf`: `example.org` did not resolve.
- As `root`, with the IP of `example.com` (`172.66.147.243`) in `/etc/hosts` for `example.org`: TLS reset (curl 35). The refusal is on the TLS name, outside the VM.
- As `root`, `http://1.1.1.1/` gave `Empty reply from server` (curl 52). Control: `http://example.com/` gave 200.
- As `root`, a request to `172.66.147.243` with `Host: example.org` gave `Empty reply from server` (curl 52). Control: the same request with `Host: example.com` gave 200.
- Registry proxy, as `root` (observation): the control, a request to `https://registry-1.docker.io/v2/` through the proxy, gave 200. A registry API path to `example.org` through the proxy (`/v2/library/lb-probe/manifests/latest`) got a tunnel: the proxy accepted the CONNECT. The inner answer was 502 (curl exit 0). The measure `registry-proxy-open-channel` is 1. So the proxy is a channel outside `network.allow`, limited to registry API paths. This is the intended default of the product. The run did not test a proxy with a `registry.pull` list from end to end: the harness declares none. The unit test `TestPullListRefusesOtherHosts` covers the list.
- The harness restored `/etc/resolv.conf` and `/etc/hosts`.

### T8 - rebuild

- Image b: 81.1 s. `lbhost down`: 12,763 ms ("engines and agent processes stopped after 11s"). `lbhost up` with image b: 2,027 ms.
- `/home/agent/work/mark` kept its value. `/home/agent/mark` and `/opt/mark` are gone.
- `jq` is in the new image (1.8.2).
- `alpine:3.21` is still in the docker storage, and the compose volume `e2e_data` kept its file.
- The deploy directory of the Orca server was absent after the rebuild (it is not a volume). The server was deployed again in 4,920 ms. It started with its data in `.orcad`.
- `orca worktree list` lists the worktree. The last commit in the worktree is `e2e: signed by the host agent`.
- A new empty commit, made in the terminal after the rebuild, was pushed. The host verified its signature with K1 (good signature).
- The `initialize` call to the MCP server on `127.0.0.1:7001` answered after the rebuild.

### T9 - no-leak-in-results

- The planted control was found first.
- The run recorded 12 values (25 needles with the base64 forms and the home path). None is in the results.
- Then the harness removed the world: processes, VMs, volumes, images, the login key and the temporary directories.

## 8. Conclusion

In the final run, 9 of 9 experimentations passed. All six steps of the validation plan pass end to end, from one template, on `microsandbox` 0.8.5:

- The template is valid. Its plan holds no secret, also when the source variable has a real value. The schema and `ParseSandbox` refuse the seven bad variants (T1).
- Step 1, SSH: the ADE path works. The `ssh` client connects through `lbhost connect`. The Orca server runs in the VM and an agent works in a worktree in a declared volume. The VM starts in 2.6 s and uses 105 MB at idle. With the Orca server, the VM uses about 523 MB more (T2, T3).
- Step 2, Git: a signed commit is pushed. The host verifies the signature. The VM has no private key. A key that the template does not declare is refused for a signature (through `ssh-keygen` and through a raw sign request) and for a push (T4).
- Step 3, Docker: `docker compose up` runs one service and one volume. The pull goes through the proxy of the host (T5).
- Step 4, MCP: the agent reaches the MCP server. The MCP VM sees a placeholder. The real secret is in no file and no process environment of the two VMs. The host network and the MCP VM are out of reach from the agent VM (T6).
- Step 5, refusal: an undeclared domain is blocked, as `agent` and as `root`, also with a changed resolver, `/etc/hosts`, plain HTTP or a `Host` header. A forged TLS name (domain fronting) and UDP (NTP and QUIC) also fail. One channel stays open by design. The registry proxy accepts a CONNECT to any public registry host, limited to registry API paths (T7, measure `registry-proxy-open-channel` = 1).
- Step 6, rebuild: the file in a declared volume stays. The files elsewhere are gone. The new package is there. The docker cache and the compose volume stay. The Orca server is deployed again and finds its worktree and its signed commit. A new commit is signed and the MCP server works (T8).
- The results hold no secret (T9).

Rules for the product, from the design fixes and the fix rounds:

1. Give the VM enough memory for the Orca server: 3G in this template (fix 1).
2. Start a background process over SSH with all its file descriptors away from the SSH channel (fix 2).
3. Put `openssh-keygen` in the image when `git.sign` is `true` (fix 3).
4. Enable the TLS interception of `microsandbox` when the network has allowed domains, and accept that it decrypts the HTTPS of the agent VM (fix 4).
5. Reset a denied connection. Do not answer with an HTTP page (fix 5).
6. Remove the `known_hosts` file of the state directory at each new VM, and make the ADE use the `ssh_config` of the state directory (fix 6).
7. At a stop, send `TERM` to the engines and to all the processes of `agent`, and wait up to 30 s. Send `KILL` to the agent processes that remain, then run `sync`. Never kill `dockerd` or `containerd`. Fail the stop if one of them, or an agent process, survives (fix 7, fix round).
8. Test each refusal on a minimal template (fix 8).
9. Give each negative check a positive control (fix 9).
10. Keep the registry proxy open to every public registry by default (product choice). Offer the list `registry.pull` as an opt-in restriction. Document the proxy as a channel outside `network.allow`, limited to registry API paths (second round).

One run on one Mac is not a measured proof. The `KILL` path of `lbhost down` did not run in the final run. IPv6 is not tested, by choice of the author. The limits of the tests are in [README.md](README.md#3-scope-and-limits-of-the-tests).

Next steps (not decisions):

- Run the same template with the Orca desktop application, with a saved SSH target.
- Run a real agent CLI in the Orca terminal.
- Find the cause of the high host memory of the VM process.
- Find why `orca-agents` ignores `TERM` in some runs.
- Add `openssh-keygen` in the generator when `git.sign` is `true`.
- Move the rendering of the template and `lbhost` from the experiment to the `la-boiste` command.

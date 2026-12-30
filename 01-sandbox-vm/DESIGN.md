# POC - Design of the comparison of microsandbox and smolvm

This document explains what the experimentations test and how they work. It gives the compared tools and the themes, the architecture, the criteria, the SDK gaps, the scenarios and the protocol of each test. It has no results: they are in [RESULT.md](RESULT.md). The goal and the limits of the tests are in [README.md](README.md). The terms are in the [glossary](README.md#appendix-a-glossary).

## 1. Compared tools and themes

The context and the goal of the experimentation are in [README.md](README.md#1-context-and-goal).

The tests answer seven questions. Each theme has one question:
- Memory: can the sandbox set a limit without reserving RAM, grow when running, and give memory back to the host?
- Performance: what is the cost to create and start a micro-VM, and how many micro-VMs can run at the same time?
- Storage: can a new micro-VM reuse a volume after destroy and rebuild?
- Network: can the host control outgoing traffic, isolate sandboxes, and allow only declared communication?
- Lifecycle: do stop, start, destroy and rebuild work reliably?
- Integration: do SSH, keys and signed commits work without exposure of the private keys of the host?
- Guest: do Docker and Compose work?

Memory has three separate values:
- The memory declared to the micro-VM.
- The memory the guest uses.
- The RSS of the virtualization process on the host.

The two tools are:

| Tool | How the Go program drives it |
|---|---|
| [`microsandbox`](https://github.com/superradcompany/microsandbox) | The Go SDK embeds the runtime. No server is needed. |
| [`smolvm`](https://github.com/smol-machines/smolvm) | The Go SDK `smolvm-go` uses a local server, `smolvm serve` (HTTP, `127.0.0.1:8080` by default). The server must run during the tests. |

Each tool has the same `lab` package API, so the tests have the same steps for both tools. The CLI of each tool is used only for what its SDK does not expose (see [section 5](#5-sdk-gaps)).

## 2. Test architecture

The Go program controls the micro-VM through the SDK Go. Mark each use of the CLI with `// SDK gap:` in the code. Measure memory on the host with `internal/hostmem` (RSS, read with `ps`) and in the guest (`/proc/meminfo`).

```mermaid
flowchart LR
    subgraph Mac["Mac (host)"]
        PRG["Go program<br/>microsandbox/ or smolvm/<br/>experiment SDK and lab"]
        VMP["micro-VM process<br/>(RSS measured)"]
        GW["gateway<br/>DNS filter and HTTP/HTTPS proxy"]
        NET["Internet"]
        PORT["published ports<br/>(SSH, MCP)"]
        AGT["host SSH agent<br/>(T25)"]
    end
    subgraph VM["Linux micro-VM aarch64 (guest)"]
        G["guest: Alpine"]
        SSHD["sshd (T22)"]
        MCP["MCP (T12)"]
    end
    PRG -->|"SDK Go API"| VMP
    VMP --> G
    G -->|"default route"| GW
    GW -->|"allowed: declared destinations"| NET
    GW -. "denied: DNS, proxy, reset" .-> G
    PORT -->|"published port"| SSHD
    PORT -->|"published port"| MCP
    AGT -->|"vsock (T25)"| G
```

Only the traffic that the policy declares crosses the gateway. The published ports are the only path from the Mac to the guest. The SSH agent uses vsock.

## 3. Code layout

Each tool has one Go program. The programs use the experiment SDK in [../00-experimentations-sdk/](../00-experimentations-sdk/README.md). The SDK runs the experimentations, writes the logs and the results, and checks the requirements. The directory names of each tool are the values of the `--domain` flag.

```text
01-sandbox-vm/
├── microsandbox/        msb program, microsandbox Go SDK
│   ├── main.go          starts the program
│   ├── lab/             shared helpers
│   ├── memory/          T1 to T7, one file for each experimentation
│   ├── network/         T8 to T13
│   ├── lifecycle/       T14 to T21
│   ├── integration/     T22 to T26
│   ├── scenario/        T27
├── smolvm/              smolvm program, smolvm-go SDK (same layout)
├── results/             run results, one folder for each tool
├── internal/hostmem/    host RSS, read with ps
├── internal/memtouch/   guest program that allocates heap and stack memory
├── DESIGN.md            this file
├── README.md            context, limits and rerun
└── RESULT.md            results of the reference run
```

## 4. Comparison criteria

Select the solution that gives the most reliable sandbox manager with the least added complexity. Base the choice on observed results, not on announced features.

| Criterion | Weight |
|---|---:|
| Network isolation and security | 25 % |
| Memory management | 20 % |
| Lifecycle | 15 % |
| Volume persistence | 10 % |
| Start performance | 10 % |
| SSH and Git integration | 10 % |
| Docker and guest environment | 5 % |
| API ergonomics | 5 % |
| Total | 100 % |

Network isolation and isolation between sandboxes are mandatory. A solution that fails them cannot be selected without an architecture correction.

Status rules. The SDK defines PASS, PARTIAL, FAIL and SKIP: see the [SDK README](../00-experimentations-sdk/README.md#statuses). This experimentation adds these rules:
- FAIL and N/A separate "not supported natively" from "impossible with the proposed architecture". A function that the tool does not support natively is FAIL (T10 for both tools).
- PARTIAL means limits or adaptations apply. It does not always mean a defect of the tool.
- N/A means not applicable.

## 5. SDK gaps

The code marks each gap with `// SDK gap:`. The tables list these gaps, and the workaround that the code applies to each one. The tests adapt to the gaps in this way. For the effect on the statuses, see [RESULT.md](RESULT.md#4-reasons-for-partial-fail-and-skip).

microsandbox:

| Gap | Test | Workaround |
|---|---|---|
| The Go SDK cannot list the image cache. | T17 | The program runs the `msb image ls` CLI command. |
| The Go SDK does not expose the PID of the VM process. | T20 | The program finds the process with `ps`, by the unique micro-VM name. |

smolvm:

| Gap | Test | Workaround |
|---|---|---|
| `--mem` is the only memory setting, and it is the ceiling. | T2 | `Options.MaxMemoryMiB` returns `ErrUnsupported`. |
| The SDK resizes disks only, not memory. | T2 | The program runs the `smolvm machine resize --mem` CLI command. |
| The hot memory resize works only in steps of 2 GiB. | T2 | The program grows the memory in steps of 2 GiB. |
| The SDK has no vsock route. | T25 | `Options.Vsock` returns `ErrUnsupported`. The program uses the CLI option `--ssh-agent`. |
| The SDK has no SSH agent option. | T25 | The program runs `smolvm machine create --ssh-agent`, then `machine start`. |
| Mounts take host directories only. Named volumes need the CLI, and Linux only. Named volumes are not supported on macOS. | T14 to T16, T19, T21, T27 | Named volumes return `ErrUnsupported`. Some tests create the whole micro-VM with the CLI. |
| The SDK has no volume API. A volume exists after its first use. | T14 to T16, T21 | `CreateVolume` and `RemoveVolume` return `ErrUnsupported`. Presence is checked by mounting the volume again. |
| The egress allow-list takes CIDR blocks only, not domain names. | T8 | A domain name returns `ErrUnsupported`. |
| Sandbox rules are not in the SDK. A machine joins a named network only at creation. | T10 | No workaround. The test records FAIL (not supported natively). |
| A micro-VM created with the API cannot reach a listener on the Mac. A micro-VM created with the CLI can. | T12 | No workaround. The test records FAIL. |
| The SDK has no environment at creation. | All | The program sends `Env` with each `Exec`. |
| The SDK does not print the host data directory of a machine. | T13 | The program runs the `smolvm machine data-dir` CLI command. |
| The SDK exec has no user option. | T11, T12 | The root tests run as the default guest user. |
| The command line of the VM process has no machine name. | T3 to T6, T19, T20 | The PID comes from the server (`MachineInfo.PID`). |
| The SDK has no suspend and resume. | T18 | Not tested. The test records stop and start only. |
| The SDK stop is graceful. | T19 | The program runs a hard stop with the CLI `--force` option. |
| The SDK has no SSH readiness call. | T17 | The program polls the published port. |
| The SDK has no key helper. | T27 | The program runs the host `ssh-keygen` command. |
| The SDK does not list machines created with the CLI. | T21, T27 | The program uses CLI commands for these machines. |

## 6. Scenarios

| ID | Domain (`--domain`) | Test | Priority | Expected result |
|---|---|---|---|---|
| T1 | memory | Memory limit at rest | Critical | The limit does not reserve proportional RAM on the host. |
| T2 | memory | Hot grow from 3 GB to 8 GB | High | The guest sees 8 GB without a restart. Record the limits. |
| T3 | memory | Real consumption | Critical | The host RSS follows the real memory use of the guest. |
| T4 | memory | Memory release | Critical | The guest gives the freed memory back to the host. |
| T5 | memory | Load of 10 x 300 MiB, 8 vCPU / 16 GB | High | No crash, the RSS is consistent, and the memory returns after the load. |
| T6 | memory | Micro-VM density | Critical | 2, 4 then 8 micro-VMs run at the same time, with no abnormal memory leak. |
| T7 | memory | CPU limit | Medium | The micro-VM respects the configured number of vCPU. |
| T8 | network | Outgoing network filter | Critical | Only declared destinations are reachable (HTTP, HTTPS, DNS, TCP, UDP, IPv4/IPv6), and the host enforces the filter, not only the DNS. |
| T9 | network | Network isolation between sandboxes | Critical | Two micro-VMs do not communicate by default. |
| T10 | network | Communication between sandboxes | Critical | An explicit rule allows it. The block returns when you remove the rule. |
| T11 | network | Bypass as root | Critical | Routes, `/etc/hosts` and `resolv.conf` do not give access to a forbidden destination. |
| T12 | network | MCP access | High | The MCP is reachable and all other destinations stay blocked. |
| T13 | network | Isolation between micro-VMs | Critical | No access to the files, processes, disks or resources of another micro-VM. |
| T14 | lifecycle | Named volume | High | The volume data survives the destroy of the micro-VM. |
| T15 | lifecycle | Rebuild | High | After destroy and recreate, files outside the volume are lost and the volume is intact. |
| T16 | lifecycle | Volume lifecycle | Medium | Detach, reattach, read-only and remove work independently of the micro-VM. |
| T17 | lifecycle | Start (10 cold, 30 warm) | High | The guest and SSH work in a few hundred ms with the image in the cache. |
| T18 | lifecycle | Stop then start | High | A file outside the volume survives. Record what happens to the started process. |
| T19 | lifecycle | Guest crash | High | The tool detects the crash, and the micro-VM can be recovered or destroyed. |
| T20 | lifecycle | Virtualization process crash | High | Cleanup is possible, and the micro-VM is rebuilt with its volume. |
| T21 | lifecycle | Resource cleanup | High | Destroy removes processes, sockets, ports and temporary files. The volumes stay. |
| T22 | integration | SSH from the Mac | High | Port 22 is open on the Mac. Key login and the `-L` tunnel work. Check the external exposure. |
| T23 | integration | No private key in the guest | High | The guest contains only the keys created in the guest. |
| T24 | integration | Signed Git commit | Medium | A guest key signs the commit, the host verifies it, and the push goes to a mounted bare repository. |
| T25 | integration | Host SSH agent | Medium | The guest can sign without a key copy. Record who can use the socket. |
| T26 | integration | Docker in the micro-VM | Medium | `dockerd`, a container and `docker compose` work (volumes and networks included). Record the ARM64 limits. |
| T27 | scenario | Full rebuild of a workspace | Critical | Persistent data stays, temporary data is lost, and SSH works again. |

## 7. Test protocols

Measure the reference at rest after stabilization.

### 7.1 Memory and resources

#### T1 - Memory limit

1. Start a micro-VM with a 2 GB limit.
2. Measure RSS, VSZ and guest memory at start.
3. Measure them again after 30 seconds.
4. Measure them again after 2 minutes.
5. Repeat steps 1 to 4 with an 8 GB limit, then a 16 GB limit.
6. Compare the results at rest.

#### T2 - Hot grow

1. Start a micro-VM with 3 GB.
2. Check the memory that the guest sees.
3. Change the limit to 8 GB.
4. Check the new memory without a restart.
5. Check that the existing processes still work.

#### T3 / T4 - Allocation and release

```mermaid
stateDiagram-v2
    [*] --> Rest
    Rest : 8 GB micro-VM at rest
    Rest --> Allocated : allocate and touch memory (measure host RSS at each level)
    Allocated : 512 MiB, 2 GiB and 6 GiB allocated and touched
    Allocated --> Freed : free the memory
    Freed : Memory freed in the guest
    Freed --> Measure5 : after 5 s
    Measure5 : Host RSS measured at 5 s
    Measure5 --> Measure15 : after 15 s
    Measure15 : Host RSS measured at 15 s
    Measure15 --> Measure60 : after 60 s
    Measure60 : Host RSS measured at 60 s
    Measure60 --> [*]
```

1. Start a micro-VM with 8 GB.
2. Allocate and touch 512 MiB of memory.
3. Measure the host RSS.
4. Allocate and touch 2 GiB of memory.
5. Measure the host RSS.
6. Allocate and touch 6 GiB of memory.
7. Measure the host RSS.
8. Free the memory.
9. Measure the host RSS after 5, 15 and 60 seconds.

T3, T4 and T5 run 3 passes, each with a new micro-VM. The logs give min, median, p95 and max.

#### T5 - Memory load

1. Start a micro-VM with 8 vCPU and 16 GB.
2. Start 10 independent processes.
3. Make each process allocate and touch 300 MiB.
4. Check that no crash occurs.
5. Free the allocations and measure how much memory returns to the host.

The load tests memory only. The RSS peak depends on the sampling interval (500 ms).

#### T6 - Density

1. Start 2 micro-VMs of 2 GB each.
2. Measure the resources.
3. Repeat with 4 micro-VMs, then 8 micro-VMs.
4. Compare total RSS, RSS of each micro-VM, CPU and start time.

#### T7 - CPU limit

1. Start a micro-VM with 1 vCPU.
2. Run a constant CPU load.
3. Repeat with 2 vCPU, then 4 vCPU.
4. Compare the CPU use on the host.

### 7.2 Network and isolation

#### T8 - Outgoing network filter

```mermaid
flowchart LR
    G["Guest"] --> F{"Outgoing filter"}
    F -->|"declared destination (MCP)"| OK["Allowed destination"]
    F -->|"other destination or direct IP"| KO["Forbidden destination, blocked"]
    R["Root changes routes, /etc/hosts, resolv.conf"] -.-> G
    R -.->|"no effect on the filter"| F
```

1. Declare an allowed destination.
2. Check that the destination is reachable.
3. Test a destination that is not allowed.
4. Repeat with a direct connection by IP.
5. Test these protocols: HTTP, HTTPS, DNS, direct TCP, UDP, IPv4 and IPv6.

#### T9 - Network isolation between sandboxes

```mermaid
flowchart LR
    A["VM A"] -.->|"blocked by default"| B["VM B"]
    B -.->|"blocked by default"| A
    A --- F["Host / filter"]
    B --- F
```

1. Start two micro-VMs.
2. Expose a test service in each micro-VM.
3. Try to connect the two micro-VMs.
4. Check that the default rules block the connections.

#### T10 - Communication between sandboxes

```mermaid
stateDiagram-v2
    [*] --> Blocked
    Blocked : Communication blocked (default)
    Allowed : Communication allowed
    Blocked --> Allowed : declare the rule
    Allowed --> Blocked : remove the rule
```

Steps `start-two` and `check-blocked-by-default` run before any rule and keep their own result.

1. Start two micro-VMs.
2. Check that the tool blocks the communication by default.
3. Declare a rule that allows communication between them.
4. Check that the communication works.
5. Remove the rule.
6. Check that the rule blocks the communication again.

Rule: if the tool does not support a rule between micro-VMs natively, the steps `declare-rule`, `check-allowed` and `remove-rule` FAIL with "not supported natively". The experimentation FAILs.

#### T11 - Bypass as root

1. Declare an allowed destination.
2. Test a destination that is not allowed.
3. Change `/etc/hosts` and `resolv.conf` as root.
4. Change the routes.
5. Test IPv4 and IPv6.
6. Check that no forbidden destination becomes reachable.

The test covers only these four paths: routes, `/etc/hosts`, `resolv.conf` and IPv4/IPv6.

#### T12 - MCP

1. Configure an allowed MCP endpoint.
2. Start a micro-VM.
3. Check the communication with the MCP.
4. Test destinations that are not allowed.
5. Check that the filter stays active with a root guest.

Rules:
- The two tools reach the MCP stand-in in different ways. `microsandbox` uses the gateway and a host rule that opens port 8000. The stand-in listens on the loopback address of the Mac. `smolvm` uses the LAN address of the Mac, and the stand-in listens on it for the whole experimentation.
- If the MCP is not reachable from the guest, step 3 FAILs.
- In this case, the checks of the forbidden destinations pass trivially, because the guest cannot reach the Mac. They do not prove that the filter works.

#### T13 - Isolation between micro-VMs

1. Start two micro-VMs.
2. Create a file in each guest.
3. Expose a test service in each micro-VM.
4. Check that each micro-VM cannot access the files and resources of the other micro-VM.
5. Start a process in each micro-VM.
6. Check that the other micro-VM cannot see or reach the process.
7. Check that a micro-VM cannot access the disks of the other micro-VM.
8. Check that no unauthorized access exists.

### 7.3 Storage and lifecycle

#### T14 / T15 - Persistence and rebuild

```mermaid
stateDiagram-v2
    [*] --> VolumeCreated
    VolumeCreated : Named volume created
    VolumeCreated --> VM1 : start VM1 with the volume
    VM1 : VM1 running (guest file and volume file)
    VM1 --> VM1Destroyed : destroy VM1
    VM1Destroyed : VM1 destroyed (volume kept)
    VM1Destroyed --> VM2 : create VM2 with the same volume
    VM2 : VM2 running (guest file absent, volume file present)
    VM2 --> [*]
```

1. Create a named volume.
2. Start a micro-VM with this volume.
3. Create a file in the filesystem of the guest.
4. Create a file in the volume.
5. Destroy the micro-VM.
6. Create a micro-VM again with the same volume.
7. Check that the guest file is absent.
8. Check that the volume file is present.

#### T16 - Volume lifecycle

1. Create several named volumes.
2. Attach and detach the volumes.
3. Reuse a volume in another micro-VM.
4. Test the read-only mount.
5. Remove a volume explicitly.

#### T17 - Start

1. Start a micro-VM with the image in the cache.
2. Measure the creation time.
3. Measure the time until the guest is available.
4. Measure the time until SSH is available.
5. Measure the hypervisor start time separately.
6. Repeat 10 times cold and 30 times warm.

The logs give min, median, p95 and max. Cold starts and warm starts are reported separately.

#### T18 - Stop / Start

1. Start a micro-VM.
2. Create a file and start a process.
3. Stop the micro-VM.
4. Start the same micro-VM again.
5. Check the file and the behavior of the process.

Record if the full stop, suspend and resume modes exist. Record how they differ.

#### T19 / T20 - Crash handling

```mermaid
stateDiagram-v2
    [*] --> Running
    Running : New micro-VM running with persistent volume
    Running --> Crash : pass a, abrupt stop of the guest
    Running --> Crash : pass b, crash of the virtualization process
    Crash : Micro-VM down
    Crash --> Reported : observe the state of the manager
    Reported : State reported
    Reported --> Cleaned : clean the resources
    Cleaned : Resources cleaned (volume kept)
    Cleaned --> Recreated : create a micro-VM with the volume
    Recreated : Micro-VM created again with the volume
    Recreated --> [*]
```

Run two passes. Use a new micro-VM with a persistent volume for each pass.

**Pass a - abrupt stop of the guest (T19)**

1. Start a micro-VM with a persistent volume.
2. Crash the guest kernel from inside the guest with `sysrq` (`echo c > /proc/sysrq-trigger`). If `sysrq` has no effect, stop the micro-VM with a hard stop. The experimentation is then PARTIAL, because it is not a real guest crash.
3. Observe the state that the manager reports.
4. Check that the manager cleans the resources.
5. Create a micro-VM again with the existing volume.

**Pass b - abrupt stop of the virtualization process (T20)**

1. Start a micro-VM with a persistent volume.
2. Kill the virtualization process on the host.
3. Observe the state that the manager reports.
4. Check that the manager cleans the resources.
5. Create a micro-VM again with the existing volume.

#### T21 - Cleanup

1. Create and start several micro-VMs.
2. Destroy the micro-VMs.
3. Check that the processes, sockets, ports and temporary files are gone.
4. Check that the persistent volumes remain. If the tool does not support named volumes on the host, this step (`check-volumes-kept`) is PARTIAL.
5. Check the network interfaces of the host.
6. Check the open file descriptors of the host.
7. Repeat the create and destroy cycle several times.

### 7.4 Integration and guest environment

#### T22 - SSH

```mermaid
flowchart LR
    M["Mac"] -->|"published port"| P["Host port"]
    P --> G["Guest, port 22"]
    M -->|"ssh -L tunnel"| T["Local port"]
    T -->|"through SSH"| G
    G --> S["Service in the guest"]
```

1. Start a micro-VM with SSH.
2. Publish the SSH port on the Mac.
3. Connect with a key.
4. Test an SSH tunnel with `-L`.
5. Check the exposure of the port from the external network.

#### T23 / T24 - Keys and Git

1. Create a signing key in the guest.
2. Check that no private key of the host is in the guest.

**T24 part a - local signature**

3. Configure Git in the guest to sign commits.
4. Make a signed commit.
5. Check the signature from the host.

**T24 part b - push to a bare repository**

6. Push the commit to a mounted bare repository.
7. In the bare repository, check the commit and its signature.

#### T25 - SSH agent

```mermaid
sequenceDiagram
    participant G as Guest
    participant S as SSH agent socket
    participant H as Host agent
    G->>S: Signature request
    S->>H: Forward the request
    H->>H: Sign with the private key
    H-->>S: Signature
    S-->>G: Signature
    Note over G,H: The private key never leaves the host
```

1. Start the SSH agent on the host.
2. Expose its socket to the guest.
3. Run an operation that needs a signature.
4. Check that the private key is not in the guest.
5. Record the access rights of the socket.

#### T26 - Docker

1. Start the guest.
2. Start `dockerd`.
3. Run a container.
4. Test `docker compose`.
5. Test the Docker volumes and networks.

### 7.5 Full scenario

#### T27 - Rebuild of a workspace

```mermaid
stateDiagram-v2
    [*] --> VM1
    VM1 : 4 GB micro-VM and named volume (temporary file, persistent file, SSH checked)
    VM1 --> Destroyed : destroy micro-VM
    Destroyed : Micro-VM destroyed (volume kept)
    Destroyed --> VM2 : create micro-VM again with the same volume
    VM2 : Micro-VM created again (temporary file gone, persistent file kept, SSH works again)
    VM2 --> [*]
```

1. Create a micro-VM with 4 GB of RAM.
2. Attach a named volume.
3. Create files in the temporary filesystem and in the volume.
4. Check the SSH access.
5. Destroy the micro-VM.
6. Create a micro-VM again with the same volume.
7. Check that the temporary data is gone.
8. Check that the persistent data remains.
9. Check that SSH works again.

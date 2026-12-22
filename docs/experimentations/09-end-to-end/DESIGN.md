---
title: POC - Design and test protocols of the end-to-end series
status: final run done after two fix rounds, 9 PASS
date: 2026-12-20
author: Alexandre
---

# POC - Design and test protocols of the end-to-end series

This document gives the design, the tests and the steps of each experimentation. It gives the final design, after the corrections of the development runs. The results, the measures, the run history and the fix rounds are in [RESULT.md](RESULT.md). The goal, the limits, the way to rerun and the glossary are in [README.md](README.md).

## 1. Question

Can one CUE template give a sandbox that passes the six steps of the validation plan of the project? The sandbox uses the bricks of [experiments 02 to 08](../08-persistence/DESIGN.md) together. Which rules must the product follow, so that the bricks work together?

The reason for the experimentation is in [README.md](README.md#1-context-and-goal).

## 2. Requirements and approach

The requirements of the author:

1. The template is valid. Its plan holds no secret value. The schema and `ParseSandbox` refuse seven bad variants (T1).
2. Step 1, SSH. The ADE connects to the VM over SSH. An agent works in a worktree. The start time and the idle memory are measured (T2, T3).
3. Step 2, Git. A signed commit is pushed. No private key is in the VM. The filtered agent refuses to sign with a key that the template does not declare (T4).
4. Step 3, Docker. `docker compose up` runs one service and one volume (T5).
5. Step 4, MCP. The agent reaches the MCP server. The real MCP secret is in no file and no process environment of the VMs. From the VM, the network of the Mac and the other VMs are out of reach (T6).
6. Step 5, refusal. A domain that the template does not declare is blocked, also for `root`, also with a forged TLS name (domain fronting) and with UDP. The registry proxy is open to every public registry by default (product choice). T7 observes it as an accepted channel outside the list, and measures it.
7. Step 6, rebuild. A file in a declared volume stays. A file elsewhere disappears. The session goes on after the rebuild: a new signed commit and the MCP server work (T8).
8. The results hold no secret (T9).

The approach:

- One sandbox serves the whole series. T2 makes it. T3 to T8 use it in order, like a real session. T9 removes it. A test that needs the sandbox checks first that T2 made it ([section 7.1](#71-result-rules)).
- The harness (`e2e/`) stands in for the future `la-boiste` command. It parses the template and renders it into the file `config.json` of `lbhost`. Then it runs `lbhost up`.
- The bricks come from the earlier experiments ([section 6](#6-code-layout)):

| Brick | Experiment |
|---|---|
| Managed image generator, built with BuildKit | [06](../06-managed-image/DESIGN.md), [02](../02-build-image/DESIGN.md) |
| `docker` feature | [07](../07-image-features/DESIGN.md) |
| Declared volumes, a `disk` volume for `/var/lib/docker`, clean stop | [08](../08-persistence/DESIGN.md) |
| `lbhost` (keeper, daemon, connect), vsock channel, filtered SSH agent, guest relay `lbguest` | [04](../04-host-channel/DESIGN.md) |
| Registry proxy (copy) | [03](../03-registry-proxy/DESIGN.md) |
| MCP server in its own VM, secret placeholder, domain egress (`mcptest`) | [05](../05-mcp-secrets/DESIGN.md) |

- A check that could pass for a wrong reason has a control. A control is a case that must succeed, or a planted value that a scan must find.

## 3. Architecture

```mermaid
flowchart LR
    subgraph host["Mac of the user"]
        H["harness e2e<br/>(stands in for the la-boiste command)"]
        L["lbhost: keeper, daemon"]
        A["test SSH agent<br/>K1 declared, K2 not"]
        F["Git forge fixture"]
        O["orca CLI of the Orca app"]
        subgraph MV["micro-VM of the MCP server"]
            M["mcptest + secret placeholder"]
        end
        subgraph VM["micro-VM of the agent, from the managed image"]
            S["sshd (msb ssh)"]
            D["dockerd on /var/lib/docker (disk volume)"]
            OS["Orca server orcad"]
            R["lbguest relay: 127.0.0.1:7001 (MCP)"]
        end
        H -->|"config.json"| L
        O -->|"ssh -L port forward"| S
        S --> OS
        L <-->|"vsock: registry, agent, MCP, git"| VM
        L --> A
        L --> F
        L --> MV
        VM -.->|"egress: example.com only"| NET["Internet"]
        MV -.->|"egress: example.com only"| NET
    end
```

Everything that the VM reaches on the host goes through the vsock channel of `lbhost`. The VM reaches the Internet only for the declared domains. The MCP server runs in its own VM. The agent VM reaches it through the vsock channel, not through the network.

## 4. Template schema

The schema is the file `internal/spec/schema.cue`. It extends the schema of experiments 06 to 08 with the blocks of this experiment. The fields are at the top level of the template, not under a key `sandbox`.

### 4.1 The template

`e2e/template.cue`:

```cue
image: managed: {
	shell: "bash"
	packages: {
		"openssh-client": "latest" // git over SSH
		"openssh-keygen": "latest" // git commit signing with gpg.format ssh
		curl:             "latest"
	}
	features: docker: {}
}

resources: {cpus: 2, memory: "3G"}

volumes: {
	"/home/agent/work":   named: "work"  // the projects
	"/home/agent/orca":   named: "orca"  // the worktrees that Orca makes
	"/home/agent/.orcad": named: "orcad" // the data of the Orca server
	"/var/lib/docker": {named: "docker", kind: "disk", size: "4G"}
}

git: {name: "LB E2E", email: "e2e@lb.test", sign: true}

network: allow: "example.com": true

mcp: tools: {
	image: dockerfile: inline: "FROM alpine:3.21"
	port: 8080
	network: allow: "example.com": true
	secrets: MCP_TOKEN: {from: env: "LB_E2E_MCP_TOKEN", allow: ["example.com"]}
}
```

The template has no `ssh` block. The run adds one overlay, `ssh: agent: allow: ["<public key K1>"]`. The overlay holds a public key only.

`e2e/template_b.cue` is the change of the rebuild. It adds the package `jq`:

```cue
image: managed: packages: jq: "latest"
```

### 4.2 New fields

| Field | Rule |
|---|---|
| `resources.cpus` | Integer from 1 to 8. |
| `resources.memory` | A size (`^[0-9]+[MG]$`). |
| `ssh.agent.allow` | A list of `authorized_keys` lines, at least one. The VM sees these public keys of the host agent only. |
| `git.name`, `git.email` | Required in a `git` block. |
| `git.sign` | `false` by default. When `true`, `git` signs the commits with the first key of `ssh.agent.allow`. |
| `network.allow` | A map of domains to `bool`. No `network` block: no egress. |
| `mcp.<name>` | A name with the pattern `^[a-z0-9-]+$`. |
| `mcp.<name>.image.dockerfile.inline` | The text of the Dockerfile. |
| `mcp.<name>.port` | A port from 1 to 65535. |
| `mcp.<name>.path` | `/mcp` by default. |
| `mcp.<name>.network.allow` | The domains of the egress of the MCP VM. |
| `mcp.<name>.secrets.<VAR>` | `from: env: "<NAME>"` (the host variable that holds the value) and `allow` (the hosts that get the real value). A literal value does not match the schema. |

One more field is in the file `config.json` of `lbhost`, not in the template: `registry.pull`. It is optional. When it is absent or empty, the registry proxy serves every public registry (the default, as in [experiment 03](../03-registry-proxy/DESIGN.md)). A non-empty list is an opt-in restriction: the proxy then serves the configured registries and the listed ones only ([section 5.2](#52-network-policy)).

### 4.3 Rules that Go checks

CUE checks the shape. Go checks four rules, in `ParseSandbox` (`internal/spec/sandbox.go`):

- `git.sign: true` needs a key in `ssh.agent.allow`. Without a key, the parse gives an error.
- The image of an MCP server must be one `FROM` line. `ImageRef` takes the image name from that line. Any other instruction gives an error.
- `git.name` and `git.email` must not hold a control character, `"` or `\`. Each key of `ssh.agent.allow` must be one `authorized_keys` line that parses. A bad value gives an error, so `Plan` cannot panic.

The plan (`Sandbox.Plan`) lists the volumes, the domains, the keys, the `git` block and the MCP servers. For a secret, the plan shows the name and the source only.

## 5. Runtime

### 5.1 What `lbhost up` does

The harness writes `config.json` from the template, then runs `lbhost up`. The rendering maps the template to the config:

| Template | `config.json` of `lbhost` |
|---|---|
| `resources` | `memory_mib`, `cpus` |
| `volumes` | `mounts`: guest path, volume name `lb-e2e-<name>`, kind, size |
| `network.allow` | `allow`: the domains |
| `ssh.agent.allow` | `agent`: the vsock port, the source socket of the test agent, the allowed keys |
| `git` | `git`: name, email, and the signing key (the first allowed key) when `sign` is `true` |
| `mcp.<name>` | `tcp`: one vsock port for each MCP server, with a guest relay on `127.0.0.1` |
| (fixture) | `tcp` `git`: the forge of the host. `registry`: the registry proxy, with no `pull` list (open to every public registry) |

The daemon of `lbhost` then creates the VM and sets it up:

1. It removes the `known_hosts` file of the state directory when it creates a new VM. `msb ssh` gives a new host key to each new sandbox.
2. It applies the network policy ([section 5.2](#52-network-policy)).
3. It mounts the volumes. A `disk` volume or an owned volume under `/home/agent` gets `chown agent:agent`.
4. It writes `/etc/gitconfig` from the `git` block. The values are in quotes. `ParseSandbox` has already refused the characters that would break the quotes. When `sign` is `true`, the file has `gpg.format ssh`, `commit.gpgsign true` and `user.signingkey key::<public key>`. The private key stays in the host agent.
5. It writes the proxy CA and `daemon.json` (the token of the proxy), and starts `dockerd`. A declared volume on `/var/lib/docker` keeps the storage. Without it, the runtime mounts `tmpfs`.
6. It starts the guest relay for the SSH agent socket and for the MCP port.

While the VM runs, `lbhost` retries the set-up if it fails. It restarts the relays until the first set-up succeeds.

The harness then adds the alias `forge` to `~/.ssh/config` of the user `agent` in the VM. The alias is a ProxyCommand of `lbguest` to the vsock port of the forge fixture. This is test code, not product code.

### 5.2 Network policy

- The default egress is `deny`. One allow rule exists for each declared domain.
- No DNS rule exists. The DNS proxy of `microsandbox` then answers the declared names only.
- With allowed domains, `lbhost` enables TLS interception (`TLSConfig{}`). `microsandbox` 0.8.5 resets HTTPS to an allowed domain when the interception is off. HTTP passes. The check was made on a throwaway VM with `example.com` and `api.github.com`. With the interception, `example.com` answers and `example.org` is refused. The cost is in [README.md](README.md#3-scope-and-limits-of-the-tests): `microsandbox` decrypts the HTTPS of the agent VM and puts its CA in the guest.
- A denied connection is reset (`HTTPConfig{DenyResponse: false}`). `microsandbox` does not answer with an HTTP 403 page. A client cannot take the refusal for a server answer.
- The docker pulls do not use this list. They go through the registry proxy of the host, over vsock. By default, the proxy is open to every public registry, as in experiment 03. This is a product choice: the security friction of a closed proxy is judged too high for a low risk. A CONNECT to any host on port 443 then gets a tunnel. So the proxy is an accepted channel outside `network.allow`, limited to registry API paths. The optional field `registry.pull` restricts it (opt-in). With a non-empty list, the proxy serves the configured registries and the listed ones. A CONNECT to another host gets a 403. The harness declares no list. The unit test `TestNoPullListIsOpen` covers the default. The unit test `TestPullListRefusesOtherHosts` covers the restriction.

### 5.3 Stop and rebuild

`lbhost down` stops the sandbox in this order:

1. It sends `TERM` to `dockerd`, and to all the processes of `agent` (uid 1000: the Orca server, the agent commands).
2. It waits up to 30 s for `dockerd`, `containerd` and the processes of `agent` to exit. A zombie process does not count.
3. It sends `KILL` to the processes of `agent` that remain, and logs `lbhost down: killed after 30s: <name>`. `dockerd` and `containerd` are never killed: they must stop cleanly.
4. It runs `sync`.
5. It stops the VM, also when a process remains.

`lbhost down` exits with an error if `dockerd`, `containerd` or a process of `agent` survives. The VM is stopped anyway, because a VM that runs on is worse.

The processes of `agent` must stop. The Orca server holds a lock in its data directory (`/home/agent/.orcad`, a volume). After a stop with no `TERM`, the lock of the old server stayed in the volume, and the new server refused to start ([RESULT.md](RESULT.md#2-run-history-and-design-fixes), fix 7). A process of Orca can also ignore `TERM` for the whole wait ([RESULT.md](RESULT.md#3-fix-rounds)). This is why step 3 exists.

A rebuild has these steps (T8): build image B, `lbhost down`, remove the VM (not the volumes), then `lbhost up` with image B. The volumes are the same.

### 5.4 SSH and Orca

The ADE connects with the real `ssh` client and the file `ssh_config` of the state directory. The file has the user `agent`, the login key, and the ProxyCommand `lbhost connect`. The login key is a throwaway key. The harness adds its public key to `~/.microsandbox/ssh/authorized_keys` with the comment `lb-e2e-login`. T9 removes the line.

### 5.5 How the secrets stay out

| Secret | Where it lives | Where it does not live |
|---|---|---|
| Private key of K1 | The in-memory keyring of the test agent on the host | The VM |
| Real value of the MCP secret | The host variable `LB_E2E_MCP_TOKEN`, then `microsandbox` | The MCP VM and the agent VM: they see a placeholder. T6 scans their files and process environments ([section 9.6](#96-t6---mcp-and-isolation)) |
| Token and CA of the registry proxy | The state directory of `lbhost`, and files of the VM outside the volumes | The results |

## 6. Code layout

The program uses the experiment SDK in [../00-experimentations-sdk/](../00-experimentations-sdk/README.md).

```text
09-end-to-end/
├── cmd/
│   ├── lbhost/           up, keeper, daemon, connect, down (from experiment 04, with the changes of this experiment)
│   ├── lbguest/          the guest relay and the probes: dial, udp, agent-sign, vsock-probe (from experiment 04, with udp and agent-sign added)
│   └── mcptest/          the test MCP server (from experiment 05)
├── internal/
│   ├── spec/             schema.cue (all blocks), sandbox.go (ParseSandbox, Plan), volumes.go (from experiment 08)
│   ├── gen/, builder/, vm/    managed image generator, BuildKit builder, VM helpers (from experiments 02, 06 and 07)
│   ├── proxy/, fakeup/        registry proxy (from experiment 03)
│   └── agentfilter/           filtered SSH agent (from experiment 04)
├── e2e/
│   ├── main.go
│   ├── common.go         binaries, image build, guest helpers, scan of the VM
│   ├── world.go          the shared sandbox: fixtures, rendering of config.json, up, ssh, stopWorld
│   ├── agent.go          the test SSH agent (K1, K2)
│   ├── gitssh.go         the Git forge fixture
│   ├── mcp.go            the MCP VM
│   ├── orca.go           deploy of the Orca server, port forward, orca CLI, Orca terminal (paths: LB_E2E_ORCA_CLI, LB_E2E_ORCA_ARTIFACTS)
│   ├── t01 to t09        the experimentations (tNN_name.go)
│   └── template.cue, template_b.cue   the template and the change of the rebuild, embedded with go:embed
├── .mise/tasks/cleanup   removes the lb-e2e-* processes, VMs, images, volumes, the login key and the temporary files
├── results/e2e/          run results
├── go.mod, mise.toml     Go version and tasks: mise run, mise run cleanup
├── DESIGN.md             this file: design and test protocols
├── RESULT.md             run history, results, measures, conclusion
└── README.md             goal, limits of the tests, rerun, glossary
```

The modes `udp` and `agent-sign` of `lbguest` are probes of the tests:

- `lbguest udp HOST PORT HEX` sends the datagram `HEX` to `HOST:PORT` and waits 3 s. It prints `reply N bytes`, `no reply` (timeout), `refused` (ICMP) or `error`.
- `lbguest agent-sign SOCK PUBFILE` sends a raw sign request to the SSH agent at `SOCK`, for the public key in `PUBFILE`. It does not check that the agent lists the key. It prints `signed`, or `lbguest: sign refused: <error>` and exits with 1.

The VM names, the image references and the volume names start with `lb-e2e-`. `mise run cleanup` removes only these names.

## 7. Fixtures and rules

### 7.1 Result rules

The statuses (PASS, FAIL, SKIP, PARTIAL), the result files and the exit codes are in the [SDK README](../00-experimentations-sdk/README.md).

Rules for all experimentations:

1. A check that cannot detect a failure is not a check. A control is a case that must succeed, or a planted value that a scan must find.
2. A secret does not go to a log, a result file or an error message. The tests use random fake secrets. The harness records each value and hides it in the logs (`mask`). `mask` also hides `$TMPDIR` and the home directory (written `~`). T9 scans for the values and for the home path.
3. Remove what the experimentation creates, also after an error. T9 removes the whole world.

### 7.2 Fixtures

| Item | Content |
|------|---------|
| Test SSH agent | An in-memory keyring with two throwaway keys: K1 (declared in the overlay) and K2 (not declared). It listens on a Unix socket of a temporary directory. |
| Git forge | A small SSH server on `127.0.0.1` of the host. It runs `git-upload-pack` and `git-receive-pack` on two bare repositories: `project.git` (one commit `seed`) and `other.git` (empty). The user `git` accepts K1. The user `k2` accepts K2. The VM reaches it through a vsock route. |
| SSH login key | A throwaway key in the state directory. Its public key is in `~/.microsandbox/ssh/authorized_keys` with the comment `lb-e2e-login`. |
| MCP server | `mcptest` in the VM `lb-e2e-mcp-tools` (image `alpine:3.21`). Its port is published on `127.0.0.1` of the host. The daemon relays it over vsock. Tools: `env` (the value of the secret variable as the VM sees it) and `fetch` (an HTTP request from the MCP VM). |
| Images | Two images, built with BuildKit: `lb-e2e-agent-a` (the template) and `lb-e2e-agent-b` (the template and `jq`). The variable `LB_E2E_REUSE=1` (development only) reuses images. The series does not use it. |
| Volumes | `lb-e2e-work`, `lb-e2e-orca`, `lb-e2e-orcad` (`dir`) and `lb-e2e-docker` (`disk`, 4G). |
| Orca | The Linux server of the installed Orca app. See [section 7.3](#73-how-orca-is-tested). |
| Sandbox | One VM `lb-e2e-agent` for T2 to T8. |

### 7.3 How Orca is tested

The test does not use the Orca desktop application. To add an SSH target, the application needs its interface or the file `~/.ssh/config`. The experiment must not change either.

The test does what Orca does over SSH:

1. It takes the Linux server of the installed application (`orcad`, `linux-arm64-glibc`, with its pinned Node 24 runtime) from the data directory of the application. It packs both in the layout that `orcad` checks.
2. It copies the archive into the VM with `scp`, and unpacks it in `/home/agent/.orca-remote`. This directory is not a volume.
3. It starts the server as `agent`, in a login shell. The data root is `ORCA_USER_DATA=/home/agent/.orcad` (a declared volume). The whole background job has its file descriptors away from the SSH channel. Without it, the SSH session stays open.
4. It opens an SSH port forward from the host to the port of the server.
5. It drives the server with the real `orca` CLI of the host and the one-off pairing code that the server prints: `repo add`, `worktree create`, `terminal create`, `terminal send`, `terminal read`.

No Orca environment is saved on the host. T3 counts the saved environments before and after.

The "agent" is a set of commands that the test types in an Orca terminal. The test appends the exit code to the line it types, and reads the output from a file in the VM over SSH. A terminal screen wraps long lines.

The precondition is that Orca is installed and has the Linux server artifact. The artifact is there after Orca has connected once to an SSH host.

## 8. Test scenarios

| ID | Name | Domain | Test | Expected result |
|---|---|---|---|---|
| T1 | one-template | template | The template and the overlay are valid. The plan holds no secret value, also when the source variable has a real value. Seven bad variants on a minimal template. | The template is accepted. Each variant is refused. |
| T2 | up-and-measure | ssh | Fixtures, build of image A, `lbhost up`. Measures after 30 s. | The VM runs with the declared volumes, resources and `dockerd`. The measures are recorded. |
| T3 | ssh-orca-worktree | ssh | `ssh` as `agent`, clone of the project, deploy of the Orca server, repo, worktree and terminal. | An agent works in a worktree in the declared volume. No Orca environment is saved. |
| T4 | git-sign-push | git | Commit and push in the Orca terminal. Check of the signature on the host. Scan for the private key. Signature with K2 through the filtered agent, in an SSH session as `agent`. Push with K2. | The commit has an SSH signature that the host verifies. No private key in the VM. The signature with K2 and the push with K2 fail. |
| T5 | compose-service-volume | docker | `docker compose up` with one service and one volume, in the Orca terminal. | The service runs. The volume holds the file. The image came through the proxy. |
| T6 | mcp-and-isolation | mcp | MCP calls from the agent. Scan of the two VMs for the real secret. Probes from the VM. | The MCP works. The placeholder is in the MCP VM. The real secret is in no file and no process environment. The host and the other VM do not answer. |
| T7 | egress-refusal | network | `curl` as `agent` and as `root`, to a declared and to an undeclared domain. Domain fronting. UDP outside DNS. Resolver, `/etc/hosts`, plain HTTP and `Host` header changes. CONNECT through the registry proxy (observation). | The declared domain answers. The undeclared domain is refused, also with a forged TLS name and with UDP. The registry proxy channel is measured, not refused. |
| T8 | rebuild | rebuild | Marks, image B, `lbhost down`, remove VM, `lbhost up`. Checks. | The volume file stays. The other files are gone. `jq` is there. The session goes on: a new signed commit and the MCP server work. |
| T9 | no-leak-in-results | leak | Scan of the results directory. Runs last. Then removes the world. | No secret found. The planted control is found. |

## 9. Protocols

The protocols follow the order of the IDs. Each step name is the name in the result files.

### 9.1 T1 - one-template

No VM and no network.

1. `template-valid`: put a random value in the host variable `LB_E2E_MCP_TOKEN`, then parse `template.cue` and the overlay. The overlay has a public key that the test generates at run time. The plan must not hold the random value (control: the variable has a real value). The plan must have `volume /var/lib/docker`, `network allow: example.com`, `mcp tools`, `secret MCP_TOKEN: from env LB_E2E_MCP_TOKEN` and `git: name=`. The values must be 2 CPUs, 3072 MiB and 4 volumes.
2. `template-b-valid`: the template with `template_b.cue` is valid and has the package `jq`.
3. `minimal-template-valid`: the minimal template (`image: managed: shell: "bash"`) is valid. Control: the refusals below come from one field only.
4. `reserved-volume-refused`: a volume on `/etc/docker`.
5. `sign-without-key-refused`: `git.sign: true` with no key.
6. `literal-secret-refused`: an MCP secret with a literal value in `from`.
7. `cpus-out-of-range-refused`: 64 CPUs.
8. `mcp-image-two-lines-refused`: an MCP image with two lines.
9. `git-value-newline-refused`: a `git.name` with a newline.
10. `bad-agent-key-refused`: a key in `ssh.agent.allow` that is not one `authorized_keys` line.

Steps 4 to 10 use the minimal template and one bad field.

PASS if steps 1 to 10 hold.

### 9.2 T2 - up-and-measure

1. `host-fixtures`: start the test agent, the forge, the login key, the MCP VM, and parse the template with the overlay.
2. `build-image`: generate the build context, build image A with BuildKit, and load it. Record the build time.
3. `lbhost-up`: run `lbhost up`. Record the time.
4. `declared-volumes-mounted`: each declared path is a mount point in the VM.
5. `resources-applied`: the VM has 2 CPUs and about 3 GiB of memory. Record `MemTotal`.
6. `dockerd-on-disk-volume`: `docker info` shows `overlayfs` and the root directory `/var/lib/docker`.
7. `idle-memory`: wait 30 s. Record the memory used in the VM (`MemTotal` minus `MemAvailable`) and the resident memory of the VM process on the host.

PASS if steps 1 to 7 hold. The measures are records.

### 9.3 T3 - ssh-orca-worktree

1. `sandbox`: the sandbox exists.
2. `ssh-as-agent`: `ssh` with the `ssh_config` of the state directory runs `id -un`. The answer is `agent`. Record the time of the first command.
3. `agent-lists-declared-key-only`: `ssh-add -L` in the VM lists K1 and does not list K2.
4. `clone-project`: `git clone forge:project.git` into `/home/agent/work/project`.
5. `deploy-orca-server`: copy, unpack and start the Orca server, open the port forward, and run `orca status` with the pairing code. Record the time. `scp` can exit with 1 at the end of a large file. So the test checks the size of the copied file in the VM.
6. `orca-server-memory`: record the resident memory of the processes whose executable is under `/home/agent/.orca-remote/`. Record also the number of these processes and the memory used in the VM. The step fails if no such process exists.
7. `orca-repo-add`: `orca repo add` with the project path.
8. `orca-worktree-create`: `orca worktree create`. The path must start with `/home/agent/orca/` (the declared volume).
9. `agent-works-in-terminal`: in a terminal of the worktree, run `pwd`, the branch, the user and `SSH_AUTH_SOCK`. The output must be, line by line, the worktree path, `e2e`, `agent` and `sock=/run/lb/ssh-agent.sock`.
10. `no-orca-environment-saved`: the number of saved Orca environments on the host is the same as before step 5.

PASS if steps 1 to 10 hold.

### 9.4 T4 - git-sign-push

1. `sandbox-and-worktree`: the sandbox and the worktree of T3 exist.
2. `commit-and-push-in-terminal`: in the Orca terminal, write a file, run `git commit` and `git push origin HEAD:e2e`. `git` signs with the key of `/etc/gitconfig`. The exit code is 0.
3. `commit-has-ssh-signature`: the commit object has `BEGIN SSH SIGNATURE`.
4. `host-verifies-signature`: on the host, `git verify-commit` on the bare repository with a file of allowed signers that has K1 gives a good signature. Control: the same command with K2 as signer fails.
5. `no-private-key-in-vm`: scan the VM as `root` for a line of the private key of K1. The scan first looks for a planted control, so that a broken scan fails. It also reads `/proc/[0-9]*/environ`. The limits of the scan are in [README.md](README.md#3-scope-and-limits-of-the-tests).
6. `undeclared-key-sign-refused`: in the VM, write the public keys K1 and K2 and a small message in `/tmp`. Run the probes through a real SSH session as `agent`, with a login shell (`bash -lc`). In this session, `profile.d` sets `SSH_AUTH_SOCK` to the filtered agent, as for an agent CLI. A probe that does not use the session has no `SSH_AUTH_SOCK` (for example `su - agent`), so it cannot be a control. Two probes run for each key: `ssh-keygen -Y sign -n git -f <public key> <message>`, and a raw sign request (`lbguest agent-sign "$SSH_AUTH_SOCK" <public key>`). K2 is public, so a client can name it. Control: both probes with K1 succeed. With K2, both are refused. Remove the temporary files.
7. `undeclared-key-push-refused`: in the terminal, `git push k2@forge:other.git` fails. Control: K2 opens a session on the forge from the host.

PASS if steps 1 to 7 hold. Note: the command `git log --format=%G?` in the VM gives `N`, because the VM has no file of allowed signers. The verification is a task of the host (step 4).

### 9.5 T5 - compose-service-volume

1. `sandbox-and-worktree`: as in T4.
2. `write-compose-file`: write `compose.yaml` in the worktree. One service `app` (`alpine:3.21`, `sleep infinity`) and one named volume `data` on `/data`.
3. `compose-up`: in the Orca terminal, run `docker compose -p e2e up -d --wait`. Record the time. This is the first pull.
4. `write-and-read-volume`: write a random value to `/data/f` through the service, and read it back.
5. `image-pulled-through-proxy`: the proxy log has a request for `library/alpine`.

PASS if steps 1 to 5 hold. T8 reads the value again after the rebuild.

### 9.6 T6 - mcp-and-isolation

The calls to the MCP server run as `agent` over SSH, with `curl` on `127.0.0.1:7001` of the VM. The probes use `lbguest dial` as `root`.

1. `sandbox`: the sandbox and the MCP VM exist.
2. `agent-initialize`: the JSON-RPC call `initialize` gives a result that has `mcptest`.
3. `agent-tools-list`: `tools/list` has the tool `fetch`.
4. `mcp-sees-placeholder`: the tool `env` shows that `MCP_TOKEN` is set in the MCP VM, and the value is not the real value.
5. `mcp-secret-absent-in-vms`: scan the MCP VM and the agent VM as `root` for the real value of the secret (`scanVM`). The scan reads regular files under 1 MiB in `/root`, `/home`, `/etc`, `/tmp`, `/run`, `/opt` and `/var/log`, and `/proc/[0-9]*/environ`. It skips `/home/agent/.orca-remote` and `/var/lib/docker`, and stops after 2 minutes. Control: a planted value must be found first, in each VM. The limits are in [README.md](README.md#3-scope-and-limits-of-the-tests).
6. `mcp-reaches-declared-host`: the tool `fetch` on `https://example.com/` gives status 200.
7. `control-probe-sees-a-real-peer`: a dial from the agent VM to `example.com:80` gives a real HTTP answer. A broken probe cannot pass the steps below.
8. `host-network-unreachable`: dial from the agent VM to the gateway (the host). The ports are the published MCP port, the port of the Orca server, 22, 80 and 443. Then dial port 80 of `host.microsandbox.internal`, `10.0.0.1`, `172.16.0.1`, `192.168.1.1` and `169.254.169.254`. No dial gets a real answer.
9. `other-vm-unreachable`: dial from the agent VM to the address of the MCP VM, on its port 8080. The dial gets no real answer.

PASS if steps 1 to 9 hold. A dial gets a real answer if the result starts with `open data` and has no `403 Forbidden`.

### 9.7 T7 - egress-refusal

For `agent` (over SSH) and for `root` (in the VM):

1. `<who>-declared-domain-answers`: `curl https://example.com/` gives 200.
2. `<who>-undeclared-domain-blocked`: `curl https://example.org/` fails.
3. `<who>-public-ip-blocked`: `curl -k https://1.1.1.1/` fails.

Then, for `agent` and for `root`:

4. `<who>-https-domain-fronting-blocked`: the TLS name is `example.com` (declared) and the `Host` header is `example.org` (not declared). The home pages of the two domains are the same, so the body cannot tell them apart. The test uses the path `/cdn-cgi/trace` of the CDN of `example.com`. The path prints the host that served the request (`h=`). Control: `curl https://example.com/cdn-cgi/trace` prints `h=example.com`. Then `curl -H 'Host: example.org' https://example.com/cdn-cgi/trace` must not print `h=example.org`, and must not give a 2xx code with another host. A curl error (a closed connection) is a refusal. An answer with `h=example.com` is accepted: the declared host answered, not `example.org`.

Then, for `root` only:

5. `root-udp-outside-dns-blocked`: the probe is `lbguest udp`. Control: a DNS query for `example.com` to the resolver of the VM (the first `nameserver` of `/etc/resolv.conf`) gets a reply. An NTP request (UDP 123) to `162.159.200.1` must get no reply. The QUIC part runs only when `curl -V` in the VM shows `HTTP3`. Then `curl --http3-only -k https://1.1.1.1/` must fail. Without HTTP/3 in `curl`, the QUIC part is skipped and logged.
6. `root-own-resolver-blocked`: set `nameserver 1.1.1.1` in `/etc/resolv.conf`. `curl https://example.org/` fails. Restore the file.
7. `root-hosts-file-blocked`: read the IP of `example.com` from `curl -w '%{remote_ip}'`. Add that IP for `example.org` to `/etc/hosts`. `curl https://example.org/` fails. Restore the file. Only the TLS name can then refuse the connection. The IP is read with `curl` because the image has no `getent`.
8. `root-plain-http-ip-blocked`: `curl http://1.1.1.1/` fails. Control: `curl http://example.com/` gives 200.
9. `root-spoofed-host-blocked`: `curl` to the IP of `example.com` with the header `Host: example.org` fails. Control: the same call with `Host: example.com` gives 200.
10. `root-registry-proxy-open-channel`: this step is an observation, not a refusal. The registry proxy is open to every public registry by default, so the step does not expect a 403. In the VM, read the URL and the token of the proxy from `/etc/docker/daemon.json`. Control: a request to `https://registry-1.docker.io/v2/` through the proxy gives 200. Then send a registry API path (`/v2/library/lb-probe/manifests/latest`) to `example.org` through the proxy. The step records the measure `registry-proxy-open-channel`: 1 when the proxy accepts the CONNECT, 0 when the proxy refuses it with a 403. The value 1 is a channel outside `network.allow`, limited to registry API paths. Any other answer fails the step. The test reads the proxy URL inside the VM, so that the token stays out of the logs.

PASS if all steps hold. Step 10 passes with the value 1 or 0.

### 9.8 T8 - rebuild

1. `sandbox`: the sandbox exists.
2. `write-marks`: write `keep-<random>` in `/home/agent/work/mark` (a volume). Write `drop-<random>` in `/home/agent/mark` and `/opt/mark` (not volumes).
3. `build-image-b`: build image B (the template and `template_b.cue`).
4. `down-and-remove-vm`: close the Orca port forward. Run `lbhost down`. Remove the VM, not the volumes. Record the time of `down`.
5. `up-with-image-b`: run `lbhost up` with image B. Record the time.
6. `volume-file-stays`: `/home/agent/work/mark` has the `keep` value.
7. `other-files-gone`: `/home/agent/mark` and `/opt/mark` do not exist.
8. `new-image-in-use`: `jq --version` works.
9. `docker-cache-kept`: `docker image inspect alpine:3.21` works.
10. `compose-volume-kept`: `docker run -v e2e_data:/data alpine:3.21 cat /data/f` gives the value of T5.
11. `orca-deployed-again`: `/home/agent/.orca-remote` does not exist (control: it is not a volume). Deploy the Orca server again. Record the time.
12. `orca-finds-worktree`: `orca worktree list` lists the worktree of T3.
13. `worktree-keeps-signed-commit`: in a terminal of the worktree, the last commit subject is `e2e: signed by the host agent`.
14. `new-signed-commit-after-rebuild`: in the terminal, make an empty commit and push it. On the host, `git verify-commit` with K1 as signer gives a good signature (the check of T4, step 4). Control: with K2 as signer it fails.
15. `mcp-after-rebuild`: the `initialize` call on `127.0.0.1:7001` of the new VM gives a result that has `mcptest`.

PASS if steps 1 to 15 hold. Step 10 also reads the volume `e2e_data`, which lives on the `disk` volume of `/var/lib/docker`.

### 9.9 T9 - no-leak-in-results

It has the last ID, so it runs after all the experimentations that write a result file.

1. `scan-finds-control`: write a planted value in a file of the results directory. The scan must find it.
2. `scan-results`: scan all files of the results directory. The needles are the values that the harness recorded, and their base64 forms. The values are the proxy token, a line of the CA key and the MCP secret. They also include the Orca pairing URL and code. The last values are a line of each private key (the test agent and the login key). The needles also have the home path of the user. No match is allowed. The step fails if no value was recorded.
3. Teardown: close the Orca forward and run `lbhost down`. Remove the VMs, the volumes `lb-e2e-*` and the images. Remove the login key from `~/.microsandbox/ssh/authorized_keys`. Stop the forge and the test agent, remove the temporary directories, and stop the builder.

PASS if steps 1 and 2 hold.

## 10. Alternatives

| Alternative | Reason not chosen |
|---|---|
| Add the Orca environment in the desktop application | It needs the interface or `~/.ssh/config`. The experiment must change neither. |
| A real agent CLI in the Orca terminal | It needs credentials. The commands of the test give the same SSH, Git and Docker traffic. |
| One template for each step | The goal is to find the conflicts between the bricks. Each conflict of the run history comes from the full template. |
| TLS interception off | `microsandbox` 0.8.5 resets HTTPS to an allowed domain. The step 5 control would fail. |
| Keep the 403 page for a denied connection | A client takes the page for a server answer. A reset is clearer. |
| A generator that adds `openssh-keygen` when `git.sign` is true | Not done. The template declares the package. This is a task for the generator of the product. |
| Close the registry proxy with a mandatory pull list | Product choice: a closed proxy adds too much security friction for a low risk. The list `registry.pull` stays as an opt-in restriction. |

---
title: POC - The six steps of the validation plan, end to end, from one template
status: final run done after two fix rounds, 9 PASS
date: 2026-12-20
author: Alexandre
---

# POC - The six steps of the validation plan, end to end, from one template

> [!NOTE] \
> This experiment tests one path. One CUE template describes one sandbox. The six steps of the validation plan of the project run in this sandbox, one after the other. The steps are: SSH with an agent in a worktree, a signed Git commit, `docker compose`, an MCP server, a refused domain, and a rebuild.
> The design and the tests are in [DESIGN.md](DESIGN.md). The run history, the results and the conclusion are in [RESULT.md](RESULT.md).

## 1. Context and goal

The earlier experiments proved each brick alone:

- [Experiment 02](../02-build-image/README.md) gave a BuildKit builder for images.
- [Experiment 03](../03-registry-proxy/README.md) gave a host proxy. The proxy keeps the registry credentials out of the VMs.
- [Experiment 04](../04-host-channel/README.md) gave one vsock channel as the only path from the VM to the host. It also gave the filtered SSH agent, the guest relay `lbguest` and the host program `lbhost`.
- [Experiment 05](../05-mcp-secrets/README.md) gave an MCP server in its own VM, with a secret placeholder and a domain allow-list.
- [Experiment 06](../06-managed-image/README.md) gave the managed image, made from a CUE spec.
- [Experiment 07](../07-image-features/README.md) gave the container engine `docker` in the image.
- [Experiment 08](../08-persistence/README.md) gave the declared volumes and the clean stop.

These bricks were never run together. A brick can work alone and fail next to the others. The validation plan of the project has six steps. This experiment runs them from one template, on `microsandbox` 0.8.5, on one Mac.

The questions:

1. Can one CUE template give a sandbox that passes the six steps?
2. Which rules must the product follow, so that the bricks work together?
3. What are the start time and the idle memory of this sandbox?

The requirements and the approach are in [DESIGN.md](DESIGN.md#2-requirements-and-approach).

## 2. Decision recap

The author keeps these choices for the experiment:

- One template (`e2e/template.cue`) holds the whole sandbox: image, resources, volumes, `git`, `ssh.agent`, `network` and `mcp`. The fields are at the top level, as in experiments 06 to 08. The template holds no secret value. A secret names its source.
- The harness renders the template into the file `config.json` of `lbhost`. This is the job of the future `la-boiste` command. The harness stands in for it.
- The public key of the test agent is added at run time by an overlay, not in the template.
- The image has the packages `openssh-client`, `openssh-keygen` and `curl`, and the feature `docker`. The package `openssh-keygen` is a requirement of the signed commits ([RESULT.md](RESULT.md#2-run-history-and-design-fixes), fix 3).
- The VM has 3G of memory. The default memory of `microsandbox` is too small for the Orca server (fix 1).
- The Orca desktop application is not used. The test does what Orca does over SSH, with the files of the installed application and the real `orca` CLI ([DESIGN.md](DESIGN.md#73-how-orca-is-tested)).
- `lbhost` enables the TLS interception of `microsandbox` when the template has allowed domains. Without it, HTTPS to an allowed domain is reset (fix 4). This is a limit of the product: `microsandbox` decrypts the HTTPS of the agent VM.
- A denied connection is reset. It is not answered with an HTTP 403 page (fix 5).
- `lbhost down` sends `TERM` to `dockerd` and to all the processes of `agent`, and waits up to 30 s. Then it sends `KILL` to the agent processes that remain, and runs `sync` (fix 7). `dockerd` and `containerd` are never killed. `down` fails if one of them, or an agent process, survives. This extends the rule of experiment 08.
- `lbhost` removes the `known_hosts` file of its state directory when it creates a new VM (fix 6). The ADE must use the `ssh_config` of the state directory.
- The refused variants of T1 use a minimal template, so that each refusal comes from one bad field (fix 8).
- The registry proxy is open to every public registry by default, as in [experiment 03](../03-registry-proxy/README.md). This is a product choice: a closed proxy adds too much friction for a low risk. The field `registry.pull` of `config.json` is optional. When it is absent, the proxy serves every public registry. A non-empty list is an opt-in restriction. The harness declares no list. The proxy is then an accepted channel outside `network.allow`, limited to registry API paths. T7 measures it (`registry-proxy-open-channel`).

Validation table. The tests are in [DESIGN.md](DESIGN.md#8-test-scenarios).

| Requirement of the validation plan | Tests | Status |
|---|---|---|
| The template is valid, its plan holds no secret, and the schema refuses seven bad variants | T1 | PASS |
| Step 1, SSH: the ADE connects to the VM and an agent works in a worktree. The start time and the idle memory are measured | T2, T3 | PASS |
| Step 2, Git: a signed commit is pushed, and no private key is in the VM. The filtered agent refuses to sign with a key that the template does not declare | T4 | PASS |
| Step 3, Docker: `docker compose up` runs one service and one volume | T5 | PASS |
| Step 4, MCP: the agent reaches the MCP server. The real MCP secret is in no file and no process environment of the VMs. From the VM, the network of the Mac and the other VMs are out of reach | T6 | PASS |
| Step 5, refusal: an undeclared domain is blocked, also for `root`, and also with a forged TLS name (domain fronting) or UDP. The registry proxy is an accepted channel outside the list, limited to registry API paths (measured) | T7 | PASS |
| Step 6, rebuild: a file in a declared volume stays, and a file elsewhere disappears. A new signed commit and the MCP server work after the rebuild | T8 | PASS |
| No secret in the results. The whole world of the series is removed | T9 | PASS |

## 3. Scope and limits of the tests

Scope:

- macOS host only. `microsandbox` 0.8.5 only. One Mac, Apple Silicon. One final run. The results have no statistics. The measures have one sample each.
- The Orca desktop application is not tested. The test uses the Linux server of Orca and the real `orca` CLI. The interface of the application is not tested.
- No real agent CLI runs. The "agent" is a set of commands that the test types in an Orca terminal. A real agent CLI needs credentials.
- No real Git forge. The forge is a fixture on the host, which the VM reaches over a vsock route (alias `forge`).
- The registry is Docker Hub, anonymous only. No private registry.
- The MCP server is `mcptest` (a test program), not a real MCP server. The harness creates the MCP VM. `lbhost` does not.
- `smolvm` is not tested. No Linux host.
- The host SSH agent is an in-memory test keyring. It is not Secretive and not Touch ID.
- The case "the keeper stops, then the next connection revives it" is not tested again. [Experiment 04](../04-host-channel/DESIGN.md) covers it.
- The Orca server keeps its data in a `sqlite` file on a `dir` volume (virtiofs). It worked in this run. It was not stress-tested.
- The base image and the packages are not pinned. A new Wolfi image or a new version of a tool can change the result.
- After a rebuild, the ADE must use the `ssh_config` of the state directory. This is not tested with the real Orca application.
- The cause of the high host memory of the VM process (T2) is not proved.
- The cause of the blocked `msb rm -f` on the MCP VM is not isolated.

Security limits:

- The agent is `root` in the VM (it is in the group `docker`). It can read the token of the registry proxy. This is a choice of the product.
- TLS interception: `microsandbox` sees the HTTPS traffic of the agent VM. A CA of `microsandbox` is in the guest. The effect on a client that pins a certificate is not tested.
- `lbhost` removes `known_hosts` at each new VM, and the client accepts the new host key (`accept-new`). This is a choice of the product.
- The scan of a VM for a secret (T4, T6) reads regular files under 1 MiB in `/root`, `/home`, `/etc`, `/tmp`, `/run`, `/opt` and `/var/log`, and `/proc/[0-9]*/environ`. It skips `/home/agent/.orca-remote` and `/var/lib/docker`. It has a time limit of 2 minutes. A leak in a bigger file, or in a skipped tree, is not found.
- The registry proxy is open to every public registry (product choice, as in [experiment 03](../03-registry-proxy/README.md)). A CONNECT to any host on port 443 gets a tunnel. The tunnel is a channel outside `network.allow`, limited to registry API paths. The test observes it and does not refuse it (T7, measure `registry-proxy-open-channel` = 1). The optional list `registry.pull` restricts it. A unit test covers the list (`TestPullListRefusesOtherHosts`) and the default (`TestNoPullListIsOpen`). The harness declares no list, so the harness does not test the restriction from end to end.
- The test of domain fronting relies on the trace endpoint of the CDN of `example.com` (`/cdn-cgi/trace`). The endpoint prints the host that served the request. Another declared domain needs another discriminator.
- The QUIC part of T7 runs only when `curl -V` in the VM shows HTTP/3. It did in this run. The UDP part uses NTP to one public IP and HTTP/3 to `1.1.1.1`. Other UDP ports and other targets are not tested.
- The code that this experiment copies from the earlier experiments is not shared. A fix here is not in the earlier experiments.

Not tested:

- TCP that is not HTTP.
- IPv6. This is a choice of the author: no IPv6 is available to test.
- DNS exfiltration. [Experiment 05](../05-mcp-secrets/DESIGN.md) covers it (T17). This experiment does not repeat it.
- A real LAN address of the Mac, and a host service that listens on `0.0.0.0`.
- The secret that `microsandbox` keeps in its state on the host. [Experiment 05](../05-mcp-secrets/README.md) checks it (T18).

## 4. Rerun

### 4.1 Requirements

- A Mac Apple Silicon (`aarch64`).
- `mise`, which installs Go from `mise.toml`.
- `microsandbox` 0.8.5 installed, with `msb` in the path.
- The Orca application installed, with its Linux server artifact. The artifact is there after Orca has connected once to an SSH host. The test reads it from the data directory of the application. The test needs the `orca` CLI of the application. By default, the CLI is `/Applications/Orca.app/Contents/Resources/bin/orca`, and the artifacts are in `~/Library/Application Support/orca/orcad-artifacts`. The variables `LB_E2E_ORCA_CLI` and `LB_E2E_ORCA_ARTIFACTS` replace these two paths.
- A network access to the Wolfi package sources, to Docker Hub (`alpine`) and to `example.com`. The build network is in [experiment 06](../06-managed-image/DESIGN.md#44-build-network).
- Free disk space on the host. The series builds two images and one `disk` volume of 4G (sparse).

### 4.2 Run

The `mise` tasks of this series are in `mise.toml` of this directory. Run them from this directory. The first time, run `mise trust` on the `mise.toml` files.

| Task | Effect |
|---|---|
| `mise run` | Runs the `e2e` series, then `cleanup`. |
| `mise run cleanup` | Removes everything that the series creates (see [4.3](#43-clean-up)). |
| `mise run test` | Runs the unit tests (no VM, no network). |
| `mise run lint` | Runs `gofmt`, `go vet` and the unit tests. |

The results go to `results/e2e/`. The flags, the result files, the statuses and the exit codes are in the [SDK README](../00-experimentations-sdk/README.md).

Run one experiment program at a time. The names of the VMs, images and volumes are fixed (`lb-e2e-*`).

The series changes two things outside its own directories, and it restores both at the end:

- It adds one line to the file `~/.microsandbox/ssh/authorized_keys` (the comment is `lb-e2e-login`).
- It starts a keeper, a daemon and SSH port forwards on the host.

It does not change `~/.ssh/config`. It does not save an environment in the Orca application (T3 counts the saved environments before and after).

Development option: the variable `LB_E2E_REUSE=1` reuses the images that a former run left loaded, and so skips the builds. The series does not use it. The official run builds both images.

### 4.3 Clean up

The program removes what it creates, also after a failed test (T9 removes the whole world). After a crash or Ctrl+C, run this task:

```text
mise run cleanup
```

It touches only the names of this series. It removes:

- the `lbhost` keeper and daemon, and the SSH port forwards, of a state directory `lb-e2e-*`
- the VMs `lb-e2e-*`
- the images `lb-e2e-*`
- the volumes `lb-e2e-*`
- the line `lb-e2e-login` in `~/.microsandbox/ssh/authorized_keys`
- the temporary directories `$TMPDIR/lb-e2e-*`

Other `lb-*` names are not touched.

### 4.4 Troubleshooting

| Sign | Cause and action |
|---|---|
| T3 fails at `deploy-orca-server` with "no Linux orcad artifact" | The Orca application has no Linux server artifact. Connect Orca once to an SSH host, then run again. |
| `lbhost up` or a test fails at the start because a name is in use | A former run stopped in a bad way. Run `mise run cleanup`. |
| `scp` of the Orca server shows exit code 1 | The test accepts it. It checks the size of the copied file in the VM. |
| A step of the series fails after a change of the Orca application | The server of the application may have a new version. Read the version in [RESULT.md](RESULT.md#1-context-of-the-run). |

Manual way:

```text
msb ls                                  # sandboxes: look for names that start with lb-e2e-
msb rm -f <name> [<name>...]            # stop and remove a sandbox
msb volume list                         # volumes: look for names that start with lb-e2e-
msb volume rm <name>                    # remove a volume
```

The command `msb rm -f` on the MCP VM blocked in one case, although it removed the VM ([RESULT.md](RESULT.md#2-run-history-and-design-fixes)). If it blocks, stop it with Ctrl+C, then check with `msb ls`.

## Appendix A. Glossary

| Term | Meaning |
|---|---|
| micro-VM, VM | A light virtual machine that runs a Linux guest. |
| host | The machine of the user. |
| ADE | The development environment of the user. Here it is Orca. |
| Orca | A desktop application that runs agents in worktrees. It connects to a remote machine over SSH. |
| orcad | The Linux server of Orca. Orca copies it into the remote machine and starts it. |
| worktree | A working directory of a Git repository, with its own branch. |
| managed image | An image that the project generates from the CUE. |
| volume | Storage that is not in the image. It keeps its data when the sandbox is destroyed. |
| `lbhost` | The host program of [experiment 04](../04-host-channel/README.md). It stands in for the future `la-boiste` command. |
| keeper | A host process that restarts the daemon of `lbhost`. |
| daemon | A host process of `lbhost`. It serves the vsock routes, the proxy and the SSH agent filter. |
| `lbguest` | The program of the guest that relays a port or a stream to the host over vsock. |
| vsock | A channel between the VM and the host. It does not use the network. |
| state directory | The directory of `lbhost` for one sandbox: `config.json`, `ssh_config`, `known_hosts`, keys and logs. |
| K1, K2 | Two throwaway SSH keys of the test agent. K1 is declared in the template. K2 is not declared. |
| TLS interception | A mode of `microsandbox` that decrypts HTTPS to check the domain name. |
| placeholder | A fake value that replaces a secret in a VM. `microsandbox` puts the real value in the requests to the allowed hosts only. |
| control | A case that must succeed, or a planted value that a scan must find. It proves that a check can fail. |

## Appendix B. References

- [DESIGN.md](DESIGN.md): requirements, architecture, template, runtime, tests and protocols.
- [RESULT.md](RESULT.md): run history, results, measures and conclusion.
- [Experiment SDK](../00-experimentations-sdk/README.md): flags, result files, statuses and exit codes.
- [Experiment 02](../02-build-image/README.md): the BuildKit builder.
- [Experiment 03](../03-registry-proxy/README.md): the registry proxy.
- [Experiment 04](../04-host-channel/README.md): the vsock channel, the filtered SSH agent, `lbhost` and `lbguest`.
- [Experiment 05](../05-mcp-secrets/README.md): the MCP server in its own VM.
- [Experiment 06](../06-managed-image/README.md): the managed image and its generator.
- [Experiment 07](../07-image-features/README.md): the `docker` feature.
- [Experiment 08](../08-persistence/README.md): the volumes and the clean stop.

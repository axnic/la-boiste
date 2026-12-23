# Verification status

This document gives the verification status of the statements about tests that the other pages do not keep. Each row is one statement. The other pages give only the behavior and the limits.

Columns:

- **Page**: the page that had the statement.
- **Statement**: the statement, short.
- **Status**: "Verified" and the command, the test or the experiment that shows it, or "Not verified".
- **To verify**: for "Not verified", the action that can verify it.

## How la boiste is tested

| Kind | Command | Needs msb | Host |
|---|---|---|---|
| Unit tests | `mise run ci` locally. In CI, `mise run ci:test` and `mise run ci:coverage`. | No | The CI runners `ubuntu-latest` and `macos-latest` (the default matrix of the reusable workflow `go.test.yaml`), and the Mac below. |
| VM tests and end-to-end tests | `mise run test:e2e`, `mise run test:vm`, `mise run test:mcp-vm`, `go test -tags vm ./internal/image` | Yes | One macOS Apple Silicon machine, msb 0.8.5. CI does not run them. |
| Manual runs | No script in the repository | Yes | The same Mac, msb 0.8.5. |

The unit tests use no MicroVM. A pass on the Linux runner shows that the Go code builds and its unit tests pass on Linux. It does not show that la boiste works on a Linux Host. The supported Hosts are in [Compatibility](../README.md#compatibility).

Commands:

- `mise run test:e2e`: the CLI against a real MicroVM (`internal/e2e`), then `mise run test:vm`.
- `mise run test:vm`: signing and volumes in a real MicroVM (`internal/runtime/sandbox`), then `examples/host-engine/acceptance.sh`.
- `mise run test:mcp-vm`: the MCP aggregator on real MicroVMs (`internal/toolset/mcp`).
- `go test -tags vm ./internal/image`: rebuild, local dotfiles and build secret (`internal/image/vm_test.go`).

A "manual run" is a run on a real MicroVM with no script in the repository. All runs on a MicroVM used one Apple Silicon Host and msb 0.8.5. Each ran once. The results have no statistics.

## Platforms and resources

| Page | Statement | Status | To verify |
|---|---|---|---|
| [Compatibility](../README.md#compatibility) | A Linux arm64 Host works. | Not verified. The `linux-arm64` archive runs `--version`, `--help`, `list` and `check` in containers (glibc 2.28 to 2.39), with no msb and no KVM. No MicroVM ran on Linux. | Run `mise run test:e2e` on a Linux arm64 Host with KVM. |
| [Compatibility](../README.md#compatibility) | A Linux x64 Host works. | Not verified. The `linux-amd64` archive runs `--version`, `--help`, `list` and `check` in emulated containers (glibc 2.28 to 2.39), with no msb and no KVM. No MicroVM ran on Linux. | Run `mise run test:e2e` on a Linux x64 Host with KVM. |
| [Compatibility](../README.md#compatibility) | An Intel Mac (macOS x64) works. | Not supported: the msb Go SDK has no library for `darwin/amd64`. | |
| [Compatibility](../README.md#compatibility) | A Windows Host (arm64 or x64) works. | Not supported: the CLI uses UNIX process calls. | |
| [Sandbox reference](sandbox/reference.md#harness-catalog) | The eight agent CLIs install in the image and answer `--version`. | Verified: [experiment 06](experimentations/06-managed-image/RESULT.md) | |
| [How to connect an ADE](sandbox/how-to-connect-an-ade.md) | The Orca server starts over `ssh -F <state directory>/ssh_config` and the `orca` CLI drives it. | Verified: [experiment 09](experimentations/09-end-to-end/RESULT.md) | |
| [How to connect an ADE](sandbox/how-to-connect-an-ade.md) | The Orca desktop application adds the host in its interface. | Not verified | Add the host in the Orca application and open a workspace. |
| [How to connect an ADE](sandbox/how-to-connect-an-ade.md) | An ADE other than Orca works. | Not verified | Connect another ADE (for example VS Code Remote SSH) with the `ssh_config` of the state directory. |
| [Sandbox reference](sandbox/reference.md) | The sandbox works with 2 CPUs and with 2G and 4G of memory. | Verified: `mise run test:e2e`, [experiment 09](experimentations/09-end-to-end/RESULT.md) | |
| [Sandbox reference](sandbox/reference.md#resources) | More than 2 CPUs, and a memory other than 2G and 4G. | Not verified | Start the quickstart with `resources: {cpus: 4, memory: "8G"}` and run an agent. |
| [Sandbox reference](sandbox/reference.md#resources) | Heavy uses: the server of an ADE, an agent CLI in a build. | Not verified | Start Orca with two agents and measure the memory. |
| [Sandbox reference](sandbox/reference.md) | The root disk size works. | Not verified | Start a sandbox with `resources: disk: "20G"` and check `df /`. |
| [Sandbox reference](sandbox/reference.md), [Daemon reference](daemon/reference.md) | The measures come from one run on one Host, with no statistics. | Verified once: manual runs and [experiments](experimentations/) | Run the measures several times on several Hosts. |
| [How to troubleshoot](cli/troubleshooting.md) | A full Host disk caused false build failures. | Verified: [experiment 06](experimentations/06-managed-image/RESULT.md) | |
| [Compatibility](../README.md#compatibility) | More than one Host. | Not verified | Run `mise run test:e2e` on a second Host. |
| [Compatibility](../README.md#compatibility) | La boiste works with msb 0.8.5, and the aim is all the msb 0.8.x versions. `check` does not compare the version. | Verified for 0.8.5 only. The other 0.8.x versions are not verified. | Run `mise run test:e2e` with each new msb release. |
| [About the technical choices](technical-choices.md) | Each choice comes from one run on one Host. | Verified once: [experiments](experimentations/) | |
| [About the technical choices](technical-choices.md) | smolvm on Linux. | Not verified | Run [experiment 01](experimentations/01-sandbox-vm/README.md) on a Linux Host. |

## Build and image

| Page | Statement | Status | To verify |
|---|---|---|---|
| [Reference of the boiste library](boiste-library.md), `boiste.cue` | The hosts, ports and paths of the forge and harness helpers. | Not verified: they come from the documentation of each product. | Start a sandbox with each helper, sign in, and use the harness or the forge. |
| [Reference of the boiste library](boiste-library.md), `mise.cue` | `mise.base` and `mise.npm` build a harness-only image. `mise.base` builds `packages` and public `https` dotfiles. `mise.tools` adds the tools (Node, GitHub tools with attestations). | Verified: manual closed builds on a MicroVM (`claude`; `node`; `ripgrep`; `gh`, `uv`, `jq`, `node`; `packages` and a public dotfiles repository). Without the R2 host or `release-assets.githubusercontent.com`, the build fails. Without `tuf-repo-cdn.sigstore.dev`, the attestations fail. | |
| [About the technical choices](technical-choices.md) | An open build cannot reach the Host and the local network. | Not verified | Run an open build with a `RUN` step that connects to the Host and to a private address. |
| [Tutorial: import dotfiles](sandbox/tutorial-import-dotfiles.md), [daily-driver](../examples/daily-driver/README.md) | The dotfiles path works with a throwaway local repository. | Verified: `go test -tags vm -run TestDotfilesLocal ./internal/image` | |
| [Tutorial: import dotfiles](sandbox/tutorial-import-dotfiles.md), [daily-driver](../examples/daily-driver/README.md) | A public `https` dotfiles repository builds. | Verified: manual closed build with `https://github.com/octocat/Hello-World` (no mise configuration in it) | Build with a real dotfiles repository that has a mise configuration. |
| [Tutorial: import dotfiles](sandbox/tutorial-import-dotfiles.md), [daily-driver](../examples/daily-driver/README.md) | A dotfiles URL with `ssh://` or `git@`. | Not verified | Build with an `ssh://` dotfiles URL. |
| [Tutorial: import dotfiles](sandbox/tutorial-import-dotfiles.md) | A private dotfiles repository. | Not verified | Build with a private repository and a build secret. |
| [custom-dockerfile](../examples/custom-dockerfile/README.md) | A `.dockerignore` file in a build context. | Not verified | Build the custom-dockerfile example with a `.dockerignore` that excludes a file, and check that the file is not in the context. |
| [custom-dockerfile](../examples/custom-dockerfile/README.md) | The `from: "<image>"` form. | Not verified | Start a sandbox with `image: from: "<reference>"`. |
| [custom-dockerfile](../examples/custom-dockerfile/README.md), [Tutorial: custom image](sandbox/tutorial-custom-image.md) | The pull of a base image follows the build list. Docker Hub needs `registry-1.docker.io`, `auth.docker.io` and `production.cloudfront.docker.com`. `# syntax=` needs the first two. | Verified: [experiment 02](experimentations/02-build-image/RESULT.md) and a manual run of the example | |
| [Tutorial: custom image](sandbox/tutorial-custom-image.md) | The build list of the tutorial comes from a test. | Verified: manual run | |
| `schema.cue` | Only the `env` source of a build secret. | Verified: `go test -tags vm -run TestBuildSecret ./internal/image` | Build with a `command` or a `file` source. |
| [rebuild in CLI commands](cli/commands.md) | `rebuild`: a build, a skip, the rebuild of a stale image, a failure with the tail of the log. The spinner, the time and the steps in a pseudo-terminal. | Verified: `go test -tags vm -run TestRebuild ./internal/image`, `mise run test:e2e`, manual run in a pseudo-terminal | |
| [rebuild in CLI commands](cli/commands.md) | The cut of a line to the width of the terminal. | Not verified | Run `rebuild` in a terminal of 60 columns. |

## CLI

| Page | Statement | Status | To verify |
|---|---|---|---|
| [CLI commands](cli/commands.md) | `plan`: the `mcp-servers` example on a first start (7 resources), a change of a secret source against a frozen start. | Verified: manual run, unit tests of `internal/plan` and `internal/render` | |
| [CLI commands](cli/commands.md) | `plan --all` on a started environment, `--color always` into a file, a narrow terminal. | Not verified | Run each case on a started quickstart. |
| [CLI commands](cli/commands.md) | Validation of changes with no terminal, partial IDs, all IDs, a network change, `n` and `y` at the terminal. | Verified: `mise run test:e2e` (approval by ID) and a manual run on a copy of the quickstart | |
| [CLI commands](cli/commands.md) | A copy of the quickstart with `git.sign` from a command: round 1 and round 2 with no terminal, and the command saved in `approved.json`. | Verified: manual run | |
| [CLI commands](cli/commands.md) | A terminal run with a command that feeds an image. | Not verified | Start the copy of the quickstart with `git.sign` from a command, in a terminal. |
| [CLI commands](cli/commands.md) | The IDs of commands on a real start, `rebuild` with IDs, agent variables other than `CLAUDECODE` and `AI_AGENT`. | Not verified: unit tests only | Start an environment with a `from: command:` value and no terminal. |
| [CLI design](cli/design.md) | A plan does not show a planted secret value. | Verified: unit tests of `internal/plan` | |
| [CLI design](cli/design.md) | A stop with no sync corrupted the cache of the container engine. | Verified: [experiment 08](experimentations/08-persistence/RESULT.md) | |
| [Host integration](cli/host-integration.md) | msb does not write an MCP secret in its state. | Verified: `mise run test:mcp-vm` | |
| [Troubleshooting](cli/troubleshooting.md) | `git` failed with "cannot run ssh-keygen" when the signing tool was missing. | Verified: [experiment 09](experimentations/09-end-to-end/RESULT.md) | |

## Network

| Page | Statement | Status | To verify |
|---|---|---|---|
| [About the security model](security-model.md), [Network reference](sandbox/network-reference.md) | The usual ways around the domain filter fail: direct IP, changed resolver, changed `/etc/hosts`, forged `Host` header, domain fronting, UDP outside DNS, QUIC. | Verified: [experiment 09](experimentations/09-end-to-end/RESULT.md), [experiment 01](experimentations/01-sandbox-vm/RESULT.md) | |
| [About the security model](security-model.md) | The sandbox does not reach the gateway, the Host name of msb, private addresses, the cloud metadata address, or a Toolset MicroVM. | Verified: [experiment 09](experimentations/09-end-to-end/RESULT.md), [experiment 05](experimentations/05-mcp-secrets/RESULT.md) | |
| [Network reference](sandbox/network-reference.md) | IPv6. | Not verified, by choice | Check `ip -6 addr` and an IPv6 connection in the sandbox. |
| [Network reference](sandbox/network-reference.md), [How to sign commits](sandbox/how-to-sign-commits.md) | TCP that is not HTTP. | Not verified | Allow a host on a TCP port that is not HTTP and connect with `nc`. |
| [README](../README.md#status), [How to work on a project](sandbox/how-to-work-on-a-project.md), [Network reference](sandbox/network-reference.md) | A clone and a push to a real forge over HTTPS, with the credential helper of [How to work on one of your projects](sandbox/how-to-work-on-a-project.md). | Verified: manual run on 2026-12-23 (binary `dev` built from the repository, quickstart with `GH_TOKEN` in `secrets`, `sendTo: ["github.com"]`). `git clone` of a private GitHub repository and `git push` of a new branch succeeded. The branch was on GitHub. The token was a broad `gh` token (scopes `repo`, `gist`, `workflow`, `read:org`), not a fine-grained token. | Repeat with a fine-grained token limited to one repository. |
| [README](../README.md#status), [How to work on a project](sandbox/how-to-work-on-a-project.md), [Architecture](architecture.md), [Network reference](sandbox/network-reference.md), [How to sign commits](sandbox/how-to-sign-commits.md), [Daemon](daemon/about.md), [daily-driver](../examples/daily-driver/README.md) | A clone and a push to a real forge over SSH. The runs used a forge on the Host through the vsock channel. | Not verified | Allow `github.com` on all ports and run `git push` over SSH to a throwaway repository. |
| [Network reference](sandbox/network-reference.md), [mcp-servers](../examples/mcp-servers/README.md) | A domain rule with a port other than 443, over TLS. | Not verified | Allow `host:8443` on a TLS server and connect. |
| [About the network](sandbox/network.md), [How to allow a domain](sandbox/how-to-allow-a-domain.md), [Network reference](sandbox/network-reference.md), `full-reference` | Wildcard, CIDR, private address, UDP and SSH rules. Only domain names are verified. | Not verified | Start a sandbox with each kind of rule and connect to an allowed and a refused destination. |
| [How to allow a domain](sandbox/how-to-allow-a-domain.md) | The DNS proxy did not answer a random subdomain of a declared domain. | Verified: [experiment 05](experimentations/05-mcp-secrets/RESULT.md) | |
| [How to allow a domain](sandbox/how-to-allow-a-domain.md) | A change of the allow list makes `start` create a new sandbox. | Verified by unit tests only (`TestSandboxStale` in `internal/environment`), not on a MicroVM | Change the list, run `start`, and check that the new rule works and a removed rule is refused. |
| [About the security model](security-model.md) | A client that pins a certificate, with the TLS interception. | Not verified | Run a client with a pinned certificate in the sandbox. |
| [Network reference](sandbox/network-reference.md) | Changes as root to `/etc/resolv.conf` and `/etc/hosts` have no effect on the filter. | Verified: [experiment 09](experimentations/09-end-to-end/RESULT.md) | |
| [Network reference](sandbox/network-reference.md) | One SSH forward, from the Host to the Orca server in the sandbox. | Verified: [experiment 09](experimentations/09-end-to-end/RESULT.md) | |
| [Network reference](sandbox/network-reference.md) | Remote SSH forwarding, from the sandbox to the Host. | Not verified | Run `ssh -R` through the `ssh_config` of the state directory. |
| [Network reference](sandbox/network-reference.md), [containers-and-registries](../examples/containers-and-registries/README.md) | The CA of msb in the containers of the sandbox. | Not verified | Run `curl https://<allowed host>` in a container of the sandbox engine. |
| [Network reference](sandbox/network-reference.md) | A registry API path to an undeclared domain got a tunnel and an inner 502. | Verified: [experiment 09](experimentations/09-end-to-end/RESULT.md) | |
| [Daemon reference](daemon/reference.md) | A route refused connection 226 and the next ones, with about 30 other connections. | Verified: [experiment 04](experimentations/04-host-channel/RESULT.md) | |

## Secrets

| Page | Statement | Status | To verify |
|---|---|---|---|
| [Secrets reference](sandbox/secrets.md) | The product tests found no real value in the frozen copy, the Daemon log, the state of msb, the `/proc` of the MicroVM and its files. | Verified: `mise run test:mcp-vm` | |
| [Secrets reference](sandbox/secrets.md) | The private SSH key is not in the sandbox. | Verified: `mise run test:vm` (`TestVMSigning`), [experiment 04](experimentations/04-host-channel/RESULT.md) | |
| [About the security model](security-model.md), [Secrets reference](sandbox/secrets.md), [secrets](../examples/secrets/README.md) | With a simulated agent, the real value reaches the allowed host in `Authorization: Bearer`, a custom header and `Authorization: Basic`. Root finds no real value. Another host gets nothing. | Verified: [experiment 10](experimentations/10-sandbox-secrets/RESULT.md), manual run of the secrets example | |
| [Secrets reference](sandbox/secrets.md) | A stdio server process that the msb SDK starts gets the placeholder. | Verified: [experiment 10](experimentations/10-sandbox-secrets/RESULT.md) | |
| [About the security model](security-model.md), [Secrets reference](sandbox/secrets.md), [secrets](../examples/secrets/README.md) | Secret placeholders in a real agent session, with a real GitHub token. | Not verified | Start the secrets example with a real token and let an agent call the API. |
| [Secrets reference](sandbox/secrets.md) | A real tool that checks the format of a key, with a shaped placeholder. | Not verified | Run the tool with a shaped placeholder. |
| [Secrets reference](sandbox/secrets.md), [How to work on a project](sandbox/how-to-work-on-a-project.md) | `git` over HTTPS with a placeholder in `Authorization: Basic`, through a credential helper. The sandbox gets the placeholder. msb puts the real token in the header that `git` builds, at `github.com`. | Verified: manual run on 2026-12-23 (binary `dev` built from the repository, quickstart with `GH_TOKEN` in `secrets`, `sendTo: ["github.com"]`). `$GH_TOKEN` in the sandbox was the placeholder `LB_PH_GH_TOKEN`, not the real value. The clone and the push of a private repository succeeded. Only this case is verified: not an agent session, not the reflection of the real value. | |
| [Secrets reference](sandbox/secrets.md) | An agent CLI that accepts an API key placeholder in `secrets`, for example `ANTHROPIC_API_KEY` for Claude Code. | Not verified | Start Claude Code with `ANTHROPIC_API_KEY` in `secrets` and run one prompt. |
| [Secrets reference](sandbox/secrets.md) | The reflection of the real value by an echo host. | Verified: [experiment 05](experimentations/05-mcp-secrets/RESULT.md) | |
| [Secrets reference](sandbox/secrets.md), [secrets](../examples/secrets/README.md) | A wildcard in `sendTo`, and HTTP/2. | Not verified | Declare `*.example.com` in `sendTo`; send a request over HTTP/2. |
| [Secrets reference](sandbox/secrets.md), [secrets](../examples/secrets/README.md) | A `sendTo` host that is a local HTTPS endpoint. | Not possible: msb needs port 443 and the CLI has no option for an upstream CA | |
| [Secrets reference](sandbox/secrets.md) | The places of the Host that the scan did not cover (binaries, libraries, cache, SSH files of msb). | Not verified | Scan these places for the real value. |
| [secrets](../examples/secrets/README.md) | An `env` value from a real `fnox`. | Not verified: a fake command stood for `fnox` | Start the example with `fnox` installed. |
| [About the security model](security-model.md), [mcp-servers](../examples/mcp-servers/README.md) | One session for each agent session keeps the state of a server apart; a server with a file shares it. | Verified: [experiment 12](experimentations/12-mcp-aggregator-full/RESULT.md) with `server-memory` | |
| [Host integration](cli/host-integration.md), [Daemon reference](daemon/reference.md), [rootless-podman](../examples/rootless-podman/README.md) | Real registry credentials, and a push that the proxy lets through. The push globs are checked with a stand-in registry. | Verified for the stand-in: `mise run test:vm` (`acceptance.sh`) | Push to a real registry with a real credential. |
| [containers-and-registries](../examples/containers-and-registries/README.md) | A push to `ghcr.io` with a real token. A private registry with a trusted TLS certificate. The push globs in that run. | Not verified: a `registry:2` in the sandbox and a fake token stood in; unit tests cover the globs | Push to `ghcr.io` with a real token. |

## Daemon, storage and ADE

| Page | Statement | Status | To verify |
|---|---|---|---|
| [Architecture](architecture.md) | The sandbox MicroVM stops at each stop. One msb removal command of a Toolset MicroVM did not return, but the MicroVM stopped. | Verified: `mise run test:e2e`, [experiment 09](experimentations/09-end-to-end/RESULT.md) | |
| [About the Daemon](daemon/about.md) | A second process (a supervisor) restarts the Daemon after each exit. | Verified for the experiment only ([experiment 04](experimentations/04-host-channel/RESULT.md)). The product has no such process: an SSH connection restarts the Daemon. | |
| [About the Daemon](daemon/about.md), [How to check and restart the Daemon](daemon/how-to-operate.md) | The time to restart the Daemon after a crash, through the `ProxyCommand`. | Not verified | Kill the Daemon and time the next `ssh`. |
| [Sandbox reference](sandbox/reference.md) | An owned volume and the SSH host key of the sandbox after a stop and start. | Not verified | Stop and start a sandbox, and check the volume and the host key. |
| [Sandbox reference](sandbox/reference.md) | The root file system is kept after a stop and a start. | Verified: run of msb ([experiment 08](experimentations/08-persistence/RESULT.md)) | |
| [How to recover after a crash](sandbox/how-to-recover-after-a-crash.md) | The writes of the last 3 seconds before a kill were lost. | Verified: [experiment 08](experimentations/08-persistence/RESULT.md) | |
| [How to recover after a crash](sandbox/how-to-recover-after-a-crash.md) | A procedure to remove a stale lock of an ADE. | Not verified | Kill the sandbox during an Orca session and remove the lock. |
| [How to connect an ADE](sandbox/how-to-connect-an-ade.md) | The Orca server starts with 3G and 4G. With 4G, 604 MB with two agents. With 2G, unknown. | Verified for 3G and 4G: [experiment 09](experimentations/09-end-to-end/RESULT.md) | Start Orca in a sandbox with 2G. |
| [How to sign commits](sandbox/how-to-sign-commits.md) | Signing with an in-memory SSH agent on the Host. | Verified: `mise run test:vm` (`TestVMSigning`) | |
| [How to sign commits](sandbox/how-to-sign-commits.md) | Secretive and Touch ID. | Not verified | Sign a commit from the sandbox with a Secretive key. |
| [How to run parallel agents](sandbox/how-to-run-parallel-agents.md) | Several agents at the same time in one sandbox. | Not verified: the runs used one worktree and one compose project | Follow the guide with two worktrees and two agents. |
| [Sandbox reference](sandbox/reference.md#storage) | The characters and the length of a volume name that msb accepts. | Not verified | Create volumes with long names and special characters. |
| [Sandbox composition](sandbox/composition.md) | The agent has no other path to root with `podman`. | Not verified | Audit the setuid files and the groups of the `podman` image. |
| [private-network](../examples/private-network/README.md) | `plan` marks the rule `[local]`; the MCP server reaches a fake API on the Host and the sandbox does not; the kubeconfig mount is read-only (`EROFS`). | Verified: manual run with a fake API | |
| [private-network](../examples/private-network/README.md) | A real cluster, a real Kubernetes MCP server, TLS of the cluster API with a private CA. | Not verified | Start the example against a real cluster. |
| [rootless-podman](../examples/rootless-podman/README.md) | A container that listens on a port, and container networking (`slirp4netns`). | Not verified | Run `podman run -p` in the sandbox and connect. |
| [fish-shell](../examples/fish-shell/README.md) | Dotfiles that replace the fish configuration. | Not verified | Build the fish-shell example with dotfiles that ship `config.fish`. |

## Agents and MCP

| Page | Statement | Status | To verify |
|---|---|---|---|
| [README](../README.md#status), [How to sign in to Claude Code](sandbox/how-to-sign-in-to-claude-code.md), [Sandbox composition](sandbox/composition.md), [quickstart](../examples/quickstart/README.md), [daily-driver](../examples/daily-driver/README.md) | The first part of the sign-in of Claude Code in the quickstart: the CLI runs, the sign-in URL shows, the Claude domains answer. | Verified: manual run on 2026-12-23 (binary `dev` built from the repository). `whoami` gave `agent`. `claude --version` gave `2.1.356`. `claude auth login` showed the URL `https://claude.ai/oauth/authorize?...`. `claude auth status` gave `loggedIn: false` before the sign-in. `claude.ai`, `api.anthropic.com` and `platform.claude.com` answered over HTTPS. `example.org` did not resolve. | |
| [README](../README.md#status), [How to sign in to Claude Code](sandbox/how-to-sign-in-to-claude-code.md), [Sandbox composition](sandbox/composition.md), [quickstart](../examples/quickstart/README.md), [daily-driver](../examples/daily-driver/README.md) | The end of the sign-in of an agent CLI (the code pasted) and a real agent session with a prompt, also for Claude Code. The Claude domains come from the documentation of Claude Code. | Not verified | Sign in to Claude Code in the quickstart and run one prompt. |
| [Sandbox reference](sandbox/reference.md#harness-catalog) | The agent CLI `goose` in a session. | Not verified: it installs and answers `--version` ([experiment 06](experimentations/06-managed-image/RESULT.md)) | Run a goose session in a sandbox. |
| [agents](../examples/agents/README.md) | The agents example starts on a MicroVM. | Not verified: `la-boiste check` only | Run `la-boiste start` on the example. |
| [mcp-servers](../examples/mcp-servers/README.md) | A real agent CLI on the URL of the MCP aggregator, the URL in each of the eight CLIs, the limit on the length of a tool name. | Partly verified: `claude mcp list` shows the aggregator as connected (manual run) | Ask an agent to call a tool of the aggregator. |
| [mcp-servers](../examples/mcp-servers/README.md) | `curl` and `mcpdo` clients list the prefixed tools, prompts and resources; the `memory` server is real. | Verified: manual run, `mise run test:mcp-vm` | |
| [mcp-servers](../examples/mcp-servers/README.md) | The real GitHub and Grafana MCP servers, their default commands, the flag `-address` of `mcp-grafana`. | Not verified: the `server-everything` image stood in | Start the example with the real images. |
| [Network reference](sandbox/network-reference.md#mcp) | MCP: the protocol version `2025-11-25`; a subscription after a restart of the server; a storage of a server for each client session. | Verified for `2025-11-25` ([experiment 12](experimentations/12-mcp-aggregator-full/RESULT.md)); the rest not verified | Restart a server during a subscription. |
| [Network reference](sandbox/network-reference.md#mcp) | MCP aggregator failures: a stop of a server MicroVM, a long outage, a limit on the sessions for each server. | Not verified | Stop a server MicroVM during a session. |
| [Network reference](sandbox/network-reference.md#mcp) | A file mount for an MCP server. | Not verified | Start an MCP server with a `file` mount and read the file. |
| [Network reference](sandbox/network-reference.md#registry-proxy) | A private container registry. | Not verified: only anonymous Docker Hub | Pull from a private registry with a credential. |
| [Known limits](security-model.md#known-limits) | A domain that resolves to a private address. | Not verified; `plan` cannot mark it | Allow a domain that resolves to `10.0.0.1` and connect. |

## See also

- [Compatibility](../README.md#compatibility)
- [Experimentations](experimentations/)

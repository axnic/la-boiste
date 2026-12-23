# Verification status

> **In short.** Every MicroVM run used one Apple Silicon Mac with msb 0.8.5, and each ran once. Verified on a MicroVM: the blocked paths around the network filter, no route to the Host, the secret placeholders with a simulated agent, `git` clone and push over HTTPS with a placeholder token, the start of the sign-in of Claude Code, the MCP aggregator, signing through the SSH agent filter, `git` clone and push over SSH with a deploy key, two environments at once. Verified: IP, CIDR and UDP rules, and domain rules on SSH, telnet, IMAPS and NTP with strict mode off. Not seen: IPv6 egress. Not verified: Linux, a full agent session with a prompt, VS Code, `git` push over SSH with a key of a user account, HTTP/2 with a secret.
>
> Sections: [How la boiste is tested](#how-la-boiste-is-tested), [Platforms and resources](#platforms-and-resources), [Build and image](#build-and-image), [CLI](#cli), [Network](#network), [Secrets](#secrets), [Daemon, storage and ADE](#daemon-storage-and-ade), [Agents and MCP](#agents-and-mcp).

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

Summary: macOS on Apple Silicon with msb 0.8.5 is the only tested Host. Linux archives run without a MicroVM only. Intel Macs and Windows are not supported.

| Page | Statement | Status | To verify |
|---|---|---|---|
| [Compatibility](../README.md#compatibility) | A Linux arm64 Host works. | Not verified. The `linux-arm64` archive runs `--version`, `--help`, `list` and `check` in containers (glibc 2.28 to 2.39), with no msb and no KVM. No MicroVM ran on Linux. | Run `mise run test:e2e` on a Linux arm64 Host with KVM. |
| [Compatibility](../README.md#compatibility) | A Linux x64 Host works. | Not verified. The `linux-amd64` archive runs `--version`, `--help`, `list` and `check` in emulated containers (glibc 2.28 to 2.39), with no msb and no KVM. No MicroVM ran on Linux. | Run `mise run test:e2e` on a Linux x64 Host with KVM. |
| [Compatibility](../README.md#compatibility) | An Intel Mac (macOS x64) works. | Not supported: the msb Go SDK has no library for `darwin/amd64`. | |
| [Compatibility](../README.md#compatibility) | A Windows Host (arm64 or x64) works. | Not supported: the CLI uses UNIX process calls. | |
| [Sandbox reference](sandbox/reference.md#harness-catalog) | The eight agent CLIs install in the image and answer `--version`. | Verified: [experiment 06](experimentations/06-managed-image/RESULT.md) | |
| [How to connect an ADE](sandbox/how-to-connect-an-ade.md) | The Orca server starts over `ssh -F <state directory>/ssh_config` and the `orca` CLI drives it. | Verified: [experiment 09](experimentations/09-end-to-end/RESULT.md) | |
| [How to connect an ADE](sandbox/how-to-connect-an-ade.md) | The Orca desktop application adds the host in its interface. | Not verified | Add the host in the Orca application and open a workspace. |
| [How to connect an ADE](sandbox/how-to-connect-an-ade.md#vs-code-remote-ssh) | An ADE other than Orca works, for example VS Code Remote-SSH with `remote.SSH.configFile` and `remote.SSH.localServerDownload`. | Not verified. The VS Code settings and hosts come from its documentation. | Connect VS Code with the `ssh_config` of the state directory and `remote.SSH.localServerDownload: always`. |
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

Summary: closed builds with the `boiste.mise` lists are verified for the harnesses, Node, `gh`, `uv`, `jq`, `ripgrep`, `packages` and public dotfiles. Python from mise, private and `ssh://` dotfiles, and an open build that tries the Host are not verified.

| Page | Statement | Status | To verify |
|---|---|---|---|
| [Reference of the boiste library](boiste-library.md), `boiste.cue` | The hosts, ports and paths of the forge and harness helpers. | Not verified: they come from the documentation of each product. | Start a sandbox with each helper, sign in, and use the harness or the forge. |
| [Reference of the boiste library](boiste-library.md), `mise.cue` | `mise.base` and `mise.npm` build a harness-only image. `mise.base` builds `packages` and public `https` dotfiles. `mise.tools` adds the tools (Node, GitHub tools with attestations). | Verified: manual closed builds on a MicroVM (`claude`; `node`; `ripgrep`; `gh`, `uv`, `jq`, `node`; `packages` and a public dotfiles repository). Without the R2 host or `release-assets.githubusercontent.com`, the build fails. Without `tuf-repo-cdn.sigstore.dev`, the attestations fail. `python` is not verified. | Build with `tools: {python: "3.13"}` and the three lists. |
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

Summary: `plan`, `check`, the validation of changes and `rebuild` are verified by unit tests and manual runs. Some terminal cases are not verified.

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

Summary: the usual ways around the filter fail, the sandbox has no route to the Host, and HTTPS to a declared domain works. Domain rules on a port other than 443 and on UDP work with strict mode off. IP, CIDR and UDP rules work. TLS on a port other than 443 is not intercepted. No IPv6 egress was seen. Wildcard rules are not verified.

| Page | Statement | Status | To verify |
|---|---|---|---|
| [About the security model](security-model.md), [Network reference](sandbox/network-reference.md) | The usual ways around the domain filter fail: direct IP, changed resolver, changed `/etc/hosts`, forged `Host` header, domain fronting, UDP outside DNS, QUIC. | Verified: [experiment 09](experimentations/09-end-to-end/RESULT.md), [experiment 01](experimentations/01-sandbox-vm/RESULT.md) | |
| [About the security model](security-model.md) | The sandbox does not reach the gateway, the Host name of msb, private addresses, the cloud metadata address, or a Toolset MicroVM. | Verified: [experiment 09](experimentations/09-end-to-end/RESULT.md), [experiment 05](experimentations/05-mcp-secrets/RESULT.md) | |
| [Network reference](sandbox/network-reference.md#rules), [Known limits](security-model.md#known-limits) | IPv6: no egress. | Verified: manual run on 2026-12-23 (quickstart, binary built from the repository, msb 0.8.5). `eth0` had a link-local address only (`fe80::…`, `/proc/net/if_inet6`). `net.ipv6.conf.all.disable_ipv6 = 0`. `curl -6 https://[2606:4700:4700::1111]/` failed (curl exit 7). `curl -6 https://github.com` failed (curl exit 6). The image has no `ip` and no `nc`. | Repeat on Linux, and on a Host with an IPv6 network. |
| [Network reference](sandbox/network-reference.md#strict-mode), [Known limits](security-model.md#known-limits), [How to allow a domain](sandbox/how-to-allow-a-domain.md) | A domain rule on a port other than 443, or on UDP, with strict mode off: SSH (`chat.shazow.net:22`, `github.com:22`), telnet (`towel.blinkenlights.nl:23`), IMAPS (`imap.gmail.com:993`), NTP (`time.cloudflare.com:123/udp`). With strict mode on, the same rules fail. | Verified: manual run on 2026-12-23 (binary built from the repository, msb 0.8.5, auto mode). The matrix and the bare msb CLI check are in [Strict mode](sandbox/network-reference.md#strict-mode). | Test a database protocol, for example PostgreSQL on port 5432. |
| [Network reference](sandbox/network-reference.md#strict-mode) | IP and CIDR rules (TCP 22, UDP 123) work in both modes. TLS on a port other than 443 is not intercepted (real certificate of Google on 993). | Verified: manual run on 2026-12-23, msb 0.8.5. | Test a CIDR block with a private range. |
| [README](../README.md#status), [How to work on a project](sandbox/how-to-work-on-a-project.md), [Network reference](sandbox/network-reference.md) | A clone and a push to a real forge over HTTPS, with the credential helper of [How to work on one of your projects](sandbox/how-to-work-on-a-project.md). | Verified: manual run on 2026-12-23 (binary built from the repository, msb 0.8.5, quickstart with `GH_TOKEN` in `secrets`, `sendTo: ["github.com"]`). `git clone` of a private GitHub repository and `git push` of a new branch succeeded. The branch was on GitHub. The token was a broad `gh` token (scopes `repo`, `gist`, `workflow`, `read:org`), not a fine-grained token. | Repeat with a fine-grained token limited to one repository. |
| [README](../README.md#status), [How to work on a project](sandbox/how-to-work-on-a-project.md), [Network reference](sandbox/network-reference.md), [How to sign commits](sandbox/how-to-sign-commits.md), [Daemon](daemon/about.md), [daily-driver](../examples/daily-driver/README.md) | SSH authentication through the filtered agent, and `git clone`, a commit and `git push` over SSH to a real forge. | Verified: manual run on 2026-12-23 (binary built from the repository, msb 0.8.5). `git.sign` held a throwaway ed25519 public key. The private key was in a private ssh-agent on the Host (`SSH_AUTH_SOCK` of the Daemon). Rules: `github.com:22` and `chat.shazow.net:22` (strict mode off). `ssh-add -L` listed only the declared key. `ssh -N` to a public ssh-chat server: "Authenticated using publickey". To GitHub, the public key was a deploy key with write access to a throwaway repository: "You've successfully authenticated". `git clone`, a commit and `git push` over SSH worked, the commit arrived on the remote, and the delete of the remote branch worked. Consequence: the filter signs any data, so the declared key authenticates on every server where it is registered. | Test a key registered on a user account, other forges, and a push through a rule by IP. |
| [CLI commands](cli/commands.md#ssh), [Network reference](sandbox/network-reference.md#unknown) | `la-boiste ssh -R` (remote forward). | Verified, does not work (manual run on 2026-12-23, msb 0.8.5): the msb SSH server answers "remote port forwarding failed". Only `-L` works. | |
| [How to sign commits](sandbox/how-to-sign-commits.md) | `git commit` and `git commit -S` sign with `openssh-keygen` in `packages`; the signature verifies on the Host. | Verified: manual run on 2026-12-23, msb 0.8.5. The commit object had a `gpgsig`. `ssh-keygen -Y verify -f <allowed_signers> -I <principal> -n git -s <sig> < <payload>` gave `Good "git" signature`, and a changed payload failed. Without the package: `error: cannot run ssh-keygen: No such file or directory`. In the sandbox, `git log --format=%G?` showed `N`. | |
| [How to sign commits](sandbox/how-to-sign-commits.md#limits) | `/run/lb/ssh-agent.sock` after `stop` then `start`. | Seen once: the socket was owned by root with mode 0600, and `ssh-add -L` answered "Error connecting to agent: Permission denied". A second `stop` and `start` gave `agent:agent`. Cause known: `/run` is on the persistent disk of the MicroVM, so the socket of the previous boot stayed. Provision changed the owner of the old socket, and the new relay made it again as root with mode 0600. The code now removes the old socket when the relay starts. Verified 2026-12-23 (msb 0.8.5, macOS arm64): one check and 5 `stop` and `start` cycles of an environment with `git.sign` and a filtered agent. Each time the socket was owned by user `agent` (uid 1000, mode `srw-------`), made again at each start (uptime of the MicroVM 0 min), and `ssh-add -l` as `agent` listed the declared key. The defect was intermittent and was not reproduced with the old binary: the result is a strong sign, not a proof. | Not known: more cycles, or the old binary, to reproduce the defect. |
| [About the network](sandbox/network.md), [How to allow a domain](sandbox/how-to-allow-a-domain.md), [Network reference](sandbox/network-reference.md), `full-reference` | Wildcard rules and private address rules. | Not verified | Start a sandbox with each kind of rule and connect to an allowed and a refused destination. |
| [How to allow a domain](sandbox/how-to-allow-a-domain.md), [Network reference](sandbox/network-reference.md#rules) | The DNS proxy did not answer a random subdomain of a declared domain. It did not forward an undeclared name, or a random subdomain of a declared name, to its upstream resolver. | Verified in an MCP server MicroVM: [experiment 05](experimentations/05-mcp-secrets/RESULT.md) (T17), with a logging DNS server as the upstream resolver. Verified in the image of a sandbox on 2026-12-23 (msb 0.8.5, macOS arm64): `msb run <image> --no-net --net-rule allow@github.com:tcp:443 --dns-nameserver 127.0.0.1:<port>`, because la boiste has no setting for the upstream resolver. The upstream resolver was a logging DNS server on 127.0.0.1 of the Host. The declared name `github.com` reached it (type A). None of these reached it, and all got ENOTFOUND: an undeclared name, a marked subdomain of `github.com`, an undeclared name with a long label, a TXT query, and a query sent directly to `8.8.8.8:53`. A query from the sandbox to `127.0.0.1:15353` of the Host got ECONNREFUSED. The test used the msb CLI with the same rules and DNS settings as la boiste, not the Daemon of la boiste. Strict mode on, one rule set only. | Not known: the Daemon of la boiste (not the msb CLI), strict mode off, other rule sets. |
| [How to allow a domain](sandbox/how-to-allow-a-domain.md) | A change of the allow list makes `start` create a new sandbox. | Verified by unit tests only (`TestSandboxStale` in `internal/environment`), not on a MicroVM | Change the list, run `start`, and check that the new rule works and a removed rule is refused. |
| [About the security model](security-model.md) | A client that pins a certificate, with the TLS interception. | Not verified | Run a client with a pinned certificate in the sandbox. |
| [Network reference](sandbox/network-reference.md) | Changes as root to `/etc/resolv.conf` and `/etc/hosts` have no effect on the filter. | Verified: [experiment 09](experimentations/09-end-to-end/RESULT.md) | |
| [Network reference](sandbox/network-reference.md) | One SSH forward, from the Host to the Orca server in the sandbox. | Verified: [experiment 09](experimentations/09-end-to-end/RESULT.md) | |
| [CLI commands](cli/commands.md#ssh) | Code in and out with no forge: `git push` from the Host to a bare repository in the sandbox, a branch from the agent, `git fetch` of that branch on the Host, and `tar` in both directions through the `ssh_config` of the state directory. | Verified: manual run on 2026-12-23 (quickstart, binary built from the repository, msb 0.8.5). The image has no `rsync`. | |
| [CLI commands](cli/commands.md#ssh) | Local port forwarding with `la-boiste ssh <name> -L <port>:localhost:<port>`. | Verified (manual run on 2026-12-23, msb 0.8.5): `la-boiste ssh second -L 18080:127.0.0.1:8000 -- <cmd>` with `python -m http.server 8000 --bind 127.0.0.1` in the sandbox. `curl http://127.0.0.1:18080/index.html` on the Host returned the page. Not tested: VS Code Remote-SSH and a real ADE. | Connect an ADE through the `ssh_config` of the state directory. |
| [Network reference](sandbox/network-reference.md), [containers-and-registries](../examples/containers-and-registries/README.md) | The CA of msb in the containers of the sandbox. | Not verified | Run `curl https://<allowed host>` in a container of the sandbox engine. |
| [Network reference](sandbox/network-reference.md#errors-that-a-client-sees), [How to allow a domain](sandbox/how-to-allow-a-domain.md) | Python, `uv` and `pip` in the sandbox trust the CA of msb. The hosts that `uv` needs to download a Python. | Not verified. The image sets no CA variable for them. | Run `uv sync` and `pip install` against PyPI in a sandbox with `tools: {python, uv}`. |
| [Network reference](sandbox/network-reference.md) | A registry API path to an undeclared domain got a tunnel and an inner 502. | Verified: [experiment 09](experimentations/09-end-to-end/RESULT.md) | |
| [Daemon reference](daemon/reference.md) | A route refused connection 226 and the next ones, with about 30 other connections. | Verified: [experiment 04](experimentations/04-host-channel/RESULT.md) | |

## Secrets

Summary: placeholders work in `Authorization: Bearer`, a custom header and `Authorization: Basic`, also for `git` over HTTPS. Root finds no real value. A real agent session with a placeholder, an agent CLI with an API key placeholder, and HTTP/2 are not verified.

| Page | Statement | Status | To verify |
|---|---|---|---|
| [Secrets reference](sandbox/secrets.md) | The product tests found no real value in the frozen copy, the Daemon log, the state of msb, the `/proc` of the MicroVM and its files. | Verified: `mise run test:mcp-vm` | |
| [Secrets reference](sandbox/secrets.md) | The private SSH key is not in the sandbox. | Verified: `mise run test:vm` (`TestVMSigning`), [experiment 04](experimentations/04-host-channel/RESULT.md) | |
| [About the security model](security-model.md), [Secrets reference](sandbox/secrets.md), [secrets](../examples/secrets/README.md) | With a simulated agent, the real value reaches the allowed host in `Authorization: Bearer`, a custom header and `Authorization: Basic`. Root finds no real value. Another host gets nothing. | Verified: [experiment 10](experimentations/10-sandbox-secrets/RESULT.md), manual run of the secrets example | |
| [Secrets reference](sandbox/secrets.md) | A stdio server process that the msb SDK starts gets the placeholder. | Verified: [experiment 10](experimentations/10-sandbox-secrets/RESULT.md) | |
| [About the security model](security-model.md), [Secrets reference](sandbox/secrets.md), [secrets](../examples/secrets/README.md) | Secret placeholders in a real agent session, with a real GitHub token. | Not verified | Start the secrets example with a real token and let an agent call the API. |
| [Secrets reference](sandbox/secrets.md) | A real tool that checks the format of a key, with a shaped placeholder. | Not verified | Run the tool with a shaped placeholder. |
| [Secrets reference](sandbox/secrets.md), [How to work on a project](sandbox/how-to-work-on-a-project.md) | `git` over HTTPS with a placeholder in `Authorization: Basic`, through a credential helper. The sandbox gets the placeholder. msb puts the real token in the header that `git` builds, at `github.com`. | Verified: manual run on 2026-12-23 (binary built from the repository, msb 0.8.5, quickstart with `GH_TOKEN` in `secrets`, `sendTo: ["github.com"]`). `$GH_TOKEN` in the sandbox was the placeholder `LB_PH_GH_TOKEN`, not the real value. The clone and the push of a private repository succeeded. Only this case is verified: not an agent session, not the reflection of the real value. | |
| [Secrets reference](sandbox/secrets.md) | An agent CLI that accepts an API key placeholder in `secrets`, for example `ANTHROPIC_API_KEY` for Claude Code, with `api.anthropic.com` as the only Claude host. The sign-in of Codex with a device code, a forwarded callback port or an API key. | Not verified. The hosts and the commands come from the documentation of Claude Code and of Codex. | Start Claude Code with `ANTHROPIC_API_KEY` in `secrets`, only `api.anthropic.com:443` allowed, and run one prompt. Sign in to Codex with `codex login --device-auth`. |
| [Secrets reference](sandbox/secrets.md#limits) | The `curl` command that checks if a host sends a header back. The content of `auth.json` of Codex in API key mode. | Not verified on a MicroVM. `auth.json`: from the source of Codex. | Run the command against a host that echoes the request headers. Run `codex login --with-api-key` with a placeholder and read `auth.json`. |
| [Secrets reference](sandbox/secrets.md) | The reflection of the real value by an echo host. | Verified: [experiment 05](experimentations/05-mcp-secrets/RESULT.md) | |
| [Secrets reference](sandbox/secrets.md), [secrets](../examples/secrets/README.md) | A wildcard in `sendTo`, and HTTP/2. | Not verified | Declare `*.example.com` in `sendTo`; send a request over HTTP/2. |
| [Secrets reference](sandbox/secrets.md), [secrets](../examples/secrets/README.md) | A `sendTo` host that is a local HTTPS endpoint. | Not possible: msb needs port 443 and the CLI has no option for an upstream CA | |
| [Secrets reference](sandbox/secrets.md) | The places of the Host that the scan did not cover (binaries, libraries, cache, SSH files of msb). | Not verified | Scan these places for the real value. |
| [secrets](../examples/secrets/README.md) | An `env` value from a real `fnox`. | Not verified: a fake command stood for `fnox` | Start the example with `fnox` installed. |
| [About the security model](security-model.md), [mcp-servers](../examples/mcp-servers/README.md) | One session for each agent session keeps the state of a server apart; a server with a file shares it. | Verified: [experiment 12](experimentations/12-mcp-aggregator-full/RESULT.md) with `server-memory` | |
| [Host integration](cli/host-integration.md), [Daemon reference](daemon/reference.md), [rootless-podman](../examples/rootless-podman/README.md) | Real registry credentials, and a push that the proxy lets through. The push globs are checked with a stand-in registry. | Verified for the stand-in: `mise run test:vm` (`acceptance.sh`) | Push to a real registry with a real credential. |
| [containers-and-registries](../examples/containers-and-registries/README.md) | A push to `ghcr.io` with a real token. A private registry with a trusted TLS certificate. The push globs in that run. | Not verified: a `registry:2` in the sandbox and a fake token stood in; unit tests cover the globs | Push to `ghcr.io` with a real token. |

## Daemon, storage and ADE

Summary: the stop of the MicroVM, signing, SSH authentication and push with the declared key, the flows without a forge over the `ssh_config` and two environments at once are verified. VS Code, Secretive and several agents in one sandbox are not.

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
| [How to run parallel agents](sandbox/how-to-run-parallel-agents.md#limits), [Known limits](security-model.md#known-limits) | Two environments at once, with the same volume names: isolated files and networks, different host names, one Daemon for each, and a stop of one leaves the other running. | Verified: manual run on 2026-12-23, msb 0.8.5 (`quickstart` and `second`, volumes `work` and `claude`). The `~/work` of the second was empty while the first held its files. The first reached GitHub over SSH and not PyPI, the second reached PyPI and not GitHub. | Test the memory pressure of two machines of 4G, the same Boistefile name in two folders, and an agent that tries to reach the other environment (the MicroVMs share the Host). |
| [Sandbox reference](sandbox/reference.md#storage) | The characters and the length of a volume name that msb accepts. | Not verified | Create volumes with long names and special characters. |
| [Sandbox composition](sandbox/composition.md) | The agent has no other path to root with `podman`. | Not verified | Audit the setuid files and the groups of the `podman` image. |
| [private-network](../examples/private-network/README.md) | `plan` marks the rule that opens the local network (now `# opens the local network`); the MCP server reaches a fake API on the Host and the sandbox does not; the kubeconfig mount is read-only (`EROFS`). | Verified: manual run with a fake API | |
| [private-network](../examples/private-network/README.md) | A real cluster, a real Kubernetes MCP server, TLS of the cluster API with a private CA. | Not verified | Start the example against a real cluster. |
| [rootless-podman](../examples/rootless-podman/README.md) | A container that listens on a port, and container networking (`slirp4netns`). | Not verified | Run `podman run -p` in the sandbox and connect. |
| [fish-shell](../examples/fish-shell/README.md) | Dotfiles that replace the fish configuration. | Not verified | Build the fish-shell example with dotfiles that ship `config.fish`. |

## Agents and MCP

Summary: the eight agent CLIs install. The first part of the sign-in of Claude Code is verified, the end and a real session are not. The MCP aggregator is verified with `curl`, `mcpdo` and `claude mcp list`.

| Page | Statement | Status | To verify |
|---|---|---|---|
| [README](../README.md#status), [How to sign in to Claude Code](sandbox/how-to-sign-in-to-claude-code.md), [Sandbox composition](sandbox/composition.md), [quickstart](../examples/quickstart/README.md), [daily-driver](../examples/daily-driver/README.md) | The first part of the sign-in of Claude Code in the quickstart: the CLI runs, the sign-in URL shows, the Claude domains answer. | Verified: manual run on 2026-12-23 (binary built from the repository, msb 0.8.5). `whoami` gave `agent`. `claude --version` gave `2.1.356`. `claude auth login` showed the URL `https://claude.ai/oauth/authorize?...`. `claude auth status` gave `loggedIn: false` before the sign-in. `claude.ai`, `api.anthropic.com` and `platform.claude.com` answered over HTTPS. `example.org` did not resolve. | |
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

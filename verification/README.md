# Verification status

Records of the tests, frozen on 2026-12-30. The names in the column "Page" are pages of the documentation of that date.

> **In short.** Every MicroVM run used one Apple Silicon Mac. Most used msb 0.8.5. The msb update test and the end-to-end tests of 2026-12-26 used 0.8.7. Verified on a MicroVM: the blocked paths around the network filter (strict mode on, with a prototype), no route to the Host, the secret placeholders with a simulated agent, `git` clone and push over HTTPS with a placeholder token, MCP servers in MicroVMs and on the Host (test clients and Claude Code), signing through the SSH agent filter, `git` clone and push over SSH with a deploy key, two sandboxes at once. Seen, no command recorded: the sign-in of Claude Code and a session with a prompt, the flows without a forge, and IP, CIDR and UDP rules. Verified: domain rules on SSH, telnet, IMAPS and NTP with strict mode off. Not seen: IPv6 egress. Not known: Linux, VS Code, the sign-in of Codex, a real agent session with a placeholder, `git` push over SSH with a key of a user account, HTTP/2 with a secret.
>
> Sections: [How la boiste is tested](#how-la-boiste-is-tested), [Platforms and resources](platforms.md#tested-platforms-and-resources), [Build and image](build.md#tested-build-and-image), [CLI](cli.md#tested-cli), [Network](network.md#tested-network), [Secrets](secrets.md#tested-secrets), [Daemon, storage and ADE](daemon.md#tested-daemon-storage-and-ade), [Agents and MCP](agents.md#tested-agents-and-mcp).

This document gives the verification status of the statements about tests that the other pages do not keep. Each row is one statement. The other pages give only the behavior and the limits.

Columns:

- **Page**: the page that had the statement.
- **Statement**: the statement, short.
- **Status**: "Verified" and the command, the test or the experiment that shows it, or "Not known". A manual run has its command in the cell. A manual run with no recorded command is "Seen, no command recorded": the cell keeps what was seen. It is not "Verified", and it is not "Not known".
- **To verify**: for "Not known", the action that can verify it.

## How la boiste is tested

| Kind | Command | Needs msb | Host |
|---|---|---|---|
| Unit tests | `mise run ci` locally. In CI, `mise run ci:test` and `mise run ci:coverage`. | No | The CI runners `ubuntu-latest` and `macos-latest` (the default matrix of the reusable workflow `go.test.yaml`), and the Mac below. |
| VM tests and end-to-end tests | `mise run test:e2e`, `mise run test:vm`, `mise run test:mcp-vm`, `go test -tags vm ./internal/image` | Yes | One macOS Apple Silicon machine, msb 0.8.5 or 0.8.7. CI does not run them. |
| Manual runs | No script in the repository | Yes | The same Mac. Each row gives the msb version if it is known. |

The unit tests use no MicroVM. A pass on the Linux runner shows that the Go code builds and its unit tests pass on Linux. It does not show that la boiste works on a Linux Host. The supported Hosts are in Compatibility.

Commands:

- `mise run test:e2e`: the CLI against a real MicroVM (`internal/e2e`), then `mise run test:vm`.
- `mise run test:vm`: signing and volumes in a real MicroVM (`internal/runtime/sandbox`), the removal of images (`internal/runtime/msb`), then `examples/host-engine/acceptance.sh`.
- `mise run test:mcp-vm`: the MCP servers on real MicroVMs (`internal/toolset/mcp`).
- `go test -tags vm ./internal/image`: rebuild, build secret, builder, build cache and traces (`internal/image/vm_test.go`).

A "manual run" is a run on a real MicroVM with no script in the repository. All runs on a MicroVM used one Apple Silicon Host. A record gives the msb version of its run: 0.8.5 for the runs before 2026-12-26 (the [msb update test](../13-update-msb/RESULT.md) and the SSH host key test also used 0.8.7). Each ran once. The results have no statistics. An experiment runs a prototype or msb, not the CLI, unless its row says so.

## See also

- Compatibility
- [Experimentations](../README.md)
- [Test results and measures of other pages](other-pages.md)

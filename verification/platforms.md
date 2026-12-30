# Tested: platforms and resources

Summary: macOS on Apple Silicon with msb 0.8.7 is the only tested Host. Older records used msb 0.8.5. Linux archives run without a MicroVM only. Intel Macs and Windows are not supported.

| Page | Statement | Status | To verify |
|---|---|---|---|
| Compatibility | A Linux arm64 Host works. | Not known. The `linux-arm64` archive runs `--version`, `--help`, `list` and `check` in containers (glibc 2.28 to 2.39), with no msb and no KVM. No MicroVM ran on Linux. | Run `mise run test:e2e` on a Linux arm64 Host with KVM. |
| Compatibility | A Linux x64 Host works. | Not known. The `linux-amd64` archive runs `--version`, `--help`, `list` and `check` in emulated containers (glibc 2.28 to 2.39), with no msb and no KVM. No MicroVM ran on Linux. | Run `mise run test:e2e` on a Linux x64 Host with KVM. |
| Compatibility | An Intel Mac (macOS x64) works. | Not supported: the msb Go SDK has no library for `darwin/amd64`. | |
| Compatibility | A Windows Host (arm64 or x64) works. | Not supported: the CLI uses UNIX process calls. | |
| Sandbox reference | The eight agent CLIs install in the image and answer `--version`. | Verified: [experiment 06](../06-managed-image/RESULT.md) | |
| How to connect an ADE | The Orca server starts over `ssh -F <state directory>/ssh_config` and the `orca` CLI drives it. | Verified: [experiment 09](../09-end-to-end/RESULT.md) | |
| How to connect an ADE | The Orca desktop application adds the host in its interface. | Not known | Add the host in the Orca application and open a workspace. |
| How to connect an ADE | An ADE other than Orca works, for example VS Code Remote-SSH with `remote.SSH.configFile` and `remote.SSH.localServerDownload`. | Not known. The VS Code settings and hosts come from its documentation. | Connect VS Code with the `ssh_config` of the state directory and `remote.SSH.localServerDownload: always`. |
| Sandbox reference | The sandbox works with 2 CPUs and with 2G and 4G of memory. | Verified: `mise run test:e2e`, [experiment 09](../09-end-to-end/RESULT.md) | |
| Sandbox reference | More than 2 CPUs, and a memory other than 2G and 4G. | Not known | Start the quickstart with `resources: {cpus: 4, memory: "8G"}` and run an agent. |
| Sandbox reference | Heavy uses: the server of an ADE, an agent CLI in a build. | Not known | Start Orca with two agents and measure the memory. |
| Sandbox reference | The root disk size works. | Not known | Start a sandbox with `resources: disk: "20G"` and check `df /`. |
| Sandbox reference, Daemon reference | The measures come from one run on one Host, with no statistics. | Verified once: [experiments](../) | Run the measures several times on several Hosts. |
| How to troubleshoot | A full Host disk caused false build failures. | Verified: [experiment 06](../06-managed-image/RESULT.md) | |
| Compatibility | More than one Host. | Not known | Run `mise run test:e2e` on a second Host. |
| Compatibility | La boiste works with msb 0.8.7, and the aim is all the msb 0.8.x versions. `check` does not compare the version. | Verified for 0.8.7 (next row) and, with the older SDK, for 0.8.5. The other 0.8.x versions are not known. | Run `mise run test:e2e` with each new msb release. |
| Compatibility | La boiste with the msb Go SDK 0.8.7 works with msb 0.8.7. | Verified on 2026-12-26 (Apple Silicon): `mise run test:e2e` passes (CLI, MCP status, host engine script). The user of the project reports normal daily use. The VM tests pass: `go test -tags vm ./internal/image`, `go test -tags vm -run VM ./internal/runtime/sandbox` and `mise run test:mcp-vm`. Two of them were skipped: `TestRebuild` and `TestVMJavaTrust`. | |
| With your AI agent | `curl ... \| claude` starts a session where the user can answer. | Seen on 2026-12-26, no command recorded: Claude Code 2.1.358 in a pseudo-terminal answers the piped text, then a typed question. | Run the command of the README in an empty folder, up to `start`. |
| About the technical choices | Each choice comes from one run on one Host. | Verified once: [experiments](../) | |
| About the technical choices | smolvm on Linux. | Not known | Run [experiment 01](../01-sandbox-vm/README.md) on a Linux Host. |

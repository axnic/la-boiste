---
titre: POC - Secrets of a coding agent in the sandbox
statut: one run done, 8 PASS, 0 FAIL
date: 2026-12-20
auteur: Alexandre
---

# POC - Secrets of a coding agent in the sandbox

> [!NOTE] \
> One run gave 8 PASS and 0 FAIL. A simulated agent in the sandbox used a secret that it could not read. The real value reached the allowed host in three HTTP header forms: `Authorization: Bearer`, `x-api-key` and `Authorization: Basic` (S1, S2, S4). `msb` replaced the placeholder inside the base64 text of the Basic header (S4). Another host did not get the real value (S3). Root found no real value in the VM (S5). An `msb ssh` session showed the placeholder, and the secret worked from it (S6). A placeholder with the shape of an Anthropic key worked (S7).
> Limit: the agent is simulated. No real agent session and no real tool (`gh`, `git`, `claude`) ran. See [RESULT.md](RESULT.md).
> The design and the tests are in [DESIGN.md](DESIGN.md).

## 1. Context and goal

In la boiste, a coding agent runs in the sandbox as root. An ADE starts it over SSH. The agent needs API tokens, for example a key for the Anthropic API or a GitHub token. The agent is not fully trusted. It can leak what it can read.

The [configuration spec](../../docs/specs/2026-12-20-configuration-and-cli-design.md#env-and-secrets) gives two fields for the sandbox:

- `env`: the sandbox holds the value. Each process, the agent included, can read it.
- `secrets: {from, sendTo}`: the sandbox holds an `msb` placeholder. Only the hosts in `sendTo` get the real value, in HTTP headers.

The spec says that placeholders are not tested for an agent in the sandbox. Its [Experiment 1](../../docs/specs/2026-12-20-configuration-and-cli-design.md#experiment-1-secret-placeholders-for-an-agent) asks for this test first. This experiment does it.

The question: when a secret is an `msb` placeholder, what can the agent see, and what reaches the network?

The author has four goals:

1. The agent uses a secret in an HTTP header, and the allowed host gets the real value.
2. The agent cannot read the real value, also as root and also in an SSH session.
3. Another host does not get the real value.
4. The result tells what `secrets` means for the sandbox in the spec.

The four steps of Experiment 1 map to the tests as follows:

| Step of Experiment 1 | Test | Coverage |
|---|---|---|
| 1. An HTTP tool sends the token in a header | S1, S2 | A test client (`probe`), not `gh` |
| 2. A real agent session uses the token | None | Not done. A manual step for the author ([section 4.5](#45-manual-check-with-a-real-agent-not-done)) |
| 3. Root reads the environment and the files | S5 | Done |
| 4. `git` over HTTPS with `Authorization: Basic` | S4 | `probe` builds the Basic header as `git` does. `git` does not run. |

> [!NOTE] \
> [Experiment 05](../05-mcp-secrets/README.md) tested the same `msb` mechanism for an MCP server: query, body, redirect, reflection and TLS identity. This experiment does not test these again. It tests the view of an agent: root, an SSH session, the header forms of real APIs and a shaped placeholder.

## 2. Decision recap

The author keeps these choices for the experiment:

- The agent is simulated. `probe`, a small Go HTTP client, runs in the VM as root. `msb ssh` from the Mac simulates the session of the ADE.
- One secret per sandbox, with the `msb` defaults: substitution in the headers only.
- The source of the secret is a value that the program gives to the SDK. No CUE template and no secret store.
- The fake upstream is on the Mac ([DESIGN.md](DESIGN.md#42-fake-upstream)).

Validation table. The tests are in [DESIGN.md](DESIGN.md#7-test-scenarios). The statuses are from one run: see [RESULT.md](RESULT.md).

| Requirement of the author | Tests | Status |
|---|---|---|
| The VM holds the placeholder, and the allowed host gets the real value in `Authorization: Bearer` | S1 | PASS |
| The allowed host gets the real value in a custom header (`x-api-key`) | S2 | PASS |
| Another host does not get the real value | S3 | PASS |
| `Authorization: Basic` with the placeholder in the password gives the real value to the allowed host | S4 | PASS |
| Root finds no real value in the env, the command lines or the files of the VM | S5 | PASS |
| An `msb ssh` session shows the placeholder, and the secret works from it | S6 | PASS |
| A placeholder with the shape of a real key is accepted and replaced | S7 | PASS |
| No test value, no home path and no tmp path in the results | S8, task `leak-scan` | PASS |

All tests must pass. S4 has a third outcome: PARTIAL if the placeholder reaches the upstream unchanged. In the run, all tests passed.

## 3. Scope and limits of the tests

- The agent is simulated. No real agent session ran: no Claude Code, no other agent CLI. [Section 4.5](#45-manual-check-with-a-real-agent-not-done) gives the manual step. It is not done.
- No real tool ran: no `gh`, no `git`, no `curl`. `probe` uses the Go HTTP client. A real tool can change the value before it sends it (format check, encoding). This is not tested.
- The upstream is a fake server on the Mac (`host.microsandbox.internal`). `api.anthropic.com` and `github.com` are not tested. The substitution with a public certificate chain is not tested.
- Only HTTP headers are tested. Query and body are in [experiment 05](../05-mcp-secrets/RESULT.md) (T4).
- Redirect, plain HTTP, an untrusted certificate and reflection are in [experiment 05](../05-mcp-secrets/RESULT.md) (T5, T6, T7). The reflection limit applies to an agent too. If the allowed host echoes the header that carries the value, the agent can read it.
- One secret per sandbox, and one allowed host. Two secrets in one request are not tested.
- The proxy replaces the placeholder only in HTTP requests. A tool that uses the value in another way gets the placeholder and cannot work. Examples: a CLI that checks the format of the key, a tool that signs a request with the key, `git` over SSH. This follows from the mechanism. It is not tested.
- The placeholder protects the value, not its use. The agent can send any request with the secret to the allowed host. Give each token the fewest rights that the task needs.
- The default placeholder is `$MSB_<NAME>`. It holds a `$`. A tool that expands the value again in a shell, or that URL-encodes it, can break the substitution. Only the URL encoding is tested ([experiment 05](../05-mcp-secrets/RESULT.md), T4).
- S3 has no control that the other host is reachable with no secret. The answer of `msb`, HTTP 403 `secret_policy_denied`, attributes the block to the secret policy. [Experiment 05](../05-mcp-secrets/RESULT.md) (T3) has this control.
- S5 reads the files under 1 MiB in 11 directories, on the root file system only (`find -xdev`). It does not read the memory of the processes. A value in a place that is not scanned is not tested.
- S6 runs `msb ssh` from the Mac. It is not an ADE with an SSH client and keys. [Experiment 09](../09-end-to-end/RESULT.md) (T3) tested SSH from an ADE.
- The root bypass of the network filter is not tested. See [experiment 01](../01-sandbox-vm/RESULT.md) (T11).
- A value that is read from the environment at start time is missing after a reboot. See [experiment 04](../04-host-channel/DESIGN.md#45-known-limits).
- Linux is not run. `microsandbox` only.
- The test values are random for each run and start with `lbsec-`. They are not real secrets.
- The result is for one Mac and for `microsandbox` 0.8.5.

## 4. Rerun

### 4.1 Requirements

- A Mac Apple Silicon (aarch64).
- `mise`, which installs Go from `mise.toml`.
- `microsandbox` 0.8.5 installed. The install steps are in the [README of experiment 01](../01-sandbox-vm/README.md).
- Access to Docker Hub for the image `alpine:3.21`. Docker Hub limits anonymous pulls.

No other internet access is necessary. The fake upstream runs on the Mac.

### 4.2 Run

The code is a Go module, `la-boiste/experimentations/sbxsecrets`. Its program directory is `sbxsecrets/`. The `mise` tasks are in `mise.toml` of this directory. Run them from this directory. The first time, run `mise trust` on the `mise.toml` files.

| Task | Effect |
|---|---|
| `mise run` | Runs the `sbxsecrets` series, then `leak-scan`, then `cleanup`. |
| `mise run leak-scan` | Scans `results/sbxsecrets/` for test values, `/var/folders/` and the home directory. Fails if it finds one. |
| `mise run cleanup` | Removes the VMs `lb-ms-*` and the files `$TMPDIR/lb-ms-*`. |
| `mise run lint` | Runs `gofmt` and `go vet`. No VM. |

The results go to `results/sbxsecrets/`. The exact flags, the result files, the statuses and the exit codes are in the [SDK README](../00-experimentations-sdk/README.md).

Run one experiment program at a time. The VM names are fixed (`lb-ms-s1` to `lb-ms-s7`). Experiment 05 uses the same prefix `lb-ms-`. The values of the secrets are random in each run. The results must not contain them (S8 and `leak-scan`).

### 4.3 Clean up

The program removes what it creates, also after a failed test. All temporary files are under `$TMPDIR/lb-ms-*`. After a crash or Ctrl+C, run this task:

```text
mise run cleanup
```

It touches only the names `lb-ms-*`. It does not touch other `lb-*` VMs.

Manual way:

```text
msb ls                                  # sandboxes: look for names that start with lb-ms-
msb rm -f <name> [<name>...]            # stop and remove a sandbox
```

### 4.4 Troubleshooting

| Problem | Cause | Action |
|---|---|---|
| A VM `lb-ms-*` already exists | An earlier run stopped before its clean-up. | Run `mise run cleanup`. Or run `msb ls`, then `msb rm -f <name>`. |
| Pull error or HTTP 429 from Docker Hub | Rate limit on anonymous pulls. | Wait, then run again. |
| Every request from the VM gets HTTP 403 from `msb` | The host name is not known to `microsandbox`, or the port is not in the host rule. | See [DESIGN.md](DESIGN.md#42-fake-upstream) for the host names and the ports. |
| `leak-scan` fails | A result file holds a test value or a host path. | Read the file list that the task prints. Do not publish the results. |
| S4 is PARTIAL | `msb` did not replace the placeholder inside the base64 text. | Not a problem of the bench. It is a result: record it in [RESULT.md](RESULT.md). |

### 4.5 Manual check with a real agent (not done)

This step is not in the series. It needs a real key and a human. Run it in a separate terminal, not in the session of an agent.

1. Start a sandbox with the real key as a secret. Allow `api.anthropic.com`. Set a placeholder with the shape of the key, as in S7.
2. Open a shell in the sandbox with `msb ssh <name>`.
3. Run `claude` in this shell. Send one prompt.
4. Record if the API call works. Record what `printenv` shows for the key.

PASS if the call works and the shell shows only the placeholder.

## Appendix A. Glossary

| Term | Meaning |
|---|---|
| micro-VM, VM | A light virtual machine that runs a Linux guest. |
| sandbox | The micro-VM where the coding agent runs. |
| host | The machine of the user. |
| agent | The coding agent in the sandbox. Here, `probe` and `msb ssh` simulate it. |
| ADE | The application of the user that starts the agent in the sandbox over SSH. |
| secret | An env var of the VM with a real value on the host and a placeholder in the VM. |
| placeholder | A text that stands for the real value in the VM. The network proxy replaces it. |
| shaped placeholder | A placeholder with the prefix and the length of a real key. |
| allow list, `sendTo` | The hosts that receive the real value of a secret. `sendTo` is the name in the spec. `Allow` is the name in the SDK. |
| upstream | The remote server that the agent calls. Here: the fake upstream of the host. |
| other host | The gateway IP of the VM. The same fake upstream, with a name that is not in the allow list. |
| control | A case that must succeed, or a planted value that a scan must find. It proves that a check can fail. |

## Appendix B. References

- [RESULT.md](RESULT.md): run, results and conclusion.
- [DESIGN.md](DESIGN.md): requirements, architecture, tests and protocols.
- [Experiment SDK](../00-experimentations-sdk/README.md): flags, result files, statuses and exit codes.
- [Configuration spec](../../docs/specs/2026-12-20-configuration-and-cli-design.md): `env` and `secrets`, Experiment 1.
- [Experiment 01](../01-sandbox-vm/RESULT.md): isolation tests of the micro-VM tools (T11, root bypass).
- [Experiment 04](../04-host-channel/DESIGN.md): the limit of a value from the environment.
- [Experiment 05](../05-mcp-secrets/README.md): the placeholder mechanism for an MCP server.
- [Experiment 09](../09-end-to-end/RESULT.md): SSH from an ADE.
- microsandbox: https://github.com/superradcompany/microsandbox

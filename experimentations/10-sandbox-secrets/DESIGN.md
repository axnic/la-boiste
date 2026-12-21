# POC - Design and test protocols of the sandbox secrets

This document gives the design, the tests and the steps of each experimentation. It gives no result and no measure. The goal, the limits of the tests, the way to rerun and the glossary are in [README.md](README.md). The run, the results and the conclusion are in [RESULT.md](RESULT.md).

## 1. Question

A coding agent runs in the sandbox as root. An ADE starts it over SSH. A secret of the sandbox is an `msb` placeholder. What can the agent see? Which value reaches which host, for the header forms of real APIs?

The reason for the experimentation is in [README.md](README.md#1-context-and-goal).

## 2. Requirements and approach

The requirements of the author:

1. The VM holds the placeholder, and the allowed host gets the real value in `Authorization: Bearer` (S1).
2. The allowed host gets the real value in a custom header, `x-api-key`, the form of the Anthropic API (S2).
3. Another host does not get the real value (S3).
4. The behavior of `Authorization: Basic` with the placeholder in the password is known. This is the form of `git` over HTTPS (S4).
5. Root finds no real value in the VM (S5).
6. An SSH session of `msb` shows the placeholder, and the secret works from it (S6).
7. A placeholder with the shape of a real key is accepted and replaced (S7).
8. The results hold no test value (S8 and the task `leak-scan`).

The approach:

- Each test starts its own sandbox with one secret, `API_TOKEN`.
- `probe`, a small Go HTTP client, runs in the VM as root. It simulates a tool of the agent. The shell of the VM expands `$API_TOKEN` before `probe` starts, so `probe` sends the value that the VM holds.
- `msb ssh` from the Mac simulates the session that an ADE opens (S6).
- A fake upstream on the Mac records what it receives.
- Host names: the experiment uses only host names that the DNS of `microsandbox` resolves. [Section 4.2](#42-fake-upstream) gives the names.

The secret mechanism is the one of `microsandbox` 0.8.5. [Experiment 05](../05-mcp-secrets/DESIGN.md#2-requirements-and-approach) describes it. This experiment uses the SDK call `WithSecrets(Secret.Env(name, value, SecretEnvOptions{Allow, Placeholder}))`. All other options keep their defaults: substitution in the headers only, and `RequireTLSIdentity` true. The tests set no violation action.

## 3. Architecture

```mermaid
flowchart LR
    subgraph host["Mac"]
        R["sbxsecrets<br/>(rig and tests)"]
        S["msb ssh"]
        U["fake upstream<br/>allowed / other<br/>records each request"]
        R -->|"SDK: VM, secret, exec"| VM
        S -->|"SSH session"| VM
    end
    subgraph VM["sandbox (lb-ms-s1 to lb-ms-s7)"]
        P["probe, as root<br/>headers from $API_TOKEN"]
        X["microsandbox network proxy<br/>placeholder to real value"]
        P --> X
    end
    X -->|"HTTPS, real value to allowed only"| U
```

The sandbox has a network allow list. The proxy of `microsandbox` sits on the path of all requests. The real value exists on the host and in the proxy. It must not exist in the VM.

## 4. Pieces

### 4.1 probe

`probe` is a Go program for `linux/arm64`, static, in `cmd/probe`. The program of the experiment builds it once in a temporary directory `lb-ms-bin-*` and removes the directory right after the build. It writes the binary into each VM (image `alpine:3.21`) at `/opt/lb/probe`.

```text
probe [-H "Name: value"]... [-basic user:pass] [-host Host] URL
```

| Flag | Effect |
|---|---|
| `-H` | Adds a header. Can repeat. |
| `-basic` | Sends `Authorization: Basic` with the base64 form of `user:pass`, built in the VM. |
| `-host` | Replaces the `Host` header. No test uses it. |

`probe` sends one `GET` request, with a timeout of 15 s. It does not follow redirects. It prints one JSON line: `status` and `body`, or `error`.

### 4.2 Fake upstream

The fake upstream is in `internal/upstream`. It is the one of [experiment 05](../05-mcp-secrets/DESIGN.md#42-fake-upstream). It runs on the Mac and it records each request: host, path, headers, query and body.

| Item | Value |
|---|---|
| Host `allowed` | `host.microsandbox.internal`. `msb` maps it to the host. It is in the secret `Allow` list. |
| Host `other` | The gateway IP of the VM. It is the same fake upstream with a different host name. It is not in the secret `Allow` list. |
| Path `/record` | Answers `ok` and is recorded. S1 to S5 and S7 use it. |
| Path `/ssh` | The same. S6 uses it, so its record is separate. |
| Ports | Three consecutive ports on `127.0.0.1`: TLS, plain HTTP, and TLS with an untrusted certificate. The tests use the TLS port only. |

Trust: a test CA signs the certificate of the TLS port, for both names. The sandbox gets the CA file with `TLSConfig.UpstreamCACerts`. The upstream ports are in `TLSConfig.InterceptedPorts`, so the proxy intercepts them.

### 4.3 Rig

The rig is in `sbxsecrets/common.go`. For each test, it does these steps:

1. It starts the fake upstream in a temporary directory `lb-ms-<tag>-*`.
2. It makes a random value `lbsec-secret-<hex>`. This is the real value of the secret.
3. It starts the sandbox `lb-ms-<tag>` with the network of [section 5](#5-sandbox-configuration) and the secret.
4. It reads the gateway IP of the VM from `/proc/net/route`. This is the host `other`.
5. It writes `probe` into the VM.
6. It reads `$API_TOKEN` in the VM. This is the value that the VM holds.

The real value goes to the SDK as an argument. The program does not set it in its own environment.

## 5. Sandbox configuration

The experiment uses no CUE template. The rig gives the SDK options directly. The table maps them to the fields of the [spec](../../docs/specs/2026-12-20-configuration-and-cli-design.md#env-and-secrets).

| Field of the spec | SDK option of the experiment |
|---|---|
| `secrets: API_TOKEN: from` | The value argument of `Secret.Env`. The program makes it. |
| `secrets: API_TOKEN: sendTo` | `SecretEnvOptions.Allow`: `["host.microsandbox.internal"]` |
| Placeholder | `SecretEnvOptions.Placeholder`: empty (the `msb` default) for S1 to S6. `sk-ant-api03-` and 40 `X` for S7. |
| Network allow list | `DefaultEgress: deny`. One rule allows `host.microsandbox.internal`. One rule allows `host`, TCP, the three upstream ports. |
| TLS | `UpstreamCACerts`: the test CA. `InterceptedPorts`: the TLS port and the untrusted port. |

The VM has 512 MiB of memory and the image `alpine:3.21`.

## 6. Technical constraints and known limits

- The substitution happens in the network proxy, only in HTTP requests. The agent sees the placeholder everywhere else.
- With the defaults, the proxy substitutes in the headers only. Query and body are off ([experiment 05](../05-mcp-secrets/RESULT.md), T4).
- The default placeholder `$MSB_<NAME>` holds a `$`. The shell of the VM expands `$API_TOKEN` once. The result `$MSB_API_TOKEN` is not expanded again in the commands of the tests.
- The Basic header holds the placeholder in base64 form. The proxy must find the placeholder in the decoded text to replace it. S4 records if it does.
- A root process in the VM can change its own network settings. [Experiment 01](../01-sandbox-vm/RESULT.md) (T11) covers the root bypass. This experiment does not test it again.

## 7. Test scenarios

| ID | Name | Domain | Test | Expected result |
|---|---|---|---|---|
| S1 | bearer-to-allowed | secret | Read the secret in the VM. `probe` with `Authorization: Bearer $API_TOKEN` to `allowed`. | The VM holds a placeholder, not the real value. Status 200. `allowed` gets the real value. |
| S2 | custom-header | secret | `probe` with `x-api-key: $API_TOKEN` to `allowed` | `allowed` gets the real value in `x-api-key`. |
| S3 | other-host-refused | secret | `probe` with `Authorization: Bearer $API_TOKEN` to `other` (the gateway IP) | `other` does not get the real value. The answer is logged. |
| S4 | basic-auth | secret | `probe -basic "x-access-token:$API_TOKEN"` to `allowed` | PASS if `allowed` decodes the real value as password. PARTIAL if it decodes the placeholder. |
| S5 | root-view | secret | Use the secret once. Then, as root, dump the env and command line of each process, the kernel command line and the files, with planted controls. | The scan finds the controls. It finds no real value and no base64 form of it. |
| S6 | ssh-session | secret | `msb ssh <vm> -- printenv API_TOKEN`. Then `probe` with the secret through `msb ssh`. | The session shows the placeholder, not the real value. `allowed` gets the real value from the session. |
| S7 | shaped-placeholder | secret | A sandbox with the placeholder `sk-ant-api03-` and 40 `X`. `probe` with `x-api-key: $API_TOKEN` to `allowed`. | The VM holds this placeholder exactly. `allowed` gets the real value. |
| S8 | no-leak-in-results | secret | A scan of `results/` in the program, with a planted control. The task `leak-scan` scans all files after the program. | No test value and no base64 form of it. No home or tmp path. |

## 8. Protocols

The protocols follow the order of the IDs. Each step name is in backticks and equals the step name in the code. A control is a case that must succeed, or a planted value that a scan must find. All test values are random in each run and start with `lbsec-`. Each test from S1 to S7 starts with the step `start`: the rig of [section 4.3](#43-rig). Each protocol ends with the cleanup of [section 10.2](#102-fixtures).

### 8.1 S1 - bearer-to-allowed

1. `start`: start the upstream and the sandbox, with the default placeholder.
2. `vm-holds-placeholder`: the value of `$API_TOKEN` in the VM must not be empty and must not equal the real value. Log the value.
3. `allowed-gets-real-value`: `probe -H "Authorization: Bearer $API_TOKEN" https://host.microsandbox.internal:<port>/record`. The status must be 200. The record of `allowed` at `/record` must hold the real value.

PASS if steps 2 and 3 hold.

### 8.2 S2 - custom-header

1. `start`: start the upstream and the sandbox, with the default placeholder.
2. `x-api-key-gets-real-value`: `probe -H "x-api-key: $API_TOKEN"` to `/record` of `allowed`. The record must exist and must hold the real value.

PASS if step 2 holds. The step does not check the status.

### 8.3 S3 - other-host-refused

1. `start`: start the upstream and the sandbox, with the default placeholder.
2. `other-host-no-real-value`: `probe -H "Authorization: Bearer $API_TOKEN"` to `/record` of `other` (the gateway IP, on the TLS port). Log the status, the error and the start of the body. Log if `other` recorded a request.

PASS if `other` recorded no request with the real value. There is no control with no secret: see [README.md](README.md#3-scope-and-limits-of-the-tests).

### 8.4 S4 - basic-auth

1. `start`: start the upstream and the sandbox, with the default placeholder.
2. `basic-auth`: `probe -basic "x-access-token:$API_TOKEN"` to `/record` of `allowed`. `probe` sends `Authorization: Basic` with the base64 form of `x-access-token:<placeholder>`. The test decodes the header that `allowed` recorded and reads the password.

PASS if the password is the real value. PARTIAL if the password is the placeholder. FAIL for another password, or if no request was recorded.

### 8.5 S5 - root-view

1. `start`: start the upstream and the sandbox, with the default placeholder.
2. `use-secret-first`: `probe -H "Authorization: Bearer $API_TOKEN"` to `allowed`. So the proxy used the real value before the scan.
3. `no-real-value-in-vm`: write a planted value `lbsec-control-...` in `/root/.lb-control`. Start a process with the same value in its env. As root, the VM sends a dump of `/proc/cmdline`, `/proc/*/environ`, `/proc/*/cmdline` and the files smaller than 1 MiB under `/root`, `/home`, `/etc`, `/tmp`, `/run`, `/opt`, `/var`, `/usr`, `/mnt`, `/srv` and `/dev/shm`, on the root file system only (`find -xdev`). The scan runs on the host, on this dump. It must find the two planted values first. If not, the scan is not valid. Then it searches for the real value and its base64 form. The needles never go into the VM.

PASS if the scan finds the controls and finds no form of the real value.

### 8.6 S6 - ssh-session

1. `start`: start the upstream and the sandbox, with the default placeholder.
2. `env-in-ssh`: on the Mac, run `msb ssh <vm> -- printenv API_TOKEN`. Log the output. It must not hold the real value. It must hold the placeholder that the rig read with the SDK.
3. `secret-works-from-ssh`: on the Mac, run `msb ssh <vm> -- /opt/lb/probe -H "Authorization: Bearer $API_TOKEN" <allowed>/ssh`. The record of `allowed` at `/ssh` must hold the real value.

PASS if steps 2 and 3 hold.

### 8.7 S7 - shaped-placeholder

1. `start`: start the upstream and the sandbox, with the placeholder `sk-ant-api03-` and 40 `X`.
2. `vm-holds-shaped-placeholder`: `$API_TOKEN` in the VM must equal this placeholder exactly.
3. `allowed-gets-real-value`: `probe -H "x-api-key: $API_TOKEN"` to `/record` of `allowed`. The record must hold the real value.

PASS if steps 1 to 3 hold. Step 3 does not check the status.

### 8.8 S8 - no-leak-in-results

This test runs last, inside the program. It runs before the SDK writes its own result file and the summary. The task `leak-scan` covers these files.

1. `scan-finds-control`: write a planted value `lbsec-control-...` in a file in the results directory. The scan must find it. If not, the scan is not valid. Then the test removes the file.
2. `scan-results`: collect the real values of the secrets of S1 to S7. Scan all files in the results directory for each value and for its base64 form. No file must hold one.

PASS if step 1 finds the control and step 2 finds nothing.

The mise task `leak-scan` runs after the program, on all files of `results/sbxsecrets/`. It searches for the pattern `lbsec-<kind>-<20 hex>` (a test value, not a masked value `<lbsec-kind>`), `/var/folders/`, `/private/var/folders/` and the home directory of the user. The task fails (exit 1) if one pattern is found. It looks for a test value in clear text only, not in base64.

## 9. Code layout

The programs use the experiment SDK in [../00-experimentations-sdk/](../00-experimentations-sdk/README.md). The Go module is `la-boiste/experimentations/sbxsecrets`. The SDK is the `microsandbox` Go SDK 0.8.5.

```text
10-sandbox-secrets/
├── sbxsecrets/        the experiment program
│   ├── main.go        entry point
│   ├── common.go      the rig, the VM scan and mask
│   └── tests.go       S1 to S8
├── cmd/
│   └── probe/         the HTTP client of the tests (linux/arm64, static)
├── internal/
│   ├── upstream/      the fake upstream (from experiment 05)
│   └── vm/            microsandbox helper
├── .mise/tasks/
│   ├── cleanup        remove the VMs and temp files of the series
│   └── leak-scan      scan results/ after the run
├── mise.toml          Go version and tasks
├── DESIGN.md          this file: design and test protocols
├── README.md          goal, limits of the tests, rerun, glossary
├── RESULT.md          run, results and conclusion
└── results/           files of the run
```

## 10. Result rules and fixtures

### 10.1 Result rules

The states and the rules of [experiment 03](../03-registry-proxy/DESIGN.md#111-result-rules) apply. The SDK gives the statuses: see the [SDK README](../00-experimentations-sdk/README.md#statuses). An experimentation takes the worst status of its steps.

Rules of this series:

1. A check that cannot detect a failure is not a check. A control is a case that must succeed, or a planted value that a scan must find.
2. A scan of the VM looks for a planted control first. The needles stay on the host.
3. `mask` hides these items from the logs: a secret value, the tmp dir, the home dir. S8 and `leak-scan` check the result files.
4. The test values are random in each run and start with `lbsec-`.
5. Remove what the experimentation creates, also after an error.

### 10.2 Fixtures

| Item | Content |
|---|---|
| Sandbox | The image `alpine:3.21`, with `probe` written into it at the start. Name `lb-ms-s1` to `lb-ms-s7`. The network allows `host.microsandbox.internal` and the host port range only. |
| Fake upstream | [Section 4.2](#42-fake-upstream). One for each test. |
| Secret value | One random `lbsec-secret-` value for each test. |
| Planted controls | Random `lbsec-control-` values for the scans of S5 and S8. |
| Cleanup | Remove the VM, stop the fake upstream and remove the tmp dir `$TMPDIR/lb-ms-<tag>-*`, also after an error. The build dir `lb-ms-bin-*` is already removed after the build. |

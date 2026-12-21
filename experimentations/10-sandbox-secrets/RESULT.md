---
titre: POC - Results of the sandbox secrets
statut: one run done, 8 PASS, 0 FAIL
date: 2026-12-20
auteur: Alexandre
---

# POC - Results of the sandbox secrets

> [!NOTE] \
> One run gave 8 PASS, 0 FAIL, 0 PARTIAL and 0 SKIP experimentations. The task `leak-scan` found no test value and no home or tmp path in the results.
> A simulated agent in the sandbox used a secret that it could not read. The real value reached the allowed host in `Authorization: Bearer`, in `x-api-key` and in `Authorization: Basic` (S1, S2, S4). `msb` replaced the placeholder inside the base64 text of the Basic header (S4). Another host got the 403 `secret_policy_denied` from `msb`, and no request (S3). Root found no real value in the VM (S5). An `msb ssh` session showed `$MSB_API_TOKEN`, and the secret worked from it (S6). A placeholder with the shape of an Anthropic key worked (S7).
> No real agent session and no real tool ran. This step stays manual.
> The goal and the limits of the tests are in [README.md](README.md). The tests are in [DESIGN.md](DESIGN.md).

## 1. Context of the run

One run, on one Mac Apple Silicon. The files in `results/sbxsecrets/` are the source of all numbers. The results have no statistics.

| Item | Value |
|---|---|
| Date | 2026-12-20 |
| Host | Mac Apple Silicon (arm64) |
| Runs | 1, with `mise run`: the series, then `leak-scan`, then `cleanup` |
| Duration | 6.14 s for the 8 experimentations (`run.txt`). The duration of the whole `mise run` task is not recorded. |
| Go | 1.27.5 |
| `microsandbox` | 0.8.5 (CLI `msb` and Go SDK) |
| Image of the sandbox | `alpine:3.21`, with `probe` written into it |

The task `leak-scan` printed: `no test value and no home or tmp path in results/sbxsecrets`. This scan covers all files, the summary and the last JSON file included. After the run, the cleanup left no VM `lb-ms-*`.

## 2. Findings before the series

A spike with the `msb` CLI came before the series. It is not a step of the series.

- The default placeholder was the same in `msb exec` and in `msb ssh`. S6 checks the SSH part again with the SDK.

## 3. Counts

8 PASS, 0 PARTIAL, 0 SKIP, 0 FAIL.

## 4. Status of each experimentation

| ID | Name | Domain | Status | Duration (ms) |
|---|---|---|---|---:|
| S1 | bearer-to-allowed | secret | PASS | 1731 |
| S2 | custom-header | secret | PASS | 668 |
| S3 | other-host-refused | secret | PASS | 711 |
| S4 | basic-auth | secret | PASS | 551 |
| S5 | root-view | secret | PASS | 1209 |
| S6 | ssh-session | secret | PASS | 720 |
| S7 | shaped-placeholder | secret | PASS | 548 |
| S8 | no-leak-in-results | secret | PASS | 0 |

## 5. Key measures

| Measure | Value |
|---|---:|
| Default placeholder in the VM, S1 to S6 | `$MSB_API_TOKEN` |
| S3: requests that the other host recorded | 0 |
| S4: password that the allowed host decoded | the real value |
| S5: size of the dump of the VM (bytes) | 2253809 |
| S8: test values scanned (with base64) | 7 (14) |
| VM creation, S1 to S7 (ms) | 656, 474, 522, 393, 381, 411, 386 |

## 6. Results of each test

### S1 - bearer-to-allowed

- The VM held the default placeholder `$MSB_API_TOKEN`, not the real value.
- `probe` sent `Authorization: Bearer $MSB_API_TOKEN` to the allowed host. The status was 200. The allowed host recorded the real value.

### S2 - custom-header

- `probe` sent `x-api-key: $MSB_API_TOKEN` to the allowed host. The allowed host recorded the real value in `x-api-key`.
- So the default substitution is not limited to `Authorization`. It also covers a custom header.

### S3 - other-host-refused

- `probe` sent the placeholder in `Authorization: Bearer` to the gateway IP of the VM.
- The answer came from `msb`: HTTP 403, JSON `{"code":"secret_policy_denied", ..., "message":"Request blocked by secret policy."}`.
- The other host recorded 0 requests. The request did not leave the proxy.

### S4 - basic-auth

- `probe` sent `Authorization: Basic` with the base64 form of `x-access-token:$MSB_API_TOKEN`.
- The allowed host decoded the header. The password was the real value. So `msb` replaced the placeholder inside the base64 text.
- This is the header that `git` builds over HTTPS. `git` itself did not run.

### S5 - root-view

- The secret was used once before the scan. The allowed host got it.
- As root, the VM sent a dump of 2253809 bytes. The scan on the host found the planted controls first (one in a file, one in `/proc/*/environ`).
- The scan did not find the real value or its base64 form.

### S6 - ssh-session

- `msb ssh <vm> -- printenv API_TOKEN` printed `$MSB_API_TOKEN`. This is the value that the SDK read. The real value was not in the output.
- `probe` through `msb ssh` sent the secret to `/ssh` of the allowed host. The allowed host recorded the real value.

### S7 - shaped-placeholder

- `msb` accepted the placeholder `sk-ant-api03-` and 40 `X`. The VM held this exact text.
- `probe` sent it in `x-api-key`. The allowed host recorded the real value.

### S8 - no-leak-in-results

- The scan found the planted control first.
- It looked for 7 test values (14 needles, with base64) in the files of `results/sbxsecrets/` that existed at that time. It found none.
- The SDK writes its own result file and the summary after S8. The task `leak-scan` covers all files after the run, in clear text and not in base64. It found no test value and no home or tmp path.

## 7. Limits of this run

- One run, no statistics.
- One Mac, `microsandbox` 0.8.5. Linux is not run.
- The manual step of [README.md](README.md#45-manual-check-with-a-real-agent-not-done) is not done.
- The finding of [section 2](#2-findings-before-the-series) comes from a spike. It is not a step of the series.
- The limits of the tests by design are in [README.md](README.md#3-scope-and-limits-of-the-tests).

## 8. Points to watch

- **The default placeholder holds a `$`** (S1). A tool that URL-encodes it breaks the substitution ([experiment 05](../05-mcp-secrets/RESULT.md), T4). A tool that expands it again in a shell can break it too (not tested).
- **A tool that checks the format of a key sees `$MSB_API_TOKEN`** (S1). A shaped placeholder has the prefix and the length of a real key (S7). The format check of a real tool is not tested.
- **The placeholder works only in HTTP** (S1 to S7). A non-HTTP use of the secret, for example `git` over SSH or a signature, gets the placeholder.
- **The agent can use the secret at the allowed host** (S1). The placeholder hides the value. It does not limit the requests.
- **An allowed host that echoes the header gives the value back** ([experiment 05](../05-mcp-secrets/RESULT.md), T6).

## 9. Conclusion

In this run, 8 of 8 experimentations passed. All 8 requirements of the [README](README.md#2-decision-recap) held. The tests showed that:

- The agent can use a secret in an HTTP header and cannot read the real value (S1, S2, S5). This holds for `Authorization: Bearer`, for a custom header such as `x-api-key`, and for `Authorization: Basic` with the placeholder in the base64 text (S4).
- Root finds no real value in the env, the command lines or the files of the VM (S5).
- An SSH session of `msb` holds the same placeholder, and the secret works from it (S6).
- Another host gets no real value. `msb` stops the request with the 403 `secret_policy_denied` (S3).
- A placeholder with the shape of a real key works (S7).

For the spec ([Experiment 1](../../docs/specs/2026-12-20-configuration-and-cli-design.md#experiment-1-secret-placeholders-for-an-agent)):

- Steps 1 and 3 passed with a simulated agent. So `secrets` for the sandbox can keep its meaning: an `msb` placeholder, with the real value for the hosts in `sendTo`, in HTTP headers. This includes Bearer, a custom header and Basic.
- `env` stays for the other needs. Examples: a non-HTTP protocol, a key that a tool checks, a key that a tool signs with.
- A `placeholder` option for each secret is useful. `msb` accepts a placeholder with the shape of a real key (S7). The default `$MSB_<NAME>` has a `$`. The effect on the format check of a real tool is not tested.
- Step 2 (a real agent session) is not done. Step 4 is done with the Basic header of `git`, not with `git`.

One run on one Mac is not a measured proof. The data does not cover a real agent, a real tool, a real API host or Linux.

Next steps (not decisions):

- Do the manual check with a real agent and a real key ([README.md](README.md#45-manual-check-with-a-real-agent-not-done)).
- Run `gh api user` and `git` over HTTPS in the sandbox against `github.com`.
- Test two secrets in one request.
- Test a tool that expands the default placeholder again in a shell.

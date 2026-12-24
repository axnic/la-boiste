# Report: Inès, application security engineer (run 202612231728, round 3)

The report is written to `out/ines.md`, and this is its full content. I checked nine of its key quotes against the repository files.

## 0. Context check

1. Notes about la boiste in my context before I read the clean copy: **no**. My context held generic tool and working instructions only.
2. Files read outside `<WS>`: **no**.

Two facts for the orchestrator:

- `<WS>/replays/` is empty. Every stage B step is a replay gap.
- The review sandbox shows `<WS>/out/logs/` with files named after personas. I listed the names and opened none.

## 1. Verdict

"This is one of the more honest threat models I have read for a tool of this size, and I can write a tight config from it. But the page that says 'Verified' for the network filter points to a prototype, not to `la-boiste`, and I needed far more than an hour to reach a decision. I would run a doubtful repository in it, not a sample that I know is malicious."

## 2. Scores

**Doc score: 6.5/10**

| Sub-score | /10 | Reason |
|---|---|---|
| Goal | 6 | The file passes `check`, but after about 96 minutes against a budget of 60. The brief caps this at 6. |
| Ease | 6 | No path for "audit an untrusted repository". The facts are on about ten pages. |
| Clarity | 7 | Precise and candid. A few promises are stronger than their evidence, and the "full list" of limits is not full. |
| Time | 5 | The security model and the verification table alone cost 41 minutes. |

**Product confidence: 5/10.** The steps that limit it:

- No escape test and no audit of msb or of the hypervisor (stated by the documentation).
- The filter bypass tests ran on the prototype `lbhost`, not on `la-boiste` (finding 1).
- The Daemon runs with my user rights and parses hostile data. No line-by-line review and no fuzz test (stated).
- No real agent session with a placeholder, and no tool call by an agent through the MCP aggregator (stated).
- No replay for any step of stage B.

## 3. Reading log

Times are estimates, from the parameters of the persona.

| # | Page | Words | Mode | Minutes |
|---|---|---|---|---|
| 1 | `README.md` | 1474 | careful | 5.9 |
| 2 | `docs/security-model.md` | 5420 | careful | 21.7 |
| 3 | `docs/verification.md` | 6317 | about 4000 careful, the rest skimmed | 19.3 |
| 4 | `docs/sandbox/secrets.md` | 2824 | about 1500 careful, the rest skimmed | 7.9 |
| 5 | `docs/sandbox/network-reference.md` | 3624 | about 1500 careful, the rest skimmed | 9.0 |
| 6 | `docs/sandbox/how-to-describe-the-access-of-an-environment.md` | 831 | careful | 3.3 |
| 7 | `examples/mcp-servers/` (README and Boistefile) | about 1470 | about 500 careful, the rest skimmed | 3.4 |
| 8 | `examples/secrets/` (README and Boistefile) | about 1000 | skim | 1.4 |
| 9 | `docs/sandbox/how-to-work-on-a-project.md` | 1757 | skim | 2.5 |
| 10 | `docs/getting-started.md`, steps 4 to 11 | about 1500 | skim | 2.1 |
| 11 | `docs/cli/commands.md`, `ssh`, `check`, `plan` | about 1950 | `ssh` careful, the rest skimmed | 3.9 |
| 12 | `docs/boiste-library.md`, `claude` and `mise` | about 400 | skim | 0.5 |
| 13 | `SECURITY.md` | about 650 | skim | 0.9 |
| 14 | `docs/cli/troubleshooting.md`, keychain entry | about 200 | skim | 0.3 |
| 15 | `docs/sandbox/reference.md`, builder and image | about 1600 | skim, after the first result | 2.3 |
| 16 | `docs/sandbox/network.md`, "Why domains first" to "The cost of TLS interception" | about 900 | careful, after the first result | 3.6 |
| 17 | `docs/cli/host-integration.md`, files | about 600 | careful, after the first result | 2.4 |

**Totals**

| Item | Minutes |
|---|---|
| Reading | 90 |
| Page changes | 8 |
| Searches (8) | 2.4 |
| Returns (4) | 10 |
| Actions (write the file, `check`, `plan`) | 7 |
| **Total** | **about 117, budget 60: exceeded** |
| Code and experiment checks, not counted above | about 15 |
| Wait time | 0: no replay |

- Time to the first concrete result (`check` passes): about 96 minutes.
- Different pages before the first result: 14, or 16 if each example README and Boistefile counts as two pages. The limit is 15.
- Returns: 4.

**Path**: README → security model → verification → secrets → network reference → describe the access → MCP example → secrets example → work on a project → tutorial → commands → library → SECURITY → troubleshooting → *file written, `check` passes* → sandbox reference → network → host integration.

Reasons of the returns:

1. `verification.md`: compare the "Verified" rows with the experiments that they cite.
2. `security-model.md`: check if the keychain item and the CA key are in the "full list" of limits. They are not.
3. `network-reference.md`: find what an MCP server with no allow list can reach.
4. `secrets.md`: compare its opening sentence with its "Unknown" table.

**Hidden or late critical information**

- The filter tests used a prototype. Only the experiment README says so.
- The keychain item, whose content is not verified, is only in troubleshooting and in one verification row.
- The key of the msb CA on the Host is only in one row of the network reference.
- The no-forge flow, the right one for this scenario, is only in a note of "How to work on one of your projects", in the tutorial and in the CLI reference.

## 4. Assistant moment

Minute 60, on `docs/sandbox/network-reference.md`. The budget is used, no file is written, and the facts for one decision are on several pages. Inès types:

```text
I want to audit an untrusted third-party repository with an agent in "la boiste" (current folder): Claude Code, an API key of a service that the agent uses without reading it, an MCP server, minimal network. Write the Boistefile, validate it, and list the exfiltration paths that remain according to the documentation. Separate what is verified from what is assumed.
```

What can mislead an assistant:

- It can copy `examples/mcp-servers`, whose root rule `otel.example.com:4318` turns strict mode off for every machine.
- It can copy the quickstart, which opens GitHub, a class A host.
- It can report the filter as "verified" on la boiste, because the table says so.

## 5. Stage A: success, over budget

Files in `<WS>/work/ines/`: `Boistefile.cue`, `memory/Dockerfile` (copy of the example), `audit-api-key` (dummy value).

Design:

- Claude Code with `boiste.claude.#use`.
- One secret, `AUDIT_API_KEY`, sent to `api.example.com` only.
- One stdio MCP server, `memory`, with no egress rule.
- No forge and no package registry in the sandbox. The code goes in with Git over SSH.
- `strict: true` on both machines.

`check`: `Result: 8 passed, 1 skipped. audit is ready: la-boiste start`, exit 0. Network line: `4 rules, none opens the local network`.

`plan`: `Plan: 5 to add, 0 to change, 0 to remove, 2 to build.`, exit 0. It shows:

- `allow_outbound` of the sandbox: `api.anthropic.com:443`, `claude.ai:443`, `platform.claude.com:443`, `api.example.com:443`.
- `AUDIT_API_KEY` with its file source and `send_to = ["api.example.com"]`, no value.
- Three volumes, all `# writable`.
- The block `mcp "memory"` with **no `allow_outbound` line**.

What I guessed:

1. An MCP server with no `allowOutbound` reaches nothing. The reference says "Default: Deny", but `plan` shows no line, and a build with no list is open to the Internet. I confirmed the closed default in the code only.
2. The test suite can run with no package registry. The documentation does not say how to prepare the dependencies of an untrusted repository without a class A host at run time.
3. How the hostile repository gets to the Host before the push. The documentation assumes a project that is already there.

## 6. Stage B

No replay exists, so the columns give the documentation and the test that Inès would run.

| # | Command | What the documentation says | Her own boundary test, and the expected result |
|---|---|---|---|
| 1 | `la-boiste start`, read the diff, `y` | Asks for validation. The build takes "some minutes". Possible keychain prompt: click **Always Allow**. | Compare the diff with `plan`. |
| 2 | `la-boiste ssh audit`, then `claude`, URL on the Host, code pasted | Sign-in verified by a manual run. The token is readable in the sandbox. | Read the files of `/home/agent/.claude`: the token is there. Use an account made for the audit. |
| 3 | On the Host: `git clone <url> target`, then `la-boiste ssh audit -- git init --bare /home/agent/work/target.git`, then `GIT_SSH_COMMAND="ssh -F ~/.local/state/la-boiste/audit/ssh_config" git push ssh://audit/home/agent/work/target.git main` | Push and fetch with no forge: verified by a manual run. The clone of a hostile repository on the Host is not covered. | `curl -sS https://github.com/` in the sandbox: `Could not resolve host` (exit 6). |
| 4 | In the sandbox: `git clone ~/work/target.git ~/work/target`, then the test suite | Nothing specific to hostile code. | `curl https://1.1.1.1/`: reset (exit 35). `Host` of another domain on an allowed name: exit 56. `curl http://169.254.169.254/`: no peer. DNS query for `<data>.api.anthropic.com`: no address. |
| 5 | `claude mcp add --transport http --scope user boiste http://127.0.0.1:4483/mcp`, then `claude mcp list` | The page says that this exact line is not verified, and that no agent made a tool call. | From a plain shell, `curl` the URL: it answers with no authentication, as documented. |
| 6 | `echo $AUDIT_API_KEY`, then the search for the value as root | `LB_PH_AUDIT_API_KEY`. Root finds no real value. | `grep` in `/proc/*/environ` and in the files: nothing. Send the placeholder to `claude.ai`: connection reset. Run the documented reflection test on each path of the service. |
| 7 | `git fetch ssh://audit/... agent-work:agent-work` on the Host | "`git fetch` writes only the objects and the branch in your repository" | Not exact: Git also creates tags (finding 5). She adds `--no-tags`. |
| 8 | `la-boiste stop audit`, `la-boiste remove audit`, `la-boiste volume rm audit_work audit_claude audit_memory` | Documented in Known limits and in the removal guide. | `la-boiste volume ls`: no `audit_` volume. |

## 7. Replay gaps

| Command | Situation | What I need to see |
|---|---|---|
| `la-boiste start` | First start with one secret and one Dockerfile MCP server | Output, prompts, keychain dialog, duration of the two builds |
| `git push` over the `ssh_config`, then a clone in the sandbox | No forge in the allow list | Output and errors |
| Filter bypass set (direct IP, `/etc/hosts`, resolver, `Host`, fronting, UDP, QUIC, metadata address) | `la-boiste` itself, `strict: true` | The same table as "Blocked paths", from the product |
| `claude mcp add`, then a tool call by Claude Code | stdio server with no egress | The tool result, and the Daemon log |
| A request with the placeholder, by a real agent | A real service key | The service answers, and the sandbox still holds the placeholder |
| A connection from the MCP server MicroVM | No `allowOutbound` for the server | Everything is refused |
| `stop`, `remove`, `volume rm` | After the audit | What remains on the Host |

## 8. Her assessment

### 8.1 Trust boundaries and assumptions

**Boundaries**

- The MicroVM, with its own kernel. Root in the sandbox is accepted.
- The network filter of msb, outside the MicroVM, deny by default.
- One vsock channel to the Daemon, in place of a network route to the Host.

**Assumptions, all stated by the documentation**

- msb is trusted. It runs the MicroVMs, decrypts the HTTPS and holds the real secrets.
- The hypervisor holds.
- The Host and all the processes of the user are trusted.
- Each allowed host is trusted for everything that it receives.

**What this means.** The Daemon and msb run with the rights of the user. A defect in one of them is a compromise of the user account, not only of the sandbox.

### 8.2 Exfiltration paths that remain

| Path | State for my file | Source |
|---|---|---|
| Network | Open: the three Claude hosts are class A. Source code and findings can go to an account of the attacker. `api.example.com` depends on the service. | `security-model.md:215` |
| Secrets | The key is usable at its host while the sandbox runs. A host that echoes a header reveals it. | `secrets.md:128`, `131` |
| Sign-in token of Claude Code | Readable, and can be sent to a Claude host. | `security-model.md:87` |
| MCP | Any process can call any tool, with no authentication. My server has no egress, so the risk is the parser in the Daemon and the persistence of its volume. | `security-model.md:127`, `133`, `186` |
| Control channels | The output of the commands of the Daemon reaches the Daemon and the terminal, not cleaned. | `security-model.md:164`, `189` |
| Volumes | A `dir` volume is a Host folder. A Host tool that opens it can run code. Files persist between sessions. | `security-model.md:95-97`, `176` |
| SSH agent | None: my file has no `git.sign`. `-A` would open the whole agent. | `security-model.md:187`, `190` |
| Registry proxy | None: no container engine and no registry. | `security-model.md:185` |
| Build | Open to its own list, before the hostile code runs. The agent does not use this path. The Alpine mirrors are not in `plan`. | `security-model.md:188` |
| DNS | Closed for undeclared names, in the tested cases (strict mode on, one rule set). | `verification.md:115` |
| Git on the way out | The Host fetches from a repository that the attacker controls. Not in the table of channels. | finding 5 |

### 8.3 Verified and assumed

**Verified on la boiste or its own test build**

- DNS (`verification.md:115`): "Only the declared name `github.com` reached the server."
- The placeholder with `git` (`verification.md:143`): "`$GH_TOKEN` in the sandbox was the placeholder `LB_PH_GH_TOKEN`, not the real value."
- MCP secrets (`verification.md:137`): "The product tests found no real value in the frozen copy, the Daemon log, the state of msb, the `/proc` of the MicroVM and its files."
- IPv6 (`verification.md:106`): "IPv6: no egress." One Host with no IPv6 network.

**Verified on msb or on a prototype, presented as "Verified"**

- Filter bypass (`verification.md:104`): "The usual ways around the domain filter fail".
- No route to the Host (`verification.md:105`): "The sandbox does not reach the gateway, the Host name of msb, private addresses, the cloud metadata address, or a Toolset MicroVM."
- Header forms (`verification.md:139`): "With a simulated agent, the real value reaches the allowed host". This row says that the agent is simulated.

**Assumed or not verified**

- Escape (`security-model.md:45`): "no test tries an escape".
- Code that reads hostile data (`verification.md:165-167`): "Not verified: no line-by-line review."
- Real agent with a secret (`verification.md:141`): "Not verified".
- Agent and MCP (`verification.md:195`): "Partly verified: `claude mcp list` shows the aggregator as connected (manual run)".
- A domain that resolves to a private address (`verification.md:202`): "Not verified; `plan` cannot mark it".
- Wildcards (`verification.md:114`): "Not verified".

### 8.4 What she requires before really hostile code

1. The filter bypass set, run again on the product and kept as a repeatable test.
2. A fuzz test on the three parsers of the Daemon, or the aggregator in a separate process with fewer rights.
3. On her side: a separate macOS user or a spare Mac, a Claude account made for the audit, a key with the fewest rights, one environment for each repository, and no tool of the Host in the volume folders.
4. For known malware: a disposable machine, not la boiste on her daily Mac.

### 8.5 Promises stronger than their evidence, contradictions, README gaps

**Stronger than the evidence**: findings 1, 2, 3, 4, 5, 9.

**Contradictions**: `secrets.md:5` against `secrets.md:182` (finding 3). "The full list of the known limits" against limits that are on other pages only (finding 2).

**Missing from the README**

- The Daemon and msb run with the rights of the user, so a defect there gives access to the user account. The README says only that the Daemon "gets requests from the sandbox".
- Which filter tests ran on the product.
- A link for the use "audit a repository that you do not trust".

### 8.6 Code checks (6 of 6)

| # | Claim | What the code shows |
|---|---|---|
| 1 | The network is deny by default, also with an empty list | True. `internal/runtime/msb/config.go` sets `DefaultEgress: PolicyActionDeny`. The sandbox and the MCP servers never set `IsOpen`; only `internal/image/builder.go:70` does. |
| 2 | DNS rebind protection is set to true for a closed network | True. Same function, `RebindProtection: &rebind`. |
| 3 | A refused secret is blocked and logged, explicitly | True. `SecretViolationAction: ViolationActionBlockAndLog`. |
| 4 | The SSH agent filter exists only with a signing key, and signs with declared keys only | True. `NewService` returns `nil` with no key. `SignWithFlags` refuses an undeclared key. |
| 5 | An approval ID is the first 8 bytes of a SHA-256 | True. `internal/approval/approval.go:107-109`. |
| 6 | The product tests cover the bypass of the filter | Not found. A search of `internal/e2e`, `internal/runtime/sandbox`, `internal/toolset/mcp/vm_test.go` and `examples/host-engine` for fronting, QUIC, the metadata address and `resolv.conf` gave no test. `vm_test.go` covers the secret policy and the gateway address. |

## 9. Journal

| Minute | What happens |
|---|---|
| 0-6 | README. "What stays open" is concrete. Good first sign. |
| 6-28 | Security model. Clear attacker, clear assumptions. "No test tries an escape" is written, which raises my trust. |
| 28-48 | Verification table, line by line. "Verified: experiment 09" for the most important row. I note to open it. |
| 48-57 | Secrets. The first paragraph says "no real value"; the last table says "Unknown". |
| 57-60 | Network reference. My hour is over and I have no file. I would ask an assistant here. |
| 60-75 | I continue: strict mode, the describe-the-access guide (very useful), the MCP example. |
| 75-89 | I look for how to bring in hostile code with no forge. A note sends me to the tutorial and to the CLI reference. |
| 89-96 | I write the file. `check` and `plan` pass the first time. |
| 96-117 | I compare pages. No allow list on the MCP block in `plan`: closed or open? |
| after | Experiment 09 uses `lbhost`, which "stands in for the future `la-boiste` command". My trust in the word "Verified" drops. |

## 10. Findings

1. `[severity: important]` `[type: doc]` `repo/docs/verification.md:104` and `:105`
   - What happened: the rows say "Verified: [experiment 09]" for "The usual ways around the domain filter fail" and for the absence of a route to the Host. Experiment 09 ran `lbhost`, not the product. Its README says: "It stands in for the future `la-boiste` command." The verification page never says this. I found no product test of these bypasses.
   - Expected: the status says what was tested.
   - Fix: write "Verified on the prototype `lbhost` with msb 0.8.5, not repeated on `la-boiste`" in these rows, and say it once in "How la boiste is tested" for all the experiments.

2. `[severity: important]` `[type: doc]` `repo/docs/security-model.md:145`
   - What happened: "This is the full list of the known limits." The list does not have the `ca.key` of msb, readable by each process of the Host user (`network-reference.md:44`), the keychain item whose content is not verified (`troubleshooting.md:70`), or the unknown trust store of msb for upstream certificates (`network.md`, "The trust store that msb uses for this check is not known").
   - Expected: a full list, or no such promise.
   - Fix: add these three rows, or write "the main known limits".

3. `[severity: important]` `[type: doc]` `repo/docs/sandbox/secrets.md:5`
   - What happened: "No real value is in the frozen copy, the Daemon log, the state of msb, the `/proc` of the MicroVM or its files." Line 182 of the same page says that the real value in "the binaries, the libraries, the cache and the SSH files of msb" is "Unknown". The page does not name the keychain item `dev.microsandbox.managed-secret`, which can hold the secret.
   - Expected: the opening sentence has the same scope as the scan.
   - Fix: write "The scan found no real value in ...; it did not cover the cache, the binaries, the SSH files or the macOS keychain item of msb".

4. `[severity: minor]` `[type: doc]` `repo/docs/sandbox/network.md:41`
   - What happened: "So DNS is not a channel to send data out." `verification.md:115` gives the limit: "Not known: strict mode off, other rule sets."
   - Expected: the conclusion has the limit of its test.
   - Fix: write "In the tested cases (strict mode on), DNS did not carry data out".

5. `[severity: important]` `[type: doc]` `repo/docs/cli/commands.md:557`
   - What happened: "`git fetch` writes only the objects and the branch in your repository". I ran the same form of command between local repositories: Git also created a tag from the remote (`[new tag] evil-v1 -> evil-v1`). The advice is for "code that you do not trust", so the attacker chooses the tag names in my repository.
   - Expected: a true statement and a safer command.
   - Fix: add `--no-tags` to the `git fetch` commands here and in the tutorial, and correct the sentence.

6. `[severity: important]` `[type: product]` `plan` output, block `mcp "memory"`
   - What happened: an MCP server with no `allowOutbound` shows no `allow_outbound` line, also with an explicit `allowOutbound: []`. A build with no list is open to the whole Internet, so a reader cannot know which default applies.
   - Expected: `allow_outbound = []   # no network`.
   - Fix: always print `allow_outbound` for each MicroVM, and state in `network-reference.md` that an empty list reaches nothing.

7. `[severity: important]` `[type: doc]` `repo/README.md:177` and `repo/docs/sandbox/how-to-work-on-a-project.md:10`
   - What happened: "for a repository that you do not trust, use one environment for it only". No page gives the full path for this case. I took the parts from the security model, the tutorial, the CLI reference, the MCP example and the removal guide. Nothing covers the dependencies of the test suite without a class A registry, or the first clone on the Host.
   - Expected: one short guide, "How to audit a repository that you do not trust".
   - Fix: write this guide with a closed Boistefile, the no-forge flow, the boundary tests and the clean-up, and link it from the README.

8. `[severity: minor]` `[type: doc]` `repo/docs/cli/commands.md:537` and `:545`
   - What happened: the text sends the reader to `verification.md#cli` for `-L`, and to `verification.md#daemon-storage-and-ade` for the no-forge flows. Both rows (120 and 121) are in the Network section.
   - Expected: the link opens the section that has the row.
   - Fix: change both anchors to `#network`.

9. `[severity: minor]` `[type: doc]` `repo/README.md:155`
   - What happened: "no private address unless a rule opens it". A public domain that resolves to a private address is "not known" (`security-model.md:161`), and `plan` cannot mark it.
   - Expected: the exception is in the sentence.
   - Fix: add "a domain that resolves to a private address is not tested".

10. `[severity: minor]` `[type: doc]` `repo/README.md:178`
    - What happened: "**The Daemon**, on the Host, gets requests from the sandbox". The consequence is only in the security model: a defect "would run with the rights of the user on the Host".
    - Expected: the consequence in the README, because it decides if hostile code is acceptable.
    - Fix: add "with your user rights, and its parsers have no line-by-line review".

11. `[severity: minor]` `[type: doc]` `repo/examples/mcp-servers/Boistefile.cue:16`
    - What happened: the only MCP example has the root rule `allowOutbound: ["otel.example.com:4318"]`, which turns strict mode off for the sandbox and for each server. The comment says so, but a reader who copies the file starts from the weaker mode.
    - Expected: the example to copy keeps strict mode on.
    - Fix: use port 443 in this example, and keep the port 4318 case in the network guide.

12. `[severity: important]` `[type: maintainer-decision]` `repo/docs/security-model.md:127`
    - What happened: "A move of the aggregator to a separate process is not decided." The parser of hostile data is in the same process as the registry credentials, with the rights of the user.
    - Expected: a decision, because this is the shortest path from the sandbox to the Host in the code of la boiste.
    - Fix: decide the separate process, or add fuzz tests on the three parsers and record it.

13. `[severity: important]` `[type: replay-gap]` stage B
    - What happened: `replays/` is empty. No step after `plan` can be compared with a real run.
    - Expected: at least `start`, the no-forge flow, an MCP tool call and the filter bypass set.
    - Fix: record the seven runs of section 7, the bypass set first.

## 11. What works well

- The security model names the attacker, the assets and the assumptions before the features.
- "Not verified: la boiste did not audit the code of msb or of the hypervisor, and no test tries an escape." Keep this sentence.
- The table of channels outside `allowOutbound`, with "Exists when". It let me exclude three channels in one minute.
- The classes A and B of the hosts. Few projects say that an allowed GitHub or model API is an exfiltration path.
- "How to describe the access of an environment", with its two example results.
- `verification.md` has an action for most of the unverified rows.
- The advice to put a key in the `secrets` of the MCP server when only that server uses it.
- `check` and `plan` were correct the first time, and `plan` never showed the secret value.
- The code agreed with the five behavior claims that I checked.

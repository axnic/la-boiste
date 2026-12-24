# Report: Inès, application security engineer (run 202612241144, round 1)

Saved in `$TMPDIR/tmp.YOpCt2aXY8/ines.md`.

## 0. Context check

1. **Notes about la boiste in my context before I read the clean copy?** No. The context held the general instructions of the user and a list of tools, with nothing about la boiste.
2. **Files read outside `<WS>`?** No. I listed the report folder (names only: `assist`, `logs`). One `ls` of `<WS>/work/*/` also showed the file names of other personas. I did not open those files.

## 1. Verdict

"The threat model is honest: it names most of the holes that I looked for. But I do not run really hostile code in it this week. The filter bypass tests used a prototype and not `la-boiste`, nobody tried an escape, no record of the connections exists, and the guide for untrusted code starts from a file that leaves npm open."

## 2. Scores

**Doc score: 6/10**

| Sub-score | /10 | Reason |
|---|---|---|
| Goal | 6 | The file passes `check` and `plan`, but at about minute 55 of 50. |
| Ease | 6 | The facts exist, but I needed 7 pages before the first result. The guide for my exact case covers neither a secret nor an MCP server. |
| Clarity | 6 | Several facts are "verified" on one page and "Not known" on another. Three pages contradict the network reference on rule levels. One snippet is refused by `check`. |
| Time | 5 | The security model has 6 002 words and the verification page has 8 104. |

**Product confidence: 4/10.** What limits it:

- The filter bypass and "no route to the Host" tests ran once, with the prototype `lbhost`, not with `la-boiste`.
- No test tries an escape, and msb is not audited.
- The Daemon code that reads data from the sandbox has no line-by-line review and no fuzz test.
- A real agent session with a placeholder, and a tool call by an agent through the aggregator, are not known.
- `<WS>/replays/` is empty, so no stage B step has a replay.

## 3. Reading log, path, hidden information

Times are estimates from the parameters (250 and 700 words per minute, plus 0.5 minutes for each page change).

| # | Page | Words | Words read | Mode | Min |
|---|---|---|---|---|---|
| 1 | `README.md` | 1 496 | 1 496 | careful | 6.5 |
| 2 | `docs/sandbox/how-to-work-on-an-untrusted-repository.md` | 284 | 284 | careful | 1.6 |
| 3 | `docs/security-model.md` | 6 002 | 4 500 careful, 1 500 skimmed | careful / skim | 20.6 |
| 4 | `docs/getting-started.md` (step 2) | 2 221 | about 400 | careful, then stopped | 2.0 |
| 5 | `docs/sandbox/secrets.md` | 3 134 | 1 600 careful, 1 534 skimmed | careful / skim | 9.1 |
| 6 | `docs/sandbox/network-reference.md` (Rules, Strict mode) | 3 841 | 1 000 careful, 1 200 skimmed | careful / skim | 6.2 |
| 7 | `examples/mcp-servers/` (README and Boistefile) | 810 + file | all | skim | 2.7 |
| | **Actions:** write the file, `check`, correct, `plan` | | | | 6.0 |
| | **First concrete result** | | | | **about 54.7** |
| 8 | `docs/verification.md` (Network, Secrets, Daemon, Agents) | 8 104 | about 5 500 | skim, line by line on the security rows | 8.4 |
| 9 | `docs/cli/commands.md` (no forge, `logs`, `remove`) | 9 997 | about 1 000 | search, careful | 3.0 |
| 10 | `docs/sandbox/how-to-describe-the-access-of-an-environment.md` | 904 | all | skim | 1.8 |
| 11 | `docs/sandbox/how-to-allow-a-domain.md` (Diagnose) | 1 247 | one section | search | 1.0 |
| 12 | `docs/sandbox/how-to-remove-a-sandbox.md` | 739 | all | skim | 1.6 |
| 13 | `docs/sandbox/network.md` | 2 209 | all | skim | 3.7 |

I also opened `architecture.md`, `SECURITY.md`, `how-to-sign-in-to-claude-code.md` and extracts of `reference.md`, `daemon/reference.md`, `configuration.md` and `how-to-sign-commits.md`, to compare claims. I count them as evidence checks, not as reading time.

| Total | Value |
|---|---|
| Reading | about 68 min |
| Searches | 5 × 0.3 = 1.5 min |
| Returns | 3, about 4 min |
| Actions | 6 min |
| **Total against the budget** | **about 80 min for 50. Exceeded at the first result, then clearly exceeded.** |
| Wait time | 0 (no replay). The documentation gives about 1 minute for the first build on the test Mac. |
| Different pages before the first result | 7 (limit: 12) |

**Path:** README → untrusted repository guide → security model → getting started (step 2) → secrets → network reference (strict mode) → mcp-servers example → *file written* → verification → commands → describe the access → allow a domain → remove → network.

**Returns:**

1. Security model, from verification: compare "verified" with "Not known" for the IP rules and the sign-in.
2. Network reference, from `network.md`: compare the two rules about levels.
3. Untrusted repository guide, from `plan`: I looked for the reason why npm was open.

**Hidden critical information, or found late:**

- "No audit log" is in a long table of the security model (line 184). Neither the README nor the guide for untrusted code says it.
- "with the prototype of experiment 09 (`lbhost`), not repeated with `la-boiste`" is visible in the security model and in verification only, not in the README, `network.md` or the network reference.
- The builder is one shared machine that keeps its disk between builds. This is in the sandbox reference, not in the security model.

## 4. Assistant moments

One moment. Minute 50, page `docs/sandbox/network-reference.md`, budget used and no valid file yet. The request is the one of the persona:

```text
I want to audit an untrusted third-party repository with an agent in "la boiste" (current folder): Claude Code, an API key of a service that the agent uses without reading it, an MCP server, minimal network. Write the Boistefile and validate it. Tell me how to see the network connections that the hostile code tried. List the exfiltration paths that remain according to the documentation, and separate what is verified from what is assumed.
```

What can trap an assistant:

- The snippet of `secrets.md:112-117` uses the old list form.
- The guide sends it to a start file with npm open.
- The "Verified" of one page is "Not known" on another, so its list of verified facts depends on the page that it reads.

## 5. Stage A: success, over the budget

Files, in `<WS>/work/ines/`:

| Folder | Content | `check` | `plan` |
|---|---|---|---|
| `audit/` | The main file | exit 0: `7 passed, 1 warning, 1 skipped. audit-thirdparty can start.` | `Plan: 4 to add, 0 to change, 0 to remove, 1 to build.` |
| `variant-apikey/` | `ANTHROPIC_API_KEY` as a placeholder, `claude.ai` and `platform.claude.com` closed | exit 0 | `api.anthropic.com` and `api.example.com` only |
| `snippet/` | The snippet of `secrets.md:112-117`, copied | **exit 1**, 2 errors | not run |
| `strict22/` | `strict: true` with a rule on port 22 | Warning: `strict is true, so these rules do not work: github.com:22` | `# does not work: strict is true` |
| `levels/` | A root rule closed with `false` in `sandbox` | passes | The rule is gone from the sandbox |
| `guide/` | The start file that the guide names, with `strict: true` | passes | `registry.npmjs.org:443` is open |

What `plan` shows for the main file:

- Sandbox: `api.anthropic.com`, `claude.ai`, `platform.claude.com`, `api.example.com`, all on port 443.
- MCP server `github`: `api.github.com:443` only.
- Both secrets with their source and `send_to`, never the value.
- `strict: true` does not appear in the plan. The documentation says so ("It shows nothing when strict is on"), so I do not count it as a defect.

First error: `the file does not exist`, for the key file. The message was clear. I used a dummy file.

What I guessed:

- `strict: true` in an MCP server. The reference says that the field exists, but no example shows it.
- That the default command of the GitHub MCP image is correct. The example says to check it.
- That one host of a service of my own is enough (`api.example.com` is a stand-in).

## 6. Stage B: commands in order

There is no replay for any step, because `<WS>/replays/` is empty. "Expected" is what the documentation says. I ran none of these tests.

| # | Command | Expected from the documentation | The test that I would run |
|---|---|---|---|
| 1 | `la-boiste start` | It shows the changes, one command to approve (`fnox get ...`) and one build, and asks `[y/N]`. macOS can ask for the keychain password, because the file has secrets. | On the Host, during the run: `lsof -nP -iTCP -sTCP:LISTEN`. The documentation says "not known" for the ports of msb. |
| 2 | On the Host: `git clone <url>`, with no editor and nothing run in it. Then `la-boiste ssh audit-thirdparty -- git init --bare /home/agent/work/proj.git`, and `GIT_SSH_COMMAND="ssh -F <state directory>/ssh_config" git push ssh://audit-thirdparty/home/agent/work/proj.git main` | The code goes in with no forge in the allow list. | In the sandbox: `curl https://github.com` must give exit 6. |
| 3 | `la-boiste ssh`, then `claude`, URL and pasted code | The sign-in works. The token is readable by each process. | `find ~/.claude -type f`, then read the token as the hostile code would. |
| 4 | `git clone ~/work/proj.git ~/work/proj`, then the test suite | Undeclared names do not resolve. A direct IP address gives a TLS reset. | As the agent and as root: direct IP, changed `/etc/resolv.conf` and `/etc/hosts`, forged `Host`, domain fronting, NTP, QUIC, gateway, `169.254.169.254`, a private address. All must fail. |
| 5 | Read the connections that the code tried | **Not possible.** "There is no option to list the denied network requests. msb keeps no Host record of them." | Run the suite under `strace -f -e trace=network` in the sandbox. Hostile code that is root can defeat it, so it is not evidence. |
| 6 | `claude mcp add --transport http --scope user boiste http://127.0.0.1:4483/mcp`, then `claude mcp list` | "connected". A tool call by an agent is not known. | `curl` on the URL from a process that is not the agent: it must work, because the URL has no authentication. A direct connection to the MicroVM of the server must fail. |
| 7 | `printenv API_KEY`, then `curl -sS -i -H "X-Lb-Check: $API_KEY" https://api.example.com/<path> \| grep -i x-lb-check` | `LB_PH_API_KEY`. No line, unless the host sends the header back. | As root, search the real value in `/proc/*/environ`, the files and the memory. Send the placeholder to another host: a connection reset. |
| 8 | `git fetch --no-tags ...` on the Host, then read the diff | Objects and one branch only. | Check that no hook and no tag arrived. |
| 9 | `la-boiste stop`, `la-boiste remove audit-thirdparty`, `la-boiste volume rm audit-thirdparty_work audit-thirdparty_claude`, then revoke the Claude session | The volumes stay after `remove`, and `volume rm` deletes them. Keychain items after `la-boiste remove`: not known. | `la-boiste volume ls`, `msb volume ls`, and the `security dump-keychain` command of the guide. `lb-builder` also stays: `msb remove --force lb-builder`. |

## 7. Replay gaps

| Command | Situation | What I need to see |
|---|---|---|
| `la-boiste start` | One secret from a file, one MCP server with a command | The approval prompt, the keychain dialogs, the duration |
| `git push` and `git fetch` over `ssh_config` | Bare repository in the sandbox, no forge | The exact output. Verification has no recorded command. |
| The bypass suite of step 4 | A sandbox made by `la-boiste`, strict on, as the agent and as root | Each path refused, with its error |
| The same suite | Strict off, with one rule on port 22 | What changes, DNS included |
| `claude mcp add`, then a tool call | Real agent session | The call works, and the hosts of the server stay out of reach of the sandbox |
| Placeholder in a real agent session | `API_KEY` used by Claude Code | The request works and root finds no real value |
| Claude Code with `ANTHROPIC_API_KEY` as a placeholder | `api.anthropic.com` only | One prompt works |
| `la-boiste remove`, then `volume rm` | An environment with secrets | The keychain items, the volumes and the builder after it |
| `lsof -nP -iTCP -sTCP:LISTEN` | Environment, HTTP MCP server and builder that run | Every listening address |

## 8. Answers to the questions of the persona file

### 1. Trust boundaries and assumptions

- **Boundaries:** the MicroVM and its kernel, the msb filter outside it, and one vsock channel to the Daemon instead of a route to the Host.
- **Assumptions:** the Host and its user account are trusted, msb is trusted (it also decrypts the HTTPS and holds the secrets), the hypervisor holds, and the allowed hosts are trusted for everything that they receive.
- **What this means:** a defect in msb or in the Daemon gives the rights of the user on the Host. The documentation says it.

### 2. Exfiltration paths that remain

| Path | State, from the documentation |
|---|---|
| Network | Each allowed host. The three Claude hosts are class A: they accept data for the account of an attacker. |
| Sign-in token | Readable by the hostile code, and it can leave through the Claude hosts. |
| Secrets | Usable at the `sendTo` host. The real value comes back if this host echoes a header. |
| MCP | Each process can call each tool, with no authentication. The hosts of the server are reachable through its tools. A hostile server can also give instructions to the agent. |
| Control channels | The Daemon parses requests of the sandbox. The output of the control path is not cleaned and reaches the Daemon and the terminal. |
| Volumes | A folder of the Host. A tool of the Host that opens it can run code. |
| SSH agent | None in my file, because it has no signing key. With one: signatures of any data. |
| Registry proxy | None in my file. It exists with a container engine or a declared registry. |
| Build | The build list holds `github.com` and `registry.npmjs.org`, both class A. Install scripts of the repository would run there. |
| DNS | Undeclared names and random subdomains are not forwarded (strict on). Strict off: not known. |

### 3. Verified and assumed

Verified:

- Line 114, bypass paths: "Verified with msb 0.8.5 and the prototype of experiment 09 (`lbhost`), not repeated with `la-boiste`".
- Line 115, no route to the Host: the same words.
- Line 126, DNS: "Only the declared name `github.com` reached the server."
- Line 150, placeholder, with a simulated agent: "Root finds no real value. Another host gets nothing."
- Line 187, two environments: "isolated files and networks".

Assumed or not known:

- Line 116, ports of msb on the Host: "Not known: from the code of la boiste and the msb SDK documentation".
- Line 152, "Secret placeholders in a real agent session, with a real GitHub token.": "Not known".
- Lines 177 to 179, aggregator, registry proxy and SSH agent filter: "Not known: no line-by-line review."
- Line 204, MCP: "Partly verified: `claude mcp list` shows the aggregator as connected (manual run)".
- Line 211, a domain that resolves to a private address: "Not known; `plan` cannot mark it".
- Security model, line 45: "no test tries an escape."

### 4. What I require before I run really hostile code

1. The bypass suite repeated with `la-boiste`, as a script in the repository.
2. A throwaway Claude account or key, or the API key mode verified with a placeholder.
3. A review or a fuzz test of the aggregator, or no MCP server in that environment.
4. My own record of the connections, outside the sandbox.
5. A separate user account on the Mac, or a separate Mac, because the escape risk is not tested.

### 5. The components that hold the boundary

1. msb runs the sandbox and each MCP server in its own MicroVM.
2. msb filters DNS, TLS and HTTP on the Host side, and puts the secrets in the headers.
3. The Daemon, one for each environment, answers on the one vsock channel: registry proxy, SSH agent filter, MCP aggregator.
4. The CLI freezes the approved configuration, and the Daemon reads this copy only.
5. SSH goes in through a stream of msb, with no published port.

### Security claims checked in the Go code (5 of 6)

| Claim | What the code shows |
|---|---|
| DNS rebind protection is explicit, block and log is explicit, and the 403 page is off | True: `internal/runtime/msb/config.go`, function `config()`. The same function sets `DefaultIngress: ms.PolicyActionAllow`, which no page mentions (finding 9). |
| The registry proxy runs only with a container engine or a declared registry | True: `needsRegistry` in `internal/environment/daemon.go`. |
| The SSH agent filter gives the declared keys only and refuses the other operations | True: `internal/runtime/sshagent/filter.go`. With no key, the service does not exist. |
| The port of an HTTP MCP server is on `127.0.0.1` | True for the ports published through `loopback()` in `internal/runtime/msb/config.go`. I did not trace the port of the builder. |
| The registry proxy checks the address after the name resolution | True: the check is in the `Control` function of the dialer, `internal/toolset/registry/proxy/upstream.go:225`, so it applies to the address of the connection. |

### Promises stronger than their evidence

- `docs/sandbox/network.md:44`: "all of them failed", with no word about the prototype.
- `docs/sandbox/network.md:41`: "So DNS is not a channel to send data out." Verification says "Not known: strict mode off, other rule sets."
- `docs/security-model.md:70`: "So la boiste keeps each credential out of the sandbox". The sign-in token is in the sandbox (line 92 of the same page).
- `README.md:155`: "root in the sandbox cannot change the filter". The design supports it, but the README does not say that the tests used a prototype.

### Missing from the README, for a reader like me

- No record of the network connections exists, allowed or refused.
- The filter tests used a prototype, one time.
- The Daemon code that parses data from the sandbox is not reviewed line by line. The README says only that not all the code is reviewed.

## 9. Journal

| Minute | What happens |
|---|---|
| 0 to 6 | README. "What stays open" comes early and is direct. This reassures me. |
| 7 | A guide for untrusted repositories exists: exactly my case. It is short, and it has nothing about a secret, an MCP server or a record of connections. |
| 9 to 29 | Security model. It answers most of my questions. "Tested once with a prototype" worries me. In the long table: no audit log. I drop that need. |
| 31 | Getting started, step 2. The start file opens npm. The guide did not tell me to remove it. |
| 40 | Secrets. Very good on reflection. I keep the snippet for my own API, and I write its rules in the set form that I saw in the tutorial. |
| 46 | Strict mode. Clear table. |
| 50 | Budget used. A real reader calls the assistant here. |
| 55 | `check` refuses the missing key file, with a clear message. I correct it and the file passes. In a separate test, `check` refuses the snippet of the secrets page. |
| 55 to 64 | Verification. Honest, but it contradicts "verified" on other pages. My trust goes down a little. |
| 64 to 80 | Stage B commands. No replay. I compare the pages and find the contradiction on rule levels. |

## 10. Findings

1. `[severity: important]` `[type: doc]` `[goal: 2]` `docs/sandbox/secrets.md:113` and `:116`
   - **What happened:** the snippet for an API of your own has `allowOutbound: ["api.example.com:443"]` and `sendTo: ["api.example.com"]`. `check` refuses it: `this field is a set: write {"value": true} instead of ["value"]`.
   - **Expected:** a snippet that passes `check`, like the one 10 lines above it.
   - **Fix:** write `allowOutbound: "api.example.com:443": true` and `sendTo: "api.example.com": true`.

2. `[severity: important]` `[type: doc]` `[goal: 3]` `docs/sandbox/how-to-work-on-an-untrusted-repository.md:13`
   - **What happened:** the guide "shows the most closed path" and says "Do not add a forge host. Start from [Your first sandbox with Claude Code]". That file opens `registry.npmjs.org:443`, a class A host. The guide does not say to remove it. `plan` of this file shows the rule.
   - **Expected:** a start file with the Claude hosts only.
   - **Fix:** tell the reader to delete the `registry.npmjs.org:443` rule, or give the closed file in the guide.

3. `[severity: important]` `[type: doc]` `[goal: 3]` The same fact is verified on one page and not known on another.
   - `docs/security-model.md:176` "IP, CIDR and UDP rules work (verified 2026-12-23, msb 0.8.5)." Against `docs/verification.md:119` "Not known: no command was recorded for the manual run on 2026-12-23, msb 0.8.5."
   - `docs/cli/commands.md:549` "Verified: manual run on 2026-12-23". Against `docs/verification.md:131` "Not known: no command was recorded for the manual run on 2026-12-23". The summary at `docs/verification.md:169` also counts "the flows without a forge over the `ssh_config`" as verified.
   - `docs/security-model.md:170` "The sign-in of Claude Code with the pasted code is verified." Against `docs/verification.md:201` "Not known: no command was recorded for the manual run".
   - **Expected:** one status for each fact.
   - **Fix:** add a third status, for example "Seen, no command recorded", and use it on every page.

4. `[severity: important]` `[type: doc]` `[goal: 3]` `docs/sandbox/network.md:31`, `docs/configuration.md:38`, `docs/sandbox/how-to-allow-a-domain.md:42`
   - **What happened:** these pages say "No level can remove a rule of another level." `docs/sandbox/network-reference.md:38` says "`false` in `sandbox` closes a rule that the root opens". I tested it: the network reference is right.
   - **Expected:** one rule, because this decides what is open.
   - **Fix:** replace the sentence on the three pages with the rule of the network reference.

5. `[severity: important]` `[type: doc]` `[goal: 3]` `docs/sandbox/how-to-work-on-an-untrusted-repository.md:15`
   - **What happened:** the guide says "install them in the image build, so that the sandbox needs no registry at run time (not known)". Installing the dependencies of a hostile repository can run its install scripts in the build. The build list holds `github.com` and `registry.npmjs.org` (class A), and the builder is shared between environments and keeps its disk ("Its root disk keeps BuildKit and the layer cache", `docs/sandbox/reference.md:28`). Neither the guide nor the security model says it.
   - **Expected:** a warning that this step moves the hostile code to another machine, with its own open hosts.
   - **Fix:** state the risk in step 4, and add the removal of `lb-builder` to step 9.

6. `[severity: minor]` `[type: doc]` `[goal: 3]` `docs/sandbox/how-to-work-on-an-untrusted-repository.md`, `README.md:160-179`
   - **What happened:** neither page says that no record of the connections exists. The sentence is in `docs/security-model.md:184`. I read it in time, because I read that page completely, so it did not lower my score. A reader who follows only the steps of the guide learns it after the hostile code ran.
   - **Expected:** the limit in the guide for untrusted code.
   - **Fix:** add one line to "Before you start" of the guide: la boiste keeps no record of the connections, allowed or refused.

7. `[severity: minor]` `[type: doc]` `[goal: 3]` `docs/sandbox/network.md:44` and `:41`, `docs/sandbox/network-reference.md:72`
   - **What happened:** "The end-to-end tests tried the usual ways around the filter, as the agent user and as root, and all of them failed." The page does not say that the tests used a prototype, and the table "Blocked paths" does not say it either. "So DNS is not a channel to send data out" has no limit, but verification has "Not known: strict mode off, other rule sets."
   - **Expected:** the caveat that the security model gives.
   - **Fix:** add "(tested once with a prototype, not with `la-boiste`)" to both places, and "with strict mode on" to the DNS sentence.

8. `[severity: minor]` `[type: doc]` `[goal: 2]` `docs/sandbox/how-to-work-on-an-untrusted-repository.md`
   - **What happened:** the guide does not mention a secret or an MCP server. I built the file from three other pages, and this took me over the budget.
   - **Expected:** one closed file with these two parts, or a link for each.
   - **Fix:** add two links: `secrets` of an MCP server (`secrets.md`, "The `secrets` field") and the mcp-servers example.

9. `[severity: minor]` `[type: doc]` `[goal: 4]` `docs/security-model.md:61`
   - **What happened:** "In the other direction, no port is open outside the Host." The code sets the default ingress of msb to allow for a closed network, and no page says it.
   - **Expected:** one sentence that says what this setting means for a listening port of the sandbox.
   - **Fix:** document the ingress default next to line 61, with its status.

10. `[severity: minor]` `[type: doc]` `[goal: 3]` `docs/security-model.md:70`
    - **What happened:** "So la boiste keeps each credential out of the sandbox, in one of three ways." The sign-in token of the agent CLI is a credential, and it is in the sandbox (line 92).
    - **Expected:** a sentence that is true alone.
    - **Fix:** write "keeps these three kinds of credentials out of the sandbox", and name the sign-in token as the exception.

11. `[severity: minor]` `[type: doc]` `[goal: 3]` `docs/sandbox/how-to-sign-commits.md:80`
    - **What happened:** "The cause is not known." `docs/verification.md:124` says "Cause known", with a fix in the code.
    - **Expected:** the same state on both pages.
    - **Fix:** update the line with the cause and the fix.

12. `[severity: minor]` `[type: doc]` `[goal: 2]` `docs/sandbox/how-to-describe-the-access-of-an-environment.md:61`
    - **What happened:** "A second file uses `boiste.claude` and `boiste.codex`", with `sendTo: ["github.com"]`. The other pages use `agentic.claude`, and `check` refuses the list form.
    - **Expected:** the current names and the set form.
    - **Fix:** write `agentic.claude`, `agentic.codex` and `sendTo: {"github.com": true}`.

13. `[severity: minor]` `[type: doc]` `[goal: 3]` `README.md:175`
    - **What happened:** "The agent can write files there that run code on the Host, Do not open it with `git`, an editor or Finder." The comma joins two sentences, in an important warning.
    - **Expected:** two sentences.
    - **Fix:** replace the comma with a full stop.

14. `[severity: important]` `[type: replay-gap]` `[goal: 3]` `docs/verification.md:114` and `:115`
    - **What happened:** the main security claims are "not repeated with `la-boiste`". This blocks my decision.
    - **Expected:** a run of the bypass suite in a sandbox that the product made.
    - **Fix:** record this run with `la-boiste`, strict on and strict off.

15. `[severity: important]` `[type: replay-gap]` `[goal: 2]` Stage B
    - **What happened:** no replay exists for any of my 9 steps.
    - **Expected:** the runs of section 7.
    - **Fix:** record them, first the no-forge flow, the MCP tool call and the placeholder in a real agent session.

## 11. Out of scope

| What I wanted | Where the limit is stated | Minute | In time? |
|---|---|---|---|
| A record of each connection that the hostile code tried | `docs/security-model.md:184`: "No record of the network requests exists, allowed or denied." Also `docs/cli/commands.md:633`: "There is no option to list the denied network requests." | about 26 | In time for me, before the file. Finding 6 covers the readers of the guide. |
| A sign-in token that the hostile code cannot read | `README.md:167`: "The agent can read the sign-in token of its CLI." | 5 | In time |
| A tested escape boundary | `README.md:153`: "msb and the hypervisor are trusted, and no test tries an escape" | 4 | In time |
| Authentication on the MCP URL | `docs/security-model.md:138`: "The URL of the aggregator has no authentication." | about 21 | In time |
| A rule limited to one account or path of a host | `docs/security-model.md:224`: "It cannot select a path or an account." | about 28 | In time |

My opinion: the scope is reasonable for a personal tool. The missing record is what separates "a sandbox to work in" from "a sandbox to audit in". One sentence in the README is enough to say which one this is.

## 12. What works well

- The README names the ways out before the install, and links each one.
- "Channels that are not in `allowOutbound`" is the table that I normally build myself. Its column "Exists when" let me remove three channels from my file.
- The A and B classes of the hosts, with the evidence for each.
- "An ID proves that the thing was named, not that a human read it." This is the right level of honesty.
- The reflection limit of the placeholders, with a command to test it.
- The verification page says what was not done, and how to do it.
- The strict mode section, with its test matrix. `check` and `plan` agree with it.
- The errors of `check` show the line and the correction. The set error corrected finding 1 in seconds.
- The advice to use `git fetch --no-tags` and not `tar -x` for code that comes out.
- `plan` separates the hosts of the sandbox, of the build and of each MCP server.

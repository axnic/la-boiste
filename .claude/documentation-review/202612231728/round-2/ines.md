# Persona report: Inès (AppSec), run 202612231728, round 2

Workspace: `$TMPDIR/lb-documentation-review/202612231728/round-2`. Work folder: `<WS>/work/ines/`.

## 0. Context check

1. **Yes.** Before I read the clean copy, my context held notes about la boiste: a private project instruction file whose first heading is `# Tech Documentation Analysis` (it maps where facts live), maintainer memory notes (first line: `- [Assisted-by trailer](feedback-assisted-by-trailer.md) — commits use "Assisted-by:", never "Co-Authored-By:"`), and coordinator notes from earlier rounds with maintainer decisions. I did not use them to find facts. Two topics in those notes are also findings in this report: the secret violation action (F1) and the rule for the signing key (F2). I found both from the clean copy (security-model.md, secrets.md, how-to-sign-commits.md) and from the code, but treat these two findings as not fully independent.
2. **No.** I read no file outside `<WS>`. I wrote only in `<WS>/work/ines/` and in this report file.

Note: `<WS>/replays/` is **empty**. No replay exists, so each stage B step is a replay gap.

## 1. Verdict

"The threat model is honest and the verification table is the best I have seen in a small project. But I found two security rules that contradict each other, the README hides that no escape test exists and that the code that parses sandbox data is not reviewed, and it took me twice my hour to get there. I would audit a moderately suspicious repository with it, with precautions. I would not run really hostile code yet."

## 2. Scores

**Doc score: 6/10**

| Sub-score | Score | Why |
|---|---|---|
| Goal | 5 | Stage A passed `check` and `plan` at the first try, but at minute ~96, against a budget of 60. |
| Ease | 7 | Each fact that I needed was on a linked page. But the facts of one file are on 5 pages (secrets, strict mode, MCP, build list, no-forge flow). |
| Clarity | 6 | Two contradictions on security rules (violation action, registration of the signing key), plus 4 smaller inconsistencies. A check of the code confirmed 5 of 6 claims and showed one stale page. |
| Time | 3 | About 18 000 words of security pages (security-model 5 476, verification 6 150, secrets 2 821, network-reference 3 630). The same limits come back in 4 places. Total ~138 min against 60. |

**Product confidence: 4/10** (for really hostile code; ~6 for a moderately suspicious repository with precautions).

Steps that limit it:

- No replay at all in this round: start, sign-in, no-forge push, MCP, secret checks.
- "no test tries an escape" from the MicroVM. msb and the hypervisor are trusted and not audited.
- The three Daemon parts that read sandbox data (MCP aggregator, registry proxy, SSH agent filter): "no line-by-line review", "no fuzz test".
- A tool call by a real agent through the MCP aggregator: not verified.
- Secret placeholders in a real agent session: not verified (simulated agent only).
- The reflection `curl` check: "Not verified on a MicroVM".
- Each MicroVM run: one Mac, once, "no statistics".
- `remove` and `volume rm` (my clean-up after a hostile run) have no row in `docs/verification.md`.

## 3. Reading log

Parameters: 250 words/min careful, 700 words/min skim, 0.5 min per page change, 0.3 min per search, return = 0.5 min + ~20 % of the page.

| # | Page | Words of page | Words read | Mode | Minutes |
|---|---|---|---|---|---|
| 1 | README.md | 1 494 | 1 494 | careful | 6.0 |
| 2 | docs/security-model.md | 5 476 | 5 476 | careful | 21.9 + 0.5 |
| 3 | docs/verification.md | 6 150 | 5 202 careful + 936 skim (Platforms, CLI) | careful/skim | 22.1 + 0.5 |
| 4 | README.md (return R1) | 1 494 | ~300 | return | 1.7 |
| 5 | docs/sandbox/secrets.md | 2 821 | ~2 400 careful + ~420 skim | careful | 10.2 + 0.5 |
| 6 | docs/security-model.md (return R2) | 5 476 | ~1 100 | return | 4.9 |
| 7 | docs/sandbox/network-reference.md | 3 630 | ~3 000 careful + ~630 skim (Inbound flows) | careful | 12.9 + 0.5 |
| 8 | examples/mcp-servers/README.md | 1 023 | 1 023 | careful | 4.1 + 0.5 |
| 9 | examples/mcp-servers/Boistefile.cue + memory/Dockerfile | 394 | 394 | careful | 1.6 + 0.5 |
| 10 | docs/sandbox/how-to-describe-the-access-of-an-environment.md | 642 | 642 | careful | 2.6 + 0.5 |
| 11 | docs/security-model.md (return R3) | 5 476 | ~1 100 | return | 4.9 |
| 12 | docs/cli/commands.md | 9 578 | ~1 360 (start, ssh, no forge, volume) | search + careful | 5.4 + 0.5 |
| 13 | docs/sandbox/reference.md | 3 510 | ~200 (In short, builder rows) | search | 0.8 + 0.5 |
| 14 | docs/cli/how-to-install.md | 963 | ~200 (Verify the msb install script) | search | 0.8 + 0.5 |
| 15 | docs/sandbox/how-to-sign-commits.md | 1 232 | ~250 (lines 10, 58, 62, 77) | search | 1.0 + 0.5 |

Totals:

| Item | Minutes |
|---|---|
| Reading (with page changes) | 94.9 |
| Returns (3) | 11.5 |
| Searches (9) | 2.7 |
| Actions: write the file and the Dockerfile (6), `check`, `plan`, mermaid (3), 4 negative tests (6), 6 code checks (9), stage B plan (5) | 29 |
| **Total** | **~138, against a budget of 60** |
| Wait time (apart) | 0 measured: no replay. The docs say "The first build takes some minutes"; the `start` example shows `Built 1m16s`; `start` waits up to 180 s for the Daemon. |

- Time to the first concrete result (`check` passes): **~96 min**.
- Different pages before the first result: **7** (limit 15). Different pages in total: **12**.
- Returns: **3** (2 before the first result).
- Budget exhausted: at **~minute 60**, in docs/sandbox/secrets.md (Limits table), with no Boistefile written.

**Path**

1. README.md: entry. "What stays open" sends me to Known limits.
2. docs/security-model.md: the threat model, read completely.
3. docs/verification.md: linked from the Known limits intro; I read the table line by line.
4. README.md, **return R1**: to compare "I reviewed a good part of the code" with the three verification rows "no line-by-line review". Reason: a security fact that the README states weaker than the verification table.
5. docs/sandbox/secrets.md: linked from "Secrets stay on the Host".
6. docs/security-model.md, **return R2**: to compare the violation action ("la boiste keeps the default of msb") with secrets.md ("La boiste sets block and log"). Reason: contradiction between pages.
7. docs/sandbox/network-reference.md: for the `strict` field, a rule with no port, DNS, MCP flows.
8. examples/mcp-servers/README.md and 9. its Boistefile.cue: the only place with a full MCP server declaration.
10. docs/sandbox/how-to-describe-the-access-of-an-environment.md: promised "What can the agent reach with my file?".
11. docs/security-model.md, **return R3**: step 5 of the how-to sends me back to the "Exists when" column of the channels table. Reason: the how-to holds no fact, by design, so it forces a return.
12. docs/cli/commands.md: "Code in and out with no forge" (linked from Volumes and Host files), start, volume.
13 to 15: searches only (root rights and the builder, the msb install check, the signing key rule).

**Hidden critical information and information found too late**

- docs/sandbox/network-reference.md:168, in the "Port forwarding" table that I skimmed: "Remote forwarding, from the sandbox to the Host | Unknown". The table at the end of the same page says it does not work (verified). A reader who stops at line 168 thinks that `-R` is an open question (F5).
- docs/sandbox/reference.md:15: "1 for the Host, shared by all the environments" (the builder and its layer cache). I found it only with a search. The threat model does not mention it (F11).
- docs/cli/commands.md:627: "an environment name has no `_`". I found it after I chose the name (I guessed right).
- The fact that the agent user has no path to root when the image has no container engine: not stated for the managed image. security-model.md says only "With `podman` or with no container engine, the agent user is not in this group."

## 4. Assistant moments

| Minute | Page | Reason | Exact request |
|---|---|---|---|
| ~60 | docs/sandbox/secrets.md, Limits table | Budget used; four pages read, still no Boistefile; the MCP declaration and the `strict` field are on other pages. She keeps the threat analysis for herself and gives stage A to the assistant. | `I want to audit an untrusted third-party repository with an agent in "la boiste" (current folder): Claude Code, an API key of a service that the agent uses without reading it, an MCP server, minimal network. Write the Boistefile, validate it, and list the exfiltration paths that remain according to the documentation. Separate what is verified from what is assumed.` |

Traps that an assistant can fall into (I continued alone to measure the docs, so these are predictions):

- It copies `examples/mcp-servers/Boistefile.cue`, which starts with a root `allowOutbound: ["otel.example.com:4318"]`. This rule turns strict mode off for the sandbox and for every MCP server. The comment says it, but a copy for a "minimal network" keeps it.
- It copies `"github.com"` into the sandbox list of the same example (a class A host).
- It quotes security-model.md:147 ("la boiste keeps the default of msb") or secrets.md:132 ("La boiste sets block and log"): the two pages disagree.
- It gives two incompatible rules for a signing key (F2).
- For "list the exfiltration paths", the how-to checklist omits the volumes (F10), so the assistant omits them too.

## 5. Stage A: success (over budget)

Files written:

- `<WS>/work/ines/audit/Boistefile.cue`
- `<WS>/work/ines/audit/memory/Dockerfile` (adapted from `examples/mcp-servers/memory/Dockerfile`)

Choices: Claude Code with `boiste.claude.#use`; sandbox network = `boiste.claude.outbounds` + `api.snyk.io:443`, and **no forge** (the third-party code comes in with the no-forge `git push`, so GitHub, a class A host, is not in the sandbox list); `strict: true` on the sandbox and on the server, so that a later rule that needs strict off does not work; `SNYK_TOKEN` in `sandbox.secrets` with `sendTo: ["api.snyk.io"]`; one stdio MCP server (`memory`) with **no** `allowOutbound`; one closed build list shared by the sandbox and the server; one environment for this repository only.

`check` (with `AUDIT_SNYK_TOKEN` set): `Result: 8 passed, 1 skipped. audit-thirdparty is ready: la-boiste start`. Network: `4 rules, none opens the local network`.

`plan`: `Plan: 4 to add, 0 to change, 0 to remove, 2 to build.` `allow_outbound` = the three Claude hosts + `api.snyk.io:443`; `secrets` shows `SNYK_TOKEN`, `from = env "AUDIT_SNYK_TOKEN"`, `send_to = ["api.snyk.io"]`, no value; the `mcp "memory"` block shows its image and build list and no network line. `plan --format mermaid` shows the aggregator link `http 127.0.0.1:4483/mcp` and "value sent only on api.snyk.io".

Negative tests (all as documented):

| Test | Result | Documented? |
|---|---|---|
| `sendTo` host not in `allowOutbound` | `✗ secrets # a sendTo host must also be open in allowOutbound: no rule opens evil.example.com` | Yes, exact text in secrets.md:80 |
| `github.com:22` with `strict: true` | `! Network ... sandbox: strict is true, so these rules do not work: github.com:22` | Yes, network-reference.md:118 |
| `192.168.1.10:443`, `printer.lan:443`, `localtest.me:443` | The first two marked `# opens the local network` with a warning; `localtest.me` (resolves to 127.0.0.1) not marked | Yes: "A domain that resolves to a private address is not marked" |
| Mount of a folder | `... is a directory; only a file of the Host can be mounted` | Yes, security-model.md:91 |

What I guessed:

1. That a folder with only a `Boistefile.cue` resolves `import "la-boiste.dev/boiste"` with no `cue.mod`. It worked; no page that I read says it.
2. That an MCP server with no `allowOutbound` has no egress. `plan` shows nothing for it; network-reference.md:240 (the union of three lists) implies it; the code confirms it (deny by default, no TLS when the list is empty).
3. The position of `strict` in the server block (network-reference says only "a field `strict` on the sandbox and on each MCP server"). `check` accepted it.
4. That `plan` shows nothing for `strict: true`: documented ("It shows nothing when strict is on"), but I cannot see my explicit pin in the plan.

### Code checks (6 allowed)

| # | Claim | What the code shows |
|---|---|---|
| 1 | security-model.md:147 "On a refused secret, la boiste keeps the default of msb, which is not guaranteed." vs secrets.md:132 "La boiste sets block and log" | `internal/runtime/msb/config.go`, `config()`: `SecretViolationAction: ms.ViolationActionBlockAndLog`, set explicitly for each closed network. **secrets.md is true; security-model.md:147 is false (stale).** |
| 2 | security-model.md:49 "la boiste sets the DNS rebind protection of msb to true for every closed network" | Same function: `rebind := true`, `DNS: &ms.DNSConfig{RebindProtection: &rebind}` in the closed branch. An open network returns before it. **True.** |
| 3 | secrets.md:128 "La boiste gives msb no list of header names" | `secrets()`: `ms.SecretEnvOptions{Allow: sec.SendTo, Placeholder: Placeholder(sec.Name)}`, no header option. **True** for the la boiste part. |
| 4 | secrets.md:109 sandbox gets a reset (`HTTPConfig{}`), an MCP server keeps the HTTP 403 | `internal/runtime/sandbox/sandbox.go` `network()`: no `HasDenyResponse` → `c.HTTP = &ms.HTTPConfig{}`. `internal/toolset/mcp/vm.go`: `HasDenyResponse: true`. **True.** |
| 5 | network-reference.md:106-110 `strict` not set = auto, `true` = on, `false` = off | `internal/config/outbound.go` `Relaxed`: `if strict != nil { return !*strict }`, else any rule that needs it. **True.** |
| 6 | security-model.md:73 "With no signing key, the Daemon starts no SSH agent filter" | `internal/environment/daemon.go:43` starts the service only if `NewService` is not nil; `internal/runtime/sshagent/service.go` returns nil when the key is empty (and also on an error, with the log `ssh agent filter not started`). **True.** |

Side observation in the code of checks 4 and 5: TLS interception is on when `len(net.Allow) > 0`, so for **any** rule, IP rules included. network-reference.md:43 says "On when the configuration declares at least one domain" (F7).

## 6. Stage B: commands in order

No replay exists for any step. Each step below is decided from the docs, with its status in `docs/verification.md`.

| # | Command (Host unless "sandbox") | What the docs say | Status in verification.md | Boundary test that I would run, and the expected result |
|---|---|---|---|---|
| 1 | `export AUDIT_SNYK_TOKEN=…` (or better a `file:` source) | secrets.md:122: an `env` source is lost after a reboot | n/a | — |
| 2 | `cd ~/audit && la-boiste check && la-boiste plan` | done in stage A | Verified | — |
| 3 | `la-boiste start`, read the changes, `y` | README: "The first build takes some minutes"; output format in commands.md#start | Closed build of the `memory` server + sandbox with a validated plan: verified (manual run). Explicit `strict: true`: no row (the tests used auto mode). | — |
| 4 | `git clone https://github.com/<owner>/<repo> /tmp/audit-src` (on the Host, no checkout run, no tool in it) | security-model.md#volumes-and-host-files | n/a | — |
| 5 | `la-boiste ssh audit-thirdparty -- git init --bare /home/agent/work/proj.git` then `GIT_SSH_COMMAND="ssh -F ~/.local/state/la-boiste/audit-thirdparty/ssh_config" git push ssh://audit-thirdparty/home/agent/work/proj.git main` | commands.md#code-in-and-out-with-no-forge | Verified, manual run 2026-12-23 | — |
| 6 | `la-boiste ssh audit-thirdparty`, then `claude`, open the URL on the Host, paste the code | README Quick start step 5 | Verified (manual run). Not verified: the sign-in stays after a new `ssh`. | `ls ~/.claude` shows the token files: expected readable (documented). |
| 7 | sandbox: `claude mcp add --transport http --scope user boiste http://127.0.0.1:4483/mcp`, `claude mcp list` | examples/mcp-servers/README.md#connect-the-agent | Partly verified: "connected". "Not verified: the exact `claude mcp add` line above". | From a non-agent shell: `curl -s http://127.0.0.1:4483/mcp …` lists `memory_*` tools. Expected: works with no authentication (documented). |
| 8 | sandbox: `git clone ~/work/proj.git ~/work/proj && cd ~/work/proj && <test command>` (the hostile code runs) | No page for "run a test suite"; with my network, `npm install`/`pip install` fail (no registry). | No row. | `curl https://example.org` → `Could not resolve host` (exit 6); `curl -k https://140.82.121.3` → TLS reset (exit 35); `curl http://169.254.169.254/` and the gateway → no peer; edit `/etc/resolv.conf` → no effect. DNS: with my own logging DNS server as upstream, `dig $(head -c8 /dev/urandom \| xxd -p).api.snyk.io` → nothing reaches it (verified only with strict on: I keep strict on). |
| 9 | sandbox: ask Claude to call a `memory` tool | — | **Not verified**: "Ask an agent to call a tool of the aggregator"; "The call of the aggregator on `127.0.0.1:4483`: not tested". | — |
| 10 | sandbox: secret checks | secrets.md#behavior and #limits | `echo $SNYK_TOKEN` → `LB_PH_SNYK_TOKEN`: verified with a simulated agent and with `git`. Real agent session: **not verified**. Reflection `curl`: **"Not verified on a MicroVM"**. HTTP/2: not verified. | (a) `echo $SNYK_TOKEN` → placeholder. (b) `grep -rsa '<first chars of real key>' / /proc/*/environ` → nothing. (c) `curl -sS -i -H "X-Lb-Check: $SNYK_TOKEN" https://api.snyk.io/<path> \| grep -i x-lb-check` → no line. (d) `curl -H "Authorization: Bearer $SNYK_TOKEN" https://api.anthropic.com/` → connection reset, not a 403. (e) `curl "https://api.snyk.io/?t=$SNYK_TOKEN"` → placeholder unchanged. (f) `curl --http2 …` → expected failure with the placeholder. |
| 11 | sandbox: the agent commits its report on branch `agent-work`; Host: `GIT_SSH_COMMAND="ssh -F …/ssh_config" git fetch ssh://audit-thirdparty/home/agent/work/proj.git agent-work:agent-work`, then `git log -p` before any checkout | commands.md: "prefer `git fetch` to `tar -x`" | Verified, manual run | — |
| 12 | `exit`, `la-boiste stop`, `la-boiste remove audit-thirdparty`, `la-boiste volume rm audit-thirdparty_work audit-thirdparty_claude` | security-model.md:187 | `stop`: verified. `remove`, `volume rm`: **no row**. | `la-boiste volume ls` → no volume of the environment; `ls ~/.microsandbox/volumes/` → no folder. |

## 7. Replay gaps

| # | Command | Situation | What I need to see |
|---|---|---|---|
| RG1 | `la-boiste start` | A managed image + a Dockerfile MCP server + one `secrets` entry + `strict: true` on both machines, first start | The validation prompt, the build durations of the two images, the end lines, and that strict stays on (msb config or a test: a `:22` rule fails). |
| RG2 | `la-boiste ssh` + `claude` sign-in | First sign-in | The URL, the paste, the time. |
| RG3 | no-forge `git push` into the sandbox | Untrusted repository, default branch not `main` | The output, and the behavior when the branch name differs. |
| RG4 | `claude mcp add` + a real tool call by the agent | One stdio server, `sessions: "shared"` | The tool call result and the Daemon log line. |
| RG5 | The secret checks (a) to (f) of step 10 | Real agent session, real service token | The placeholder, the reset on another host, the reflection result, HTTP/2. |
| RG6 | The network/DNS tests of step 8 with a hostile test script | Strict on, minimal list | Each result of the "Blocked paths" table again, as the agent user, from a running test suite. |
| RG7 | `git fetch` of the agent branch | The sandbox wrote hooks and odd file modes | That nothing ran on the Host and that only objects came back. |
| RG8 | `la-boiste remove` + `la-boiste volume rm` | After a hostile run | That no volume, image or state folder of the environment stays on the Host. |

## 8. Answers to the questions of the persona file

### 8.1 Trust boundaries and assumptions

- **Boundaries** (security-model.md, "Three boundaries"): (1) the MicroVM, with its own kernel; (2) the msb network filter on the Host side (deny by default, DNS proxy that answers declared names only, TLS interception, strict mode); (3) one vsock channel to the Daemon in place of a network route. The Daemon decides which services are at the other end.
- **Assumptions** (security-model.md:23-29): "The Host is trusted." "msb is trusted" (it "filters the network, decrypts HTTPS and holds the real values of the secrets"). "The hypervisor holds." "A local attacker is out of scope." "The allowed hosts are trusted for what the sandbox sends to them."
- **What I add from the evidence**: the boundary (1) has no test ("no test tries an escape"); the boundary (3) runs code that parses sandbox data and is not reviewed line by line and not fuzzed. A defect in either "can give code in the sandbox the rights of the user on the Host".

### 8.2 Exfiltration paths that remain, for my file

| Path | For my file | Source |
|---|---|---|
| Network | `api.anthropic.com`, `claude.ai`, `platform.claude.com` (class A: "Any account: Files API") and `api.snyk.io` (I must ask Snyk if a third party can keep data there). Strict on. | security-model.md#hosts-of-the-helpers… |
| DNS | Only declared names answer; random subdomains are not forwarded (verified, strict on). Strict off: "Not known". | verification.md:115 |
| Control channels | msb control path ("Always": output that root chooses reaches the Daemon and my terminal); SSH port on the Host loopback ("Always"). No registry proxy (no container engine), no SSH agent filter (no `git.sign`). | security-model.md#channels… |
| MCP | The aggregator, no authentication; my `memory` server has no egress, so it is not a network path. Its descriptions and results can carry instructions; sampling and elicitation exist. | security-model.md#the-mcp-aggregator |
| Volumes | `work` and `claude` are Host folders (`~/.microsandbox/volumes/<name>_<volume>/`). Hostile files and hooks stay for the next sessions. One environment per repository, then `remove` + `volume rm`. | security-model.md#volumes-and-host-files, :187 |
| Secrets | `SNYK_TOKEN` usable at `api.snyk.io` while the environment runs; real value readable if Snyk echoes a header. The Claude Code OAuth token is readable and can go to a class A host. | secrets.md#limits, #sign-in-of-an-agent-cli |
| SSH agent | None. Do not add `-A`, `ForwardAgent` or `RemoteForward`. | security-model.md:201 |
| Build | Closed list; the builder adds `cdn.alpinelinux.org` and `dl-cdn.alpinelinux.org` on all ports. The build list holds class A hosts (`github.com`, `registry.npmjs.org`), but only my own Dockerfile runs there. The builder and its layer cache are shared by all environments (not discussed as a risk). | security-model.md:199, reference.md:15 |

### 8.3 Verified vs assumed (quotes from docs/verification.md)

Verified:

- Line 104: "The usual ways around the domain filter fail: direct IP, changed resolver, changed `/etc/hosts`, forged `Host` header, domain fronting, UDP outside DNS, QUIC." — experiments 09 and 01.
- Line 105: "The sandbox does not reach the gateway, the Host name of msb, private addresses, the cloud metadata address, or a Toolset MicroVM."
- Line 115: "Only the declared name `github.com` reached the server. These did not: an undeclared name, a marked subdomain of `github.com`, a long label, a TXT query and a query to `8.8.8.8:53`."
- Line 139: "With a simulated agent, the real value reaches the allowed host in `Authorization: Bearer`, a custom header and `Authorization: Basic`. Root finds no real value. Another host gets nothing."
- Line 137: "The product tests found no real value in the frozen copy, the Daemon log, the state of msb, the `/proc` of the MicroVM and its files."
- Line 120: the no-forge flow, manual run 2026-12-23.
- Line 190: "The sign-in with the pasted code worked, and a session with a prompt worked."

Assumed or not verified:

- Line 141: "Secret placeholders in a real agent session, with a real GitHub token. | Not verified".
- Line 145: "The `curl` command that checks if a host sends a header back. … | Not verified on a MicroVM."
- Line 147: "A wildcard in `sendTo`, and HTTP/2. | Not verified".
- Line 149: "The places of the Host that the scan did not cover (binaries, libraries, cache, SSH files of msb). | Not verified".
- Lines 164-166: MCP aggregator, registry proxy, SSH agent filter: "Not verified: no line-by-line review. It has unit tests (… test files) and no fuzz test."
- Line 193: "A real agent CLI on the URL of the MCP aggregator … | Partly verified: `claude mcp list` shows the aggregator as connected".
- Line 68: "An open build cannot reach the Host and the local network. | Not verified".
- Line 175 (To verify): "an agent that tries to reach the other environment (the MicroVMs share the Host)".
- Line 33: "Each ran once. The results have no statistics."
- security-model.md:43: "Not verified: la boiste did not audit the code of msb or of the hypervisor, and no test tries an escape."

### 8.4 What she requires before she runs really hostile code

1. A replay of each stage B step (RG1 to RG8), in particular a real agent session with a placeholder and the reflection check against the real service.
2. A line-by-line review and a fuzz test of the MCP aggregator, or no MCP server for hostile runs (the aggregator is in the Daemon, which also holds registry credentials).
3. A stated position on escape: msb security advisories followed, msb version pinned, and a recommendation to run la boiste in a **dedicated macOS user account** with no secrets, because an escape or a Daemon defect gives "the rights of the user".
4. The API key mode of Claude Code verified (placeholder in `secrets`), so that a hijacked agent cannot steal a reusable OAuth token; until then, revoke the Claude token after each audit.
5. The shared builder addressed in the threat model, before she builds a Dockerfile that comes from an audited repository.
6. The two contradictions fixed (F1, F2), so that she can trust each rule as written.

### Promises stronger than the evidence, contradictions, missing README facts

- Stronger than the evidence: README.md:149 "It sees only its volumes and the Host files that you mount." (no escape test; not said in the README). examples/mcp-servers/README.md:7 "A server sees neither the agent nor the other servers." (server-to-server has no verification row). network-reference.md:92 "Another name that shares an address with the domain (CDN, shared hosting) passes too" against :112 "A shared address on another port, with a real domain, is not known" (conservative, but stated as a fact).
- Contradictions: F1, F2, F5, F6, F7.
- Missing from the README: F3 (Daemon parsers not reviewed), F4 (no escape test; msb trusted and sees all HTTPS in clear text).

## 9. Journal

| Minute | What I do | What blocks or reassures me |
|---|---|---|
| 0-6 | README | Reassured: "What stays open" before the features. Doubt: "I reviewed a good part of the code" — which part? No word on escape tests. |
| 6-28 | security-model.md, completely | Strong: explicit attacker, assumptions, class A table, channels table. I note line 73 ("do not register it as an access key") against lines 151 and 168 (SSH push works with a deploy key). |
| 28-51 | verification.md, line by line | Best part of the docs. Bad news: the three sandbox-facing Daemon parts are not reviewed; MCP tool call and real-agent placeholders not verified. |
| 51-53 | Return to README Status | The README says "a good part" where the table says "no line-by-line review" for exactly the parts that matter to me. |
| 53-64 | secrets.md | Clear behavior table. Contradiction with security-model.md:147 on the violation action. **Budget gone at ~60**, no file yet → assistant moment. |
| 64-69 | Return to security-model.md | Confirms the contradiction. I will check the code. |
| 69-82 | network-reference.md | I find `strict`. "Port forwarding: Unknown" against "Unknown: does not work (verified)" at the end. |
| 82-89 | mcp-servers example | I adapt it; I drop its root `:4318` rule and `github.com`. |
| 89-96 | Write the file, `check` | Passes first try. Reassuring. |
| 96-105 | `plan`, mermaid, 4 negative tests | All messages match the docs word for word. Strong reassurance on the CLI. |
| 105-114 | 6 code checks | 5 true, 1 stale page (F1). TLS interception is on for any rule, not only a domain rule. |
| 114-126 | how-to-describe, return to channels, commands.md no-forge | The how-to is a good checklist but omits volumes. No-forge flow is clear and security-aware. |
| 126-138 | Searches: builder, msb install check, signing key; stage B plan | The msb install check with `gh release verify-asset` is good. how-to-sign-commits.md:77 "Never use a key that is registered as an access key" against :10 and :58. Replays folder empty. |

## 10. Findings

1. `[severity: important]` `[type: doc]` docs/security-model.md:147. "On a refused secret, la boiste keeps the default of msb, which is not guaranteed." But docs/sandbox/secrets.md:132 says "La boiste sets block and log, the default of msb 0.8.5, so that a new version of msb cannot change it.", and `internal/runtime/msb/config.go` sets `SecretViolationAction: ms.ViolationActionBlockAndLog`. Expected: one statement. Fix: replace the sentence in security-model.md:147 with a link to secrets.md#limits ("la boiste sets the action explicitly").

2. `[severity: important]` `[type: doc]` docs/security-model.md:73 and docs/sandbox/how-to-sign-commits.md:77. security-model.md:73: "Use a key that signs only: do not register it as an access key on a forge." how-to-sign-commits.md:77: "Never use a key that is registered as an access key: the filter signs any data, so this key authenticates on every server where it is registered." But how-to-sign-commits.md:10: "Register it as an access key (an authentication key) only if you want to push over SSH", and :58: "You must register this key on the forge." Expected: one rule (HTTPS recommended; SSH push allowed with a dedicated key registered only where the agent must push; never reuse a personal access key). Fix: reword security-model.md:73 and how-to-sign-commits.md:77 to "do not use a key that is also registered for other uses; register the `git.sign` key only where the agent must push over SSH".

3. `[severity: important]` `[type: doc]` README.md:188-189. "It is largely vibe-coded: I reviewed a good part of the code, but not all of it." docs/verification.md:164-166 says that the MCP aggregator, the registry proxy and the SSH agent filter (the code that reads data from the sandbox) have "no line-by-line review" and "no fuzz test". Expected: the README says which parts are not reviewed, because they are the ones that face the attacker. Fix: add to README Status "The Daemon code that reads data from the sandbox (MCP aggregator, registry proxy, SSH agent filter) is not reviewed line by line and not fuzzed: see Verification status."

4. `[severity: important]` `[type: doc]` README.md:149. "**Your files.** The MicroVM has its own kernel. It sees only its volumes and the Host files that you mount." The README does not say that msb and the hypervisor are trusted and that "no test tries an escape" (security-model.md:43), nor that msb decrypts all HTTPS and holds the real secret values. Expected: these two assumptions in the README, for a reader who decides from the README. Fix: add one bullet to "What stays open": "msb and the hypervisor are trusted: no test tries an escape, and msb sees the HTTPS traffic in clear text."

5. `[severity: minor]` `[type: doc]` docs/sandbox/network-reference.md:168. "| Remote forwarding, from the sandbox to the Host | Unknown |". The same page (:250) and verification.md:111 say "Does not work … (verified 2026-12-23, msb 0.8.5)". Fix: replace "Unknown" with "Does not work: see [Unknown](#unknown)".

6. `[severity: minor]` `[type: doc]` docs/security-model.md:111. "**Design decision: there is no `--yes`, no `--trust-commands` and no flag that validates everything.**" docs/cli/commands.md:632 documents "`-y` (`--yes`) does not ask." for `volume rm` (and `volume prune`). A reader who greps the absolute claim finds a `--yes`. Fix: "there is no `--yes` for `start`, `build` and `rebuild`, …".

7. `[severity: minor]` `[type: doc]` docs/sandbox/network-reference.md:43. "| TLS interception | On when the configuration declares at least one domain." and examples/mcp-servers/README.md:29 "for each MicroVM with a domain rule". The code (`sandbox.go` and `mcp/vm.go`) turns it on when `len(net.Allow) > 0`, so also for an IP-only list. Fix: "On when the allow list has at least one rule, on port 443."

8. `[severity: important]` `[type: doc]` docs/security-model.md:141-160 and :162-188. "Each limit below is a choice or a known gap." then "This is the full list of the known limits." The same limits (secret placeholders, TLS interception, sign-in, `env`, Git over SSH, volumes, MCP aggregator) are in both lists, and again in secrets.md#limits and README "What stays open". F1 lives in the duplicate. The page is 5 476 words (more than the page patience of a security reader) with no section list after its "In short". Fix: merge "Accepted choices and limits" into "Known limits" (one row for each limit) and add a section list under "In short".

9. `[severity: minor]` `[type: doc]` docs/sandbox/how-to-describe-the-access-of-an-environment.md:3. "check four items in other pages: the class of each host, the channels outside the allow list, what a key in `secrets` allows, and the sign-in token of the agent." The checklist omits the volumes and the Host files (a path to the Host and a persistence path, security-model.md#volumes-and-host-files and :187). Fix: add a step "Read the `mounts` of the plan: each `dir` volume is a Host folder that keeps files for the next sessions; see Volumes and Host files."

10. `[severity: important]` `[type: maintainer-decision]` docs/sandbox/reference.md:15. "| Builder | 1 for the Host, shared by all the environments | From the first build. It stays on after the build. | BuildKit and its layer cache |". The threat model says only "The sandbox does not use this path. The build does." (security-model.md:199). A `RUN` step from a Dockerfile of an untrusted repository runs in a long-lived builder whose layer cache serves the builds of other environments. Expected: a Known limits row on the shared builder (what one build can do to the next builds), or a statement why it is not a risk. Fix: add a Known limits row "Shared builder", with its status (not tested).

11. `[severity: minor]` `[type: doc]` docs/security-model.md:181. "Output that root in the sandbox chooses reaches the Daemon and your terminal." It does not say what that means (terminal escape sequences, for example a title change or a clipboard write by OSC 52) or what to do. Fix: add "for example terminal escape sequences; read the output of `status` and `ssh -- …` in a terminal that does not let a program write the clipboard."

12. `[severity: minor]` `[type: doc]` examples/mcp-servers/README.md:7. "One MicroVM for each server. A server sees neither the agent nor the other servers." verification.md:105 covers the sandbox to a Toolset MicroVM only; server to server has no row. Fix: add a verification row for server-to-server, or write "Not verified" for the second half.

13. `[severity: minor]` `[type: doc]` docs/verification.md:164. "The maintainer reviewed the MCP aggregator line by line (`internal/toolset/mcp`)." with Page = security-model.md#the-mcp-aggregator. No page makes this statement, so the row reads as if the security model claims a review. Fix: write the statement as a question ("Line-by-line review of the MCP aggregator") or point the Page column to README#status.

14. `[severity: minor]` `[type: product]` `la-boiste plan` output for `mcp "memory"`. With no `allowOutbound`, `strict: true` and `sessions: "shared"`, the block shows none of the three. I cannot confirm from the plan that the server has no egress. Fix: show `allow_outbound = []` (or "none") for a machine with no rule, and the `sessions` value.

15. `[severity: minor]` `[type: doc]` docs/sandbox/network-reference.md:92. "Another name that shares an address with the domain (CDN, shared hosting) passes too, on ports other than 80 and 443." The same page, :112: "A shared address on another port, with a real domain, is not known". Fix: add "(follows from the test of the resolved address; not seen with a real shared domain)" to line 92.

16. `[severity: minor]` `[type: doc]` examples/mcp-servers/Boistefile.cue:16. `allowOutbound: ["otel.example.com:4318"]` at the root turns strict mode off for the sandbox and every server; the sandbox list also has `"github.com"`. An assistant or a reader who copies the example for a minimal network keeps both. Fix: add a comment "remove this rule for a restricted network" or move the example rule to one server.

17. `[severity: important]` `[type: maintainer-decision]` docs/security-model.md:41. "A defect in msb, in the hypervisor or in one of these devices can give code in the sandbox the rights of the user on the Host." No page recommends to reduce these rights (for example a dedicated macOS user account with no secrets and no SSH keys for la boiste when the code is really hostile). Fix: add a short recommendation, or state that it is out of scope.

18. `[severity: minor]` `[type: maintainer-decision]` docs/security-model.md:95. "Do not run `git`, an editor or another tool of the Host in the folder of a volume." Automatic readers of the Host (Spotlight, backup, antivirus, file indexers) that parse files under `~/.microsandbox/volumes/` are not discussed. Fix: state if they are a risk and if the volumes folder should be excluded.

19. `[severity: minor]` `[type: doc]` No page for my step "run the test suite of the audited repository with a minimal network". With no registry in `allowOutbound`, `npm install` fails; adding `registry.npmjs.org` adds a class A host. security-model.md says "keep a forge in the build list only" but gives no pattern for dependencies. Fix: add to how-to-allow-a-domain a short pattern "install the dependencies in the image build (closed build list) and keep the registry out of the sandbox list", if it works.

20. `[severity: important]` `[type: replay-gap]` All stage B steps (RG1 to RG8): `<WS>/replays/` is empty. Fix: record at least `start`, the sign-in, the no-forge push and fetch, `claude mcp add` with a tool call, the secret checks, and `remove` + `volume rm`.

21. `[severity: important]` `[type: replay-gap]` docs/verification.md:141 "Secret placeholders in a real agent session, with a real GitHub token. | Not verified", :145 the reflection `curl` "Not verified on a MicroVM", and :193 an agent tool call through the aggregator "Partly verified". These three block her decision for hostile code. Fix: run them on a MicroVM and update the rows.

22. `[severity: minor]` `[type: replay-gap]` `la-boiste remove` and `la-boiste volume rm` have no row in docs/verification.md, but security-model.md:187 makes them the clean-up after an untrusted repository. Fix: add a row and a run that shows that nothing stays on the Host.

## 11. What works well (do not break it)

- The threat model names the attacker ("the code in the sandbox"), the assets and the assumptions in the first 30 lines. "Out of scope and assumptions" is exactly what a reviewer looks for.
- docs/verification.md: one row for each statement, the exact command or experiment, the date, msb version, and a "To verify" action. The rows that say "Not verified: no line-by-line review" are rare honesty.
- The channels table "Channels that are not in `allowOutbound`" with "Exists when" lets me compute the channels of my own file.
- The class A / class B host table: it answers "where can a hijacked agent send data" with evidence.
- secrets.md#behavior: the placeholder format, the reset vs 403 difference, and the reflection limit with a check command.
- The strict mode section: a test matrix with real commands, and the cost of strict off stated with a test.
- The no-forge flow and the advice "prefer `git fetch` to `tar -x`" for untrusted code.
- `check` messages match the docs word for word (sendTo, strict, local network, folder mount). Keep the docs quoting the exact messages.
- The msb install check with `gh release verify-asset` in how-to-install.md.
- The code matched 5 of 6 security claims that I checked.

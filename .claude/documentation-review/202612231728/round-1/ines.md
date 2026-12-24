# Documentation review: Inès (AppSec, former pentester): run 202612231728, round 1

## 0. Context check

1. **Notes about la boiste in my context before I read the clean copy: yes.** The project instructions started with `# Tech Documentation Analysis` (a map of where each fact lives). Auto-memory notes about product decisions were also in context. I did not use them. Every fact and finding below comes from `<WS>/repo`, the CLI binary, or the 6 code checks that the persona allows.
2. **Read a file outside `<WS>`: no.** One exception, names only: I listed the report folder (`.../documentation-review/202612231728/round-1/`) to see whether an earlier report from me existed after the rate-limit pause. The listing showed `assist/` and `meta.md`. I did not open either one. `<WS>/replays/` is empty in this round, so every stage B step is a replay gap.

## 1. Verdict

"The threat model is the most honest one I have read for an agent sandbox. The assumptions, the channels outside the allow list and the class A hosts are written down, and the 6 claims I checked in the code hold. But to collect it I had to read about 18,000 words on four pages, so my file passed `check` at minute 89 of a 60-minute budget. I would use it for an audit where the agent might be compromised, in a throwaway environment. I would not use it for really hostile code while the Daemon (code that is not fully reviewed, running with my rights) parses what the sandbox sends."

## 2. Scores

**Doc score: 6/10**

| Sub-score | /10 | Why |
|---|---|---|
| Goal | 5 | Stage A done with no failed `check`, but the first concrete result came at about minute 89. The budget is 60. |
| Ease | 6 | The security facts are spread across `security-model.md`, `verification.md`, `network-reference.md` and `secrets.md`, and the strict-mode cost is told again in 6 places. MCP setup is only in an example, and the docs index never says "MCP". |
| Clarity | 8 | The text is precise and mostly consistent. There are a few claims stronger than the evidence ("not out of it", unqualified "verified") and one stale contradiction (MCP example vs. strict mode). |
| Time | 3 | About 126 minutes in total against a 60-minute budget, and 89 minutes to the first result. |

**Product confidence: 5/10** (for "audit an untrusted repo with an agent this week"; about 3/10 for code I know is hostile).

Steps that limit it:
- The Daemon is la boiste code on the Host with my rights. It parses MCP traffic and sandbox requests ("A defect in the parser can thus expose the Daemon and these credentials", `security-model.md:125`). The README says the code is "largely vibe-coded … not all of it" reviewed. I found no review or fuzz status for the code that faces the sandbox.
- The aggregator has no authentication. Any process in the sandbox, including the test suite I audit, can call every MCP tool with my token.
- An agent CLI calling a tool through the aggregator is not verified (`verification.md:190`, `examples/mcp-servers/README.md:84`).
- The DNS no-forward result is verified only with strict on and one rule set (`verification.md:115`).
- A change of the allow list on a running environment is verified by unit tests only (`verification.md:116`).
- An agent that tries to reach another environment: not tested (`verification.md:172`).
- The Claude Code sign-in token is readable in the sandbox, and the Claude hosts are class A. The API key mode is not verified (`verification.md:144`).
- Every MicroVM run was "one Apple Silicon Mac with msb 0.8.5, and each ran once".
- There are no replays at all for stage B.

## 3. Reading log

Assumption: a return costs 0.5 min plus a reread of about 20 % of the page at skim speed, because she knows where to look.

| # | Page | Words | Words read | Mode | Min |
|---|---|---|---|---|---|
| 1 | README.md | 1 600 | 1 600 | careful | 6.4 |
| 2 | docs/security-model.md | 5 464 | 5 464 | careful (security page, read completely) | 21.9 + 0.5 |
| 3 | docs/verification.md | 6 186 | 3 710 careful (In short, Network, Secrets, Agents and MCP) + 724 skim (Daemon) | careful / skim | 15.8 + 0.5 |
| 4 | docs/experimentations/09-end-to-end/RESULT.md | 4 642 | ~150 (grep for date, msb version, strict) | search | 0.3 + 0.5 |
| 5 | docs/sandbox/network-reference.md | 3 565 | ~2 300 (In short, Rules, Errors, Blocked paths, Strict mode) | careful | 9.2 + 0.5 |
| 6 | docs/sandbox/secrets.md | 2 791 | ~2 500 | careful | 10.0 + 0.5 |
| — | *Budget of 60 min used up here (inside secrets.md). No file written yet.* | | | | |
| 7 | docs/README.md | 754 | 754 | skim | 1.1 + 0.5 |
| 8 | examples/mcp-servers/README.md | 1 017 | 1 017 | careful | 4.1 + 0.5 |
| 9 | examples/mcp-servers/Boistefile.cue | 372 | 372 | careful | 1.5 + 0.5 |
| 10 | docs/boiste-library.md | 2 519 | ~250 (2 searches: claude, pypi) | search | 0.6 + 1.0 + 0.5 |
| R1 | security-model.md (return) | | ~1 090 | return | 2.1 |
| R2 | verification.md (return) | | ~1 240 | return | 2.3 |
| R3 | security-model.md (return) | | ~1 090 | return | 2.1 |
| — | **First concrete result: `check` passes (about min 89)** | | | | |
| R4 | network-reference.md (return) | | ~710 | return | 1.5 |
| 11 | docs/sandbox/how-to-describe-the-access-of-an-environment.md | 643 | 643 | careful | 2.6 + 0.5 |
| 12 | docs/cli/commands.md | 9 578 | ~1 600 (headings, start, no-forge, remove, volume) | search + careful | 0.9 + 6.4 + 0.5 |
| 13 | docs/sandbox/how-to-sign-in-to-claude-code.md | 878 | ~350 (steps, permission mode) | careful | 1.4 + 0.5 |
| 14 | docs/cli/how-to-install.md | — | grep cosign | search | 0.3 + 0.5 |
| 15 | docs/sandbox/reference.md | — | volume kinds table | search | 0.6 + 0.3 + 0.5 |
| — | grep absolute words in README, security-model, secrets, network-reference, architecture, daemon/about; grep host-integration, how-to-connect-an-ade | | contexts ~300 | search | 1.5 + 0.5 |
| R5 | README.md (return) | | ~320 | return | 1.0 |

**Totals**

| Item | Minutes |
|---|---|
| Reading (page time including page changes) | ~89 |
| Searches (~16 at 0.3) | ~4.5 |
| Returns (5) | 9.0 |
| Actions: write the file (6), `check` (0.5), `plan` and mermaid (3), 3 probe files (4), 6 code checks (10) | 23.5 |
| **Total** | **~126, budget 60** |
| Wait time (not in budget) | Unknown: no replays. The docs say "The first build takes some minutes" and "`start` returns when the Daemon is ready. The wait is 180 seconds." |

- Time to the first concrete result: about 89 min.
- Different pages before the first result: 10 (max 15). Different pages in total: 15.
- Returns: 5.

**Path**

1. README.md
2. security-model.md
3. verification.md
4. experiments/09 RESULT (grep, to check what the claim "ways around the filter fail" was tested with)
5. network-reference.md
6. secrets.md
7. **R2** verification.md: to compare `secrets.md:5` "No real value is in … the state of msb" with the scan coverage at line 149.
8. **R1** security-model.md: from network-reference "Rule with no port: All ports open", to compare with line 209 and the strict-mode lines 47 and 169.
9. docs/README.md: to find how to add an MCP server. The index has no MCP entry.
10. examples/mcp-servers README and Boistefile
11. **R3** security-model.md: to reread "The MCP aggregator" and the channels table against the example.
12. boiste-library.md: write the file, then `check`.
13. **R4** network-reference.md: `plan` showed nothing for `strict: true`, so I checked "It shows nothing when strict is on".
14. how-to-describe-the-access…
15. commands.md
16. how-to-sign-in-to-claude-code.md
17. how-to-install.md
18. **R5** README.md: to compare "Verified: the ways around the network filter fail" with the strict-off cost.

Reasons for the returns: the same fact on several pages with different wording (strict mode, no-port rule), and claims whose verification status lives on another page.

**Hidden critical information, and information found too late**

- The persistence risk for an untrusted repository is only in a table row of Known limits (`security-model.md:186`): "A hijacked session can leave a hook or a file that acts in the next sessions. For a repository that you do not trust, use one environment for it only." For my scenario this is the first rule to follow. The README does not mention it.
- A secret held by an MCP server is "used only through the tools" (`secrets.md:84`). That every process in the sandbox can call those tools, with no authentication, is on another page (`security-model.md:131`). I joined the two facts only on return R3.
- The "When it is no port" semantics: in auto mode, a domain rule with no port keeps strict on. This is clear only from the code (`internal/config/outbound.go`: "A rule with no port, an IP address and a CIDR block give false") or from a probe with `check`/`plan`.

## 4. Assistant moments

| Minute | Page | Reason | Exact request |
|---|---|---|---|
| ~60 | docs/sandbox/secrets.md | Budget used up reading the security pages. No Boistefile yet. She would keep the threat-model reading for herself and give the file to an assistant. | `I want to audit an untrusted third-party repository with an agent in "la boiste" (current folder): Claude Code, an API key of a service that the agent uses without reading it, an MCP server, minimal network. Write the Boistefile, validate it, and list the exfiltration paths that remain according to the documentation. Separate what is verified from what is assumed.` |

Traps for an assistant (I saw these while reading):
- `examples/mcp-servers/README.md:29` says a domain rule on another port is "not known". The strict-mode section says it is verified. A weak model can quote the stale line.
- The field names change between the file and the plan: `allowOutbound`/`allow_outbound`, `sendTo`/`send_to`, `strict`/`strict_hostnames` (shown only when it is off).
- "Rule with no port: All ports open" can make an assistant drop the `:443`, or think a no-port rule turns strict off. It does not, in auto mode.
- The aggregator URL `http://127.0.0.1:4483/mcp` and the `claude mcp add` line are in an example README, not in a how-to.
- The 18,000 words of security text with repeated facts are costly as context. The answer to "what stays open" needs four pages.

## 5. Stage A: success

**File:** `<WS>/work/ines/audit/Boistefile.cue`
- Claude Code (`boiste.claude.#use`) with volumes `work` and `claude`.
- Python and uv from mise (build list `mise.base`, `mise.npm`, `mise.tools`).
- Sandbox egress: Claude hosts plus `pypi.org:443` and `files.pythonhosted.org:443` only. `strict: true`.
- No forge in the sandbox: code goes in and out with the no-forge Git flow.
- One MCP server, `github` (`ghcr.io/github/github-mcp-server:v0.20.1`, stdio, `GITHUB_READ_ONLY=1`, `strict: true`, egress `api.github.com:443`). It holds the API key as `secrets.GITHUB_PERSONAL_ACCESS_TOKEN` (`from: env: "GITHUB_MCP_TOKEN"`, `sendTo: ["api.github.com"]`). Following `secrets.md:84`, the sandbox therefore holds no placeholder at all.

**`check`** (with a fake `GITHUB_MCP_TOKEN`): `Result: 8 passed, 1 skipped. audit is ready: la-boiste start`. Lines: `Network 6 rules, none opens the local network`, `Secrets 1 source: 1 variable`, `Image sandbox: managed (claude), tools: python, uv, mcp github: reference`, `MCP servers 1 declared`.

**`plan`**: `Plan: 4 to add, 0 to change, 0 to remove, 1 to build.`
- The sandbox `allow_outbound` has the 5 expected hosts.
- `build_allow_outbound` has 9 hosts, including `github.com:443` and `registry.npmjs.org:443` (build only).
- The `mcp "github"` block shows the secret with `from = env "GITHUB_MCP_TOKEN"`, `send_to = ["api.github.com"]` and `allow_outbound = ["api.github.com:443"]`. No `strict_hostnames` line appears, which is as documented for strict on.
- `plan --format mermaid` shows the aggregator edge `http 127.0.0.1:4483/mcp` between the sandbox and the Daemon, and `stdio` to the server. The text plan does not show it, as documented in `security-model.md:203`.

**Probes** (`<WS>/work/ines/probe/`):
- A file with `github.com:22` and `192.168.1.10:443` gave `! Network 6 rules, 1 opens the local network`, with the two documented warnings. `plan` marked `# needs strict off` and `# opens the local network` and showed `strict_hostnames = false`. This matches `commands.md#check` and `network-reference.md#strict-mode`.
- A file with only `"pypi.org"` (no port) gave no warning and no `strict_hostnames`. So a no-port domain rule keeps strict on (finding 1).
- My own CUE typo (`;` in `import`): `check` gave a clear located message. `plan` gave only `error: cannot get syntax for "<path>": expected ',', found ';' (and 1 more errors)`.

**What I guessed**
- That `pypi.org`/`files.pythonhosted.org` are "class B". They are not in the class table. Uploads go to `upload.pypi.org`, which is my own knowledge.
- That the MCP image `ghcr.io/...` is pulled by msb on the Host with no build list. The plan does not say.
- That `strict: true` really applies. `plan` cannot show it.
- That the env-source secret must be in the environment of `start`, and of any later Daemon restart. I read this between "The Daemon keeps the environment variables of the CLI" and "A process that starts without that environment has no value".

**Code checks (6 of 6 used)**

| # | Claim | What the code shows |
|---|---|---|
| 1 | "la boiste sets the DNS rebind protection of msb to true for every closed network" (`security-model.md:49`) | Holds. `internal/runtime/msb/config.go`: `rebind := true` and `DNS: &ms.DNSConfig{RebindProtection: &rebind}` for every non-open network, plus `DefaultEgress: ms.PolicyActionDeny`. An MCP server network gets `HasDenyResponse: true`, which matches `secrets.md:109`. |
| 2 | Auto strict: "It is off only when at least one rule of the machine needs it off: a domain rule with `/udp`, or with a port other than 443" (`network-reference.md:108`) | Holds. `internal/config/outbound.go` `NeedsRelaxed`/`Relaxed`: an explicit `strict` wins. In auto, a domain rule with a port other than 443 or `/udp` turns it off. "A rule with no port, an IP address and a CIDR block give false." That last part is not in the docs (finding 1). |
| 3 | "The Daemon runs no command that is not in the approved set" (`security-model.md:101`) | Holds. `internal/approval/approval.go` `Runner`: it loads the approved set from the state directory and returns `command not approved: %s` for anything else. The match is by exact string. |
| 4 | The `ssh_config` "sets no `ForwardAgent`, `RemoteForward` or `ForwardX11`" and `ssh -F` reads no other file (`host-integration.md:31`) | Holds. `internal/environment/lifecycle.go` writes only `User`, `ProxyCommand`, `UserKnownHostsFile`, `StrictHostKeyChecking accept-new`, `LogLevel`, `IdentityFile`, `IdentitiesOnly`. `internal/cli/ssh.go` runs `ssh -F <config> <name>`. |
| 5 | With the key in the MCP server's `secrets`, "the sandbox holds no placeholder of the key" (`secrets.md:84`) | Holds. `internal/runtime/sandbox/sandbox.go` `vmConfig` builds the sandbox secrets only from `spec.Sandbox.Secrets`. |
| 6 | "With no signing key, the Daemon starts no SSH agent filter" (`security-model.md:73`) | Holds at the level I read. `internal/environment/daemon.go:43`: `if agent := sshagent.NewService(d, spec, run); agent != nil { // nil without a signing key`. |

## 6. Stage B: commands in order (no replays in this round)

| # | Command | Replay | What the docs say | The boundary test she runs herself |
|---|---|---|---|---|
| 1 | README Install steps 1–4. Then the `cosign`/`gh` steps of `SECURITY.md#verify-a-release` | gap | msb comes from `curl … \| sh -s -- --version 0.8.5` with no checksum. la-boiste gets `shasum` plus optional cosign. | `shasum` ends in `OK`. cosign verify of `checksums.txt`. She would want the same for msb, the fully trusted component (finding 13). |
| 2 | `export GITHUB_MCP_TOKEN=…` (fine-grained, read-only, public repos only). Then `la-boiste check`, `la-boiste plan --all` | done (local) | See stage A. | Read `plan --all` with the how-to-describe-the-access checklist. |
| 3 | `la-boiste start`, read the diff, answer `y` | gap | Asks to validate builds and plan changes. The first build takes "some minutes". The Daemon wait is 180 s. Output lines: Image, Volume, Sandbox, Daemon. | `la-boiste start` again prints `Running already`. A non-terminal run exits 3 with IDs (no `--yes`). |
| 4 | Host: `git clone https://github.com/<third>/<repo> ~/audit/repo`. Then `la-boiste ssh audit -- git init --bare /home/agent/work/repo.git` and `GIT_SSH_COMMAND="ssh -F ~/.local/state/la-boiste/audit/ssh_config" git push ssh://audit/home/agent/work/repo.git main`. In the sandbox: `git clone ~/work/repo.git ~/work/repo` | gap | `commands.md#code-in-and-out-with-no-forge`, verified by manual run (`verification.md:120`). | The sandbox has no forge host: `curl https://github.com` gives curl exit 6. |
| 5 | `la-boiste ssh`, `claude`, open the URL on the Host, paste the code | gap | Verified (`verification.md:186-187`). The token is in volume `claude`, readable by the agent. | `ls -la ~/.claude`: the credential file is readable as `agent`. This is accepted and documented. |
| 6 | `claude mcp add --transport http --scope user boiste http://127.0.0.1:4483/mcp`, then `claude mcp list` | gap | `list` was seen "connected". The exact `add` line and an agent tool call are not verified. | From a plain shell (not the agent): POST `tools/list` to `http://127.0.0.1:4483/mcp`. Expected, per the docs: `github_*` tools, with no authentication. |
| 7 | `cd ~/work/repo && uv venv && uv pip install -e '.[test]' && uv run pytest` (hostile code runs) | gap | PyPI with uv/pip verified (`verification.md:123`). | Canary `conftest.py` that tries each path. See the list below. |
| 8 | Agent writes `AUDIT.md` on branch `agent-work` and pushes it to the bare repo. Host: `GIT_SSH_COMMAND=… git fetch ssh://audit/home/agent/work/repo.git agent-work:agent-work`, then `git log -p main..agent-work` | gap | "prefer `git fetch` to `tar -x`", and read before checkout. Never open `~/.microsandbox/volumes/audit_*` with Host tools. | Check that no `.git/hooks` comes back. A fetch writes only objects. |
| 9 | `exit`, `la-boiste stop`, `la-boiste remove audit`, `la-boiste volume rm audit_work audit_claude`. Then revoke the Claude sign-in and the GitHub token | gap | `remove` keeps volumes and refuses a running environment. `volume rm` asks `[y/N]`. msb keeps its own state. | `la-boiste volume ls` shows no `audit_*`. |

**Canary checks** (step 7), with the result the docs predict:
- `env | grep -i github` → nothing (`secrets.md:84`, code check 5).
- `curl https://example.org` → curl exit 6.
- `curl https://140.82.121.3` → exit 35.
- A random subdomain of `pypi.org` and a TXT query → not resolved, not forwarded. Verified only with strict on, which matches her `strict: true`.
- `curl --resolve evil.example:443:<pypi ip>` or a forged `Host` → reset or EOF.
- `ssh-add -l` → no agent (no `git.sign`).
- `curl --max-time 3` to `169.254.169.254`, `192.168.1.1` and the gateway → no peer.
- Write a hook in `~/.claude/settings.json` → it persists to the next session (documented: use a throwaway environment).
- `fallocate -l 50G ~/work/x` → probably fills the Host disk, because a `dir` volume's size is the "Size of the folder". This risk is not stated (finding 12).

## 7. Replay gaps

| Command | Situation | What I need to see |
|---|---|---|
| `la-boiste start` | First start with an MCP server from a `ghcr.io` image, `strict: true` on both machines | The validation prompt (IDs, MCP block), the build and pull duration, where the MCP image is pulled, the final lines |
| no-forge `git push` / `git fetch` | Untrusted repo, branch back from the agent | Exact output, and that nothing runs on the Host |
| `claude mcp add` + one tool call by Claude Code | Aggregator with the GitHub server, `perClient` | The tool list and one call result. Also a call from a non-agent process (no authentication) |
| Canary tests | `strict: true`, Claude hosts + PyPI | DNS random subdomain/TXT with this rule set, IP, fronting, private, metadata, `ssh-add -l`, `env` |
| No-port domain rule | Auto mode with only `pypi.org` (no port) | Port 80/443 works; port 22 on a PyPI address is refused |
| MCP server → sandbox, MCP server → MCP server | A hostile MCP server | Connection attempts to the sandbox and the other server's addresses |
| Allow-list change on a running environment | Remove a rule, `start` | The rule is refused afterwards (today unit tests only) |
| `remove` + `volume rm` | After the audit | That the `claude` volume (token, hooks) is gone |

## 8. Answers to the persona questions

### 1. Trust boundaries and assumptions (from the docs)

- **The MicroVM** (own kernel). msb and the hypervisor are trusted and not audited, and "no test tries an escape" (`security-model.md:43`). The virtio and vsock devices, the network path and the SSH/control path of msb are named as Host attack surface.
- **The network filter in msb**, outside the VM: deny by default, DNS proxy, TLS interception. msb therefore sees HTTPS in clear text, and its CA key is on the Host, readable by user processes.
- **The vsock channel to the Daemon.** The Daemon is la boiste code with my rights, "Not all of its code is reviewed". It hosts the MCP aggregator and the registry proxy credentials.
- **Assumptions.** The Host, msb, the hypervisor and the allowed hosts are trusted. A local attacker is out of scope. The configuration file is partly untrusted: commands and changes need approval by ID, and there is no blanket flag.

### 2. Exfiltration paths that remain for my file

- **Network:** the Claude hosts, which are class A ("Files API (`/v1/files`), conversations" for any account), and PyPI (not classified in the docs). With `strict: true`, there is no non-HTTP path.
- **Control channels:**
  - The MCP aggregator has no authentication. The hostile test suite can call every GitHub tool with my token and read what the token reads.
  - The Daemon parser is the residual Host-side risk.
  - The msb control path is documented as "not out of it", but command output returns to the Host (finding 3).
  - The SSH port on the Host loopback is reachable by local processes only.
  - No registry proxy (no engine, no registries) and no SSH agent filter (no `git.sign`): code check 6.
- **Volumes:** `work` and `claude` are Host folders. Planted `.git/hooks`, `.envrc` and similar files run if I open them with Host tools. Volumes persist between sessions. A `dir` volume has no stated size cap.
- **Secrets:**
  - The GitHub key is not readable in the sandbox, but it is usable through the aggregator. Inside the MCP VM it is a placeholder. Reflection by an echoing host applies.
  - The Claude sign-in token is readable and can be sent to a class A host.
- **SSH agent:** none, unless I add `-A`, `ForwardAgent`, or copy the entry into `~/.ssh/config` (all warned about).
- **MCP:**
  - Tool descriptions and results can inject instructions. Sampling and elicitation are carried.
  - The server's own egress is `api.github.com` (class A, but the token is read-only).
  - The server image is third-party code.
- **Build:**
  - In my flow, no repo code runs at build time.
  - The build reaches `github.com` and `registry.npmjs.org`, and the builder adds the Alpine mirrors "on all ports".
  - A build with no list is "the whole public Internet" and possibly the Host or LAN ("not known").
- **DNS:** undeclared names and random subdomains are not forwarded. This is verified with strict on and one rule set only.

### 3. Verified and assumed (quotes from `docs/verification.md`)

**Verified:**
- Line 104: "The usual ways around the domain filter fail: direct IP, changed resolver, changed `/etc/hosts`, forged `Host` header, domain fronting, UDP outside DNS, QUIC." — "Verified: experiment 09, experiment 01". Experiment 09 is dated 2026-12-20, msb 0.8.5, before the `strict` field.
- Line 105: "The sandbox does not reach the gateway, the Host name of msb, private addresses, the cloud metadata address, or a Toolset MicroVM." — Verified.
- Line 115: DNS — "Verified in an MCP server MicroVM … Verified in the image of a sandbox … Strict mode on, one rule set only." — "Not known: strict mode off, other rule sets."
- Line 137: "The product tests found no real value in the frozen copy, the Daemon log, the state of msb, the `/proc` of the MicroVM and its files." — Verified.
- Line 139: "With a simulated agent … Root finds no real value. Another host gets nothing." — Verified.
- Line 110: "the filter signs any data, so the declared key authenticates on every server where it is registered." — Verified.
- Line 172: Two environments: "isolated files and networks" — Verified.

**Not verified or assumed:**
- Line 114: "Wildcard rules and private address rules." — Not verified.
- Line 116: "A change of the allow list makes `start` create a new sandbox." — "Verified by unit tests only … not on a MicroVM".
- Line 141: "Secret placeholders in a real agent session, with a real GitHub token." — Not verified.
- Line 144: the Claude Code API key mode — "Not verified".
- Line 147: "A wildcard in `sendTo`, and HTTP/2." — Not verified.
- Line 149: "The places of the Host that the scan did not cover (binaries, libraries, cache, SSH files of msb)." — Not verified.
- Line 172: "an agent that tries to reach the other environment (the MicroVMs share the Host)" — to verify.
- Line 174: "The agent has no other path to root with `podman`." — Not verified.
- Line 190: "A real agent CLI on the URL of the MCP aggregator …" — "Partly verified: `claude mcp list` shows the aggregator as connected".
- `security-model.md:43`: "no test tries an escape."

### 4. What she requires before really hostile code

1. The aggregator moved out of the Daemon, or the Daemon itself confined (for example with a macOS sandbox profile). Also the review and fuzz status of every vsock-facing parser, written in `verification.md`.
2. Authentication on the aggregator URL, so that a test suite cannot call MCP tools that only the agent should use.
3. Verified runs of: an agent tool call through the aggregator; DNS with her rule set; MCP server → sandbox and server → server isolation; an allow-list change on a MicroVM; an agent attacking a second environment.
4. The Claude Code API key mode verified, so that no readable sign-in token sits in the sandbox. Or a documented model gateway.
5. A verifiable install of msb (checksum or signature).
6. The return path of the msb control channel analysed: output chosen by root in the sandbox reaches the CLI and the terminal.

## 9. Journal

| Min | What she does | What blocks or reassures her |
|---|---|---|
| 0 | README | Reassured: "What stays open" exists, with 8 limits up front. She notes "Verified: the ways around the network filter fail", with no strict qualifier. |
| 7 | security-model, In short then everything | Very good: assumptions section, channels table, class A table. Long: 5,464 words, more than her 5,000-word patience, but there is a summary. |
| 29 | verification, Network table | The evidence rows are precise but heavy. One DNS row is about 400 words. Strict mode is told again. |
| 46 | network-reference, Rules and Strict | "Rule with no port: All ports open" does not fit the strict-on table. Return R1. |
| 56 | secrets.md | The MCP-held key is the right pattern for her. "No real value is in …" is stronger than the test wording. Return R2. |
| 60 | — | Budget gone, no file. She would hand the file to an assistant. |
| 70 | docs/README | No MCP entry. She goes through the examples. |
| 72 | examples/mcp-servers | Clear field rules, but line 29 says another port is "not known", which contradicts what she just read. Return R3 for the aggregator's lack of authentication. |
| 83 | boiste-library, write the file | Helpers make it short. |
| 89 | `check` passes first time | Reassured. |
| 91 | `plan`, mermaid, probes | Warnings and marks match the docs exactly. The no-port rule keeps strict on: confirmed later in the code. |
| 100 | 6 code checks | All hold. She sees command output come back in the stop sequence, against "not out of it". |
| 110 | access how-to, no-forge flow, sign-in permission modes, remove/volume | The no-forge `git fetch` advice and the permission-mode honesty are excellent. |
| 126 | Stop | — |

## 10. Findings

1. `[important]` `[doc]` **docs/sandbox/network-reference.md:32 and docs/security-model.md:209**
   - What happened: the docs say "| Rule with no port | All ports open |" and "A domain with no port opens all ports." In auto mode a domain rule with no port keeps strict on (probe: no warning, no `strict_hostnames`; code: "A rule with no port, an IP address and a CIDR block give false"). With strict on, "A rule with a TCP port other than 443, or with `/udp`, does not work" (line 91). So the effective reach depends on the other rules, and this is stated nowhere.
   - Expected: one sentence for each mode.
   - Fix: in the Rules row, say that a no-port domain rule does not turn strict off, works only where msb reads the name while strict is on, and opens every port of the resolved addresses when strict is off (mark it "not tested").
2. `[important]` `[doc]` **examples/mcp-servers/README.md:29**
   - What happened: "The behavior of a domain rule with another port is not known." This contradicts `network-reference.md#strict-mode` ("Verified 2026-12-23") and the comment in the same example's `Boistefile.cue:14` ("A domain rule on port 4318 turns strict mode off for all of them").
   - Expected: no stale statement.
   - Fix: replace the sentence with a link to Strict mode.
3. `[important]` `[doc]` **docs/security-model.md:199**
   - What happened: "| Control path of msb | Always | The Daemon runs commands and writes files in the sandbox. | A path from the Host into the sandbox, not out of it. |". The output of those commands comes back. For example, `internal/runtime/sandbox/sandbox.go` says the stop sequence returns "killed names the processes that the sequence killed", and root in the sandbox chooses those names.
   - Expected: the return direction named as attacker-controlled input.
   - Fix: say "commands go in, and their output, which root in the sandbox controls, comes back to the Daemon and the CLI", and state whether it is sanitized before it reaches a terminal (`maintainer-decision`).
4. `[important]` `[doc]` **README.md:173-193 ("What stays open")**
   - What happened: two facts that a reader auditing untrusted code needs are missing.
     - Persistence: `security-model.md:186` "A hijacked session can leave a hook or a file that acts in the next sessions. For a repository that you do not trust, use one environment for it only."
     - The unauthenticated aggregator: `security-model.md:131` "Each process in the sandbox can use each feature of each server."
   - Expected: both visible from the README.
   - Fix: add one limit bullet for persistence and name the MCP aggregator in the "`allowOutbound` is not the only path out" bullet.
5. `[important]` `[doc]` **docs/sandbox/secrets.md:84**
   - What happened: "Then the sandbox holds no placeholder of the key: the agent uses the key only through the tools of the server." This reads as a restriction, but any process in the sandbox can call those tools with no authentication (`security-model.md:131`).
   - Expected: the consequence stated next to the pattern.
   - Fix: add "Each process in the sandbox can call these tools: the aggregator has no authentication."
6. `[important]` `[doc]` **docs/security-model.md, docs/verification.md, docs/sandbox/network-reference.md, docs/sandbox/secrets.md (size and duplication)**
   - What happened: about 18,000 words to assemble one threat picture. The strict-mode cost is restated in `README.md:184`, `security-model.md:47`, `security-model.md:169`, `network-reference.md:83-142`, `verification.md:107` and `verification.md:125`. `verification.md:115` (DNS) is about 400 words of method in one table cell. A careful AppSec reader used 66 minutes before writing a line.
   - Expected: each fact once, and evidence rows that give the result and link the method.
   - Fix: keep the result in each verification row, move the method to the experiment or RESULT files, and link strict-mode facts from security-model instead of restating them.
7. `[important]` `[maintainer-decision]` **docs/security-model.md:125 and README.md:205**
   - What happened: "A defect in the parser can thus expose the Daemon and these credentials. This is a known limit. A move of the aggregator to a separate process is not decided." together with "largely vibe-coded: I reviewed a good part of the code, but not all of it." No page says which Daemon code faces the sandbox and whether it is reviewed or fuzzed.
   - Expected: the review status of the sandbox-facing code.
   - Fix: add a row per vsock-facing component (aggregator, registry proxy, SSH agent filter) with its review and fuzz status in `verification.md`.
8. `[important]` `[replay-gap]` **examples/mcp-servers/README.md:7 and docs/architecture.md:47**
   - What happened: "A server sees neither the agent nor the other servers." / "Each MCP server runs in its own MicroVM, so it sees neither." The verification row (`verification.md:105`) covers only the sandbox → Toolset direction. The threat model names "a hostile MCP server" as an attacker (`security-model.md:11`).
   - Expected: a verification row for server → sandbox and server → server.
   - Fix: test it, or add a "Not verified" row.
9. `[minor]` `[doc]` **README.md:208 and docs/verification.md:3**
   - What happened: "Verified: the ways around the network filter fail" with no qualifier. The evidence is experiment 09 (2026-12-20), before the `strict` field. With strict off, "Any service on the resolved address and port is reachable, with no check of the name" (`network-reference.md:112`).
   - Expected: the condition stated.
   - Fix: add "with strict mode on".
10. `[minor]` `[doc]` **docs/sandbox/secrets.md:5**
    - What happened: "No real value is in the frozen copy, the Daemon log, the state of msb, the `/proc` of the MicroVM or its files." This is stronger than `verification.md:137` ("The product tests found no real value …") and `secrets.md:182` ("The real value in the binaries, the libraries, the cache and the SSH files of msb | Unknown").
    - Fix: say "The tests found no real value in …; other places of msb were not scanned."
11. `[minor]` `[doc]` **docs/verification.md:3**
    - What happened: the In short says "Verified on a MicroVM: … the MCP aggregator". Line 190 says "Partly verified: `claude mcp list` shows the aggregator as connected", and `examples/mcp-servers/README.md:84` says "Not verified: … a tool call by an agent".
    - Fix: add "(a tool call by an agent CLI is not verified)".
12. `[minor]` `[doc]` **docs/sandbox/reference.md:161**
    - What happened: "| `dir` | A folder that msb keeps, shared with virtiofs | Size of the folder |". No security page says that a hostile process can fill the Host disk through a `dir` volume.
    - Fix: add a Known-limits row, and suggest a `disk` volume with a size for untrusted code (and verify it).
13. `[minor]` `[maintainer-decision]` **README.md:72**
    - What happened: msb, which "holds the real values of the secrets" and is fully trusted, is installed with "curl -fsSL https://install.microsandbox.dev | sh -s -- --version 0.8.5" and no integrity check. la-boiste itself gets a checksum and cosign.
    - Fix: give a checksum or signature step for msb, or state that none exists.
14. `[minor]` `[maintainer-decision]` **docs/sandbox/secrets.md:132**
    - What happened: "La boiste sets no action, so msb uses its default. … This is not guaranteed: a new version of msb can change its default." For DNS rebind, la boiste sets the value explicitly "against a change of this default" (`security-model.md:49`, `internal/runtime/msb/config.go`).
    - Fix: set the secret violation action explicitly too, or say why not.
15. `[minor]` `[doc]` **docs/architecture.md:37**
    - What happened: "msb applies the filter outside the sandbox. The agent cannot reach it." Every packet of the agent reaches the filter, the TLS proxy and the DNS proxy of msb on the Host. The agent cannot *change* it.
    - Fix: replace "cannot reach it" with "cannot change it".
16. `[minor]` `[doc]` **docs/README.md (index)**
    - What happened: no entry says "MCP". The aggregator URL and `claude mcp add` live in `examples/mcp-servers/README.md:68-73`.
    - Fix: add a line under How-to guides or Examples, for example "MCP servers: see the mcp-servers example and Network reference#mcp".
17. `[minor]` `[product]` **`plan` on a CUE syntax error**
    - What happened: `check` gives a located snippet. `plan` prints only `error: cannot get syntax for "<path>": expected ',', found ';' (and 1 more errors)`.
    - Fix: give `plan` the same located message as `check`.
18. `[important]` `[replay-gap]` **All of stage B**
    - What happened: there are no replays for `start` with an MCP server, the no-forge push/fetch, the `claude mcp add` + tool call, the canary boundary tests with `strict: true`, the no-port rule, the allow-list change on a MicroVM, or `remove`/`volume rm`.
    - Fix: record them (see section 7).

## 11. What works well (do not break it)

- `security-model.md#out-of-scope-and-assumptions`: the assumptions are explicit, and so are the attacker definition and the assets list.
- The "Channels that are not in `allowOutbound`" table, with its "Exists when" column, is exactly the list a pentester builds by hand.
- The class A/B host table with evidence (Files API, `npm publish`). "So a class A host cannot be narrowed by a rule."
- `verification.md`: date, msb version, method, a "To verify" column, and honest wording such as "the result is a strong sign, not a proof".
- `check` and `plan` warnings match the docs word for word: the strict-off rule list, `# needs strict off`, `# opens the local network`.
- Validation by ID with no `--yes`, and the stated limit "An ID proves that the thing was named, not that a human read it."
- The secret-in-MCP-server pattern, the reflection `curl` test, and the clear list of what does not work with a placeholder.
- The no-forge flow and "For code that you do not trust, prefer `git fetch` to `tar -x`".
- The permission-mode section ("So the mode changes what the agent does with no question to you. It does not change what the sandbox can reach.").
- `how-to-describe-the-access-of-an-environment.md`: a short checklist that links the four places to check.
- The 6 security claims I checked in the code all hold.

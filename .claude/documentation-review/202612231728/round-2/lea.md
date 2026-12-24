# Persona review: Léa (careful freelance developer), run 202612231728, round 2

## 0. Context check

1. **Notes about la boiste in my context before I read the clean copy: yes.** The project instructions file starts with the heading `# Tech Documentation Analysis`. The auto-memory starts with `- [Assisted-by trailer](feedback-assisted-by-trailer.md)`. Coordinator background notes were also present; they mention the macOS keychain prompt for `dev.microsandbox.managed-secret` and a decision about the secret violation action. I did not use the map of facts. Two effects to know: (a) my search for "keychain" (finding 4) was primed by these notes: a real Léa finds that entry only when the prompt appears; (b) I found the violation-action contradiction (finding 1) on my normal path (secrets.md Limits, then security-model.md Accepted choices), but my attention to it can have been primed.
2. **Files read outside `<WS>`: no.** (I wrote only in `<WS>/work/lea/` and in this report.)

## 1. Verdict

"The README and the Known limits table give me honest sentences that I can nearly copy to my client, and my file passed `check` with the documented examples. But I needed seven pages and 44 minutes to get there, two pages disagree on what happens to a refused secret, and one page promises a 'shaped placeholder' that I cannot configure."

## 2. Scores

**Doc score: 6/10**

| Sub-score | /10 | Why |
|---|---|---|
| Goal | 6 | Stage A done (both files pass `check`, `plan` shows exactly the wanted hosts and secrets), but the first file passed `check` at ~44 min against a 40 min budget. |
| Ease | 7 | Each fact exists and the links are good, but "what can the agent do at worst" for my file is spread over 5 pages (README, how-to-describe, security-model, secrets, verification); the how-to page that should gather it "holds no fact of its own". |
| Clarity | 7 | Very precise and honest in general. One contradiction (violation action), one misleading claim (shaped placeholder), one unannounced OS prompt (keychain). |
| Time | 5 | Total ~64 min against 40. Security-model (5 476 words) and secrets (2 821 words) are over my patience of 2 500 words. |

**Product confidence: 6/10.** "Do I use it this week for Acme?" Yes for the isolation and the network filter (verified), with the client paragraph that names the limits. Steps that limit it:

- Sign-in of Codex: not verified (verification.md, Agents and MCP / Secrets).
- A real agent session with a secret placeholder: not verified (only a simulated agent and `git` over HTTPS).
- The reflection check `curl … X-Lb-Check`: not verified on a MicroVM, and it checks one URL only.
- Clone and push with a fine-grained token: not verified (a broad token was used).
- Two client environments against a hostile agent: not tested ("For two clients, the separation against a hostile agent is not tested.").
- The sign-in stays after a new `la-boiste ssh`: not verified.
- No replay at all for stage B (the `replays/` folder of this round is empty).
- Pre-1.0, "largely vibe-coded" (README Status). For my file, none of the three unreviewed Daemon components (MCP aggregator, registry proxy, SSH agent filter) is active.

## 3. Reading log

| # | Page | Words | Words read | Mode | Minutes |
|---|---|---|---|---|---|
| 1 | `README.md` | 1 494 | 800 careful, 694 skim | careful + skim | 4.7 |
| 2 | `docs/sandbox/how-to-describe-the-access-of-an-environment.md` | 642 | 642 | careful | 2.9 + 0.5 |
| 3 | `docs/security-model.md` (In short, Accepted choices, Known limits, Channels, Hosts classes) | 5 476 | 1 800 careful, 1 200 skim | careful + skim, over patience | 10.0 + 0.5 |
| 4 | `docs/README.md` (to find a how-to) | 754 | 754 | skim | 1.2 + 0.5 |
| 5 | `docs/sandbox/how-to-work-on-a-project.md` | 1 737 | 1 000 careful, 737 skim | careful + skim | 5.6 + 0.5 |
| 6 | `docs/sandbox/secrets.md` (In short, `secrets` field, Behavior, Limits, Sign-in) | 2 821 | 1 360 careful, 700 skim | careful + skim, over patience | 7.3 + 0.5 |
| – | search "codex" in `docs/` | | | search | 0.3 |
| 7 | `docs/boiste-library.md` (Harnesses, codex, Several harnesses, mise) | 2 528 | 670 careful, 365 skim | careful + skim | 3.6 + 0.5 |
| – | **First concrete result** (write file, `check` fails on missing token files as documented, fix, `check` passes) | | | actions | 5.5 → **~44 min** |
| – | `plan`, read the output | | | action | 1.5 |
| – | search "strict" | | | search | 0.3 |
| 8 | `docs/sandbox/network-reference.md#strict-mode` | 3 630 | 450 careful, 211 skim | careful | 2.0 + 0.5 |
| – | search "shaped" in `docs/` (how do I make a shaped placeholder?) | | | search | 0.3 |
| 3' | Return: `security-model.md` (sentences to quote; refused-secret sentence) | | ~360 | return | 0.5 + 1.6 |
| 6' | Return: `secrets.md#limits` (Violation action, to resolve the contradiction) | | ~270 | return | 0.5 + 1.2 |
| 9 | `docs/verification.md` (In short, Network, Secrets, Agents rows) | 6 150 | 600 careful, 1 200 skim | careful + skim | 4.5 + 0.5 |
| – | Second client file, `check`, `plan` | | | actions | 3.0 |
| – | search "keychain" | | | search | 0.3 |
| 10 | `docs/cli/troubleshooting.md#macos-asks-for-the-keychain-password-at-each-start` | | ~120 | careful | 0.5 + 0.5 |
| – | Write the stage B command list | | | action | 2.0 |

**Totals:** reading 42.3 min, page changes 4.5 min, searches 1.2 min (4), returns 3.8 min (2), actions 12.0 min. **Total ~63.8 min against a budget of 40 min.** Budget used up at ~min 40, inside `boiste-library.md`, before the file existed. Wait time: 0 (no replay to watch; the docs give "some minutes" for the first build and nothing for the Codex sign-in). Time to first concrete result: ~44 min. Different pages before the first result: 7 (limit 8). Different pages in total: 10. Returns: 2.

**Path:** README → how-to-describe (linked from "What stays open") → security-model#known-limits (linked from how-to-describe steps 3, 5, 8) → docs/README (to find a how-to to write a file) → how-to-work-on-a-project → secrets.md (linked from the how-to, for the API key) → boiste-library (search "codex") → [file passes check] → network-reference#strict-mode → **return** security-model (to copy sentences for the client; re-reads the refused-secret sentence) → **return** secrets.md#limits (the two pages disagree) → verification.md → troubleshooting (keychain).

Reasons for the returns: one fact (what la boiste does with a refused secret) is stated on two pages with two different answers; I wanted to quote the right one.

**Hidden critical information / found too late:**

- The macOS keychain prompt at `start` (item `dev.microsandbox.managed-secret`) is only in `docs/cli/troubleshooting.md:67-72`. The start steps (README:139, getting-started:129) do not announce it, and no page says what this keychain item holds. A real Léa meets it unprepared, at her first `start`.
- `security-model.md` has no section list; I skipped "Secrets stay on the Host" and "Volumes and Host files" (I relied on the README lines for them). I possibly missed facts there.
- The status of the violation-action setting ("A unit test checks the setting") has no row in `verification.md`, although how-to-describe step 9 sends me there for each item.

## 4. Assistant moments

| Minute | Page | Reason | Exact request |
|---|---|---|---|
| ~40 | `docs/boiste-library.md` | Budget used, file not yet written; wants a second opinion on "narrowest" and a client summary | `I work for a client in TypeScript with Claude Code and Codex. I want to run them in the box of the "la boiste" repository (current folder), with Node and npm, a private GitHub repository of the client, and an API key for `api.client-example.com` that the agent can use but must not read or send anywhere else. Write the narrowest configuration possible, and explain in three sentences what the agent can and cannot reach.` |

Traps for an assistant that I saw in the docs:

- `secrets.md:120` and `:161` say a "shaped placeholder" can pass a format check. An assistant can propose it, but the schema `#Secrets` has only `from` and `sendTo` and la boiste always sets `LB_PH_<NAME>`.
- `security-model.md:147` ("keeps the default of msb, which is not guaranteed") contradicts `secrets.md:132`. An assistant that reads only the security model gives the client a weaker statement than the truth.
- `boiste.github.outbounds` looks like the obvious helper for GitHub, but it adds `github.com:22` and turns strict mode off. Only how-to-work and Known limits say so; boiste-library `## Forges` is the page an assistant reads for helpers.
- A file source under `~/.config/...` must exist, or `check` fails. An assistant that writes the file and runs `check` sees a failure; the how-to says it.

## 5. Stage A: success (over budget)

Files written: `<WS>/work/lea/acme/Boistefile.cue`, `<WS>/work/lea/globex/Boistefile.cue` (+ dummy `gh-token` and `api-key` files, mode 600, next to each file; the real file uses `~/.config/la-boiste/acme-*` but I may not write in the Host home).

```cue
package lb

import (
	"list"
	"la-boiste.dev/boiste"
)

name: "acme"

volumes: {
	work:   {kind: "dir"} // clones of the client
	claude: {kind: "dir"} // sign-in and history of Claude Code
	codex:  {kind: "dir"} // sign-in and history of Codex
}

sandbox: {
	(boiste.claude.#use & {#state: volumes.claude}).out
	(boiste.codex.#use & {#state: volumes.codex}).out
	mounts: "/home/agent/work": volumes.work

	allowOutbound: list.Concat([
		boiste.claude.outbounds,
		boiste.codex.outbounds,
		["github.com:443"],       // private repository, HTTPS only, no gh
		boiste.mise.npm,          // public npm registry
		["api.client-example.com:443"],
	])
	image: build: allowOutbound: list.Concat([boiste.mise.base, boiste.mise.npm])

	image: from: mise: git: {name: "Lea", email: "lea@example.com"}

	secrets: {
		GH_TOKEN: {
			from: file: "./gh-token"        // real use: ~/.config/la-boiste/acme-github-token
			sendTo: ["github.com"]
		}
		ACME_API_KEY: {
			from: file: "./api-key"         // real use: ~/.config/la-boiste/acme-api-key
			sendTo: ["api.client-example.com"]
		}
	}
}
```

- First `check` with `~/.config/la-boiste/acme-*` paths: `✗ Secrets 2 errors … # the file does not exist`, exit 1. The how-to told me ("`check` fails if the file of the token does not exist"). Good message.
- `check` after the fix: `8 passed, 1 skipped`, `Network 9 rules, none opens the local network`, `Secrets 2 sources: 2 files exist`, `Image sandbox: managed (claude, codex)`. No strict-mode warning.
- `plan`: `Plan: 4 to add, 0 to change, 0 to remove, 1 to build.` `allow_outbound` = the 3 Claude hosts, the 3 OpenAI hosts, `github.com:443`, `registry.npmjs.org:443`, `api.client-example.com:443`. Secrets by name, source and `send_to`, no value. No `strict_hostnames = false`, so strict mode is on (network-reference "See it in check and plan").
- `plan --format mermaid`: works; `--format svg` fails with `error: svg needs the npm package pele` and a tip; documented in commands.md.
- Second client (`globex`): changes are `name`, the API host in `allowOutbound` and `sendTo`, the secret name, and the token files (one fine-grained token per client repository). `check` passes, `plan` gives `4 to add … 1 to build`. The name must differ: "the same Boistefile name in two folders" is not tested.

What I guessed:

- The secret variable name `ACME_API_KEY` and how the agent sends it (`Authorization: Bearer` or `x-api-key`): the docs list the headers that work, but give no example for a non-GitHub API in the how-to.
- Per-client token file names under `~/.config/la-boiste/`.
- That I do not need `node` in `tools`: boiste-library says a harness from npm brings Node.js 24 and `npm` (found, not guessed).

## 6. Stage B: commands in order

No replay exists: `<WS>/replays/` is empty, so `grep -H '^| Command' <WS>/replays/*.md` finds nothing. Each step is a replay gap; its status comes from `docs/verification.md`.

| # | Command (from the docs) | Doc source | Replay | Status in verification.md |
|---|---|---|---|---|
| 1 | `mkdir -p ~/.config/la-boiste && chmod 700 ~/.config/la-boiste`; copy the token, `pbpaste > ~/.config/la-boiste/acme-github-token && chmod 600 …`; same for `acme-api-key` | how-to-work step 1 | none | Host operation |
| 2 | `la-boiste check`, `la-boiste plan` (in `~/clients/acme`) | how-to-work step 3 | not needed (run here) | – |
| 3 | `la-boiste start`, read the changes, answer `y` | README Quick start 4, getting-started:129 | **gap** | Start of quickstart verified; image with claude + codex: "the eight agent CLIs install". Duration: "some minutes". OS prompt: keychain (troubleshooting only). |
| 4 | `la-boiste ssh`, then `claude`, open the URL on the Mac, paste the code | README Quick start 5, secrets.md#sign-in | **gap** | Verified for the quickstart (one harness). |
| 5 | `la-boiste ssh acme -L 1455:localhost:1455`, then `codex login`, open the URL on the Mac (or `codex login --device-auth` after turning it on in ChatGPT) | secrets.md#sign-in-of-an-agent-cli | **gap** | Not verified. |
| 6 | In the sandbox: `git config --global credential.https://github.com.helper '!f() { echo username=lea; echo "password=$GH_TOKEN"; }; f'` | how-to-work step 4 | **gap** | Verified with a broad token; fine-grained not verified. |
| 7 | `git clone https://github.com/acme/<project> ~/work/<project>`, `cd`, `npm install`, `claude` / `codex` | how-to-work steps 5, "Work" | **gap** | Clone verified (broad token). |
| 8 | Use the key: `curl -H "Authorization: Bearer $ACME_API_KEY" https://api.client-example.com/<path>` (or the client SDK reads `ACME_API_KEY`) | secrets.md In short and Behavior | **gap** | Simulated agent verified; real agent session not verified. |
| 9 | Check the agent cannot read the key: `echo $ACME_API_KEY` prints `LB_PH_ACME_API_KEY`; `curl -sS -i -H "X-Lb-Check: $ACME_API_KEY" https://api.client-example.com/<path> \| grep -i x-lb-check` prints nothing; `plan` shows no value | how-to-work step 4 "Check the result", secrets.md#limits Reflection | **gap** | Placeholder in `$GH_TOKEN` verified; the reflection command not verified on a MicroVM. |
| 10 | `exit`, `la-boiste stop` | README Quick start 6 | **gap** | Stop verified (`mise run test:e2e`). |
| 11 | Second client at the same time: `cd ~/clients/globex && la-boiste start` while `acme` runs | Known limits, how-to-run-parallel-agents | **gap** | Files and networks isolated (verified); hostile agent not tested. |

What the docs prepared me for: the validation question (`Validate N change(s) and 1 build(s)? [y/N]`, getting-started), the end message (`<name> is running`), the Claude sign-in flow, the placeholder value. Not prepared: the keychain prompt at `start` (only in troubleshooting), how long the build of a two-harness image takes, what Codex prints.

## 7. Replay gaps

1. `la-boiste start` with two harnesses (claude, codex) and two secrets, first build. Need: full output, the validation prompt, any macOS keychain prompt and its text, duration, final message.
2. `la-boiste ssh acme -L 1455:localhost:1455` then `codex login` (and `codex login --device-auth`). Need: the URL, the callback, success message, content type of `auth.json` (token, readable).
3. `claude` sign-in in a two-harness sandbox, then `exit` and a new `la-boiste ssh`: does the sign-in stay?
4. Credential helper + `git clone` and `git push` of a private repo with a **fine-grained** token limited to one repository.
5. A real agent (Claude Code) that calls `api.client-example.com` (or any echo-free API) with `$ACME_API_KEY`. Need: the request succeeds, the agent sees only `LB_PH_ACME_API_KEY`.
6. The reflection check `curl -sS -i -H "X-Lb-Check: $NAME" … | grep -i x-lb-check` against an echo host (line shown) and a non-echo host (no line).
7. The agent sends `$ACME_API_KEY` to another allowed host (for example `github.com`). Need: what the agent sees (connection reset), and the Daemon or msb log line ("block and log").
8. Two environments `acme` and `globex` at once; from `acme`, try to reach `globex` (its SSH port on the Host loopback, its host name). Need: refused.
9. `la-boiste stop` output.

## 8. Answers to the questions (as Léa writes them to her client)

**1. What can a malicious agent do in this sandbox?** It has all the rights of the sandbox (root included). It can read and change your code in the `work` volume, push to your repository with the token (Contents read/write, that repository only), call your API with the key (any request that the key allows) while the sandbox runs, read and send the sign-in tokens of Claude Code and Codex, and leave a hook or a file in the volumes that acts in a later session. It cannot read my files, my SSH keys or my other projects, reach my local network or services on my Mac, or reach a host that is not in the list.

**2. Where can your code go out?** To the nine allowed hosts: the Anthropic hosts (`api.anthropic.com`, `claude.ai`, `platform.claude.com`), the OpenAI hosts (`api.openai.com`, `chatgpt.com`, `auth.openai.com`), `github.com`, `registry.npmjs.org` and your API. All but `auth.openai.com` and your API are "class A": they accept data for any account, also an attacker's (Files API, `npm publish`, a push to another GitHub account). Not through MCP, the registry proxy or an SSH agent: my file declares none. It can also reach my Mac through the volume folder (I do not open it) and the output shown in my terminal.

**3. Can the API key leak?** The sandbox holds only a placeholder (`LB_PH_ACME_API_KEY`); msb adds the real key only in HTTP headers to `api.client-example.com` (verified with a simulated agent; root found no real value). It leaks into the sandbox if your API sends a request header back in its answer; I can test one URL with a `curl` command (not verified on a MicroVM). A placeholder sent to another host is blocked. Not verified: a real agent session with a placeholder, HTTP/2.

**4. Are two clients' environments separated?** Each client has its own MicroVM, its own volumes (named after the environment) and its own Daemon. A test of two environments at once showed separate files and networks. Not tested: an agent that tries to reach the other environment. The docs say it plainly: "For two clients, the separation against a hostile agent is not tested."

**Paragraph for the client (120 words):**

> For your project, Claude Code and Codex run in a virtual machine on my Mac (la boiste, pre-1.0). It has its own kernel and sees only your code: not my files, my SSH keys or my other clients' projects. Its network reaches only Anthropic, OpenAI, github.com, the public npm registry and your API; other hosts are refused. Your API key does not enter the machine: it holds a stand-in, and the real key is added only to requests to your API. Limits: the agent can use the key with your API, and a hijacked agent could upload your code to GitHub, npm, Anthropic or OpenAI under another account. The separation of two clients' machines is not tested against an attack.

(The key sentence is true only if the reflection check on the client API is negative.)

**Contradictions and unclear points on these questions:**

- Refused secret: `security-model.md:147` "On a refused secret, la boiste keeps the default of msb, which is not guaranteed." vs `secrets.md:132` "La boiste sets block and log, the default of msb 0.8.5, so that a new version of msb cannot change it." I checked the code (my one claim): `internal/runtime/msb/config.go:234` sets `SecretViolationAction: ms.ViolationActionBlockAndLog`. secrets.md is right.
- Shaped placeholder: offered as a way past a key-format check (`secrets.md:120`, `:161`), but la boiste always sets `LB_PH_<NAME>` (`secrets.md:101`) and `#Secrets` has only `from` and `sendTo` (schema linked from secrets.md).
- `security-model.md:55` "It has one vsock channel to the Daemon." For my file, the Channels table and how-to-describe list no Daemon service. What does the Daemon serve on that channel then? Not said.
- What the keychain item `dev.microsandbox.managed-secret` holds, and why `la-boiste` needs it: not said.

## 9. Journal

| Minute | What I do | Blocks / reassures |
|---|---|---|
| 0–5 | README | Reassured: "What it protects" and "What stays open" are concrete and quotable. Worried: "largely vibe-coded", "Not verified: … the sign-in of Codex, a real agent session with a placeholder". |
| 5–8 | how-to-describe | Good method (plan, classes, channels, keys, tokens, verification), but it only links. I must open 4 more pages. Its example has no secret and no forge. |
| 8–19 | security-model, Known limits | Long (5 476 words, no section list). The column "What it means for you" is exactly what I need. The two-clients row is honest. Class A/B table: the key idea for my client. |
| 19–21 | docs/README | Looking for a how-to to write the file. |
| 21–27 | how-to-work-on-a-project | Very good: token for one repo, "For the narrowest list, with no gh, write only `github.com:443`", the port 22 trap. |
| 27–35 | secrets.md | Placeholder, reflection, sign-in tokens readable. Notes "La boiste sets block and log". Confused by "shaped placeholder": how? |
| 35–40 | boiste-library (search codex) | "Several harnesses" gives the exact pattern. Budget used. I would ask an assistant here. |
| 40–44 | Write the file, `check` | Failure on missing token files is expected (documented). Passes after fix. |
| 44–46 | `plan` | Exactly what I want. Secrets by name only. |
| 46–49 | network-reference#strict-mode | Confirms strict mode is on (no `strict_hostnames = false`). |
| 49–53 | Returns to security-model and secrets | The refused-secret sentence differs between the two pages. I need the code to decide. Doubt. |
| 53–58 | verification.md | Honest statuses. Codex sign-in and a real agent with a placeholder: not verified. |
| 58–61 | Second client | Easy: change name, API host, secret name, token files. |
| 61–64 | Stage B list; troubleshooting | Keychain prompt at each `start`, not announced on the start step, item not explained: a careful user hesitates to click "Always Allow". |

## 10. Findings

1. `[severity: important]` `[type: doc]` `docs/security-model.md:147`. Quote: "On a refused secret, la boiste keeps the default of msb, which is not guaranteed." `docs/sandbox/secrets.md:132` says "La boiste sets block and log, the default of msb 0.8.5, so that a new version of msb cannot change it." The code (`internal/runtime/msb/config.go:234`, `SecretViolationAction: ms.ViolationActionBlockAndLog`) agrees with secrets.md. Expected: one answer. Fix: replace the sentence in security-model.md with "On a refused secret, la boiste sets block and log explicitly; see Secrets reference."

2. `[severity: important]` `[type: doc]` `docs/sandbox/secrets.md:120` and `:161`. Quotes: "A shaped placeholder can pass such a check." and "A [shaped placeholder](#behavior) can pass such a check." But `secrets.md:101` says "La boiste sets the placeholder `LB_PH_<NAME>`", and `#Secrets` (`internal/config/schema.cue:353`) has only `from` and `sendTo`. Expected: a way to set it, or a statement that la boiste cannot. Fix: say that msb accepts a shaped placeholder but la boiste always sets `LB_PH_<NAME>` and has no field for it (or add the field: maintainer decision).

3. `[severity: important]` `[type: doc]` `docs/sandbox/how-to-describe-the-access-of-an-environment.md:3`. Quote: "This page holds no fact of its own. It gives the order and the links." Its only "Example result" is a file with one harness, no secret and no forge. To answer "what can the agent do at worst" for a file with two harnesses, a forge token and an API key, I read 5 pages (~13 000 words) and passed my budget. Expected: a worked example close to the common case. Fix: add a second example result for a file with `claude` + `codex`, `GH_TOKEN` and one API key (rows: hosts with classes, channels "none", keys and their hosts, readable tokens, not verified).

4. `[severity: important]` `[type: doc]` `README.md:139` "Run `la-boiste start`, read the changes, and answer `y`. The first build takes some minutes." and `docs/getting-started.md:129`. `docs/cli/troubleshooting.md:69` says "at each `start`, macOS asks for the keychain password, for `la-boiste` and the item `dev.microsandbox.managed-secret`." No page says what this item holds. (Discovery primed by my context: see Context check.) Expected: the start step announces the prompt and says what the item is, so that a careful user can decide to click **Always Allow**. Fix: add one sentence to the start step of the README and the tutorial, with what the item holds and a link to the troubleshooting entry.

5. `[severity: minor]` `[type: doc]` `docs/security-model.md:55`. Quote: "It has one vsock channel to the Daemon. The Daemon decides which services are at the other end." For a file with no MCP server, no registry and no `git.sign`, the Channels table and the how-to-describe example say "none", but no page says if the channel exists and what the Daemon serves on it. Expected: one clear statement. Fix: add to the Channels table (or this section) what the Daemon serves on vsock when no Daemon service is declared.

6. `[severity: minor]` `[type: doc]` `docs/security-model.md:5`. The page has 5 476 words; its "In short" has no section list, unlike `verification.md` and `how-to-work-on-a-project.md`. Known limits starts at line 162. Expected: a section list to jump to Known limits, Channels and Hosts classes. Fix: add a "Sections:" line to the In short.

7. `[severity: minor]` `[type: doc]` `docs/verification.md` (Secrets section). `secrets.md:132` says "The reset was seen with the default of msb 0.8.5. A unit test checks the setting.", but verification.md has no row for the violation action, and how-to-describe step 9 tells me to check each item there. Fix: add a row (statement, unit test name, "reset seen with the default of msb 0.8.5").

8. `[severity: important]` `[type: replay-gap]` Sign-in of Codex (`codex login` with `-L 1455:localhost:1455`, or `--device-auth`): "Not verified" (`docs/verification.md`, Secrets / Agents and MCP). Blocks the "Codex" half of my scenario.

9. `[severity: important]` `[type: replay-gap]` A real agent session that uses a secret placeholder with a non-GitHub API, and the reflection `curl` check: "Not verified" / "Not verified on a MicroVM". Blocks the sentence "your API key does not enter the machine".

10. `[severity: important]` `[type: replay-gap]` Two environments of two clients, with an agent that tries to reach the other environment: "Not tested" (`docs/security-model.md:186`). Blocks a separation guarantee for my clients.

11. `[severity: minor]` `[type: replay-gap]` `la-boiste start` of a two-harness, two-secret file (duration, prompts including keychain), and a fine-grained token for clone and push. No replay in this round.

## 11. What works well

- README "What it protects" and "What stays open": short, concrete, honest; I can quote them.
- Known limits, column "What it means for you", and the sentence "For two clients, the separation against a hostile agent is not tested." Exactly the honesty I need.
- The class A / class B table of hosts, with evidence: it turned "allowed hosts" into concrete risks for my client.
- how-to-work-on-a-project: token for one repository, "For the narrowest list, with no gh, write only `"github.com:443"`", and the warning about `boiste.github.outbounds` and port 22.
- `check` error for a missing secret file (`# the file does not exist`), announced by the how-to.
- `plan` shows secrets by name, source and `send_to`, never the value; strict mode visible by its absence, as network-reference says.
- boiste-library "Several harnesses": a copyable example for two agent CLIs.
- verification.md: each statement with "Verified" plus the method, or "Not verified" plus how to verify.

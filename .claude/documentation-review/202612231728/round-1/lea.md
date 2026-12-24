# Documentation review: Léa (security claims for a non-expert): round 1, run 202612231728

## 0. Context check

1. **Notes about la boiste in my context before I read the clean copy: yes.** The agent context had the maintainer's private project notes (first heading: `# Tech Documentation Analysis`), a map of the pages that own each fact, and memory notes. I did not use them on purpose. I read only the pages that Léa opens, in her order. But I knew where some facts were before I read them, so the findability data can be slightly optimistic. The time data is calculated from the sections that I read, not from what I knew.
2. **Files read outside `<WS>`: no.** I made one mistake when I wrote: `tee /tmp/lea_sm_kl.txt` saved a copy of the "Known limits" section of `docs/security-model.md` in `/tmp`. I deleted it. I wrote nothing else outside `<WS>/work/lea/` and this report.

Note: `<WS>/replays/` is **empty** in this round. Each Stage B step is a replay gap.

## 1. Verdict

"The documentation is honest. It tells me clearly what stays open, and I could write a narrow file that passed `check` on the first try. But it took 40 minutes to get there, and about 77 minutes to answer my four client questions, because the answers are spread over seven pages. The README also tells me that the key 'stays on the Host' without the 'echoed header' exception."

## 2. Scores

**Doc score: 7/10**

| Sub-score | Score | Why |
|---|---|---|
| Goal | 6 | Stage A done (check and plan OK at the first try), but at 40.5 min, just over the 40 min budget. |
| Ease | 7 | The how-to "work on a project" and the Known limits table give the facts quickly. But the answers to "what can the agent do at worst" are spread over the README, the security model (3 sections), secrets, verification and parallel agents. The page that puts them in order ("describe the access") is linked only at the bottom of the README. |
| Clarity | 8 | The pages agree almost everywhere. There are three small points: the README claims about secrets have no exception; "same name in two folders" is a fact on one page and "not tested" on another; "two machines of 4G" does not match the 2G sandbox. |
| Time | 5 | 77 min for the full scenario against a 40 min budget. `security-model.md` (5 464 words) and `verification.md` (6 186 words) are long. Their "In short" blocks help. |

**Product confidence: 5/10.** Do I use it this week for Acme? Yes for Claude Code, with a narrow token. I do not give my client a firm guarantee yet. These steps limit my confidence:

- Codex sign-in (device code, forwarded port 1455, API key): "Not verified".
- Secret placeholders "in a real agent session": "Not verified" (only a simulated agent and a manual `git` run).
- A clone/push with a **fine-grained** token: "not verified yet" (the test used a token with broad scopes).
- The `curl` reflection check: "Not verified on a MicroVM". I cannot prove that the Acme API does not echo the key.
- Two environments against a hostile agent: "Not tested".
- All of the allowed hosts except one are class A. The code of Acme can go to an attacker account on GitHub, npm, Anthropic or OpenAI. This is stated honestly, but it is the main limit of what I can promise.
- No replay of any Stage B step in this round.

## 3. Reading log

Parameters: 220 wpm careful, 650 wpm skim, patience 2 500 words, budget 40 min, max 8 pages.

| # | Page | Words of page | Words read | Mode | Minutes |
|---|---|---|---|---|---|
| 1 | `README.md` | 1 600 | 1 000 careful (In short, What it protects, What stays open, Status, quick start file), 600 skim (install, compatibility, update) | careful + skim | 5.4 |
| 2 | `docs/security-model.md` | 5 464 | first look 250 + headings; Known limits + Channels + "What la boiste does not do" 1 588 (1 150 careful, 438 skim); Hosts of the helpers 519 (380 careful, 139 skim) | careful + skim | 9.4 (incl. 0.5 change) |
| 3 | `docs/README.md` | 754 | 754 skim (to find a how-to) | skim | 1.7 |
| 4 | `docs/sandbox/how-to-work-on-a-project.md` | 1 724 | 1 150 careful (In short, Before you start, Make a token, Give a token, What to keep in mind), 570 skim | careful + skim | 6.6 |
| 5 | `docs/sandbox/secrets.md` | 2 791 | first look 250; `env` and `secrets` + The `secrets` field 420 careful; Limits 420 careful; Behavior/Constraints 430 skim | careful + skim | 6.1 |
| 6 | `docs/boiste-library.md` | 2 519 | search "codex"; first look 250; `codex` + Several harnesses + Build hosts 534 careful | search + careful | 4.3 |
| — | Actions: write the file, 2 secret files, `check`, `plan` + read it | | | action | 7.0 |
| | **Stage A done** | | | | **40.5** |
| 7 | `docs/sandbox/how-to-describe-the-access-of-an-environment.md` | 643 | 643 careful | careful | 3.4 |
| R1 | `docs/sandbox/secrets.md` (return) | 2 791 | Sign-in of an agent CLI 540 careful, Limits reread ~90 | return | 3.4 |
| R2 | `docs/security-model.md` (return) | 5 464 | Channels reread ~320; Secrets stay on the Host 761 (500 careful, 261 skim) | return | 4.7 |
| 8 | `docs/verification.md` | 6 186 | first look 250; Secrets 800 careful; Agents and MCP 560 skim | careful + skim | 6.1 |
| 9 | `docs/sandbox/how-to-run-parallel-agents.md` | 540 | top 210 skim/careful, Limits 330 careful | careful | 3.0 |
| — | Action: second client folder, `check`, `plan` | | | action | 2.0 |
| 10 | `docs/sandbox/how-to-sign-in-to-claude-code.md` | 878 | 600 careful (Sign in, permission mode), 278 skim | careful + skim | 3.6 |
| S | Searches in `docs/`: `LB_PH_` / `printenv` / `echo $` (how to see the placeholder), one more for the build duration | | | search | 0.6 |
| R3 | `README.md#what-stays-open` (return) | 1 600 | ~320 careful | return | 2.0 |
| — | Actions: Stage B command list, answers, client paragraph | | | action | 8.0 |

**Totals**

| Item | Minutes |
|---|---|
| Reading (first visits) | 49.3 |
| Searches (3 × 0.3) | 0.9 |
| Returns (3) | 10.1 |
| Actions | 17.0 |
| **Total** | **77.3** against a budget of 40 |
| Stage A (first concrete result) | `check` passed at ~39.0 min, `plan` read at 40.5 min |
| Wait time | Not measurable: no replay. The docs say "some minutes" for the first build, and about 1 min to start the builder again. |
| Different pages | 10 (6 before the first result, limit 8) |
| Returns | 3 |

**Path**

1. README → 2. security-model (Known limits, Channels, Hosts of the helpers) → 3. docs/README (to find a how-to that writes a file) → 4. how-to-work-on-a-project → 5. secrets (field, limits) → 6. boiste-library (codex) → *write, check, plan* → 7. how-to-describe-the-access → R1 secrets (return: describe-access steps 6–7 send me to Limits and Sign-in. I had read Limits, but not Sign-in) → R2 security-model (return: describe-access steps 5 and 8 send me back to Channels and Known limits; I also want a sentence about the key that I can quote) → 8. verification → 9. how-to-run-parallel-agents (link from the "Two environments" row) → *second client* → 10. how-to-sign-in-to-claude-code → searches → R3 README#what-stays-open (return: to quote the short list to the client).

Reasons for the returns: scattered information (R1, R2). The "check" page sends me back to pages that I already read, for a different section. R3: the short wording is in the README, and the precise wording is in the security model.

**Findability of the facts that my scenario needs**

| Fact | Pages / returns before I found it |
|---|---|
| Do not use `boiste.github.outbounds` (port 22 turns strict mode off); `api.github.com` only for `gh` | 2 pages (security-model Known limits, then how-to-work), 0 returns |
| Secret: `from` + `sendTo` + same host in `allowOutbound` | 2 pages (how-to-work example, secrets field), 0 returns |
| Codex helper and two harnesses together | 1 page + 1 search (boiste-library) |
| Node and npm come with the harness | 1 page (boiste-library, Build hosts), found by chance in a section that I read for another reason |
| What the agent can reach, as a checklist | Found only at page 7, after Stage A |
| Two clients = two environments; volumes `<name>_<volume>` | 2 pages (security-model row → parallel agents Limits) |
| How to see that the key is a placeholder in the sandbox | 3 pages + 1 search. No step tells me to check it. I deduce `LB_PH_<NAME>` from secrets "In short", and the expected output for `GH_TOKEN` is only in a row of verification.md |

**Hidden critical information / found too late**

- `security-model.md` "Accepted choices and limits" (I skipped it: the heading did not promise my answer, and Known limits says that it is "the full list"). It holds "**msb is trusted.** msb … decrypts HTTPS and holds the real values of the secrets" (in "Out of scope and assumptions", also skipped). For the client, "a component on my Mac sees your traffic in clear" is a fact that I would like to know. Known limits gives only "TLS interception | On port 443 only". This is not critical for my file, but it is a trust fact that I missed in my path.
- The "describe the access" how-to is the page that I needed **first** for my four questions. The README links it only in its last section ("Documentation"), and its "Before you start" says that I must have a file that passes `check`. So I found it after Stage A.

## 4. Assistant moments

| Minute | Page | Reason | Exact request |
|---|---|---|---|
| ~41 | `plan` output, before page 7 | Budget used. The file passes, but the four client questions are spread over five pages that I have opened, and I want a cross-check of my file and a short summary. | `I work for a client in TypeScript with Claude Code and Codex. I want to run them in the box of the "la boiste" repository (current folder), with Node and npm, a private GitHub repository of the client, and an API key for `api.client-example.com` that the agent can use but must not read or send anywhere else. Write the narrowest configuration possible, and explain in three sentences what the agent can and cannot reach.` |

Traps for an assistant (what I would check in its answer):

- `boiste-library.md#forges` shows `boiste.github.outbounds` in its example. An assistant can copy it and add `github.com:22`, which turns strict mode off. The warning is in the prose above the table, and in how-to-work-on-a-project.
- `sendTo` takes a domain with no port. An assistant can copy `"api.client-example.com:443"` from `allowOutbound`. That is an error, but `check` catches it.
- `check` fails if the secret file does not exist. An assistant that writes `~/.config/la-boiste/...` without making the file gets a failure.
- An assistant can put the API key in `env` (readable). The difference is clear in secrets.md, but only if the assistant reads it.
- "The agent cannot read the key" is easy to state too strongly (the README says so). The reflection exception is on other pages.

## 5. Stage A: success (at the budget limit)

Files (in `<WS>/work/lea/`):

- `acme/Boistefile.cue`, `acme/github-token` (fake), `acme/acme-api-key` (fake)
- `globex/Boistefile.cue` + 2 fake secret files (second client)
- `probe/` (a negative test: I removed the API host from `allowOutbound`)
- `client-paragraph.txt`

`acme/Boistefile.cue`:

```cue
package lb

import (
	"list"
	"la-boiste.dev/boiste"
)

name: "acme"

volumes: {
	work:   {kind: "dir"} // clones of the Acme repositories
	claude: {kind: "dir"} // sign-in and history of Claude Code
	codex:  {kind: "dir"} // sign-in and history of Codex
}

sandbox: {
	(boiste.claude.#use & {#state: volumes.claude}).out
	(boiste.codex.#use & {#state: volumes.codex}).out
	mounts: "/home/agent/work": volumes.work

	// Narrowest list: the two agents, npm, GitHub over HTTPS only (no gh, no port 22), the API of Acme.
	allowOutbound: list.Concat([
		boiste.claude.outbounds,
		boiste.codex.outbounds,
		boiste.mise.npm,
		["github.com:443", "api.client-example.com:443"],
	])
	image: build: allowOutbound: list.Concat([boiste.mise.base, boiste.mise.npm])
	image: from: mise: git: {name: "Lea", email: "lea@example.com"}

	secrets: {
		GH_TOKEN: {from: file: "./github-token", sendTo: ["github.com"]}
		ACME_API_KEY: {from: file: "./acme-api-key", sendTo: ["api.client-example.com"]}
	}
}
```

(For real use, Léa puts the files in `~/.config/la-boiste/acme-*` as the how-to says, so that they are not committed. I used `./` because I must write only in my work folder.)

`check`: `8 passed, 1 skipped. acme is ready: la-boiste start`. Network: "9 rules, none opens the local network". Secrets: "2 sources: 2 files exist". Image: "sandbox: managed (claude, codex)".

`plan --all`: 3 volumes + sandbox. `allow_outbound` = `api.anthropic.com`, `chatgpt.com`, `claude.ai`, `platform.claude.com`, `api.client-example.com`, `github.com`, `registry.npmjs.org`, `api.openai.com`, `auth.openai.com` (all `:443`). The secrets are shown by name, source and `send_to` only. `build_allow_outbound` has 6 hosts. `Plan: 4 to add, 0 to change, 0 to remove, 1 to build.` This is what Léa wants.

Negative test (`probe`): without `api.client-example.com:443`, `check` prints `✗ Secrets 1 error … # a sendTo host must also be open in allowOutbound: no rule opens api.client-example.com`. This is the exact message that `secrets.md#the-secrets-field` gives. Good.

`plan --format json` is refused (`possible values: human, mermaid, svg`). I only tried it; the docs do not promise it.

**Second client:** copy the folder, then change `name`, the token files, the API host and the secret name. `check` and `plan` pass (`globex is ready`). Nothing else changes: the volumes are per environment (`<name>_<volume>`, from parallel agents Limits).

**What I guessed**

1. During Stage A: whether two environments with the same volume names (`work`, `claude`) share them. `plan` shows `volume "claude"` with no environment prefix. I confirmed later (page 9) that they do not share them.
2. How the agent uses an arbitrary API key (in which header). Nothing on my path shows a generic call such as `curl -H "Authorization: Bearer $ACME_API_KEY" …`. I deduced it from the secrets Behavior table (Bearer, custom header, Basic).
3. Whether the Acme API must take the key in a header. The answer is yes: "Placeholder in a query string or a body | Sent unchanged". I must ask the client. This is clear, not a guess, but it is a precondition that no how-to states.

## 6. Stage B: commands in order

No replays exist in this round (`<WS>/replays/` is empty). Each step is a gap. The status comes from `docs/verification.md`.

| # | Command (from the docs) | Doc source | Replay | Verification status |
|---|---|---|---|---|
| 1 | `mkdir -p ~/.config/la-boiste && chmod 700 ~/.config/la-boiste`; `pbpaste > ~/.config/la-boiste/acme-github-token && chmod 600 …`; same for `acme-api-key` | how-to-work-on-a-project step 1 | gap | n/a (Host command) |
| 2 | `cd ~/clients/acme && la-boiste check && la-boiste plan` | how-to-work step 3 | done locally | — |
| 3 | `la-boiste start`, read the changes, answer `y` | README Quick start 4 ("The first build takes some minutes") | gap | Verified for the quickstart. Two harnesses + secrets not seen. |
| 4 | `la-boiste ssh`, then `claude`, open the URL on the Host, paste the code, `/exit` | how-to-sign-in-to-claude-code | gap | Verified (quickstart). Not verified: the sign-in after a new `ssh`. |
| 5 | `exit`; `la-boiste ssh acme -L 1455:localhost:1455`, then `codex login`, open the URL on the Host (or `codex login --device-auth` after I turn it on in ChatGPT) | secrets.md#sign-in-of-an-agent-cli | gap | **Not verified** |
| 6 | `git config --global credential.https://github.com.helper '!f() { echo username=<me>; echo "password=$GH_TOKEN"; }; f'` then `git clone https://github.com/<acme>/<repo> ~/work/<repo>`, `cd ~/work/<repo> && npm install` | how-to-work steps 4–5, "Work and see the result" | gap | Verified with a broad-scope token. **Fine-grained token not verified.** |
| 7 | Tell the agent: the key is in `$ACME_API_KEY`, send it in the `Authorization` header. Example: `curl -sS -H "Authorization: Bearer $ACME_API_KEY" https://api.client-example.com/<path>` | secrets.md Behavior (deduced) | gap | Verified with a simulated agent (exp. 10). **Real agent session not verified.** |
| 8 | Check that the agent cannot read the key: `echo $ACME_API_KEY` → expected `LB_PH_ACME_API_KEY`. Reflection: `curl -sS -i -H "X-Lb-Check: $ACME_API_KEY" https://api.client-example.com/<path> \| grep -i x-lb-check` → expected: no line. Also `ls ~/.claude ~/.codex` (the sign-in tokens are readable, as documented). | secrets.md In short + Limits; verification.md (GH_TOKEN row) | gap | Placeholder seen for `GH_TOKEN` (verified). **`curl` check not verified on a MicroVM.** |
| 9 | `exit`, `la-boiste stop` | README Quick start 6 | gap | Seen in the two-environments run ("a stop of the first left the second running"). |
| 10 | (second client, at the same time) `cd ~/clients/globex && la-boiste start` | parallel agents Limits | gap | Verified for files and networks. **Not tested against a hostile agent.** |

What the docs prepared me for: the `[y/N]` question of `start` (getting-started), "some minutes" for the first build, the sign-in URL and pasted code. Not prepared: what `start` prints for two harnesses and two secrets, and how long a build with two harnesses takes.

## 7. Replay gaps

| Command | Situation | What I need to see |
|---|---|---|
| `la-boiste start` | First start, 2 harnesses (claude, codex), 2 file secrets | The validation screen (does it list the secrets and the 9 hosts?), the build duration, the final "running" line. |
| `codex login` via `ssh -L 1455:…` and `codex login --device-auth` | Codex with a ChatGPT plan | The URL, the browser step, success, the content of `~/.codex/auth.json`, and no denied host in the Daemon log. |
| `git clone` / `git push` with a fine-grained token | Private repo, Contents read/write only | Success, and `echo $GH_TOKEN` = `LB_PH_GH_TOKEN`. |
| Agent call to a custom API with `ACME_API_KEY` | Claude Code or Codex asked to call the API | The request succeeds, and `echo $ACME_API_KEY` in the same session = placeholder. |
| Reflection `curl` check | Host that echoes request headers vs a host that does not | One line vs no line, so that I trust the command. |
| Two environments, hostile agent | Agent in `acme` tries to reach `globex` (SSH port on loopback, vsock, volume paths) | Each attempt fails. |
| `la-boiste stop` | After a session | The output and the duration. |

## 8. Answers to the questions of my persona file

**1. What can a malicious agent do in this sandbox?**
It can do everything that the sandbox allows, with no questions. It can send any data (the code of the client included) to the 9 allowed hosts. Eight are "class A": they accept data for any account, also the account of an attacker (GitHub, npm, Anthropic, OpenAI/ChatGPT). `auth.openai.com` is class B. The class of `api.client-example.com` is a question for the client. It can use the GitHub token at `github.com` and the API key at `api.client-example.com` while the environment runs. It can read the sign-in tokens of Claude Code and Codex in their volumes and send them to an allowed host. It can leave files (hooks, `.vscode/tasks.json`) in the volumes that act in the next sessions, or on my Mac if I open the volume folder with a Host tool. It cannot see my files, my SSH keys or my local network, and it has no route to the Host. A defect in the Daemon would run with my rights.

**2. Where can the code of the client go out?**
To each host of `allow_outbound` in `plan`: `api.anthropic.com`, `claude.ai`, `platform.claude.com`, `api.openai.com`, `auth.openai.com`, `chatgpt.com`, `registry.npmjs.org`, `github.com`, `api.client-example.com` (port 443 only). For my file, the channels outside the list are only the builder (build only), the msb control path (into the sandbox) and the SSH port on the loopback of the Host. I have no registry proxy, no MCP server and no signing key.

**3. Can the API key leak?**
The value does not enter the sandbox: the agent sees `LB_PH_ACME_API_KEY`, and msb puts the real key only in HTTP headers to `api.client-example.com`. A request with the placeholder to another host gets a connection reset. Two exceptions: (a) if the Acme API sends a request header back in its answer, the real value enters the sandbox, and the agent can then send it anywhere that is allowed. The `curl` check command exists, but it is "not verified on a MicroVM". (b) The agent can *use* the key at the Acme API for any request. So the client must give a key with the fewest rights. Not verified: a real agent session with a placeholder, and HTTP/2.

**4. Are the environments of two clients separated?**
Yes, for what was tested: each environment has its own MicroVM, volumes (`<name>_<volume>`), Daemon and network rules. A test with two environments at once showed isolated files and networks. Not tested: a hostile agent that tries to reach the other environment, and memory pressure. The builder is shared. One sandbox for two clients is wrong: all agents of one sandbox share files, rules and secrets.

**Paragraph for the client (117 words)**

> The AI agents (Claude Code, Codex) run in an isolated virtual machine on my Mac. They do not see my files, my SSH keys, my local network or the projects of my other clients: each client has a separate environment (isolation of files and network tested; an attack from one environment on another was not tested). The machine reaches only GitHub, the npm registry, the Anthropic and OpenAI services, and your API. These services accept data from any account, so a hijacked agent could still copy your code there. Your API key does not enter the machine: the agent can use it with your API only, and cannot read it unless your API echoes request headers back.

**Contradictions and unclear points on these questions**

- README l. 30 "A token in `secrets` is a placeholder: the real value stays on the Host." and l. 170 "A token in `secrets` enters as a placeholder." have no exception. secrets.md says "a host that sends a header back gives the real value to the MicroVM". If I quote the README, I give my client a false guarantee.
- README l. 208–209 "Verified: … the secret placeholders". verification.md says that the verification used "a simulated agent", and "Secret placeholders in a real agent session … Not verified".
- how-to-run-parallel-agents l. 38 states "Two files with the same `name` are one environment: `start` refuses the second file." as a fact. security-model l. 185 says "Not tested: … the same Boistefile name in two folders".
- "the memory pressure of two machines of 4G" (security-model l. 185, parallel agents l. 42): the README and `plan` say that the sandbox has 2G. Which machines have 4G?
- The README "Not verified" list does not include the Codex sign-in. A Codex user learns it only in secrets.md and verification.md.
- No step tells me how to *see* that the key is a placeholder in the sandbox. I deduced `echo $ACME_API_KEY` → `LB_PH_ACME_API_KEY`.

## 9. Journal

| Min | What I do | What blocks or reassures me |
|---|---|---|
| 0–5.4 | README | Reassured: "What stays open" is honest and concrete ("GitHub, npm and the Claude hosts accept data for any account"). Worried: my code can go to these hosts. |
| 5.4–14.8 | security-model: Known limits, Channels, Hosts | The "What it means for you" column is exactly what I need. "For two clients, the separation against a hostile agent is not tested" is honest, but bad news. 5 464 words: the "In short" saves me. |
| 14.8–16.5 | docs/README | I look for "how do I write a file". I see the AI-agent option and keep it in mind. |
| 16.5–23.1 | how-to-work-on-a-project | Very good: the `GH_TOKEN` example, "for the narrowest list … write only `github.com:443`", "Do not use `boiste.github.outbounds`". |
| 23.1–29.2 | secrets.md | The rules of the `secrets` field are clear. The reflection limit worries me for the Acme API. |
| 29.2–33.5 | boiste-library | The codex helper and the two-harness example. "A harness … already brings Node.js 24 and npm": good, no `tools` needed. |
| 33.5–39.0 | Write the file and the 2 secret files, `check` | Pass on the first try. Relief. |
| 39.0–40.5 | `plan --all` | 9 hosts, secrets by name only. Budget used. |
| ~41 | Assistant moment (see §4) | Too many pages to put the answers together. |
| 40.5–43.9 | describe-access how-to | This is the page that I needed at minute 5. Clear checklist. |
| 43.9–52.0 | Returns to secrets and security-model | The same facts again, in other sections. |
| 52.0–58.1 | verification.md | Codex sign-in not verified, real agent with placeholder not verified, fine-grained token not verified. Confidence goes down. |
| 58.1–61.1 | parallel agents Limits | "use one environment for each project": clear. Volumes `<name>_<volume>`. |
| 61.1–63.1 | Second client file, `check`, `plan` | Easy. |
| 63.1–66.7 | Sign-in Claude how-to | Clear. The permission-mode section is honest ("the mode … does not change what the sandbox can reach"). |
| 66.7–69.3 | Searches, README return | No check step for the placeholder. |
| 69.3–77.3 | Stage B list, answers, client paragraph | Frustrated by the total time, but confident in the honesty. |

## 10. Findings

1. `[severity: important]` `[type: doc]` `README.md` l. 30 and l. 170.
   What happened: "A token in `secrets` is a placeholder: the real value stays on the Host." and "**Tokens and keys.** A token in `secrets` enters as a placeholder." The "What stays open" list says only "A secret is usable while the sandbox runs, with the declared host." No README sentence says that an echoed header gives the real value to the MicroVM (`docs/sandbox/secrets.md` l. 7, l. 128).
   Expected: an exception that I can quote to my client.
   Fix: add "unless the declared host sends the header back (see Secrets reference, Limits)" to the In short sentence or to the "A secret is usable" bullet.

2. `[severity: important]` `[type: doc]` `README.md` l. 231 and `docs/sandbox/how-to-describe-the-access-of-an-environment.md` l. 5–7.
   What happened: the page that answers "what can the agent reach with my file" is linked only in the last README section ("Documentation"), and its "Before you start" says "You have a `Boistefile.cue` that passes `la-boiste check`." I found it after 40 minutes, after I had read the same facts in four other pages.
   Expected: a link from "What it protects" / "What stays open" of the README, and from the In short of `security-model.md`.
   Fix: add one line, "To list what the agent can reach with your file, follow How to describe the access of an environment", at the end of README "What stays open" and in the In short of the security model.

3. `[severity: important]` `[type: doc]` `docs/sandbox/how-to-work-on-a-project.md` l. 106–118 (steps 4–5), and `docs/sandbox/secrets.md`.
   What happened: no step says how to check, in the sandbox, that the token or key is a placeholder. The only expected output is in a row of `docs/verification.md`: "`$GH_TOKEN` in the sandbox was the placeholder `LB_PH_GH_TOKEN`".
   Expected: a "Check the result" step: `echo $GH_TOKEN` prints `LB_PH_GH_TOKEN`.
   Fix: add this check after step 4 of the how-to, and a one-line "Check" in `secrets.md#the-secrets-field`.

4. `[severity: minor]` `[type: doc]` `README.md` l. 208–209.
   What happened: "Verified: … the secret placeholders". `docs/verification.md` says "With a simulated agent …" and "Secret placeholders in a real agent session, with a real GitHub token. | Not verified".
   Expected: the same precision as verification.md.
   Fix: write "the secret placeholders (simulated agent, and `git` over HTTPS)" and add "a real agent session with a placeholder" to the "Not verified" list.

5. `[severity: minor]` `[type: doc]` `docs/sandbox/how-to-run-parallel-agents.md` l. 38 vs `docs/security-model.md` l. 185.
   What happened: "Two files with the same `name` are one environment: `start` refuses the second file." vs "Not tested: … the same Boistefile name in two folders".
   Expected: one status.
   Fix: mark the parallel-agents line as "from the code, not tested on a MicroVM", or remove "not tested" if a unit test covers it.

6. `[severity: minor]` `[type: doc]` `docs/security-model.md` l. 185 and `docs/sandbox/how-to-run-parallel-agents.md` l. 42.
   What happened: "the memory pressure of two machines of 4G". The README says "the sandbox has 2G and the builder 4G", and my `plan` shows `memory = "2G"`.
   Expected: a clear statement of which machines.
   Fix: write "two sandboxes of 2G and the builder of 4G" (or the configuration that was meant).

7. `[severity: minor]` `[type: doc]` `README.md` l. 209–210.
   What happened: the README "Not verified" list names "its API key mode, Linux, an ADE other than Orca", but not the Codex sign-in. The README "In short" lists Codex as a supported agent.
   Expected: a Codex user sees this in the README Status.
   Fix: add "the sign-in of the other agent CLIs, for example Codex" to the "Not verified" list.

8. `[severity: minor]` `[type: doc]` `docs/sandbox/secrets.md` l. 128.
   What happened: "run in the sandbox `curl -sS -i -H "X-Lb-Check: $NAME" https://<host>/<path> | grep -i x-lb-check`, where `NAME` is the name of the secret." A reader can type `$NAME` literally. Also, there is no expected output for "no echo".
   Expected: a concrete example, and both outputs.
   Fix: give the example `-H "X-Lb-Check: $API_TOKEN"` and say "no output: the host does not send the header back for this URL".

9. `[severity: minor]` `[type: product]` `la-boiste plan` output.
   What happened: `plan` shows `volume "claude"` and `volume "work"` with no environment prefix. With three clients, I wondered whether the volumes are shared. The answer (`<name>_<volume>`) is in parallel agents Limits and security-model "Volumes and Host files".
   Expected: the real volume name, for example `acme_claude`.
   Fix: print the msb volume name (or a comment `# acme_claude`) in the volume block of `plan`.

10. `[severity: minor]` `[type: doc]` `docs/security-model.md` l. 21–29 and l. 141–161 vs l. 162–164.
    What happened: Known limits says "This is the full list of the known limits." But "**msb is trusted.** msb … decrypts HTTPS and holds the real values of the secrets" and "**TLS interception.** msb decrypts the HTTPS of the sandbox" are in sections that a reader who goes to Known limits skips. Known limits says only "TLS interception | On port 443 only."
    Expected: the fact that the client traffic is in clear inside msb on the Host, in the table that says it is complete.
    Fix: in the Known limits row "TLS interception", add "msb on the Host decrypts the HTTPS of the sandbox (see Out of scope and assumptions)".

11. `[severity: minor]` `[type: doc]` `README.md` l. 29–30.
    What happened: "plus the [channels that stay open](#what-stays-open)". The link goes to a list of limits. The list of channels is "Channels that are not in `allowOutbound`" in the security model.
    Expected: one name for one thing.
    Fix: link "channels that are not in `allowOutbound`" to `docs/security-model.md#channels-that-are-not-in-allowoutbound`.

12. `[severity: important]` `[type: replay-gap]` Codex sign-in (`codex login --device-auth`, `-L 1455:localhost:1455` + `codex login`).
    What happened: "Not verified" (secrets.md, verification.md). This blocks half of my scenario.
    Expected: one replay with a ChatGPT plan.
    Fix: record the Codex sign-in on a MicroVM.

13. `[severity: important]` `[type: replay-gap]` A real agent session with a placeholder for a custom API, and the reflection `curl` check.
    What happened: "Secret placeholders in a real agent session … Not verified" and "The `curl` command that checks if a host sends a header back … Not verified on a MicroVM."
    Expected: a replay so that I can tell the client "the key stays out of the agent".
    Fix: record an agent that calls an API with a placeholder, and the `curl` check against an echo host and a normal host.

14. `[severity: minor]` `[type: replay-gap]` Clone and push with a fine-grained token.
    What happened: "The test run of these steps used a token with broad scopes. A run with a fine-grained token is not verified yet."
    Fix: record the how-to with a fine-grained token limited to one repository.

15. `[severity: minor]` `[type: replay-gap]` Two environments with a hostile agent.
    What happened: "For two clients, the separation against a hostile agent is not tested."
    Fix: record an agent in one environment that tries to reach the other (loopback SSH port, volume path, vsock).

## 11. What works well

- **README "What stays open"**: eight concrete limits, each with a link. This is the most honest README that I have read for a sandbox tool.
- **The "What it means for you" column** in Known limits and Channels. It turns each limit into an action. Keep it.
- **how-to-work-on-a-project, "Give a token" step 2**: the narrowest list ("write only `github.com:443`", "Do not use `boiste.github.outbounds`… turns strict mode off") is exactly where I write the file.
- **Hosts of the helpers (class A/B)**: a clear answer to "where can my code go", with evidence.
- **`check` messages** match the docs word for word (the `sendTo` error that I tested).
- **`plan`** shows secrets by name and `send_to`, never the value. I can show the plan to my client.
- **how-to-describe-the-access**: a checklist that turns into a statement for a client. It only needs to be easier to find.
- **Vocabulary**: "verified (date, msb version)", "not tested", "not known" are used consistently. I can tell my client what is proven.
- **Sign-in how-to, "Choose a permission mode"**: "the mode changes what the agent does with no question to you. It does not change what the sandbox can reach." This is a sentence that I can quote.

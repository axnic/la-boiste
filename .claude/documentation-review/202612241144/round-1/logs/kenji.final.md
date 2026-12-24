# Kenji: report, run 202612241144, round 1

This is the full text of the report, also saved in `$TMPDIR/tmp.YOpCt2aXY8/kenji.md`.

## 0. Context check

1. Notes about la boiste in my context before I read the clean copy: **No.** My context held general user instructions (tools, sandbox, agents), nothing about this project.
2. Files read outside `<WS>`: **No.** I listed the report folder and ran `command -v msb`.

Limits of my findability data:

- My wide `grep` for "gitea" and "192.168" printed lines from many pages at once (`verification.md`, `experimentations/`, the Gitea paragraph of `python-client`). A real reader does not get this view. The path in section 3 is a reconstruction of what Kenji opens, and the minutes are estimates.
- I opened some reference sections to check claims, more than Kenji reads. Facts from there are marked "hidden".
- I read the `.mmd` source of the two diagrams, not the rendered SVG. I cannot judge their legibility.
- `<WS>/replays/` is empty. No step of stage B has a replay.

## 1. Verdict

"The README told me quickly and honestly that nobody ran this on Linux, so I use the Mac mini. But my Gitea token cannot be hidden from the agent, the general guide first told me the opposite, and nobody has tested a rule for a machine on my home network."

## 2. Scores

**Doc score: 6/10**

| Sub-score | /10 | Why |
|---|---:|---|
| Goal | 6 | The file passes `check` and `plan`, but after about 50 minutes for a budget of 45. The secret part of the scenario is impossible. |
| Ease | 6 | The platform answer is immediate. The Gitea answer is in an example named "python-client". "Under the hood" needs four or more pages. |
| Clarity | 6 | Contradictions about forges of your own and private addresses. "Not known" is hard to read. One example is refused by `check`. |
| Time | 5 | About 11 % over budget before the first valid file. |

**Product confidence: 4/10.** Steps that limit it:

- A rule for a private address: "not known" in the documentation, no replay. My whole scenario depends on it.
- Clone and push over plain HTTP to Gitea: not known, no replay.
- `uv sync`: documented as "not run".
- The token is readable by the agent (a stated limit).
- Fedora: no MicroVM ever ran on Linux.

## 3. Reading log and path

| # | Page | Words | Words read | Mode | Minutes |
|---:|---|---:|---:|---|---:|
| 1 | `README.md` | 1496 | 1500 | careful | 10.0 |
| 2 | `docs/cli/how-to-install.md` | 1064 | 250 | search "Linux", then careful | 2.5 |
| 3 | `docs/architecture.md` | 1729 | 1729 | careful, diagrams first | 12.0 |
| 4 | `docs/README.md` | 827 | 827 | skim | 2.6 |
| 5 | `docs/sandbox/how-to-work-on-a-project.md` | 1798 | 1200 | first look, skim, "Use another forge" careful | 5.2 |
| 6 | `docs/security-model.md` | 6002 | 100 | search, rows of Known limits | 1.5 |
| 7 | `examples/README.md` | 695 | 695 | skim | 2.2 |
| 8 | `examples/python-client/README.md` | 333 | 333 | careful | 2.7 |
| 8b | `examples/python-client/Boistefile.cue` | about 200 | 200 | copied as a base | 1.5 |
| 9 | `docs/sandbox/secrets.md` | 3134 | 200 | search `env`, `sendTo` | 1.8 |
| 10 | `docs/cli/host-integration.md` | 2018 | 80 | search, "Value sources" | 1.3 |

| Total | Minutes |
|---|---:|
| Reading and searches, stage A | 43.3 |
| Actions (write the file 4, `check` and `plan` with two corrections 3) | 7 |
| **First concrete result (valid file)** | **about 50, budget 45** |
| Stage B reading (tutorial steps 1 to 6, start and stop, search "uv" in the library and in troubleshooting) | about 11 |
| **Total** | **about 61** |
| Wait time | Not measured: no replay. The tutorial says "about 1 minute" for the first build on the test Mac. |

Different pages before the first result: 10 (11 files with the example Boistefile). This is at the limit of `max_pages`.

**Path:** README → how-to-install → architecture → docs index → how to work on a project → known limits → examples index → python-client → secrets → host-integration → `check` passes → tutorial → start and stop.

**Returns:** 1, included in the times above. Back to the python-client README, to read again why the token must be in `env`, after `check` refused the IP address in `sendTo` (scattered information).

**Hidden critical information**

- `docs/boiste-library.md:476`: `uv` with no `--python` needs more hosts when it runs. The Python example does not say it. Kenji finds it only after `uv sync` fails.
- `docs/sandbox/secrets.md:92`: "A port or an IP address is an error." It is in a table cell, and it decides the scenario of a server known by its address.
- `docs/sandbox/reference.md:21`: the builder MicroVM, and where the cache is. The architecture page has no link to it.

**Found too late:** the impossible secret for a local forge (minute 32, after the guide said that a forge of your own works).

## 4. Assistant moments

One moment. Minute 45, `docs/sandbox/secrets.md`, budget used, and `check` answers only "field not allowed" for the address of Gitea. Kenji types:

```text
I have a Fedora Linux desktop (x86_64, KVM) and a Mac mini M2. I want to run Claude Code in "la boiste" (current folder) for a Python project (uv). My code is on my Gitea server at http://192.168.1.20:3000 on my home network, and I use a Gitea token. Tell me which machine to use, write the Boistefile with the token as a secret, and explain in a few lines how la boiste works under the hood.
```

Traps for an assistant:

- The request asks for the token as a secret. The right answer is "not possible, use `env`", and only some pages say so.
- With a name (`gitea.lan`) in place of the address, `check` exits 0 and says "homelab can start", with the token in `secrets`. An assistant can stop there with a file that cannot work.
- The list syntax in `secrets.md` is refused by `check`.

## 5. Stage A: partial success

**Machine: the Mac mini M2.** macOS arm64 is the only tested Host, and 16 GB is more than the 2G + 4G of the requirements. No MicroVM ran on Linux.

Files in `<WS>/work/kenji/`, with a dummy token:

| File | `check` | Result |
|---|---|---|
| `env-gitea/Boistefile.cue` (**the final file**) | exit 0 | `7 passed, 1 warning, 1 skipped. homelab can start.` |
| `secret-try/`, `env-variant/` | exit 1 | `../gitea-token` refused: a path must start with `~/`, `/` or `./` |
| `ip-secret/` (token in `secrets`, `sendTo` the IP address) | exit 1 | `"192.168.1.20": "192.168.1.20"   # field not allowed` |
| `domain-secret/` (token in `secrets`, name `gitea.lan`) | exit 0 | `6 passed, 2 warnings, 1 skipped. homelab can start.` |
| `docs-snippet/` (the example of `secrets.md:111-118`) | exit 1 | `this field is a set: write {"value": true} instead of ["value"]` |

The core of the final file:

```cue
sandbox: mise.#Sandbox &
    (agentic.claude & {#state: volumes.claude}).#use &
    lang.python.uv.#use &
{
    #mise: git: {name: "Kenji Watanabe", email: "kenji@example.com"}
    mounts: "/home/agent/work": volumes.work
    allowOutbound: "192.168.1.20:3000": true
    env: GITEA_TOKEN: from: file: "./gitea-token"
}
```

`plan` (exit 0) shows six rules: three Claude hosts, `pypi.org:443`, `files.pythonhosted.org:443`, and `"192.168.1.20:3000",   # opens the local network`. It shows the two volumes, and `GITEA_TOKEN` as a `file` source with no value. It ends with `Plan: 3 to add, 0 to change, 0 to remove, 1 to build.` Home Assistant and the NAS are not in the list.

What I guessed:

1. `env: NAME: from: file:`. The Gitea paragraph says "an `env` variable" and shows no code. I copied the form of `secrets`.
2. `../` in a path. Wrong guess, corrected with the message of `check` and one search.
3. The credential helper for `http://` with a port. The guide shows `https://` only.
4. The user name for a Gitea token.

## 6. Stage B

There is no replay for any step, so I cannot compare the documentation with real output.

| # | Command | What the documentation says | Status in the documentation |
|---:|---|---|---|
| 1 | `curl -fsSL https://install.microsandbox.dev \| sh -s -- --version 0.8.5` | README, Install, step 1. Clear. | Gap |
| 2 | Add `~/.local/bin` to `~/.zprofile`, then download, check and install the `darwin-arm64` archive | README, steps 2 and 3. Can be copied as is. | Gap |
| 3 | `msb --version && la-boiste --version && git --version` | Each prints a version. | Gap |
| 4 | `la-boiste check`, `la-boiste plan` | Prepared. | Done here, not a replay |
| 5 | `la-boiste start`, answer `y` | One question. Build of about 1 minute on the test Mac. No keychain dialog, because the file has no `secrets`. | Gap |
| 6 | `la-boiste ssh`, then `claude`, URL, code, `/exit` | Tutorial, step 6. Clear. | Gap. The pages disagree on the status: finding 9 |
| 7 | `git config --global credential.http://192.168.1.20:3000.helper '!f() { echo username=kenji; echo "password=$GITEA_TOKEN"; }; f'` | **Guessed** from the HTTPS form. | Gap |
| 8 | `git clone http://192.168.1.20:3000/kenji/home-automation.git ~/work/home-automation` | One paragraph in python-client. | Not known: private address rules, forges other than GitHub |
| 9 | `cd ~/work/home-automation && uv sync && uv run pytest` | "run `uv sync`" in python-client. The library page says that more hosts can be necessary. | `uv sync`: "not run" |
| 10 | `git switch -c agent/test`, commit, `git push origin agent/test` | Guide, "Get the work out". | Not known for Gitea |
| 11 | `exit`, `la-boiste stop` | Up to 30 seconds. The volumes stay. | Gap |

## 7. Replay gaps

1. **Private address rule** (`"192.168.1.20:3000": true`), Mac Host: `curl http://192.168.1.20:3000` answers from the sandbox, and a second machine of the same network is refused. Also look for a macOS permission question about the local network.
2. **Clone and push to a Gitea server over plain HTTP** with the token in `env` and the credential helper.
3. **`uv sync` and `uv run pytest`** in the managed image with only `lang.python.uv.#use`: the exact error if a host is missing.
4. **Install** of msb and la boiste on a clean Mac: output and duration.
5. **First `start`** with Python and uv: questions, build duration.
6. **Sign-in of Claude Code**, then a second `la-boiste ssh`: is the sign-in still there?
7. **`stop`**, then `start`: duration and messages.
8. **Linux x64 with KVM**: any `start`.

## 8. Answers to the questions

**1. Fedora or Mac mini?**
Fedora: not a good choice. README line 49, about minute 2: "Designed for, not known: no MicroVM ran on Linux". Mac mini: yes. README line 48, same minute: "macOS arm64 (Apple Silicon) | Tested". The tests used one Mac, and the README does not give its model.

**2. Under the hood, in my words.**

- *msb* makes and runs the small virtual machines on the hypervisor of the Host. It also filters their network from outside, answers DNS, opens the TLS, and replaces the placeholder of a secret with the real value.
- *In each MicroVM*: one holds the agents, `sshd`, small relays and the optional container engine. Each MCP server has its own. One more, the builder, runs only during a build.
- *The Daemon* is a normal process on the Host, one for each environment. It talks to the sandbox through one vsock channel. There is no network route to the Host.
- *The image*: the CUE library writes a Dockerfile (Wolfi, tools from mise, then the agent CLIs). BuildKit builds it in the builder MicroVM, with its own list of hosts. The result is loaded in msb.
- *On the disk of the Host*: volumes in `~/.microsandbox/volumes/<name>_<volume>/`, state of la boiste in `~/.local/state/la-boiste/<name>/`, programs in `~/.local/bin`, msb in `~/.microsandbox`.

The architecture page gave me the first three points. The image and the disk came from four other pages.

**3. Gitea with a secret? The other machines?**

- Gitea is reachable by configuration, but the documentation says that the behavior of a private address rule is "not known".
- The token as a secret: **no**. An IP address in `sendTo` is an error, a placeholder over plain HTTP is refused, and a local HTTPS server is not possible either. The token must be in `env`, where the agent can read it.
- The other machines: closed by default. A prototype test found no route to private addresses. With one private rule open, nobody has tested that the rest stays closed.

**4. Hard sentences and words.**

- "no private address unless a rule opens it (such a rule is not known)" (README). I understood "no such rule exists".
- "Designed for, not known" (README). A status cannot be "not known"; "not tested" is clear.
- "The agent can write files there that run code on the Host, Do not open it with `git`" (README). A comma where a full stop is necessary, and "it" is unclear.
- "With strict mode off, it opens all ports of the resolved addresses (not known). This page owns this rule." (network reference). What does a page "own"?
- Words with no definition where I met them: vsock, "vMCP", "elicitation", "strict mode" (the README links it, but does not say what it is).

## 9. Journal

| Minute | What happens |
|---:|---|
| 0 | README. The first sentence says what it is. Good. |
| 2 | Compatibility table. Linux: no MicroVM ran. Disappointed, but reassured by the honesty. Mac mini. |
| 7 | "such a rule is not known". I read it three times. Can I open my Gitea or not? |
| 10 | Install page for Linux: archives exist, no proof. Mac mini confirmed. |
| 13 | Architecture. The two diagrams are what I like. The part on the MCP aggregator is long, and I do not use MCP. |
| 24 | I still do not know how the image is built or where the files are. |
| 27 | Project guide: "a forge of your own" works the same way. Happy. |
| 32 | End of the same guide: a forge on the local network is "not possible" as a secret. Annoyed. |
| 36 | Examples index: "a forge on the local network". My exact case, even my address! |
| 39 | It says `env`, but shows no code. I write my file. |
| 45 | `check` refuses the path, then the address in `sendTo`. Budget used. This is where I ask an assistant. |
| 50 | If I continue: the `env` file passes `check`. `plan` marks the local network rule. I like `plan`. |
| 61 | I know the next commands, except the git helper for HTTP, which I guess. |

## 10. Findings

1. `[severity: important]` `[type: doc]` `[goal: 3]` `docs/sandbox/how-to-work-on-a-project.md:7` (also line 3)
   - What happened: "The steps work with any forge that accepts a token over HTTPS, for example GitLab, Codeberg or a forge of your own". Line 158 of the same page: "a forge on your local network, is not possible".
   - Expected: the limit at the top, before I read the steps.
   - Fix: say in the "In short" block that a forge on the local network cannot use `secrets`, with a link to the Gitea variant.

2. `[severity: important]` `[type: doc]` `[goal: 2]` `examples/python-client/README.md:30`
   - What happened: "so the token is an `env` variable that the agent can read". There is no code for `env`, no credential helper for `http://` with a port, and no user name. The guide shows only `credential.https://<domain>.helper`.
   - Expected: a block to copy, because this is the only page for this case.
   - Fix: add the `env` lines and the `git config` command for `http://192.168.1.20:3000`.

3. `[severity: important]` `[type: doc]` `[goal: 3]` `README.md:156`
   - What happened: "no private address unless a rule opens it (such a rule is not known)". It reads as "no such rule exists".
   - Expected: "you can write such a rule, but nobody has tested it".
   - Fix: replace "not known" with "not tested" where a test is missing, here and in the Compatibility table.

4. `[severity: important]` `[type: doc]` `[goal: 3]` `docs/sandbox/how-to-allow-a-domain.md:66`
   - What happened: "A private IP address or a CIDR block opens the local network." is followed by "IP, CIDR and UDP rules work (verified 2026-12-23, msb 0.8.5)." Known limits says "The behavior of wildcard and private address rules is not known." `docs/verification.md:119` gives "Not known: no command was recorded" even for the general IP rules. The python-client README says "The other machines stay closed." as a fact.
   - Expected: the same status on each page.
   - Fix: add "private addresses: not tested" next to each "IP rules work", and to the python-client sentence.

5. `[severity: important]` `[type: doc]` `[goal: 2]` `docs/sandbox/secrets.md:113` (also line 116)
   - What happened: the example has `allowOutbound: ["api.example.com:443"]` and `sendTo: ["api.example.com"]`. In a complete file, `check` refuses both: "this field is a set: write {"value": true} instead of ["value"]".
   - Expected: an example that passes `check`.
   - Fix: write both fields as sets.

6. `[severity: important]` `[type: doc]` `[goal: 2]` `examples/python-client/README.md:24`
   - What happened: "clone the repository and run `uv sync`". But `docs/boiste-library.md:476` says that "`uv` with no `--python`, and Poetry, need `github.com`, `mise-versions.jdx.dev`, `release-assets.githubusercontent.com` and `tuf-repo-cdn.sigstore.dev` at run time too". The example does not open all these hosts. I did not run it: the conflict is between the two pages.
   - Expected: a command that works with the hosts of the example, or a warning.
   - Fix: give the tested `uv` command in the example (`--python <interpreter>` or `UV_PYTHON_DOWNLOADS=never`), or add the hosts.

7. `[severity: important]` `[type: doc]` `[goal: 4]` `docs/architecture.md:9`
   - What happened: "## Overview" and its diagrams do not show the builder MicroVM. The page never uses the words "builder" or "BuildKit", and never says where the volumes and the image are on the disk. I needed `technical-choices.md`, `sandbox/reference.md`, `daemon/reference.md` and `security-model.md`.
   - Expected: how the image is built and a small table of the folders on the Host.
   - Fix: add a short section "How the image is built" and a table "Where the files are", with links.

8. `[severity: important]` `[type: product]` `[goal: 3]` `docs/sandbox/secrets.md:145`
   - What happened: the documentation says "Plain HTTP with the placeholder | Refused in the same way". With a secret sent to `gitea.lan` and only `gitea.lan:3000` open, `check` exits 0 and says "homelab can start." The warning says "no rule opens HTTPS (port 443, tcp) to it", not that the secret will not work there.
   - Expected: a warning that states the effect.
   - Fix: add to the warning that the placeholder is not replaced on this host without HTTPS on port 443.

9. `[severity: minor]` `[type: doc]` `[goal: 3]` `docs/verification.md:201`
   - What happened: line 196 says "The sign-in of Claude Code (with the pasted code) and a real session with a prompt are verified." The row for the same statement, line 201, starts with "Not known: no command was recorded for the manual run on 2026-12-23".
   - Expected: one status.
   - Fix: align the summary, the tutorial and the row.

10. `[severity: minor]` `[type: doc]` `[goal: 3]` `docs/boiste-library.md:451`
    - What happened: "msb does not replace a placeholder inside a base64 header". `docs/sandbox/secrets.md:139` says "`Authorization: Basic`, where msb replaces the placeholder inside the base64 text".
    - Expected: one answer.
    - Fix: correct the wrong page. The verified `git` clone supports `secrets.md`.

11. `[severity: minor]` `[type: product]` `[goal: 2]` `docs/sandbox/secrets.md:92`
    - What happened: for `sendTo: {"192.168.1.20": true}`, `check` prints `"192.168.1.20": "192.168.1.20"   # field not allowed`. It shows a value that I did not write, and not the reason. The page has the rule: "A port or an IP address is an error."
    - Expected: "sendTo needs a domain, not an IP address".
    - Fix: give this case its own message, as for the lists.

12. `[severity: minor]` `[type: doc]` `[goal: 1]` `README.md:175`
    - What happened: "The agent can write files there that run code on the Host, Do not open it with `git`, an editor or Finder."
    - Expected: two sentences.
    - Fix: put a full stop after "Host", and write "Do not open this folder".

13. `[severity: minor]` `[type: doc]` `[goal: 4]` `docs/architecture.md:51`
    - What happened: "## Why one MCP aggregator" is the longest section, with "sampling, roots or elicitation" and "vMCP". A reader with no MCP server reads it for minutes before he reaches the credentials.
    - Expected: the general parts first.
    - Fix: move the details of the aggregator to the Daemon reference, and keep one paragraph and the diagram.

14. `[severity: important]` `[type: replay-gap]` `[goal: 3]` `docs/security-model.md:176`
    - What happened: "The behavior of wildcard and private address rules is not known." This blocks my decision.
    - Expected: one real run.
    - Fix: record replay gaps 1 and 2 of section 7.

15. `[severity: minor]` `[type: replay-gap]` `[goal: 2]` `docs/getting-started.md:1`
    - What happened: no replay exists for install, `start`, sign-in, `uv sync` and `stop`.
    - Expected: one recorded run of each.
    - Fix: record replay gaps 3 to 7 of section 7.

## 11. Out of scope

| Wanted | Where the limit is stated | Minute | In time? |
|---|---|---:|---|
| Run on Fedora x86_64 | `README.md:49`: "Designed for, not known: no MicroVM ran on Linux" | 2 | In time |
| Gitea token as a secret | `docs/sandbox/how-to-work-on-a-project.md:158`: "A `sendTo` host that is a local HTTPS endpoint, for example a forge on your local network, is not possible". For plain HTTP: `examples/python-client/README.md:30`: "A server on the local network cannot receive a `secrets` value" | 32 | Late: finding 1 |
| A tested rule for one machine of the home network | `docs/security-model.md:176`: "The behavior of wildcard and private address rules is not known." | 7 (unclear), 34 (clear) | Late: findings 3 and 4 |

Opinion: the scope is right for a hobby project. A forge on the home network is a common case for this public, so a stated workaround is worth a full example.

## 12. What works well

- The Compatibility table is near the top. It answers "does it run on my machine?" in two minutes, with no marketing.
- The text separates what was verified from what was not. This gives me trust, even if the words "not known" are difficult.
- The two diagrams of the architecture page, and its "Why..." headings.
- The python-client example treats a Gitea server on the local network and is honest about the readable token.
- `plan` marks `# opens the local network` on the exact rule, and never shows the token.
- `check` explains the old list form with the correct new form.
- The glossary: short definitions, with "Not to confuse with".

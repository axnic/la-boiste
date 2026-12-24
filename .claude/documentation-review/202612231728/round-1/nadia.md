# Persona report: Nadia (daily operations), run 202612231728, round 1

## 0. Context check

1. **Notes about la boiste in my context before I read the clean copy: yes.** The project instructions file began with the heading `# Tech Documentation Analysis` (a map of where each fact lives). Memory notes were also loaded (first line: `- [Assisted-by trailer](feedback-assisted-by-trailer.md) — commits use "Assisted-by:", never "Co-Authored-By:"`). I did not use them. I found each fact below by reading or searching in `<WS>/repo`, and I count the time of each search.
2. **Files read outside `<WS>`: no.** I only listed the report folder (it held `assist/` and `meta.md`) to find where to write. I did not open those files. Inside `<WS>`, I read Go code for one claim only (section 10, note A).

Environment artefact: `lb plan` compares the file with the **real** state directory of this Host, which already holds a frozen copy of an environment named `quickstart` (with `GH_TOKEN` from `/tmp/lbverify-secret/github-token`, `git_sign = file "/tmp/lbsign/id.pub"`, `github.com:22`, `chat.shazow.net:22`). So my `plan` output shows removals that Nadia would not see. Future rounds should use a unique environment name.

## 1. Verdict

"I got JupyterLab and my dataset volume into the file in about 25 minutes, but I guessed how to install JupyterLab. Then the keychain prompt that I get at every start is in no page at all, the SSH push problem sent me through four pages that contradict each other, and the update section does not give me an order. I ran out of time between my two meetings."

## 2. Scores

**Doc score: 6/10**

| Sub-score | /10 | Why |
|---|---|---|
| Goal | 6 | Stage A passed `check` and `plan` at about minute 25. But I stayed blocked for more than 3 minutes on incident 1 (not documented), and the whole scenario took about 53 min, against a budget of 45. |
| Ease | 6 | Troubleshooting has a good "In short" index, and `commands.md` has a good "I want to…" table. But three of the seven incidents have no entry, and the facts on disk usage and update are split over 3 to 4 pages. |
| Clarity | 7 | Most of the text is precise. I found contradictions on SSH push (sign-commits page), "updated in-place" against "creates a new sandbox", remote forward "Unknown" against "Does not work", and python "verified" against "not verified". |
| Time | 5 | About 52.8 min against a budget of 45, with 11 returns. |

**Product confidence: 5/10**. "Do I use it for my notebooks this week?" Probably yes, with the password prompt and on 0.8.5. These steps limit the score:

- The keychain prompt at each start is not explained. I do not know if it is safe to type my password or to click "Always Allow".
- A closed build with `python` in `tools` is "not verified" (`docs/verification.md`, `docs/boiste-library.md`). JupyterLab in the image is not tested at all.
- The CDN names of Hugging Face are not known. Each new domain recreates the sandbox, so finding them by trial costs one `start` each time.
- Other msb 0.8.x versions: "Targeted, not tested".
- No replay exists for any stage B step (the `replays/` folder is empty).

## 3. Reading log

| # | Page | Words of page | Words read | Mode | Min |
|---|---|---:|---:|---|---:|
| A1 | README.md | 1 600 | 550 | skim (headings, In short, Quick start file, Documentation) | 0.85 |
| A2 | docs/README.md | 754 | 754 | skim | 1.7 |
| A3 | examples/README.md | 736 | 400 | skim (table) | 1.1 |
| A4 | examples/daily-driver/Boistefile.cue | 255 | 255 | careful | 1.6 |
| A5 | docs/sandbox/reference.md | 3 496 | 1 003 careful + 162 skim | careful on In short, #image, python paragraph (L129), #volume-kinds, #volume-lifetime; skim #what-survives; 1 search "python" | 5.4 |
| A6 | all docs, search "jupyter" | – | – | search: 0 hits | 0.3 |
| A7 | docs/sandbox/how-to-allow-a-domain.md | 1 153 | 709 | careful (top, Find the exact names, Declare the domain) | 3.6 |
| A8 | docs/cli/commands.md | 9 578 | 381 | careful (In short, "I want to…" table, `ssh` paragraph on `-L`) | 2.15 |
| A9 | actions: Google "mise jupyterlab" (2), write file (4), `check` (0.5), read `plan` (1.5) | | | action | 8.0 |
| I1 | docs/cli/troubleshooting.md | 3 929 | 263 | careful In short + 3 searches ("keychain", "password", "managed-secret"): 0 hits | 2.55 |
| I1 | README.md (return) | | | search "keychain": 0 | 0.8 |
| I1 | docs/cli/commands.md (return) | | | search "keychain": 0 | 0.8 |
| I1 | action: Google the item name | | | action | 1.0 |
| I2 | troubleshooting.md (return) | | 120 | search "no answer" + careful on the entry | 1.3 |
| I3 | troubleshooting.md (return) | | 70 | search "Connection closed": 0; scan In short; entry "cannot reach a domain" | 1.4 |
| I3 | how-to-allow-a-domain.md (return) | | 184 | careful "Open a port that is not HTTPS" | 1.3 |
| I3 | docs/sandbox/how-to-work-on-a-project.md | 1 724 | 283 | careful In short | 1.7 |
| I3 | docs/sandbox/how-to-sign-commits.md | 1 222 | 400 | careful "What you need" + "Push the commit" | 2.25 |
| I3 | how-to-work-on-a-project.md (return) | | 478 | careful "Give a token for a private repository and a push" | 2.6 |
| I4 | commands.md (return) | | 580 | careful (plan, first paragraph; Validation of changes, In a terminal, With no terminal) + action `diff` (1) | 4.05 |
| I5 | docs/cli/how-to-change-an-environment.md | 1 168 | 700 | careful | 3.55 |
| I6 | troubleshooting.md (return) | | 87 | search "disk" + entry | 1.2 |
| I6 | commands.md (return) | | 559 | skim #volume, #image | 1.35 |
| I7 | README.md (return) | | 182 | careful #update, #compatibility | 1.3 |
| I7 | how-to-change-an-environment.md (return) | | 100 | careful "Apply a change after an update of the CLI" | 0.95 |

**Totals**

| Item | Minutes |
|---|---:|
| Reading (careful + skim) | 29.3 |
| Searches (10) | 3.0 |
| Page changes | 5.0 |
| Returns (11) | 5.5 |
| Actions | 10.0 |
| **Total** | **≈ 52.8, against a budget of 45** |
| Wait time (not in the budget) | Not measured: there is no replay. The docs give 67 s for a build with `claude` only, and about 1 min to recreate the builder (the build list changed). I expect 3 to 5 min for my rebuild. No doc gives a time for python or jupyterlab. |

- Time to the first concrete result (`check` passes): about minute 23. `plan` read: about minute 25.
- Different pages: 11 (7 before the first result, under `max_pages` = 10).
- Returns: 11.

**Path**

1. README → docs/README → examples/README → daily-driver Boistefile (to find how to add tools) → sandbox/reference (#image, python paragraph, #storage) → search "jupyter" (nothing) → how-to-allow-a-domain → commands (`-L`). File written, `check`, `plan`.
2. I1: troubleshooting (In short, searches) → README (return: "maybe in Requirements or Install") → commands (return: last place in my habits) → Google.
3. I2: troubleshooting (return, to search the new message).
4. I3: troubleshooting (return) → how-to-allow-a-domain (return, from the entry "The sandbox cannot reach a domain") → how-to-work-on-a-project (its In short names SSH push) → how-to-sign-commits (#push-the-commit) → how-to-work-on-a-project (return, to apply the HTTPS fix after I found the contradiction).
5. I4: commands (return, "See what start will change" in the table).
6. I5: how-to-change-an-environment.
7. I6: troubleshooting (return) → commands (return, "Clean the volumes and the images").
8. I7: README (return, #update) → how-to-change (return, the link of #update).

Why I came back to pages: my habit is "troubleshooting, then README, then commands" for each incident. The facts of incidents 3, 6 and 7 are scattered over several pages. The link of README#update sends me to a section of a page that I had already read.

**Hidden critical information and information found too late**

- **The builder disk can be removed** (`msb remove --force lb-builder`, docs/sandbox/reference.md#builder, row "Stop or removal"). The troubleshooting entry "full disk" says that the builder disk "grows and does not shrink", but it does not give this command. I read it only because I had opened the reference for stage A. A real Nadia in incident 6 does not see it.
- **The backup command** (`tar` over the `ssh_config`, docs/cli/commands.md#code-in-and-out-with-no-forge). how-to-change step 4 says "Copy the data" with no link. In incident 5, I did not find how to copy notebooks out.
- **SSH needs a declared key registered on the forge.** This is in network-reference.md ("Git over SSH: the authentication and the push work with the declared key") and in sign-commits. how-to-allow-a-domain, which the troubleshooting entry sends me to, does not say it. With only the "Open a port that is not HTTPS" section, I add `github.com:22` and get the next error.
- **`python` with a closed build list is not verified.** This is in boiste-library.md#build-hosts-mise and verification.md. My path (reference.md line 129) says "verified".

## 4. Assistant moments

| Minute | Page | Reason | Exact request |
|---|---|---|---|
| ≈ 29 | docs/cli/troubleshooting.md | The keychain prompt is not in any page (0 hits for "keychain", "password", "managed-secret" in troubleshooting, README and commands). I was blocked for more than 3 min, and I was already at 2/3 of my budget. | `My la boiste sandbox (repository in the current folder) has problems: `la-boiste status` shows registry, ssh-agent and mcp with "no answer", and macOS asks for my keychain password at each start. Also, add JupyterLab on port 8888 (I want to open it in the browser of my Mac) and a volume for a dataset of 20 GB to my Boistefile (it is examples/quickstart/Boistefile.cue). Tell me how to apply the change without losing my data.` |

Risks for an assistant (seen in my test):

- Keychain: nothing in the docs, so an assistant guesses (for example "click Always Allow"), with no source.
- JupyterLab: no example. An assistant can write `jupyterlab: "latest"` in `tools`, and `check` accepts it: `✓ Image sandbox: managed (claude), tools: jupyterlab, python, uv`. The error comes only at the build.
- Data loss: `plan` prints `# sandbox will be updated in-place`. An assistant that reads this can say "no data loss", but the sandbox is recreated.
- "no answer": the docs are correct. But with the quickstart file, `status` lists no service at all (section 10, note A). An assistant that sees `registry` and `mcp` in the request can add a container engine or MCP servers to "fix" them.

## 5. Stage A: **success (with guesses)**

Files: `<WS>/work/nadia/Boistefile.cue` (main), plus two test files, `colleague/Boistefile.cue` (incident 4) and `bogus/Boistefile.cue` (a test of the tool names).

What I added to the quickstart file:

```cue
volumes: data: {kind: "dir"} // datasets (about 20 GB), survives a rebuild
sandbox: {
	mounts: "/home/agent/data": volumes.data
	image: from: mise: tools: {python: "3.12", uv: "latest", "pipx:jupyterlab": "latest"}
	allowOutbound: list.Concat([boiste.claude.outbounds, [
		"github.com:443", "api.github.com:443",
		"huggingface.co:443", "pypi.org:443", "files.pythonhosted.org:443"]])
	image: build: allowOutbound: list.Concat([boiste.mise.base, boiste.mise.tools, boiste.mise.npm,
		["pypi.org:443", "files.pythonhosted.org:443"]])
}
```

JupyterLab in the browser of the Mac: this is not a field of the file. It is `la-boiste ssh quickstart -L 8888:localhost:8888` (commands.md#ssh, found from the "I want to…" table).

`check`: `Result: 8 passed, 1 skipped. quickstart is ready: la-boiste start`. It shows `✓ Volumes 3 declared, 3 mounted`, `✓ Network 8 rules, none opens the local network` and `✓ Image sandbox: managed (claude), tools: pipx:jupyterlab, python, uv`.

`plan`: `+ volume "data"`, `+ tools = {pipx:jupyterlab, python, uv}`, `~ hash ... # start rebuilds it`, `+ "/home/agent/data" = volume.data # writable`, `+ huggingface.co:443, pypi.org:443, files.pythonhosted.org:443` and the new build hosts. Last line: `Plan: 1 to add, 1 to change, 0 to remove, 1 to build.` The block header is `# sandbox will be updated in-place` (see finding 4). There are also removals that come from the Host state (section 0).

What I guessed:

1. **How to install JupyterLab**: the `pipx:` backend of mise. It comes from Google, not from the docs. A search for "jupyter" in the docs gives 0 hits, and there is no example of a PyPI tool in `tools`.
2. **The build hosts for JupyterLab** (`pypi.org`, `files.pythonhosted.org` in `build.allowOutbound`). The docs say only "A tool from a different source needs its own hosts".
3. **`dir` or `disk` for 20 GB**: the table gives the facts ("Size of the folder" against "Fixed capacity") but no advice for a large dataset. I chose `dir`, so there is no fixed size to choose.
4. **The Hugging Face CDN names**: the docs say to find them from the errors and that wildcards are "not known". This is honest, but each name that I add costs one `start` that recreates the sandbox.
5. Default memory (2G) for pandas: not in my scenario, and I did not look for it. The troubleshooting page has an entry for "out of memory".

## 6. Stage B: the commands in their order

The `replays/` folder is empty, so every step is a replay gap (section 7).

| # | Command | From the docs | Replay |
|---|---|---|---|
| 1 | `la-boiste check` then `la-boiste plan` | how-to-change steps 2 and 3 | none needed (ran here) |
| 2 | (I5) Move notebooks that are outside `~/work` into `~/work` (`la-boiste ssh`, then `mv`). For a copy on the Host: `ssh -F ~/.local/state/la-boiste/quickstart/ssh_config quickstart 'tar -c -C ~/work .' \| tar -x -C <empty folder>` | how-to-change "Before you start" / step 4. I found the tar form only by chance (commands.md#code-in-and-out-with-no-forge). | gap |
| 3 | `la-boiste start`, read the blocks, answer `y` to `Validate N change(s) and N build(s)? [y/N]` | how-to-change step 5, commands.md#in-a-terminal. The docs say that the builder is recreated when `build.allowOutbound` changes (about 1 min). | gap |
| 4 | `la-boiste status` | how-to-change step 6: "no stale item" | gap |
| 5 | `la-boiste ssh quickstart -L 8888:localhost:8888`, then in the sandbox `jupyter lab --no-browser --port 8888`, then open `http://localhost:8888` on the Mac | commands.md#ssh. `-L` is verified with `http.server` (verification.md). | gap |
| 6 | (I1) Keychain prompt at each `start` | nothing in the docs | gap |
| 7 | (I2) `la-boiste logs`, then `la-boiste stop`, then `la-boiste start` | troubleshooting "`status` shows … a failed service": "the Daemon runs but did not answer in 2 seconds … run `la-boiste logs`, then `la-boiste stop` and `la-boiste start`" | gap |
| 8 | (I3) Switch to HTTPS: `git remote set-url origin https://github.com/<me>/<repo>.git`; on the Host, `pbpaste > ~/.config/la-boiste/github-token`; add `secrets: GH_TOKEN: {from: file: ..., sendTo: ["github.com"]}`; `check`, `plan`, `start`; set the credential helper in the sandbox | how-to-work-on-a-project#give-a-token-for-a-private-repository-and-a-push | gap |
| 9 | (I4) `diff Boistefile.cue colleague/Boistefile.cue`; copy only the new domain line into my own file; `la-boiste plan` (it shows `+ "<domain>:443"`); `la-boiste start`, answer `y` | commands.md#plan, #validation-of-changes. I tested `lb -c colleague/Boistefile.cue plan`: it shows `+ "kaggle.com:443"` as expected. | gap for `start` |
| 10 | (I6) `la-boiste volume ls`, `la-boiste image ls`, `la-boiste image prune`, `la-boiste volume prune` (it asks before it removes data), `msb remove --force lb-builder` (from the reference only) | troubleshooting "full disk", commands.md#volume, #image, reference.md#builder | gap |
| 11 | (I7) `la-boiste stop` (my guess: no doc says it), install the new CLI as in README#install step 3, keep msb 0.8.5 (my choice: "Other msb 0.8.x: Targeted, not tested"), `la-boiste check`, `la-boiste plan`, `la-boiste rebuild` | README#update, how-to-change#apply-a-change-after-an-update-of-the-cli | gap |

## 7. Replay gaps

| Command | Situation | What I need to see |
|---|---|---|
| `la-boiste start` after stage A | Quickstart file plus `tools: {python, uv, "pipx:jupyterlab"}` and a closed build list with PyPI | The validation prompt, the builder recreated, the build time, and whether `pipx:jupyterlab` installs in a closed build. Status: python with a closed list is "not verified" (verification.md, boiste-library.md); jupyterlab is not tested. |
| `la-boiste start` on macOS | The keychain prompt for `la-boiste` / `dev.microsandbox.managed-secret` at each start | The prompt, which answer stops it ("Always Allow"?), and whether it is still current. Status: not in verification.md. |
| `la-boiste status` / `logs` / `stop` / `start` | Services with `no answer` | The real `status` output, the log line, and that `stop` then `start` clears it. Status: not in verification.md. |
| `git push` over SSH in the quickstart | No `github.com:22` rule, no `git.sign` | The exact error text. The docs show "Connection closed" only for strict on **with** a `:22` rule. |
| `la-boiste start` with a colleague's domain | A network change only | The prompt (`Validate 1 change(s)`), the `Sandbox Removed` line with its reason, and the files outside volumes gone. |
| `volume ls`, `image ls`, `image prune`, `volume prune`, `msb remove --force lb-builder` | Full disk | The sizes and the reclaimed space, and whether removing the builder frees its 16 GiB. |
| CLI update with an environment that runs | New release | What `status` shows before `stop` (`unreadable answer`?), and whether `rebuild` works directly. Status: no row in verification.md. |
| msb update to a newer 0.8.x | Same environment | Whether it works. Status: "Verified for 0.8.5 only" (verification.md). |
| `la-boiste ssh quickstart -L 8888:localhost:8888` with JupyterLab | Notebook in the browser of the Mac | The page opens, and the WebSocket kernel works over `-L`. Status: `-L` verified with `http.server` only. |

## 8. Answers to the questions of my persona file

**1. Each incident**

| # | Incident | Solved | Min | Pages opened | The fix | Cause explained? |
|---|---|---|---:|---|---|---|
| 1 | Keychain prompt at each `start` | **No** | 5.2 (then Google, then the assistant) | troubleshooting, README, commands | none in the docs | No. 0 hits for "keychain", "password", "managed-secret" or "dev.microsandbox" in all of `docs/` and the README. |
| 2 | `status`: services `no answer` | Yes | 1.3 | troubleshooting | `la-boiste logs`, then `la-boiste stop` and `la-boiste start` | Yes: "the Daemon runs but did not answer in 2 seconds. It is stuck, or it is a Daemon of an older version". Short and useful. |
| 3 | `git push` over SSH: `Connection closed` | Partial | 9.25 | troubleshooting, how-to-allow-a-domain, how-to-work-on-a-project, how-to-sign-commits | Change the remote to HTTPS and add a token (`secrets`, `sendTo: ["github.com"]`) | Partly. No entry has this message. I put together the cause from 3 pages: no `:22` rule, and SSH needs a declared key registered on the forge, which the sign-commits page tells me not to do. |
| 4 | Colleague's Boistefile adds a domain | Yes | 4.05 | commands | `diff`, copy only the new line, `plan` (it shows `+ "<domain>:443"`), `start` and answer `y`. The ID validates exactly what the diff showed. | Yes. In a terminal the approval is one `y` for all the pending changes. So "approve only that" means that I keep only that change in my file. No page says this as a workflow. |
| 5 | Apply stage A without data loss | Yes | 3.55 | how-to-change | Put the notebooks in `~/work` (a declared volume). The new `data` volume is empty anyway. Then `start` and answer `y`. | Yes: "Only the declared volumes keep their files". But `plan` says `# sandbox will be updated in-place` (finding 4), and step 4 gives no copy command. |
| 6 | Disk almost full | Partial | 2.55 | troubleshooting, commands | `volume ls` / `image ls`, `image prune`, `volume prune` (only the `undeclared`/`orphan` volumes) | Partly: "about 12 GB", builder disk 16 GiB "does not shrink". It does not say how to get that space back (the command is only in reference.md#builder), and it does not say what msb snapshots and pulled base images are or whether I can remove them. |
| 7 | New la boiste release and new msb 0.8.x | Partial | 2.25 | README, how-to-change | My guess: `stop`, new CLI, keep msb 0.8.5, `check`, `plan`, `rebuild` | No order, no "stop first", and no msb procedure. "Stay in the versions of Compatibility" is unclear for a 0.8.x that is "Targeted, not tested". |

**2. Which incident makes her stop?** Incident 1, the keychain prompt. It comes back at **each** `start`. It asks for her **macOS password**, which is a security question. No page names it, so she does not know if typing the password, or clicking "Always Allow", is safe. The docs speak a lot about secrets that stay on the Host, so a silent password prompt from an unknown item `dev.microsandbox.managed-secret` breaks her trust. Incident 3 comes second: the page about SSH says "it works" and "do not do it" for the same key.

## 9. Journal

- **0–2.** The README is familiar. I go to "Documentation", then docs/README. No how-to for "add a tool".
- **2–5.** In examples/README, the row "daily-driver: Tools, packages" looks right. The file shows `image: from: mise:` and the comment "with dotfiles, tools and aliases are an error". So a field `tools` exists. Reassuring.
- **5–10.** In sandbox/reference, the #image row "`tools` versions" and the python paragraph (L129) give `tools: {python: "3.12", uv: "latest"}` and the PyPI hosts. Very useful. The volume tables are clear: a named volume survives a rebuild.
- **10–12.** "jupyter": 0 hits. I google "mise jupyterlab" and get `pipx:jupyterlab`. This is a guess.
- **12–16.** how-to-allow-a-domain is clear about the subdomains and the method. I add `huggingface.co:443`, knowing that I will find the CDN names from the errors.
- **16–18.** In commands, the "I want to… Open a server of the sandbox in the browser" row leads to `-L`. Good.
- **18–25.** I write the file. `check` is green. `plan` shows my changes, but the header `# sandbox will be updated in-place` makes me think that nothing is lost. I worry: does "in-place" mean that my files stay?
- **25–30.** Keychain: nothing anywhere. I google it, then give up and ask the assistant. Frustrated.
- **30–31.** "no answer": found at once, with the cause and the action. Relief.
- **31–40.** "Connection closed": not in troubleshooting. I go through the network entry, then the SSH port section ("strict mode off": what is the cost to me?), then the project page, then the sign-commits page, which says SSH push works with a key that I must not register. I switch to HTTPS plus a token. This is a long detour.
- **40–44.** Colleague's file: plan plus validation are well explained. I keep only the new line.
- **44–48.** Applying stage A: how-to-change is good. My budget is used here.
- **48–51.** Disk: the prune commands are good, but nothing on the builder disk or on the total size of `~/.microsandbox`.
- **51–53.** Update: I find the CLI steps but no order, and no clear rule for the new msb. I decide to stay on 0.8.5.

## 10. Findings

1. `[severity: blocker]` `[type: doc]` **docs/cli/troubleshooting.md** (whole page; also README.md, docs/cli/commands.md). The macOS keychain prompt for `la-boiste` (item `dev.microsandbox.managed-secret`) at each `start` is in no page. A search for "keychain", "password", "managed-secret" or "dev.microsandbox" in `docs/` and in the README gives 0 hits. The page says "Find your symptom in the list below." **Expected:** an entry with the cause (what msb stores in the keychain and why it asks), whether "Always Allow" is safe, or a sentence that the prompt cannot occur anymore. **Fix:** add the entry "macOS asks for the keychain password at each `start`", with the cause, the safe answer and the version that changed it.

2. `[severity: important]` `[type: doc]` **docs/cli/troubleshooting.md** (no entry). The message `Connection closed` of a `git push` over SSH is not in troubleshooting, the README or commands. It is only in docs/sandbox/network-reference.md L112 and L129, and only for strict on **with** a `:22` rule. My file, the quickstart file, has no `:22` rule. **Expected:** an entry "`git push` over SSH fails". **Fix:** add the entry. Cause: the quickstart allows GitHub on 443 only, and SSH needs a `:22` rule (strict off) plus a `git.sign` key registered on the forge. Action: use HTTPS with a token (link to how-to-work-on-a-project#give-a-token-for-a-private-repository-and-a-push).

3. `[severity: important]` `[type: doc]` (or `maintainer-decision`) **docs/sandbox/how-to-sign-commits.md L10 against L58.** L10: "Do not register it as an access key (an authentication key) on a forge or a server." L58: "A push over SSH also works (verified 2026-12-23, msb 0.8.5). The declared key authenticates through the SSH agent filter, on a server where the key is registered." The only key that a file can declare is `git.sign` (glossary L123, daemon/reference L64). So an SSH push needs exactly what L10 forbids. **Expected:** one clear rule. **Fix:** in "Push the commit", say that a push over SSH needs the `git.sign` key registered as an access key, which L10 advises against, so HTTPS with a token is the recommended path.

4. `[severity: important]` `[type: product]` **`plan` output; docs/cli/commands.md L188.** For my stage A change, `plan` prints `# sandbox will be updated in-place` above `~ hash = "e0cf3ede5b5f" -> "0e7533c22fa9"   # start rebuilds it`. But docs/cli/how-to-change-an-environment.md says that `start` "Rebuilds the stale images and creates a new sandbox", and the files outside volumes are lost. For a reader who worries about data loss, "in-place" (the Terraform word for "not destroyed") gives the opposite message. **Expected:** the plan says that the sandbox is recreated and that the files outside the declared volumes are lost. **Fix:** print `# sandbox will be recreated (files outside volumes are lost)` when the image hash, the network, the mounts, the resources or the env change, and update the list of block comments in commands.md L188.

5. `[severity: important]` `[type: doc]` **README.md L195–200 (#update).** "Install the new release as in [Install](#install), then follow [Apply a change after an update of the CLI]…" and "**msb.** Stay in the versions of [Compatibility](#compatibility). `msb update` can go out of them." These lines give no order (CLI or msb first), no "stop the environments first" (troubleshooting L199 shows that an old Daemon gives `unreadable answer`), and no command to install a given msb version. "Stay in the versions" is unclear: Compatibility says "Other msb 0.8.x | Targeted, not tested". **Expected:** a numbered procedure. **Fix:** write 5 steps: `la-boiste list` and `stop` each environment; install the CLI; keep msb 0.8.5 or install a given 0.8.x with `--version`, at your own risk; `check`, `plan`; `rebuild`.

6. `[severity: important]` `[type: doc]` **docs/cli/troubleshooting.md L118** (full disk). "Action: free disk space on the Host. La boiste needs about 12 GB. `la-boiste image prune` and `la-boiste volume prune` remove the images and the volumes that no environment uses." This text gives no way to get back the space of the builder disk, although L117 says that it "grows and does not shrink". The command (`msb remove --force lb-builder`) is only in docs/sandbox/reference.md#builder. Snapshots and pulled base images ("A full cleanup of the Host also needs msb", docs/cli/host-integration.md L56) have no command. **Expected:** one list of what takes space, with the safe command for each item. **Fix:** in this entry, list volumes (`volume ls`), images (`image prune`), the builder (`msb remove --force lb-builder`, next build about 1 min longer) and the other msb data (`du -sh ~/.microsandbox`), and say what is safe to remove.

7. `[severity: minor]` `[type: doc]` **docs/sandbox/reference.md #image; docs/agent-guide.md L54.** There is no example of a Python application (JupyterLab) as a tool. Only `python` and `uv` are shown. A search for "jupyter" in all the docs gives 0 hits. Also, `check` accepts any tool name (`✓ Image sandbox: managed (claude), tools: jupyterlab, python, uv`), and the error comes only at the build. **Expected:** one line on how to add a PyPI tool to the image, and its build hosts. **Fix:** add a row "A tool from PyPI: `"pipx:<name>": "<version>"` with `pypi.org:443` and `files.pythonhosted.org:443` in `build.allowOutbound` (not verified)", and say that `check` does not verify tool names.

8. `[severity: minor]` `[type: doc]` **docs/cli/how-to-change-an-environment.md L31.** "4. Optional. Copy the data of your volumes that you cannot get back. La boiste has no snapshot command." There is no command and no link. The `tar` commands are in docs/cli/commands.md#code-in-and-out-with-no-forge. Also, the risk is for files **outside** the volumes, not inside them. **Fix:** "Move the files that you need into a declared volume, or copy them to the Host with `tar` (see [Code in and out with no forge](commands.md#code-in-and-out-with-no-forge))."

9. `[severity: minor]` `[type: doc]` **docs/sandbox/network-reference.md L169 against L250.** L169: "| Remote forwarding, from the sandbox to the Host | Unknown |". L250: "Does not work: the msb SSH server answers "remote port forwarding failed" (verified 2026-12-23, msb 0.8.5)." **Fix:** change L169 to "Does not work (see [Unknown](#unknown))".

10. `[severity: minor]` `[type: doc]` **docs/verification.md L67 against docs/sandbox/reference.md L129.** L67 says "`python` is not verified" (closed build with `mise.tools`). reference.md L129 says "Python tools (verified 2026-12-23, msb 0.8.5, managed image with `tools: {python: "3.12", uv: "latest"}` …)". A reader sees "verified" and "not verified" for the same tool. **Fix:** say in both places what is verified (the runtime with python in the image) and what is not (the build with a closed list `mise.base` + `mise.tools`).

11. `[severity: minor]` `[type: doc]` **examples/quickstart/Boistefile.cue L20.** "// Claude Code in the managed image. Its sign-in and history survive a rebuild." But docs/verification.md (sign-in row) lists, under "To verify": "That the sign-in stays after `exit` and a new `la-boiste ssh` (volume `claude`)". The README Status also says this is "Not verified". **Fix:** say in the comment "(not verified)", or verify it.

12. `[severity: minor]` `[type: product]` **`check` with a second file of the same name.** `lb -c colleague/Boistefile.cue check` prints `quickstart is ready: la-boiste start`, but docs/cli/commands.md says that "`start` and `rebuild` refuse a second file with the same `name` as an environment that another file owns." **Fix:** `check` warns when the name belongs to another file (it can read `config_file`).

13. `[severity: minor]` `[type: doc]` **No how-to for a Boistefile that another person sends** (incident 4). The facts exist (README L213 "each person approves their own copy", examples/README "Read a file that you did not write before you start it.", commands.md#validation-of-changes), but no page puts them together. **Fix:** add 5 lines to how-to-change: `diff` the two files, keep only the changes that you accept, `plan`, read each new rule, secret and command, then `start`. The approval covers only what `plan` showed.

14. `[severity: minor]` `[type: replay-gap]` All the stage B steps (section 7). The most urgent replays are the keychain prompt and the `start` with python and jupyterlab in a closed build.

**Note A: the one claim that I checked in the code.** Claim (docs/cli/commands.md L483): "A service is listed only when the configuration needs it." `internal/environment/daemon.go` `serviceNames` adds `registry` only if `needsRegistry`, `ssh-agent` only if `git.sign` is set, and `mcp` only if `mcp.Needed`. When the Daemon does not answer, `status.go` `health` lists these names with `no-answer`. **The claim is true.** So with Nadia's quickstart file, symptom 2 (`registry`, `ssh-agent` and `mcp` with "no answer") cannot show: the observation came from a fuller file (the frozen state on this Host has `git_sign`). This is not a doc defect.

## 11. What works well (do not break it)

- **The "In short" index of troubleshooting**, grouped by phase. The "no answer" entry gives the symptom text, the cause and the action in 3 lines. That is the ideal format.
- **The "I want to…" table at the top of commands.md.** It gave me `-L` and the volume and image cleanup with no reading of the 9 500 words.
- **docs/cli/how-to-change-an-environment.md**: the table "What you changed → what `start` does", and "Only the declared volumes keep their files". This is exactly what a user who fears data loss needs.
- **docs/sandbox/reference.md L129 (Python tools)** and the PyPI row of how-to-allow-a-domain. These are concrete hosts, with what failed and what worked.
- **The validation design** (one ID for each change, the same blocks as `plan`, no `--yes`). It answers "approve exactly what I saw".
- **The `volume rm`/`volume prune` confirmations** and the "Total reclaimed space" lines. They are reassuring for data.
- **The honest statements of limits** ("wildcard … not known", "Targeted, not tested").

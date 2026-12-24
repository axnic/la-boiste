# Answer

Configuration: `$TMPDIR/lb-documentation-review/202612231728/round-2/assist/lea/Boistefile.cue`

The agent can reach `api.client-example.com`, `github.com` (HTTPS, for clone and push) and `registry.npmjs.org` (for `npm install`), plus the agent APIs of Claude Code and Codex. It sees only a placeholder for the client key and the GitHub token, and msb puts the real value in the HTTP headers sent to `api.client-example.com` and `github.com` only. It cannot reach any other host, port 22, the Host, or the network, and a placeholder sent to an undeclared host is refused with a connection reset. The limits: the allowed hosts accept data for any account, so an agent that follows hostile instructions can send data to them; the agent can use the client key for any request at `api.client-example.com`; and if that API echoes a request header back, the real key reaches the sandbox.

Setup steps before `la-boiste start`:
1. Create `~/.config/la-boiste/github-token` (fine-grained token, one repository, Contents read and write) and `~/.config/la-boiste/client-api-key`, mode 600. Do not commit them.
2. Replace the `git` name and email with your identity.
3. Run `la-boiste check`, then `la-boiste plan`, then `la-boiste start`.
4. In the sandbox, set the credential helper for `github.com` (see `docs/sandbox/how-to-work-on-a-project.md`, step 4). Run it again after each rebuild.

Notes for the reader:
- The `tools` pin is `node: "22.12.0"`. I did not check that this version exists: replace it with the Node version you use.
- Sign-in mode is used for Claude Code and Codex (their own helper hosts). API-key mode for those harnesses is not verified, and I did not check whether the agents should call `api.client-example.com` directly as their model backend. If they should, the harness hosts may be removed, but the harness then needs its own configuration, which the docs do not cover.
- The SSH push and the `gh` CLI are not in this file: each would need `github.com:22` (strict mode off) or `api.github.com:443`.
- `check` passed with dummy token files in a test copy. `plan` shows the two secrets and their hosts. I did not start a sandbox (no VM), so the placeholder substitution and the reset behaviour are not verified here.

--- LOG ---

Files read:
- `docs/configuration.md`
- `docs/sandbox/network.md` (only the first 2 KB preview; the output was cut)
- `docs/sandbox/how-to-sign-commits.md`
- `docs/sandbox/secrets.md`
- `docs/sandbox/how-to-work-on-a-project.md`
- `docs/sandbox/network-reference.md` (lines 1-10, strict mode section, line 142, line 229)
- `internal/config/boiste/mise.cue`, `claude.cue`, `codex.cue`, `github.cue`, `boiste.cue` (header)
- `internal/config/schema.cue` (the `#Mise` block, lines 270-340)
- `examples/quickstart/Boistefile.cue`, `examples/daily-driver/Boistefile.cue`
- `bin/lb --help`, `lb check` and `lb plan` (run in a test copy)

Hesitations, guesses and corrections:
- Output path: the requested path is under `.claude/documentation-review/`, outside the folder I am allowed to write in. I wrote the answer to `assist/lea/lea.md` instead. The coordinator must copy it.
- `node: "22.12.0"`: a guessed exact version. The docs say a prefix like "22" does not pin, so I used an exact one, but I did not verify that it exists.
- Harness hosts kept: I guessed that the agents need their own sign-in hosts, not the client API, as their backend. The user's request does not say which.
- Sign-in mode vs API-key mode for Claude Code and Codex: I chose sign-in because API-key mode is "not verified" in `secrets.md`.
- Sign-in tokens of the harnesses are readable in the sandbox (`secrets.md`, sign-in section). This is outside the client key requirement, but the user should know it.
- Git identity: placeholder `Your Name` / `you@example.com`, because the user did not give one.
- Test: `check` and `plan` ran on a copy with dummy files, because `~/.config/la-boiste/*` do not exist here and I must not write outside my folder.
- Doc discrepancy found: `secrets.md` says la boiste sets "block and log" as the violation action (the msb default), while the product decision in the coordinator's round-2 answers is to set `block` explicitly. I did not change anything; the doc will need the update once the product change lands.
- Doc gap: the GitHub fine-grained token path is "not verified" in `how-to-work-on-a-project.md`. I used it anyway, as the user asked for a private repository. The user should test it.
- Read gap: I read only the first 2 KB of `network.md`, so I did not read its rules on the allow list in full.

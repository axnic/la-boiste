I wrote a narrow `Boistefile.cue` for one client project, with Claude Code and Codex, Node and npm, the client's private GitHub repository, and the client API key. It is in `assist/lea/Boistefile.cue`, with a short `README.md` next to it. I did not run `la-boiste check` or `plan`, so the CUE is not validated, and nothing has run in a MicroVM.

The agent reaches only nine hosts, all on port 443: `api.anthropic.com`, `claude.ai`, `platform.claude.com`, `api.openai.com`, `auth.openai.com`, `chatgpt.com`, `github.com`, `api.client-example.com` and `registry.npmjs.org`. The GitHub token and the client API key enter as placeholders, and msb puts the real value only into HTTP headers of requests to `github.com` and `api.client-example.com`, so the agent cannot read them unless those hosts echo headers back. It cannot reach the Host's files beyond the one `work` volume, its SSH keys, the local network, or any port other than 443, but it can read the Claude and Codex sign-in tokens and send them to the AI hosts, and any allowed host accepts data for any account, so code can leave through `github.com`.

Before you start: create a fine-grained GitHub token limited to the client repository and two files in `~/.config/la-boiste/` (mode 600). Replace the placeholder commit identity. Check the header style of the client API, since the config assumes `Authorization: Bearer` or `x-api-key`.

--- LOG ---

Files read:
- /var/folders/.../round-4/repo/README.md
- /var/folders/.../round-4/repo/internal/config/boiste/README.md, boiste.cue, claude.cue, codex.cue, github.cue, mise.cue
- /var/folders/.../round-4/repo/docs/sandbox/secrets.md, how-to-describe-the-access-of-an-environment.md, how-to-work-on-a-project.md (section "Give a token for a private repository and a push")
- /var/folders/.../round-4/repo/docs/sandbox/network-reference.md (sections Strict mode and SSH, partly)
- /var/folders/.../round-4/repo/docs/sandbox/reference.md (lines 45 and 130, by grep)
- /var/folders/.../round-4/repo/examples/secrets/Boistefile.cue, examples/secrets/README.md, examples/private-network/Boistefile.cue
- /var/folders/.../round-4/repo/internal/config/schema.cue (sections #Mise, #Secrets, by grep)
- /var/folders/.../round-4/bin/lb (wrapper script, not the binary)

Hesitations, guesses and corrections:
- Read "the box of the la boiste repository (current folder)" as the sandbox working on the client repository, not on the la-boiste source tree.
- Assumed the client repository is on github.com, not GitHub Enterprise. If it is GHE, that host replaces `github.com` in both `allowOutbound` and `sendTo`.
- Corrected a draft that used `boiste.github.outbounds`: its `github.com:22` rule turns strict mode off, so I used `github.com:443` only.
- Dropped `api.github.com` because no `gh` is used.
- Kept the full `boiste.claude.outbounds` and `boiste.codex.outbounds` lists. Whether `api.openai.com` is needed for the ChatGPT sign-in of Codex is a guess (not verified).
- Node: relied on the harness bringing Node 24 and npm (docs/sandbox/reference.md), not on a `tools` pin. Not verified in a run.
- The client API header (Bearer or x-api-key) is a guess; the docs do not cover it.
- Did not run `la-boiste check` or `plan`: the wrapper sets XDG_RUNTIME_DIR to round-4/state, and I did not want to write under round-4. The state folder looked empty when I checked it. I did run `bin/lb --help` earlier through the same wrapper, and did not check whether it wrote anything.
- The "narrowest" reach still includes the full Claude and Codex helper lists. Those lists are the helpers' own; I did not narrow them further because I could not verify a smaller set.

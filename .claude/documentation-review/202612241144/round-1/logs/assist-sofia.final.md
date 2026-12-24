The configuration is in `assist/sofia/Boistefile.cue`, and `la-boiste check` passes on a scratch copy with dummy secret files (8 passed, 1 skipped). `plan` lists 10 run-time hosts. I did not run `start`, and the real `~/.config/acme/` secret files are not needed until you run it.

The answer and log are in `$TMPDIR/tmp.YOpCt2aXY8/assist/sofia.md`. The content is below.

---

# Client "acme" in la boiste: Claude Code and Codex, GitHub, PyPI, one API key

## Result

The configuration is in `assist/sofia/Boistefile.cue`. It starts from `examples/python-client`, with two narrowing changes and one addition. `la-boiste check` passes (8 passed, 1 skipped) and `plan` lists 10 run-time hosts, run in a scratch copy with dummy secret files. I did not run `start`.

## What the agent can and cannot reach

The agent can reach, over HTTPS on port 443 only, `github.com` (clone and push, with a token limited to the client repository and sent only to `github.com`), `pypi.org` and `files.pythonhosted.org` (packages), `api.client-example.com` (where the API key is substituted, and nowhere else), and the Claude and OpenAI hosts that Claude Code and Codex need to run and sign in. It cannot read the GitHub token or the API key, since it holds only placeholders; it cannot reach any other host, the local network, or the Host files beyond its three volumes (`work`, `claude`, `codex`); and the sandbox cannot stop a push to `main`, because it does not know branch names. What it can still do is send any data it holds to the hosts it can reach, since GitHub, PyPI and the AI providers accept data for any account, and it can read its own Claude and Codex sign-in tokens, so the `agent/*` rule must be enforced on GitHub with a ruleset and the client should accept that code could leave through those hosts.

## The configuration, and what changed from the example

- `api.github.com:443` is closed (`false`). Git over HTTPS needs only `github.com`. If the agent must open pull requests with the API, reopen it.
- `env: UV_PYTHON_DOWNLOADS: "never"`. Without it, `uv` may download a Python from GitHub at run time, which is a host you did not ask for.
- `strict: true` is kept, so a rule that needs strict mode off fails at `check`.
- Versions are not pinned: `python` 3.13 is a minor version and `uv` is `latest`. Pin both to exact versions if you want a repeatable image. I did not choose them for you.

## Steps for you (on the Host)

1. Create `~/.config/acme/github-token`: a fine-grained token, **Only select repositories** (the client repository), **Contents: read and write**, no other permission. Do not give it Administration.
2. Create `~/.config/acme/api-key` with the client key. The client API must take the key in an HTTP header (`Authorization` or `x-api-key`) and must not echo request headers back. A key in a query string or a body is sent unchanged, so it would leak nothing and would not work.
3. On GitHub, add a **repository ruleset** that targets all branches except `agent/*` (exclude pattern `agent/*`), with restrictions on updates and deletions, and no bypass for the account whose token the agent uses. Use it to protect `main` and every other branch. The sandbox cannot do this; GitHub's ruleset exclude patterns are documented at https://docs.github.com/en/rest/repos/rules (I confirmed the exclude option in the API reference, not in the settings screen, so check the UI).
4. Run `cd <folder> && la-boiste check`, then `la-boiste plan`, then `la-boiste start`, and answer `y`.
5. In the sandbox (`la-boiste ssh`), run the credential helper so that `git` sends the token, as in the docs (`how-to-work-on-a-project.md`, step 4): `git config --global credential.https://github.com.helper '!f() { echo username=<github-user>; echo "password=$GH_TOKEN"; }; f'`. Then clone the repository into `~/work`, and push only with `git push origin HEAD:agent/<topic>`.
6. Sign in: `claude auth login` and `codex login --device-auth` (or the other method in the secrets reference).
7. Do not open the `work` volume with Git, an editor or Finder on the Host. It is a Host folder, and the agent can plant files there that run code on the Host.

## Open points and risks

- **Git push with a placeholder is not verified on a MicroVM.** `secrets.md` says msb substitutes inside `Authorization: Basic`, which is what git sends. `lang/use.cue` says the opposite for credentials in a URL. The fine-grained token has not been tested either. Test a push to an `agent/*` branch first.
- **Sign-in tokens of Claude Code and Codex are readable by the agent.** They are needed for the agent to run, and the hosts accept data for any account. An API key mode would avoid the sign-in file, but it is not verified for Codex or for the Claude API-only host.
- **Narrower options I did not apply** (untested in the docs): closing `claude.ai` and `platform.claude.com` after sign-in, and `chatgpt.com` and `auth.openai.com` if you use only an API key. Test each closure before relying on it.
- **Output of the client API.** If the API returns a header that contains the key, the real value goes to the agent. Check that before you give it the key.

--- LOG ---

Files read:
- `repo/README.md`, `repo/AGENTS.md`, `repo/llms.txt`
- `repo/skills/configure-sandbox/SKILL.md`
- `repo/docs/agent-guide.md`
- `repo/internal/config/boiste/mise/lang/python.cue`, `lang/registries.cue`, `lang/use.cue`
- `repo/internal/config/boiste/mise/agentic/codex.cue`, `agentic/harness.cue`
- `repo/internal/config/boiste/mise/scm/github.cue`, `hosts/hosts.cue`
- `repo/examples/python-client/Boistefile.cue`, `python-client/README.md`, `daily-driver/Boistefile.cue`
- `repo/docs/sandbox/secrets.md` (placeholders, limits, sign-in), `docs/sandbox/network-reference.md` (strict mode), `docs/security-model.md` (known limits, channels), `docs/sandbox/how-to-work-on-a-project.md` (tokens and push), `docs/sandbox/how-to-work-on-an-untrusted-repository.md`
- Command output: `bin/lb --help`, `bin/lb --version`, `lb check` and `lb plan` in a scratch copy

Hesitations, guesses and corrections:
- `bin/lb --help` prints `la-boiste` as the program name; I ran the binary as `./bin/lb`.
- Agent guide says `sandbox.strict` is "never / leave unset", while `network-reference.md` and `security-model.md` recommend `strict: true`; I kept `strict: true`.
- `lang/use.cue` says msb does not replace a placeholder inside a base64 header, while `secrets.md` says `Authorization: Basic` is replaced; I followed `secrets.md` and flagged the git push as untested.
- The python-client example opens `api.github.com`; I closed it for push-only use.
- `UV_PYTHON_DOWNLOADS=never` is a `uv` setting from my own knowledge, not from this repo's docs; I added it and flagged it.
- I assumed the client API takes the key in a header; this is not known, and the answer now says so.
- I assumed Claude Code and Codex need their sign-in hosts; the closures I did not apply are listed as untested.
- I was unsure whether `api.github.com` is needed for git over HTTPS; I closed it, since the docs list only `github.com` for the push path. Reopen it if the agent must use the GitHub API.
- The `check` run needed secret files, so I used dummy files in `assist/sofia/test-check/`; the real Boistefile keeps the `~/.config/acme/` paths.
- GitHub ruleset exclude patterns: confirmed only in the REST API reference through a web search, not in the settings UI.

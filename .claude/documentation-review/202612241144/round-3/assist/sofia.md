# Sandbox for the client repository: Claude Code, Codex, Python/uv, GitHub, one client API

**Files:** `assist/sofia/client/Boistefile.cue` (plus `cue.mod/module.cue`). Nothing in `repo/` was changed.

**Checked:** `lb check` and `lb plan --all` pass on a copy with dummy secret files (`assist/sofia/client-check/`). The real secret files (`~/.config/client/…`) do not exist yet, so `check` fails on them until you create them. I did not run `start`: no VM here.

## What the agent can and cannot reach

The agent can reach, on HTTPS port 443 only, the hosts of Claude Code (`api.anthropic.com`, `claude.ai`, `platform.claude.com`), Codex (`api.openai.com`, `auth.openai.com`, `chatgpt.com`), `github.com`, PyPI (`pypi.org`, `files.pythonhosted.org`) and `api.client-example.com`, and it sees only placeholders for the GitHub token (sent only to `github.com`) and the client key (sent only to `api.client-example.com`). It cannot reach any other host, the local network, your Mac's folders, SSH, the registry proxy, an MCP server or a container engine, and `api.github.com` is closed. The allow list limits hosts, not content: the agent can send any code it reads to any open host (including the Claude and OpenAI APIs in normal use), it can read its own Claude and Codex sign-in tokens, and it can use both credentials freely at their hosts; the Boistefile cannot stop a push to `main` or to a branch other than `agent/*`, so that rule must live in GitHub.

## The configuration

- **Volumes:** `work`, `claude`, `codex`, all `disk`. A `dir` volume is a folder of your Mac, and the sign-in token would sit there.
- **Network:** `strict: true`, so a rule on another port fails `check`. Products open their own hosts (listed above). `"api.github.com:443": false`, because `gh` is not needed. `api.client-example.com:443` is open, which the secret needs.
- **Secrets:** `GH_TOKEN` → `github.com`; `CLIENT_API_KEY` → `api.client-example.com`. Both come from files outside the repo.
- **Other:** `UV_PYTHON_DOWNLOADS=never` (uv uses mise's Python, no extra downloads). No container engine, MCP server, SSH, signing key or `build.allowOutbound`.
- **Choices I made:** the name `client`, `disk` sizes 10G/1G/1G, and Codex left in ChatGPT sign-in mode (see the log).

## What to do outside la boiste

1. **Create the secret files on the Mac** (`chmod 600`):
   ```sh
   mkdir -p ~/.config/client && chmod 700 ~/.config/client
   pbpaste > ~/.config/client/github-token && chmod 600 ~/.config/client/github-token
   pbpaste > ~/.config/client/api-key && chmod 600 ~/.config/client/api-key
   ```
   Replace the placeholder name and e-mail in `#mise: git` first.
2. **GitHub token:** fine-grained, one repository only, Contents read/write, no other permission. The token limits the repository, not the branch.
3. **GitHub ruleset** (the only place that can stop a push to `main`):
   - On `main`: require a pull request, and restrict direct updates.
   - Make the token's owner a user who is **not** on the bypass list. A dedicated agent account is cleaner.
   - To block every branch except `agent/*`, target all branches and exclude `agent/*`. The exact pattern syntax is in GitHub's ruleset UI; I could not verify it here.
   - Test from the sandbox: `git push origin HEAD:main` must fail, and so must a push to a non-agent branch if you chose the broad ruleset.
4. **Client API key:** ask the client for a scoped, revocable key. Ask whether their API echoes request headers. If it does, the real key reaches the sandbox (see the reflection limit in `docs/sandbox/secrets.md#limits`). The curl check there is not known on a MicroVM, so run it against their endpoint first.
5. **Tell the client:** Claude Code and Codex send the code they read to Anthropic and OpenAI as part of their normal work. No network setting prevents that. Get their written agreement before you use this on their repository.

## Run

```sh
cd <folder with Boistefile.cue>
<path>/lb check && <path>/lb plan && <path>/lb start && <path>/lb ssh
```

In the sandbox, set the git credential helper (see `docs/sandbox/how-to-work-on-a-project.md`):
```sh
git config --global credential.https://github.com.helper '!f() { echo username=<your-github-user>; echo "password=$GH_TOKEN"; }; f'
git clone https://github.com/<owner>/<repo> ~/work/<repo>
```
`echo $GH_TOKEN` should print `LB_PH_GH_TOKEN`, not the token. Then work on an `agent/<task>` branch and `git push origin agent/<task>`.

## Not verified

- `start`, `uv sync`, a real `git push` over HTTPS with a fine-grained token, Codex in API-key mode, the GitHub ruleset behaviour for this token, and the header-echo behaviour of the client API.

--- LOG ---

**Files read**

- `repo/docs/sandbox/how-to-allow-a-domain.md`
- `repo/docs/sandbox/how-to-describe-the-access-of-an-environment.md`
- `repo/docs/sandbox/how-to-work-on-a-project.md`
- `repo/docs/sandbox/secrets.md` (lines 84–170, 184–203, plus heading grep)
- `repo/docs/security-model.md` (lines 9–23, 159–211, plus heading grep)
- `repo/docs/sandbox/network-reference.md` (lines 26–58, 87–125, plus heading grep)
- `repo/docs/sandbox/reference.md` (grep only: disk volumes, builder)
- `repo/docs/configuration.md` and `repo/docs/boiste-library.md` (grep only)
- `repo/examples/python-client/Boistefile.cue`, `repo/examples/python-client/README.md`
- `repo/examples/cue.mod/module.cue`
- `repo/internal/config/boiste/mise/agentic/codex.cue`, `agentic/claude.cue`
- `repo/internal/config/boiste/mise/lang/python.cue`, `lang/use.cue`, `lang/registries.cue` (first 120 lines)
- `repo/internal/config/boiste/mise/hosts/hosts.cue`, `scm/github.cue`
- `repo/internal/config/schema.cue` and `mise/image.cue` (grep only)
- Directory listing of `repo/`; `bin/lb --help`
- Not read in full: `repo/docs/sandbox/network.md` (preview only)

**Hesitations, guesses and corrections**

- Python example: I checked `lang.python.uv.#use` against `use.cue` and `python.cue` rather than trusting the README.
- Volume syntax: `work: kind: "disk", size: "10G"` on one line applies `size` to the `volumes` level. `check` failed with 12 errors; fixed with braces.
- Secret paths: `check` fails when `~/.config/client/*` is missing. I did not create files in your home. I tested a copy with dummy files in `assist/sofia/client-check/`.
- Binary name: the file is `bin/lb`, but its help and the docs say `la-boiste`. I used `lb`.
- Codex: I kept ChatGPT sign-in, which opens three hosts and stores a readable token. The docs mark API-key mode as "not known", and you gave no OpenAI key.
- Volume kind: I chose `disk` over `dir` because the docs say a `dir` volume is a Host folder. Agent sessions on `disk` volumes and their speed are not measured.
- `api.github.com`: I closed it on the guess that git needs only `github.com`. The plan confirms it is closed; I did not run a push.
- Branch restriction: la boiste cannot enforce it (docs: out of scope). The GitHub ruleset advice comes from the docs, and the exact behaviour for a fine-grained token is not known there. I flagged it as unverified.
- Header echo: the docs say the reflection check is not known on a MicroVM. I recommend checking the client API but did not run it.
- Sizes: `disk` sizes 1G for the agent state volumes are a guess; Codex history may need more.

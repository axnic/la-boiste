# Claude Code and Codex in a la boiste sandbox for the client repository

The configuration is in `round-2/assist/sofia/Boistefile.cue`. `la-boiste check` passes everything except the two token files, which you have not created yet. `la-boiste plan` shows the changes. I did not run `start`.

## What the agent can and cannot reach

The agent can reach, over HTTPS on port 443 only, `github.com` (to clone and push the client repository, with a token limited to that one repository), `pypi.org` and `files.pythonhosted.org` (PyPI through uv), `api.client-example.com` (with the client API key), and the service hosts that Claude Code and Codex need to run. It cannot read the GitHub token or the client API key: it sees only the placeholders `LB_PH_GH_TOKEN` and `LB_PH_CLIENT_API_KEY`, and msb substitutes the real values only in HTTP headers sent to `github.com` and `api.client-example.com` respectively, and cannot reach any other host or the Host's files outside its own three volumes. What la boiste cannot do is restrict pushes by branch: the token limits the repository, not the branch, so the `agent/*` rule must be enforced on GitHub (see step 3), and the agent's own Claude Code and Codex sign-in tokens, stored in their volumes, are readable by the agent and can be sent to those harnesses' hosts.

## The Boistefile

```cue
package lb

import (
	"la-boiste.dev/boiste/mise"
	"la-boiste.dev/boiste/mise/agentic"
	"la-boiste.dev/boiste/mise/lang"
	"la-boiste.dev/boiste/mise/scm"
)

name: "client-agents"

volumes: {
	work:   {kind: "dir"}
	claude: {kind: "dir"}
	codex:  {kind: "dir"}
}

sandbox: mise.#Sandbox &
	(agentic.claude & {#state: volumes.claude}).#use &
	(agentic.codex & {#state: volumes.codex}).#use &
	scm.github.#use &
	lang.python.uv.#use &
{
	// Commit identity: placeholders, replace before `start`.
	#mise: git: {name: "Your Name", email: "you@example.com"}

	mounts: "/home/agent/work": volumes.work

	// Only the client repository is cloned: git needs github.com only.
	// scm.github.#use also opens api.github.com (gh, gists, issues): closed here.
	// The client API is the only extra host.
	allowOutbound: {
		"api.github.com:443": false
		"api.client-example.com:443": true
	}

	// The sandbox sees LB_PH_<NAME>, never the token or key. msb puts the real
	// value in the HTTP headers of requests to the host in sendTo, and nowhere else.
	secrets: {
		GH_TOKEN: {
			from: file: "~/.config/la-boiste/client-github-token"
			sendTo: {"github.com": true}
		}
		CLIENT_API_KEY: {
			from: file: "~/.config/la-boiste/client-api-key"
			sendTo: {"api.client-example.com": true}
		}
	}

	// uv uses the Python of mise and downloads none: no extra hosts at run time.
	env: UV_PYTHON_DOWNLOADS: "never"
}
```

Resulting allow list (from `plan`): `api.anthropic.com`, `claude.ai`, `platform.claude.com`, `chatgpt.com`, `api.openai.com`, `auth.openai.com`, `github.com`, `pypi.org`, `files.pythonhosted.org`, `api.client-example.com`, all on port 443. Strict mode stays on: no rule uses another port or UDP.

## Steps for you

1. Create the GitHub token for the agent, then save it. Use a dedicated GitHub account for the agent, not your admin account (a token acts as its user, so an admin account would bypass the rule in step 3). Give that account Write on the client repository only. Make a fine-grained token limited to that repository with Contents read and write. Save it with `chmod 600 ~/.config/la-boiste/client-github-token`.
2. Save the client API key with `chmod 600 ~/.config/la-boiste/client-api-key`. Do not paste it in a chat.
3. Enforce `agent/*` on GitHub. Add a repository ruleset that targets all branches except `agent/*`, with restrict creations, updates and deletions. Put only your admin account in its bypass list, never the agent account. This needs a GitHub plan that supports rulesets on private repositories. I did not check these GitHub settings against the current GitHub documentation.
4. Replace `Your Name` and `you@example.com` in the Boistefile.
5. Run `la-boiste check`, then `la-boiste plan`, then `la-boiste start`.
6. In the sandbox, configure git once after each `start` that recreates the sandbox: `git config --global credential.https://github.com.helper '!f() { echo username=<agent-github-user>; echo "password=$GH_TOKEN"; }; f'`. Then clone the repo into `~/work`, and push only branches `agent/<name>`.

## Limits to tell the client

- The agent can use the client API key at `api.client-example.com` for any request it makes there. Narrow the key's rights on the client side.
- If the client API echoes request headers back, the real key returns to the sandbox. Ask the client to confirm it does not.
- GitHub accepts data for any account. An agent with hostile instructions can send repo content to an account it controls.

--- LOG ---

Files read:
- `repo/docs/agent-guide.md` (full)
- `repo/docs/sandbox/secrets.md` (full)
- `repo/docs/sandbox/how-to-work-on-a-project.md` (full)
- `repo/docs/security-model.md` (lines 150–266 only; lines 1–149 were not read)
- `repo/docs/configuration.md` (2 KB preview only; the output was truncated)
- `repo/docs/boiste-library.md` (excerpts: lines 95–120, 150–215, 381–420, 456–480)
- `repo/docs/getting-started.md`, `repo/docs/verification.md`, `repo/docs/architecture.md`, `repo/docs/sandbox/how-to-sign-commits.md`, `repo/docs/security-model.md` lines 1–149, `repo/internal/config/schema.cue`, `repo/examples/full-reference/Boistefile.cue`, `repo/skills/configure-sandbox/SKILL.md`: searched with grep only, not read in full
- `repo/docs/sandbox/how-to-allow-a-domain.md`: not read (the command output was lost)
- `bin/lb --help`, `bin/lb --config Boistefile.cue check`, `bin/lb --config Boistefile.cue plan`: run; no `start`

Hesitations, guesses and corrections:
- Included the Claude and Codex hosts although the request named only the GitHub, PyPI and client hosts: the agents cannot run without them, and the plan shows them.
- Closing `api.github.com:443` with `false`: took it from the docs, then checked that the plan omits it.
- Commit identity: used placeholders rather than guessing a name and email.
- Branch rule: la boiste cannot enforce it (security-model.md, "Push to some branches"), so I wrote a GitHub-side ruleset. I did not verify the GitHub ruleset details or plan availability against current GitHub docs.
- Token file paths: chose `~/.config/la-boiste/...` and did not create the files, since writes are limited to `assist/sofia`. So `check` fails on those two lines; this is expected and not a configuration error.
- Did not open `schema.cue`: validity comes from `check` ("valid against the schema"), not from reading the schema.
- Claude `claude.ai` and `platform.claude.com`: left open. Closing them is possible only in API-key mode, which the docs say is untested.
- The build list in `plan` includes `github.com` and `registry.npmjs.org`: these are build-time hosts, not the agent's runtime reach. Noted, no change.
- The Codex sign-in token (`auth.json`) and the Claude sign-in token sit in the agent volumes. The agent can read them and send them to allowed hosts. This is a gap for the agent's own tokens, not for the client key; the docs confirm it (secrets.md, "Sign-in of an agent CLI").

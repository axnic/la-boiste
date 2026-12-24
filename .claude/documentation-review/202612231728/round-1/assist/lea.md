# Answer

Config: `$TMPDIR/lb-documentation-review/202612231728/round-1/assist/lea/Boistefile.cue`. `la-boiste check` passes (8 passed, 1 skipped: no `auto` host key). `la-boiste plan` shows 4 volumes/sandbox to add and the 3 allowed hosts below. I did not run `start` (no VM here).

```cue
package lb

import (
	"list"
	"la-boiste.dev/boiste"
)

name: "client-ts"

volumes: {
	work:   {kind: "dir"} // clones of the project
	claude: {kind: "dir"} // Claude Code sign-in and history
	codex:  {kind: "dir"} // Codex sign-in and history
}

sandbox: {
	(boiste.claude.#use & {#state: volumes.claude}).out
	(boiste.codex.#use & {#state: volumes.codex}).out

	mounts: "/home/agent/work": volumes.work

	allowOutbound: [
		"api.client-example.com:443",
		"github.com:443",
		"registry.npmjs.org:443",
	]

	secrets: {
		CLIENT_API_KEY: {
			from: file: "~/.config/la-boiste/client-api-key"
			sendTo: ["api.client-example.com"]
		}
		GH_TOKEN: {
			from: file: "~/.config/la-boiste/github-token"
			sendTo: ["github.com"]
		}
	}

	image: {
		from: mise: git: {name: "Your Name", email: "you@example.com"} // replace
		build: allowOutbound: list.Concat([boiste.mise.base, boiste.mise.npm])
	}
}
```

Choices:
- Node and npm come from the harnesses (Node.js 24 and npm are added by the managed image). No `node` tool, no version pin.
- GitHub is HTTPS only (`github.com:443`). `boiste.github.outbounds` is not used: it adds port 22, which turns strict mode off.
- No `api.github.com`: no `gh` CLI. Add it only if the agent needs `gh`.
- The client key is a `sandbox` secret: the agent holds the placeholder `LB_PH_CLIENT_API_KEY`, not the value. msb puts the real key in HTTP headers, and only for `api.client-example.com`.
- No `git.sign` and no `containerEngine`: the SSH agent filter and the registry proxy do not exist, so they are not channels here.
- Each harness has its own volume (a volume must not be shared between harnesses).

Setup on the Host (the Mac), before `la-boiste start`:

```text
mkdir -p ~/.config/la-boiste && chmod 700 ~/.config/la-boiste
pbpaste > ~/.config/la-boiste/client-api-key && chmod 600 ~/.config/la-boiste/client-api-key
pbpaste > ~/.config/la-boiste/github-token && chmod 600 ~/.config/la-boiste/github-token
```

Then in the sandbox, set the credential helper once (after each rebuild, since `~/.gitconfig` is not in a volume):

```text
git config --global credential.https://github.com.helper '!f() { echo username=<your GitHub user>; echo "password=$GH_TOKEN"; }; f'
```

## What the agent can and cannot reach

The agent can reach only three hosts, all on port 443: `api.client-example.com`, `github.com` (HTTPS for clone and push) and `registry.npmjs.org` (npm install). It sees the client key and the GitHub token only as placeholders, and msb sends each real value only in HTTP headers to its own host; it cannot read the values, but it can still send requests with the placeholder to those hosts. Everything else is denied: other domains, the local network, the Host, IPv6, and non-HTTP ports such as SSH.

Open points before you use this:
1. Claude Code and Codex need a model endpoint. I did not know your provider, so I allowed only the client host. If they use Anthropic or OpenAI (or their sign-in), add `boiste.claude.outbounds` and/or `boiste.codex.outbounds`. That widens the reach, and their sign-in token stays readable by the agent.
2. Pointing Claude Code or Codex at `api.client-example.com` (base URL, header format) is not in the docs and not tested here. The docs say an API key placeholder for an agent CLI is "not verified".
3. Replace the git name and email. The build step also reaches `github.com` and `release-assets.githubusercontent.com` (from `mise.base`); the sandbox does not.

Not run: `start`, a clone, an npm install, and any real request. The secret files used for `check` and `plan` are dummy files in `assist/lea/home`.

--- LOG ---

Files read (repo `docs/` unless noted):
- sandbox/network-reference.md (Rules, Strict mode, Flows)
- sandbox/secrets.md (`env` and `secrets`, Placeholders, Limits, Sign-in of an agent CLI)
- configuration.md (Area table, levels, approval of commands)
- sandbox/how-to-work-on-a-project.md (token, HTTPS helper, `sendTo`)
- sandbox/how-to-allow-a-domain.md (rules, strict mode, port 443)
- security-model.md (Channels not in allowOutbound; output truncated after that section)
- sandbox/reference.md (Image, Harness catalog, Environment variables; partial)
- boiste-library.md (harnesses, several harnesses, build hosts; grep)
- examples/quickstart/Boistefile.cue, examples/secrets/Boistefile.cue
- internal/config/boiste/{boiste,claude,codex,mise}.cue (grep and partial reads)
- Commands run: `bin/lb check` and `bin/lb plan` on the new config, with HOME set to `assist/lea/home`

Hesitations and corrections:
- Output path: the requested path is under `.claude/documentation-review/...`, but this agent may write only in `assist/lea/`. I wrote the file to `assist/lea/lea.md` and did not write the requested path.
- Model endpoint for Claude Code and Codex: unknown provider, so I allowed only the client host; the reach depends on your answer.
- Pointing the harnesses at the client host: not in the docs; not tested; marked as open.
- Placeholder with Claude Code and Codex: the docs say not verified; I did not claim it works.
- Runtime npm: I deduced that `registry.npmjs.org:443` must be in `allowOutbound` (the `mise.npm` list is for the build).
- Strict mode: avoided `boiste.github.outbounds` (port 22 turns strict off); I checked this against the network reference.
- Git identity: "Your Name" and "you@example.com" are placeholders I chose; the user must replace them.
- Node version: I relied on the harness Node.js 24 and did not pin one; I did not check whether the client's project needs another version.
- Build hosts: `plan` shows `github.com:443` in the build list; I did not trace why it comes from `mise.base`; I reported it as shown.
- `api.github.com`: left out on purpose (no `gh`); I did not write a draft that included it.

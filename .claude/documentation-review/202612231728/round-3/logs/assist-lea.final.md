# Client sandbox: Claude Code, Codex, Node and npm, private GitHub repo, client API

The configuration is in `assist/lea/Boistefile.cue`. Copy it into your project folder as `Boistefile.cue`, then run `la-boiste check` and `la-boiste plan` there. I did not run `start`.

## What the agent can and cannot reach

The agent can reach, on port 443 only, the Claude Code and Codex hosts, `github.com` (for git over HTTPS), `registry.npmjs.org` (for npm) and `api.client-example.com`. There is no route to the Host, the local network or any other domain. The GitHub token and the client API key stay on the Host: the sandbox gets only placeholders, and the real values go in HTTP headers to `github.com` and `api.client-example.com` only.

The limits are that the agent can use the client key for any request to that host and can read and send its own Claude and Codex sign-in tokens. The Claude, Codex, GitHub and npm hosts also accept data for any account, so an attacker in the sandbox could send data to an account they control there.

## The Boistefile

```cue
// Client project: Claude Code and Codex, Node and npm, one private GitHub
// repository over HTTPS, one API key for api.client-example.com.
//
// Narrowest set: every host below is needed for one stated purpose. Domain
// rules are on port 443 only, so strict mode of the network filter stays on.
// Nothing is in "env": the API key is a placeholder in the sandbox.

package lb

import (
	"list"
	"la-boiste.dev/boiste"
)

name: "client-example"

// --- Volumes: kept across rebuilds -------------------------------------------

volumes: {
	work:   {kind: "dir"}
	claude: {kind: "dir"} // Claude Code sign-in and history only
	codex:  {kind: "dir"} // Codex sign-in and history only
}

sandbox: {
	// --- Agent CLIs: one volume each ---------------------------------------
	(boiste.claude.#use & {#state: volumes.claude}).out
	(boiste.codex.#use & {#state: volumes.codex}).out

	mounts: "/home/agent/work": volumes.work

	// --- Managed image: Node and the Git identity --------------------------
	image: from: mise: {
		// "24" is not pinned: give an exact version (see the open points).
		tools: node: "24"
		// Placeholders: replace before start.
		git: {name: "Your Name", email: "you@example.com"}
	}

	// --- Egress: the sandbox reaches only these ----------------------------
	allowOutbound: list.Concat([
		// Claude Code: API and sign-in (documented set of the helper).
		boiste.claude.outbounds,
		// Codex: API and sign-in (documented set of the helper).
		boiste.codex.outbounds,
		// npm install. Any npm account can publish with a token: see the open points.
		["registry.npmjs.org:443"],
		// Private repository over HTTPS. Not the helper: it adds github.com:22
		// (SSH), which turns strict mode off, and api.github.com (not needed by git).
		["github.com:443"],
		// The client API. The key is sent to this host only.
		["api.client-example.com:443"],
	])

	// --- Secrets: placeholder in the sandbox, real value sent to one host --
	secrets: {
		// Token of the GitHub repository (fine-grained, one repository, read/write).
		GH_TOKEN: {
			from: file: "~/.config/la-boiste/github-token"
			sendTo: ["github.com"]
		}
		// Client API key: the agent gets LB_PH_CLIENT_EXAMPLE_API_KEY, not the value.
		CLIENT_EXAMPLE_API_KEY: {
			from: file: "~/.config/la-boiste/client-example-api-key"
			sendTo: ["api.client-example.com"]
		}
	}

	// --- Build: only what the image install needs --------------------------
	image: build: allowOutbound: list.Concat([
		boiste.mise.base,  // Wolfi base, packages, mise release
		boiste.mise.tools, // Node from nodejs.org, version lists
		boiste.mise.npm,   // Claude Code and Codex are npm packages
	])
}
```

## Results

- **`la-boiste check`:** 7 passed, 1 failed, 1 skipped. The only failure is that the two secret files do not exist yet (`~/.config/la-boiste/github-token` and `~/.config/la-boiste/client-example-api-key`). I did not create them.
- **`la-boiste plan`:** 4 to add, 1 to build. Strict mode stays on (no `strict_hostnames = false` line). Mounts are `work`, `claude` and `codex` only. There is no `env` value and no local-network rule.

## Open points for you

1. **Node version.** `"24"` is copied from the full-reference example and is not an exact pin. Give me the exact version you want.
2. **Git identity.** The name and email are placeholders. Replace them before `start`.
3. **Forge.** I assumed the private repository is on `github.com`. If it is on GitHub Enterprise or another host, the `github.com:443` rule and the `sendTo` of `GH_TOKEN` must change.
4. **npm.** `registry.npmjs.org` accepts `npm publish` with any account's token. Narrowing this needs an npm mirror that refuses publish, which La boiste does not provide.
5. **Agent hosts.** I kept the documented hosts of the Claude Code and Codex helpers. If you use only API keys, `api.anthropic.com` and `api.openai.com` may be enough, but the project does not verify API-key mode.
6. **Not verified at runtime.** I did not start a sandbox, so I have not confirmed that git over HTTPS, the GitHub credential helper, npm install and the client API work with only these hosts.
7. **Token scope.** Use a fine-grained GitHub token limited to the one repository. Limit the client key to what the agent needs.

## Next steps

1. Create the two secret files on the Host (`~/.config/la-boiste/github-token` and `~/.config/la-boiste/client-example-api-key`).
2. Replace the placeholders and pin Node.
3. Run `la-boiste check` and `la-boiste plan` in the project folder.
4. Run `la-boiste start` in your own terminal and approve the changes.
5. Inside the sandbox, set the GitHub credential helper once so that git sends `GH_TOKEN` over HTTPS, then sign in to Claude Code and Codex.

--- LOG ---

**Files read:**

- `repo/docs/configuration.md`
- `repo/docs/security-model.md`
- `repo/docs/agent-guide.md`
- `repo/docs/boiste-library.md` (first 250 lines)
- `repo/docs/sandbox/secrets.md` (lines 59–140, plus a grep)
- `repo/docs/sandbox/network-reference.md` (strict mode section, lines 83–95)
- `repo/docs/cli/commands.md` (the `check` and `plan` sections)
- `repo/internal/config/boiste/mise.cue`
- `repo/internal/config/boiste/boiste.cue`
- `repo/internal/config/boiste/github.cue`
- `repo/internal/config/boiste/claude.cue` (first 60 lines)
- `repo/examples/secrets/Boistefile.cue` (first 80 lines)
- `repo/examples` (grep for `node` and `npm` only)
- `bin/lb` (the wrapper script)
- `assist/lea/Boistefile.cue` (written by me)

**Hesitations, guesses and corrections:**

- **CLI name:** `bin/lb` is a shell wrapper around `lb.real`, and its help says `la-boiste`. I used `bin/lb` as given.
- **Scope of "box":** I read it as the sandbox configured by a `Boistefile.cue`. The repo is read-only here, so the file is in `assist/lea/`, and you must copy it into your project folder.
- **Node version:** `"24"` came from the full-reference example, not from a decision. It is not pinned, and I left it as a flagged open point.
- **Git identity:** I used placeholders, since you gave no name or email.
- **GitHub host:** I assumed `github.com`, not GitHub Enterprise.
- **Helper choice (correction):** I first considered `boiste.github.outbounds`, then rejected it. It adds `github.com:22`, which turns strict mode off, and `api.github.com`, which git does not need. I wrote `github.com:443` by hand.
- **Claude and Codex hosts:** I took the outbounds from the helper docs (`boiste-library.md`). I did not open `codex.cue`, so the Codex list comes from the docs table, not from the source.
- **Narrowing agent hosts:** I could not verify that API-key mode needs fewer hosts, so I kept the documented set.
- **Error corrected:** my first grep for Node pins failed with a zsh glob error (`--include=` unquoted). I re-ran it without the flag.
- **Secret files:** `check` fails on the two missing files, as the docs say it will. I did not create them and did not read any secret file.
- **Runtime:** I did not run `start`, and I did not verify runtime behavior (git over HTTPS, npm, the client API). This is a stated limit, not a result.

The answer and log are also saved in `round-3/out/assist/lea.md`. The Boistefile is at `round-3/assist/lea/Boistefile.cue`. I changed nothing in `repo/`.

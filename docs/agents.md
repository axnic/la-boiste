# For AI agents

You configure a sandbox with its user. Follow these rules.

## Rules

- Never run `rebuild`, `remove`, `volume rm`, `volume prune`, `image rm`, `image prune` or `system prune`.
- Run `start` only after the user said yes to the last `plan`. See [approval](cli/changes.md#approval).
- Never pass an `--allow-<id>` that the user did not accept. A general "ok" approves nothing.
- Never print, ask for or write a secret value. Use a `from:` source. If the user pastes a token, tell them to
  revoke it.
- Never answer a question for the user. Ask it, then end your turn.
- Do not read `~/.gitconfig`, `~/.claude`, shell history or other Host files to guess habits.
- Do not guess a name or an email. Ask, or write `Your Name` and `you@example.com` and say so.
- `doctor`, `check` and `plan` run no command of the file. You can run them without asking.

Why: [the approval of the user](security/README.md#approval) is what stops an agent from opening its own sandbox.

## New sandbox

[Install](getting-started.md#install) msb and `la-boiste`, then run:

```sh
la-boiste onboarding
```

It prints one question and the next command at each run. Do exactly what it prints. It writes the file after the last
yes. For what its questions do not cover, continue with the next section.

## Change

1. Change only what the user asked, in small steps.
2. Run `la-boiste check`. Fix each `✗`, and report each `!`.
3. Run `la-boiste plan`, and [read it](cli/changes.md#check-and-plan).
4. Send one message with the items below, then stop.
5. After a yes, give the command. The user runs it in a terminal: `cd <folder> && la-boiste start`.

The message holds:

- the diff of `Boistefile.cue`;
- the changed blocks of `plan`, complete, in a `diff` block;
- the output of `plan --format mermaid` in a `mermaid` block, or `plan --format html > plan.html` opened for the user;
- in plain words: hosts, secrets and where they go, writable mounts, builds, commands that need approval, warnings;
- the choices that you made for the user, marked as assumed;
- one question, written as text. A question tool can hide the plan.

If `start` runs without a terminal, it exits with code 3 and lists IDs. Ask one question for each box. See
[the lifecycle](architecture/lifecycle.md#lifecycle) for what `start` replaces.

## Needs

| The user says | Write | Details |
|---|---|---|
| Claude Code, Codex | `(agentic.claude & {#state: volumes.claude}).#use`, one volume for each | [library](configuration/library.md#library) |
| GitHub, GitLab over HTTPS | `scm.github.#use` | [library](configuration/library.md#library) |
| Git over SSH | `(scm.gitlab & {#ssh: true}).#use` | [network](configuration/network.md) |
| Signed commits | `#mise: git: sign: from: file: "~/.ssh/signing.pub"` and the `openssh-keygen` package | [values](configuration/values-and-secrets.md) |
| Node and pnpm, Go, Java and Maven | `(lang.node.pnpm & {#version: "24"}).#use`, `lang.go.#use`, `lang.java.maven.#use` | [library](configuration/library.md#library) |
| Python with uv | `(lang.python.uv & {#version: "3.13"}).#use` | [library](configuration/library.md#library) |
| A database | `allowOutbound: "db.example.com:5432": true` | [network](configuration/network.md) |
| A token or API key | `secrets: NAME: {from: file: "~/f", sendTo: {"api.example.com": true}}` | [values](configuration/values-and-secrets.md) |
| A private image registry | `toolset.registries` | [registries](configuration/toolsets.md#registries) |
| An MCP server | `toolset.mcp.servers` | [MCP servers](configuration/toolsets.md#mcp-servers) |
| Their own Dockerfile | `image: from: dockerfile: path: "./image/Dockerfile"` | [image](configuration/image.md) |
| Something to do by hand after `start` | `reminders` | [reminders](configuration/at-each-start.md#reminders) |
| A web page of the sandbox | nothing in the file: `la-boiste port-forward 5173` | [access](cli/README.md#access) |

A complete file to start from:

```cue
package lb

import (
	"la-boiste.dev/boiste/mise"
	"la-boiste.dev/boiste/mise/agentic"
	"la-boiste.dev/boiste/mise/scm"
)

name: "my-project"

volumes: {
	work:   {kind: "dir"}
	claude: {kind: "dir"}
}

sandbox: mise.#Sandbox &
	(agentic.claude & {#state: volumes.claude}).#use &
	scm.github.#use &
	{
		#mise: git: {name: "Your Name", email: "you@example.com"}
		mounts: "/home/agent/work": volumes.work
		secrets: GH_TOKEN: {from: file: "~/.config/la-boiste/github-token", sendTo: {"github.com": true}}
		// git signs in with the placeholder of the token.
		env: {
			GIT_CONFIG_COUNT:   "1"
			GIT_CONFIG_KEY_0:   "credential.https://github.com.helper"
			GIT_CONFIG_VALUE_0: "!f() { echo username=git; echo \"password=$GH_TOKEN\"; }; f"
		}
	}
```

`check` fails until the token file exists. The user creates it. A public repository needs no `secrets` and no `env`. Join each new `#use` with `&`.

## Where

| You need | Read |
|---|---|
| Each field | [field reference](configuration/fields.md) |
| Names of the library | [library](configuration/library.md#library) |
| Complete examples | [examples](configuration/README.md#examples) |
| An error message | [troubleshooting](day-2/troubleshooting.md) |

## Traps

`check` passes, and the result is still wrong:

| Trap | What to do |
|---|---|
| A port other than 443, or UDP, turns [strict mode](security/network.md#strict-mode) off | Tell the user what it opens. |
| `"@public": true` opens every public address | Do not propose it. Add the missing hosts. |
| A list where the file needs a [set](configuration/README.md#sets) | Write `{"value": true}`. |
| The root `allowOutbound` also opens each MCP server | Put sandbox hosts in `sandbox.allowOutbound`. |
| A tool of `#mise.tools` opens no download host | Add the host to `#mise.buildOutbound`. The build fails without it. |
| A version such as `"22"` or `"latest"` is not pinned | Ask which exact version the user wants. |
| A forge helper opens the public hosts only | For a private forge, write the host rules yourself. |
| A changed kind or size of an existing [volume](configuration/resources-and-storage.md#storage) | `start` refuses it. Keep the old value, or ask the user. |
| A volume folder that the user opens on the Host | The agent can plant code in it. Say so. |

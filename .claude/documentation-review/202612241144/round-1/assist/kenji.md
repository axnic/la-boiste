# la boiste for your Gitea + Python (uv) project

## Which machine: the Mac mini M2

Use the Mac mini. The docs test la boiste only on a Mac with Apple Silicon. Linux is "designed for, not known: no MicroVM ran on Linux", so the Fedora desktop would be a guess, even with KVM. Check the memory of the Mac mini first: the docs say 8 GB is not known to work, and the sandbox plus the first build want about 12 GB of free disk. 16 GB is the safer target (that is my reading of the budget, not a tested figure).

Install on the Mac mini: msb 0.8.5 and la-boiste, as in the README's Install section. The binary in the release is named `la-boiste`.

## The Boistefile

Saved at `assist/kenji/Boistefile.cue`:

```cue
package lb

import (
	"la-boiste.dev/boiste/mise/agentic"
	"la-boiste.dev/boiste/mise/lang"
	"la-boiste.dev/boiste/mise"
)

name: "gitea-python"

volumes: {
	work:   {kind: "dir"} // your clones, in ~/work of the sandbox
	claude: {kind: "dir"} // sign-in and history of Claude Code
}

// Claude Code and Python with uv. No forge helper: the forge is Gitea, not GitHub.
sandbox: mise.#Sandbox &
	(agentic.claude & {#state: volumes.claude}).#use &
	lang.python.uv.#use &
{
	// Strict mode stays on: the Gitea rule below is an IP rule, which works in both modes.
	strict: true

	// The name and email of the commits made in the sandbox. Replace them.
	#mise: git: {name: "Your Name", email: "you@example.com"}

	mounts: "/home/agent/work": volumes.work

	// Gitea on the home network, plain HTTP on port 3000. plan marks this rule as
	// opening the local network. Nothing else on the LAN is meant to be reachable.
	allowOutbound: "192.168.1.20:3000": true

	// The token is NOT in "secrets": msb only substitutes a secret in HTTPS headers
	// to a domain in "sendTo", and Gitea is an IP over plain HTTP. So the agent can read it.
	// Use a token that you can revoke, with the fewest scopes that work.
	env: GITEA_TOKEN: from: file: "~/.config/la-boiste/gitea-token"
}
```

### Why the token is not a `secret`

You asked for the token as a secret. The docs rule that out for this server:

- `sendTo` takes domains only. An IP address is an error.
- Secret substitution works only in HTTP headers to a declared host, and only over HTTPS. Your Gitea is `http://192.168.1.20:3000`.
- A local HTTPS endpoint in `sendTo` is not possible.

So the token goes in `env`, read from a file of the Mac. The file source keeps the value out of the Boistefile. The agent and every process in the sandbox can still read it. Treat it accordingly:

- Create a dedicated Gitea user or token for the agent, with only the repository scopes it needs, and revoke it when you stop.
- Anything the agent can reach (for example the Claude hosts or pypi.org) could receive the token if the agent is hostile. The docs call allowed hosts trusted for that reason.

### Set-up on the Mac mini

```sh
mkdir -p ~/.config/la-boiste && chmod 700 ~/.config/la-boiste
pbpaste > ~/.config/la-boiste/gitea-token && chmod 600 ~/.config/la-boiste/gitea-token   # copy the token first
cd <folder of the Boistefile>
la-boiste check    # fails until the token file exists
la-boiste plan     # shows GITEA_TOKEN as a file source, never the value
la-boiste start
la-boiste ssh
```

In the sandbox:

```sh
claude                       # open the URL it shows in the Mac browser, paste the code
git config --global credential.http://192.168.1.20:3000.helper '!f() { echo username=<your-gitea-user>; echo "password=$GITEA_TOKEN"; }; f'
git clone http://192.168.1.20:3000/<owner>/<repo>.git ~/work/<repo>
cd ~/work/<repo> && uv sync
```

Gitea should accept a token as the password. I did not test it against your server.

### What I checked here

I ran `check` and `plan` only. Nothing was started, and I installed nothing.

- `check`: the file parses and validates. The only error is the missing token file, which is expected. The warning is the LAN rule.
- `plan`: 3 to add, 1 to build. `allow_outbound` holds `192.168.1.20:3000` (marked `opens the local network`), `api.anthropic.com`, `claude.ai`, `platform.claude.com`, `pypi.org` and `files.pythonhosted.org`. There is no GitHub rule, so the forge helper is not used.

## How la boiste works under the hood

- The `la-boiste` CLI runs on your Mac. It reads the Boistefile, saves a frozen copy with no secret values, and starts one Daemon per environment. The Daemon runs only while the environment runs.
- The `mise` library writes the Dockerfile of the image (Claude Code, uv, Python). msb builds it.
- msb runs the sandbox as a MicroVM with its own kernel. Its network filter runs outside the VM: deny by default, DNS answers only the declared names, and TLS on port 443 is checked by name.
- Secrets: the VM holds a placeholder. msb swaps in the real value in HTTP headers, only for hosts in `sendTo`.
- The VM has no route to the Mac. It reaches the Daemon over one vsock channel (registry proxy, SSH agent filter, MCP aggregator).
- `start` shows the changes and waits for your approval. `ssh` opens a shell in the sandbox.

--- LOG ---

Files read:

- `repo/README.md`
- `repo/docs/getting-started.md`
- `repo/docs/architecture.md` (first 60 lines)
- `repo/docs/agent-guide.md` (presets and traps)
- `repo/docs/configuration.md` (lines 55-80)
- `repo/docs/cli/commands.md` (grep for the default file name)
- `repo/docs/cli/host-integration.md` (value sources)
- `repo/docs/sandbox/secrets.md`
- `repo/docs/sandbox/network.md` (lines 40-80)
- `repo/docs/sandbox/network-reference.md` (lines 1-60, 85-100)
- `repo/docs/sandbox/how-to-allow-a-domain.md` (lines 55-80)
- `repo/docs/sandbox/how-to-work-on-a-project.md` (lines 56-115)
- `repo/docs/sandbox/reference.md` (budget of the Host)
- `repo/examples/python-client/README.md`
- `repo/examples/python-client/Boistefile.cue`
- `repo/internal/config/boiste/mise/lang/python.cue`
- `repo/internal/config/boiste/mise/scm/github.cue`
- `repo/internal/config/schema.cue` (grep only, not the full file)
- `bin/lb` (`--help`, `--version`, `check`, `plan` run in `assist/kenji`)

Hesitations, guesses and corrections:

- Machine choice: I hesitated between the Fedora desktop and the Mac mini. I chose the Mac mini because the docs test only Apple Silicon and say Linux is not known.
- Token as `secrets`: I first intended it. The docs rule it out (IP in `sendTo`, plain HTTP, no local HTTPS), so I corrected to an `env` file source.
- LAN rule: I did not verify whether `192.168.1.20:3000` exposes only that host and port or the whole local network. `plan` marks it "opens the local network", and `check` says its behavior is not known. I took the example's word that the other machines stay closed.
- Strict mode with an IP rule: I guessed it works with `strict: true`. The network reference says IP rules work in both modes (verified by the maintainer on msb 0.8.5), not by me.
- Binary name: `bin/lb` identifies itself as `la-boiste` and the docs use that name, so I used `la-boiste` in the commands.
- Python version: I left the default `3.13` from the library. Your project may need another. Not checked.
- Git identity: placeholder `Your Name` / `you@example.com`, since you gave no identity.
- Gitea token helper: the credential helper and the token-as-password behavior are my reading of Gitea, not tested against your server.
- Memory: 16 GB is my own margin over the 8 GB "not known" in the docs. I did not measure anything.

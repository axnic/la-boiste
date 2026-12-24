# la boiste for your Python project: Mac mini M2, Gitea, Claude Code

## Which machine: the Mac mini M2

Use the Mac mini. It is the only Host that la boiste has tested: Apple Silicon, msb 0.8.5. The Fedora desktop is not supported yet. The docs say Linux is "not known": no MicroVM has run on Linux, so I cannot tell you it works there. Check that the Mac has at least 16 GB of memory. The sandbox takes 2 GB and the image builder takes 4 GB; a Mac with 8 GB is "not known to work".

## The token cannot be a `secrets` entry (deviation from your request)

I wrote the token as an `env` variable read from a file, not as a `secret`. This is the one thing that differs from what you asked, and the reason is in the tool:

- `secrets` sends the real value only to a domain in `sendTo`. The schema accepts a domain only, and `192.168.1.20` is not one. I tested this: `la-boiste check` on a variant with `sendTo: "192.168.1.20"` fails with `field not allowed`.
- Even with a name, msb puts secrets only in HTTPS requests on port 443. Your Gitea is plain HTTP on port 3000, and a placeholder sent over plain HTTP is refused.

So the agent can read the token. Limit the damage:

- Create a Gitea token for this one repository only, with the fewest rights (read and push to this repo).
- Revoke it in Gitea when you stop the project.

## Boistefile

Saved at `assist/kenji/Boistefile`:

```cue
package lb

// Claude Code on a Python project (uv), code on a Gitea server at 192.168.1.20:3000.
// Run on the Mac mini M2: the only Host tested (Apple Silicon, msb 0.8.5).

import (
	"la-boiste.dev/boiste/mise/agentic"
	"la-boiste.dev/boiste/mise/lang"
	"la-boiste.dev/boiste/mise"
)

name: "pyproject"

volumes: {
	work:   kind: "dir" // the clone of the project, kept across rebuilds
	claude: kind: "dir" // sign-in and history of Claude Code
}

sandbox: mise.#Sandbox &
	(agentic.claude & {#state: volumes.claude}).#use &
	lang.python.uv.#use &
{
	#mise: git: {
		name:  "Your Name"       // replace before start
		email: "you@example.com" // replace before start
	}

	mounts: "/home/agent/work": volumes.work

	// Gitea token. It is an env variable, not a secret: a secret cannot reach
	// a local server (see the note below). The agent CAN read this value.
	// Use a token with access to this one repository only.
	env: GITEA_TOKEN: from: file: "~/.config/gitea/token"

	// uv uses the Python of mise and downloads none.
	env: UV_PYTHON_DOWNLOADS: "never"

	// The Gitea server on the home network. An IP rule keeps strict mode on.
	// plan marks it as a local-network rule, and check warns about it.
	allowOutbound: "192.168.1.20:3000": true
}
```

## Steps

1. On the Mac mini, in `~/pyproject` (or any folder you like) save the Boistefile, and create the token file without pasting the token in the chat:
   ```sh
   mkdir -p ~/.config/gitea && chmod 700 ~/.config/gitea
   read -s -r T && printf '%s' "$T" > ~/.config/gitea/token && chmod 600 ~/.config/gitea/token && unset T
   ```
   Then replace `Your Name` and `you@example.com`.
2. `la-boiste check`. I ran it: the schema is valid, and the only error is the missing `~/.config/gitea/token`, which step 1 creates. It also warns about the local-network rule, which is expected.
3. `la-boiste plan`, then `la-boiste start`, and answer `y` after reading the changes.
4. `la-boiste ssh`. Inside the sandbox:
   ```sh
   git config --global credential.http://192.168.1.20:3000.helper '!f() { echo username=<your-gitea-user>; echo "password=$GITEA_TOKEN"; }; f'
   cd ~/work && git clone http://192.168.1.20:3000/<user>/<repo>.git . && uv sync
   claude auth login   # open the URL on the Mac, paste the code back
   ```
5. Test the network first: `curl -sS -o /dev/null -w '%{http_code}\n' http://192.168.1.20:3000/api/v1/version`. This reaches a private address, which la boiste has not tested.

## Caveats

- **Plain HTTP.** The token goes over the LAN in clear text. If you can serve Gitea over HTTPS on 3000 with a certificate the sandbox trusts, prefer that. I have not tested it.
- **Private address.** Reaching `192.168.1.20` from the sandbox is "not known". Step 5 is the test. If it fails, the project cannot use this Gitea from the sandbox.
- **`$GITEA_TOKEN` in `la-boiste ssh`.** The docs do not confirm that an `ssh` session gets `env` variables. Run `echo $GITEA_TOKEN` in step 4; if it is empty, the git helper needs another way.
- **No Gitea helper exists.** `scm` has GitHub, GitLab, Codeberg, Bitbucket, Azure DevOps and SourceHut only, so the Gitea rule is written by hand, as above.
- **Strict mode.** I left `strict` unset. The IP rule keeps it on automatically. The python example sets `strict: true`; either works here.

## How la boiste works under the hood

- A CLI, `la-boiste`, runs on the Host. For each environment it starts one **Daemon**, which lives only while the environment runs.
- The agent runs in a **MicroVM** (a small VM with its own kernel), made by **msb** (microsandbox). The sandbox has no network route to the Host, and it talks to the Daemon over one **vsock** channel.
- **Network:** msb filters outbound traffic outside the MicroVM, so root inside the sandbox cannot change it. Deny by default; you list the hosts it may reach.
- **Secrets:** a `secrets` value stays on the Host. The sandbox holds only a placeholder, and msb puts the real value in HTTP headers to the `sendTo` hosts. An `env` value is plain inside the sandbox.
- **Your files:** the sandbox sees only its volumes. Code moves in and out through git.
- **You** connect with `la-boiste ssh`, or from an ADE over SSH.

## Not known, and what would settle it

- Linux (Fedora) support: run `mise run test:e2e` on a Fedora x64 host with KVM.
- Reaching a private address (`192.168.1.20`) from the sandbox: step 5 above.
- `$GITEA_TOKEN` in an `ssh` session: `echo $GITEA_TOKEN` after step 4.

--- LOG ---

Files read (under `repo/` unless noted):
- README.md
- llms.txt
- docs/agent-guide.md (full)
- docs/sandbox/secrets.md (full)
- docs/sandbox/network-reference.md (full)
- docs/architecture.md (first 60 lines)
- docs/security-model.md (grep only)
- docs/verification.md (grep only)
- docs/boiste-library.md (grep, then the Forges and Languages sections)
- docs/cli/how-to-install.md (grep only)
- examples/python-client/README.md and Boistefile.cue
- internal/config/schema.cue (grep, then the secrets, sendTo and rule sections)
- internal/config/boiste/mise/lang/python.cue and registries.cue (head)
- internal/config/boiste/mise/scm/github.cue and codeberg.cue
- `bin/lb --help` (output only)
- Listed, not read: AGENTS.md, docs/getting-started.md, docs/cli/commands.md, docs/daemon/reference.md

Hesitations, guesses and corrections:
- Machine: the Fedora KVM desktop has no tested path (Linux "not known"), so I chose the Mac mini. The 8 GB Mac memory case is unknown; I asked you to check 16 GB.
- Token: you asked for a secret, but `sendTo` rejects an IP and plain HTTP cannot carry a placeholder. I used an `env` file source and said so. I confirmed the rejection with `check` on `secrets-variant/Boistefile`.
- Strict mode: I followed the catalog ("leave unset") over the python example (`strict: true`). The claim that an IP rule keeps strict on comes from the network reference, not from a test.
- Git identity: `Your Name` and `you@example.com` are placeholders; I did not guess your name or email.
- Credential helper: copied from the python-client README, untested. The `$GITEA_TOKEN` in an `ssh` session is not confirmed by the docs, so I made it a check.
- Host line in `check`: it reports msb 0.8.5 on this machine, which is not your Mac. I did not rely on it.
- I did not run `start`, `plan`, `rebuild` or any install, and I did not create any file under `~/.config` or outside `assist/kenji`.
- Files written: `assist/kenji/Boistefile`, `assist/kenji/secrets-variant/Boistefile`, and this answer.

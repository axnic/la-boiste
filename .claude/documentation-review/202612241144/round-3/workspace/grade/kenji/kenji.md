# La boiste for your Python project on Gitea

## 1. Which machine

**Use the Mac mini M2.** It is the only host that la boiste has been tested on: macOS on Apple Silicon, with msb 0.8.5 (the docs' compatibility table says "Tested").

The Fedora desktop is not a supported choice yet. Linux x64 is "Not known": no MicroVM has ever run on Linux. KVM is required on Linux, but the docs do not say it works. Using Fedora means you would be the first to test it.

Mac mini memory: the docs need 2 GB for the sandbox and 4 GB for the builder. They say an 8 GB Mac is "not known to work", so use a 16 GB model. You also need about 12 GB of free disk for the first build.

## 2. The token cannot be a secret here

I could not write the token as a `secrets` entry for this Gitea server, because the configuration would be refused:

- `sendTo` takes domain names only. The schema regex requires a letters-only TLD, so `192.168.1.20` is rejected. I ran `la-boiste check` on a test file with it and got `"192.168.1.20": field not allowed` (`Boistefile.token-as-secret-test`).
- Secret substitution only works over HTTPS on port 443. Your Gitea is plain HTTP on port 3000.

So the token must stay out of the sandbox entirely. The recommended setup does that: the Host talks to Gitea, and the sandbox never sees the token.

## 3. The Boistefile

`Boistefile` (validated with `la-boiste check`: 8 passed, 1 skipped, nothing started):

```cue
package lb

import (
	"la-boiste.dev/boiste/mise/agentic"
	"la-boiste.dev/boiste/mise/lang"
	"la-boiste.dev/boiste/mise"
)

name: "gitea-python"

volumes: {
	work:   kind: "dir" // the project, as a bare repository and its clone
	claude: kind: "dir" // sign-in and history of Claude Code
}

sandbox: mise.#Sandbox &
	(agentic.claude & {#state: volumes.claude}).#use &
	lang.python.uv.#use &
{
	strict: true
	mounts: "/home/agent/work": volumes.work
	env: UV_PYTHON_DOWNLOADS: "never"
}
```

Gitea is not in the allow list, and the sandbox gets no token. The Host keeps the Gitea token in its own credential store.

**Workflow:**

```sh
# On the Mac, in your project folder (the Boistefile is next to it)
git clone http://192.168.1.20:3000/<user>/<repo>.git ~/src/<repo>   # Host credentials
cd ~/src/<repo>
la-boiste check && la-boiste start

# Put the project in the sandbox with git over SSH (no forge in the sandbox)
la-boiste ssh gitea-python -- git init --bare /home/agent/work/proj.git
GIT_SSH_COMMAND="ssh -F <state directory>/ssh_config" git push ssh://gitea-python/home/agent/work/proj.git main

la-boiste ssh gitea-python
# In the sandbox:
git clone ~/work/proj.git ~/work/proj && cd ~/work/proj
uv sync            # not verified in the sandbox; uv pip install is
claude             # sign in once; the claude volume keeps it

# Back on the Mac: read the agent's branch, then push it to Gitea yourself
GIT_SSH_COMMAND="ssh -F <state directory>/ssh_config" git fetch --no-tags ssh://gitea-python/home/agent/work/proj.git agent-work:agent-work
```

`<state directory>` is printed by `la-boiste`, for example `~/.local/state/la-boiste/gitea-python/ssh_config` on macOS. Review the fetched branch before you push it to Gitea.

**Fallback, if the agent itself must run `git` against Gitea:** use `Boistefile.gitea-token-in-env`. It opens `192.168.1.20:3000` and passes the token as an `env` variable. The agent can read that variable and send it anywhere the network allows. Use a token scoped to one repository. The docs say the behavior of a LAN address rule is not known. `check` flags this file with a warning about the local network and an error because `./gitea-token` does not exist yet.

## 4. How it works under the hood

- **CLI and Daemon.** `la-boiste` runs on the Mac and reads the Boistefile (CUE, checked against a schema). `start` builds the image in a separate builder MicroVM and starts the sandbox in a MicroVM through msb. One Daemon per environment runs from `start` to `stop`. It serves the registry proxy, the MCP aggregator and the SSH agent filter.
- **Isolation.** The sandbox is a MicroVM with its own kernel. It has no network route to the Mac. Its only channel to the Host is one vsock connection to the Daemon.
- **Network.** msb filters traffic outside the VM. Everything is denied except the hosts you list in `allowOutbound` and the hosts of the products you add (here, PyPI for uv).
- **Secrets.** A `secrets` value enters the sandbox as a placeholder. msb puts the real value into HTTP headers, only for the `sendTo` hosts, and the real value never enters the VM. Commit signing uses the Mac's SSH agent, so the private key never enters the VM.
- **SSH.** The CLI opens an msb stream to the sandbox. No SSH port is published, and `la-boiste ssh` is the entry point.

## Limits

- The agent can read its own Claude sign-in token from the `claude` volume. The docs say the sign-in with a pasted code was seen, but no command was recorded.
- `uv sync` inside the sandbox is not verified. Only `uv pip install` is.
- Everything here was checked against the docs and the schema. I did not start a sandbox, so the workflow above is untested.

--- LOG ---

Files read (in `/var/folders/.../round-3/repo`):
- `README.md`: compatibility, requirements, install, in-short sections
- `docs/verification.md`: "How la boiste is tested" and "Platforms and resources" tables (first lines only)
- `docs/architecture.md`: in-short block and components table (first 40 lines)
- `docs/security-model.md`: in-short block, "No route to the Host", "Known limits" table (grep and excerpts)
- `docs/sandbox/secrets.md`: grep of `sendTo` rules and limits (excerpts)
- `docs/sandbox/network.md`, `docs/sandbox/network-reference.md`, `docs/sandbox/how-to-allow-a-domain.md`: grep of IP, CIDR, private-address and strict-mode lines only
- `docs/sandbox/how-to-work-on-a-project.md`: grep of the forge and `sendTo` lines only
- `docs/agent-guide.md`: lines 130–175 (secrets and preset examples)
- `docs/cli/commands.md`: global options (lines 17–47) and "Files and code in and out with no forge" (lines 547–576)
- `docs/diagrams`: `docs/assets/diagrams/how-it-works.mmd`
- `examples/python-client/README.md` and `examples/python-client/Boistefile.cue`
- `examples/quickstart/Boistefile.cue`, `examples/daily-driver/Boistefile.cue`
- `internal/config/boiste/mise/lang/python.cue` (lines 10–40, the uv product)
- `internal/config/schema.cue`: `_domain`/`#Domain` regex and the `sendTo` rules (grep excerpts)
- `docs/getting-started.md`, `docs/configuration.md`, `docs/daemon/about.md`: not read in full (output was too large; only grep hits seen)
- `bin/lb --help`, and `bin/lb check` on three draft files (no `start` run)

Hesitations, guesses and corrections:
- The request asked for the token as a `secrets` entry. I tried that reading first and it is refused: `sendTo` rejects an IP address (`check` confirmed it). I changed the design to keep the token on the Host.
- `security-model.md` says the sandbox does not reach private addresses, but `examples/python-client/README.md` says an IP rule opens the local network. I used the example's rule for the fallback only, and flagged it as untested.
- The Mac mini memory: the docs say 8 GB is "not known". I recommended 16 GB as a safe choice, which is my judgement, not a documented number.
- The fallback's `./gitea-token` path comes from the example. I did not check it against a real Host layout.
- `check` reported "msb 0.8.5, ssh, git" on this machine. That is the machine I ran it on, not the Mac mini, so it does not prove the Mac mini works.
- The Fedora/KVM answer rests on the docs' "Not known" rows, not on a test. No Linux MicroVM was run.
- `uv sync` in the sandbox: the example says "Not known", so I marked it unverified.
- Output path: you asked for `tmp.gi4XtY0UFS/assist/kenji.md`, but my write rules allow only `round-3/assist/kenji/`. I wrote the answer to `round-3/assist/kenji/kenji.md` and returned it in full in the chat.

# La boiste for your Python project on Gitea

## 1. Which machine

**Use the Mac mini M2.** It is the only host la boiste has been tested on: macOS on Apple Silicon with msb 0.8.5.

Don't use the Fedora desktop yet. Linux x64 is "Not known" in the docs, and no MicroVM has ever run on Linux. KVM is required there, but the docs don't say it works, so you would be the first to test it.

Mac mini memory: the docs need 2 GB for the sandbox and 4 GB for the builder, and say an 8 GB Mac is "not known to work". Use a 16 GB model. You also need about 12 GB of free disk for the first build.

## 2. The token cannot be a secret here

The token can't go in `secrets` for this Gitea server:

- `sendTo` takes domain names only. The schema regex requires a letters-only TLD, so `192.168.1.20` is rejected. `la-boiste check` on a test file gave `"192.168.1.20": field not allowed`.
- Secret substitution only works over HTTPS on port 443. Your Gitea is plain HTTP on port 3000.

So the token stays out of the sandbox entirely. The Host talks to Gitea and the sandbox never sees the token.

## 3. The Boistefile

`Boistefile` (`la-boiste check`: 8 passed, 1 skipped; nothing started):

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
# On the Mac, in your project folder
git clone http://192.168.1.20:3000/<user>/<repo>.git ~/src/<repo>   # Host credentials
cd ~/src/<repo>
la-boiste check && la-boiste start

# Put the project in the sandbox over git+SSH
la-boiste ssh gitea-python -- git init --bare /home/agent/work/proj.git
GIT_SSH_COMMAND="ssh -F <state directory>/ssh_config" git push ssh://gitea-python/home/agent/work/proj.git main

la-boiste ssh gitea-python
# In the sandbox:
git clone ~/work/proj.git ~/work/proj && cd ~/work/proj
uv sync            # not verified in the sandbox; uv pip install is
claude             # sign in once; the claude volume keeps it

# Back on the Mac: fetch the agent's branch, review it, then push to Gitea yourself
GIT_SSH_COMMAND="ssh -F <state directory>/ssh_config" git fetch --no-tags ssh://gitea-python/home/agent/work/proj.git agent-work:agent-work
```

`<state directory>` is where `la-boiste` keeps its files, for example `~/.local/state/la-boiste/gitea-python/ssh_config` on macOS.

**Fallback**, if the agent itself must run `git` against Gitea: use `Boistefile.gitea-token-in-env`. It opens `192.168.1.20:3000` and passes the token as an `env` variable. The agent can read that variable and send it to any allowed host, so use a token scoped to one repository. The docs say the behavior of a LAN address rule is not known.

## 4. How it works under the hood

- **CLI and Daemon.** `la-boiste` runs on the Mac and reads the Boistefile (CUE, checked against a schema). `start` builds the image in a builder MicroVM and starts the sandbox in another MicroVM through msb. One Daemon per environment runs from `start` to `stop` and serves the registry proxy, the MCP aggregator and the SSH agent filter.
- **Isolation.** The sandbox is a MicroVM with its own kernel and no network route to the Mac. Its only channel to the Host is one vsock connection to the Daemon.
- **Network.** msb filters traffic outside the VM. Everything is denied except the `allowOutbound` hosts and the hosts of the products you add (PyPI for uv here).
- **Secrets.** A `secrets` value enters the sandbox as a placeholder. msb puts the real value into HTTP headers, only for `sendTo` hosts. Commit signing uses the Mac's SSH agent, so the private key never enters the VM.
- **SSH.** The CLI opens an msb stream to the sandbox. No SSH port is published; `la-boiste ssh` is the entry point.

## Limits

- The agent can read its own Claude sign-in token from the `claude` volume.
- `uv sync` inside the sandbox is not verified. Only `uv pip install` is.
- I checked everything against the docs and the schema. I did not start a sandbox, so the workflow is untested.

Files are in `round-3/assist/kenji/`: `Boistefile`, `Boistefile.gitea-token-in-env`, `Boistefile.token-as-secret-test`, `kenji.md`.

--- LOG ---

Files read (under `round-3/repo`):
- `README.md`: compatibility, requirements, install, in-short sections
- `docs/verification.md`: test and platform tables (first lines only)
- `docs/architecture.md`: in-short block and components table (first 40 lines)
- `docs/security-model.md`: in-short block, "No route to the Host", "Known limits" (excerpts)
- `docs/sandbox/secrets.md`: grep of `sendTo` rules and limits
- `docs/sandbox/network.md`, `network-reference.md`, `how-to-allow-a-domain.md`: grep of IP, CIDR, private-address and strict-mode lines only
- `docs/sandbox/how-to-work-on-a-project.md`: grep of forge and `sendTo` lines only
- `docs/agent-guide.md`: lines 130–175
- `docs/cli/commands.md`: lines 17–47 and 547–576 (no-forge transfer)
- `docs/assets/diagrams/how-it-works.mmd`
- `examples/python-client/README.md`, `examples/python-client/Boistefile.cue`
- `examples/quickstart/Boistefile.cue`, `examples/daily-driver/Boistefile.cue`
- `internal/config/boiste/mise/lang/python.cue` (lines 10–40)
- `internal/config/schema.cue`: `_domain`/`#Domain` regex and `sendTo` rules (excerpts)
- Not read in full (output too large, only grep hits seen): `docs/getting-started.md`, `docs/configuration.md`, `docs/daemon/about.md`
- `bin/lb --help`, and `bin/lb check` on three draft files (no `start` run)

Hesitations, guesses and corrections:
- The request asked for the token as a `secrets` entry. I tried that first; `sendTo` rejects an IP address, which `check` confirmed. I moved the token to the Host.
- `security-model.md` says the sandbox does not reach private addresses, but the python-client example says an IP rule opens the LAN. I used the example's rule only in the fallback and flagged it as untested.
- The 16 GB recommendation is my judgement: the docs only say 8 GB is "not known".
- The fallback's `./gitea-token` path comes from the example and was not checked against a real Host layout.
- The `msb 0.8.5` line from `check` came from this machine, not the Mac mini, so it does not prove the Mac mini works.
- The Fedora/KVM answer rests on the docs' "Not known" rows; no Linux MicroVM was run.
- `uv sync` in the sandbox is unverified (the example says "Not known").
- Output path: you asked for `tmp.gi4XtY0UFS/assist/kenji.md`, but my write rules allow only `round-3/assist/kenji/`. I wrote `round-3/assist/kenji/kenji.md` and returned the full content here.

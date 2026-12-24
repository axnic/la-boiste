Claude Code can run on your Fastify API in la boiste, but the agent's changes will not appear live in your Mac folder the way a Docker Compose volume would. la boiste never mounts a Mac folder, because the agent could write files there that run code on your Mac. Instead, your project goes in with `git push` and the agent's work comes back with `git fetch`. You review it and merge it into your project.

The answer file is at `assist/ana/ana.md`, and the config is at `assist/ana/Boistefile.cue`. I did not write to the `tmp.YOpCt2aXY8/assist/ana.md` path you named, because the operator rule limits writes to `round-1/assist/ana/`.

## What to install

On an Apple Silicon Mac, with about 12 GB of free disk and an Internet connection. An 8 GB Mac is not known to work.

1. **msb 0.8.5**, the MicroVM engine. The docs' verified route needs `gh`:
   ```sh
   cd "$(mktemp -d)"
   gh release download v0.8.5 -R superradcompany/microsandbox -p install.sh
   gh release verify-asset v0.8.5 install.sh -R superradcompany/microsandbox
   sh install.sh --version 0.8.5
   ```
   The script puts `msb` in `~/.local/bin`. Add that folder to your `PATH`, then open a new terminal.
2. **la boiste** (`la-boiste`). Download the `darwin-arm64` release from the GitHub releases page, check it with `shasum -a 256 --ignore-missing -c checksums.txt` (the output must end with `OK`), and move the binary to `~/.local/bin/`. The README has the exact commands.
3. **git**, from the Xcode command line tools. `ssh` is already on macOS.
4. A **Claude account**.

You do not install Node or npm on the Mac. The sandbox has them.

## Configuration

Keep the environment in its own folder, `~/fastify-sandbox`, not in your project. This keeps the file out of your Git history.

```cue
package lb

import (
    "la-boiste.dev/boiste/mise/agentic"
    "la-boiste.dev/boiste/mise/lang"
    "la-boiste.dev/boiste/mise"
)

name: "fastify-api"

volumes: {
    work:   {kind: "dir"} // the bare repository and the clone of the project
    claude: {kind: "dir"} // sign-in and history of Claude Code
}

// Claude Code and Node.js 24 in the managed image. No forge is opened: the
// project goes in and out with Git over SSH (no GitHub, no token).
sandbox: mise.#Sandbox &
    (agentic.claude & {#state: volumes.claude}).#use &
    (lang.node & {#version: "24"}).#use &
{
    // Nothing of the Mac is mounted here: no folder, no file, no SSH key.
    mounts: "/home/agent/work": volumes.work

    #mise: {
        git: {name: "Your Name", email: "you@example.com"}
        packages: libatomic: true // Node.js 24 needs it at run time
    }
}
```

Replace `Your Name` and `you@example.com`. Change `#version` if your project needs another Node version.

What the sandbox gets: two volumes that live under `~/.microsandbox/volumes/`, not your project. Outbound access only to Claude's hosts and `registry.npmjs.org`. No SSH agent or signing key, so your `~/.ssh` keys are never reachable.

## What to type, in order

Run these in the Mac Terminal. "In the sandbox" means the shell that `la-boiste ssh` opens.

1. Check the file and read the plan. Neither starts anything:
   ```sh
   cd ~/fastify-sandbox
   la-boiste check
   la-boiste plan
   ```
   I ran both on this file. `check` passes. `plan` shows the two volumes and the four hosts, with no Mac mounts.
2. Start it, then answer `y`. The first build takes a few minutes:
   ```sh
   la-boiste start
   ```
3. Check the isolation and sign in to Claude Code:
   ```sh
   la-boiste ssh fastify-api
   curl -sS https://example.org/     # expect: Could not resolve host
   claude                            # open the URL in the Mac browser, paste the code
   /exit
   exit
   ```
4. Prepare the project on the Mac. Git sends only committed files, so an uncommitted `.env` never reaches the sandbox:
   ```sh
   cd ~/my-api
   git init -b main                  # skip if it is already a repository
   printf 'node_modules/\n.env\n' >> .gitignore
   git add . && git commit -m "First version"
   git ls-files | grep -i -E '\.env|secret|token|\.pem$' || echo "nothing suspicious"
   ```
5. Create the bare repository in the sandbox and push your project to it:
   ```sh
   la-boiste ssh fastify-api -- git init --bare /home/agent/work/api.git
   GIT_SSH_COMMAND="ssh -F $HOME/.local/state/la-boiste/fastify-api/ssh_config" git push ssh://fastify-api/home/agent/work/api.git main
   ```
   Replace `main` if your branch has another name.
6. Clone it in the sandbox, install, and start Claude Code:
   ```sh
   la-boiste ssh fastify-api
   git clone -b main ~/work/api.git ~/work/api
   cd ~/work/api && npm install
   claude
   ```
   Ask Claude Code to work on a new branch, for example `agent-work`.
7. Run the API and view it in the Mac browser. Open a second Mac Terminal and forward the port:
   ```sh
   la-boiste ssh fastify-api -L 3000:localhost:3000
   # in that sandbox shell:
   cd ~/work/api && npm run dev      # or your start script
   ```
   Open `http://localhost:3000`. Change `3000` in both places if your server uses another port.
8. Get the agent's work back. In the sandbox, run `git push origin agent-work`. On the Mac, stay on `main` and fetch:
   ```sh
   cd ~/my-api && git switch main
   GIT_SSH_COMMAND="ssh -F $HOME/.local/state/la-boiste/fastify-api/ssh_config" git fetch --no-tags ssh://fastify-api/home/agent/work/api.git agent-work:agent-work
   git log -p main..agent-work
   ```
   Read the diff, especially `package.json` scripts and dependencies, `.vscode/`, `.envrc` and Git hooks. These can run code on your Mac. When you are satisfied, run `git merge agent-work`.
9. Stop: type `exit` in the sandbox, then `la-boiste stop fastify-api`. The project and the Claude sign-in persist.

Commands with `la-boiste ssh fastify-api -- ...` work from any folder.

**Do not open** `~/.microsandbox/volumes/fastify-api_work/` on the Mac with Finder, Git or an editor. The docs warn that the agent can write files there that run code on your Mac. If you want a copy without Git, the docs allow a tar copy into an **empty** folder, but fetch with Git is safer for untrusted code.

## Gaps I did not verify

- I did not run `start`, the sign-in, `npm install` or the Fastify server. I ran `check` and `plan` only.
- Not known: whether the `la-boiste ssh` shell gets the Node CA variable that `lang.node` sets. If `npm install` fails with `SELF_SIGNED_CERT_IN_CHAIN`, this is the likely cause.
- Not known: whether the Claude sign-in survives a new `la-boiste ssh`.
- Not known: the Fastify port forward. The docs verified it only with a Python server.
- The agent can read its own Claude sign-in token, and can send data to the four allowed hosts. Do not put secrets in the repository.
- This is pre-1.0 software, tested on one Apple Silicon Mac.

--- LOG ---

Files read:
- README.md (compatibility, requirements, install, quick start, what stays open, update)
- docs/getting-started.md (all steps)
- docs/configuration.md (all)
- docs/sandbox/how-to-work-on-a-project.md (all)
- docs/security-model.md (volumes and Host files, configuration file, SSH rows, persistence rows, plus a grep)
- docs/sandbox/reference.md (volume kinds, lifetime, Host files, Node.js of a harness, plus a grep)
- docs/cli/commands.md (check, plan, ssh, files in and out with no forge, build, rebuild, remove, plus a grep)
- docs/cli/how-to-install.md (msb install verification, update section)
- docs/sandbox/how-to-sign-in-to-claude-code.md (permission modes)
- docs/boiste-library.md (lang products, Node notes, product rules)
- docs/verification.md (grep only, for the Node and CA rows)
- docs/agent-guide.md: not read. A `head -300` command output was saved to a file I did not open.
- bin/lb: `--version`, `--help`, `check` and `plan` on assist/ana/Boistefile.cue. No `start`.

Hesitations, guesses and corrections:
- Output path: the request named tmp.YOpCt2aXY8/assist/ana.md, but the operator rule limits writes to round-1/assist/ana/. I wrote to assist/ana/ana.md.
- The binary is `lb`, but its help and the docs say `la-boiste`. I used `lb` for checks and `la-boiste` in the user's commands.
- First idea: a live bind mount of a Mac folder. The docs say la boiste never mounts a Host folder, so I changed the plan to a Git round trip and said so first.
- I chose `lang.node` with `libatomic` over the getting-started file, because the docs say the Node image needs `libatomic` and the CA variable. Whether the `ssh` shell gets that variable is not known, so I flagged it.
- I guessed Node 24 (the harness default) and port 3000 (the Fastify default). Both are placeholders.
- My `check` command piped into `head`, so `$?` showed head's exit code. I relied on the "Result" line.
- Fastify port forward and sign-in over `ssh` are untested; flagged as not known.

# Claude Code on your Fastify API, in la boiste

## Short answer

la boiste runs Claude Code in a MicroVM. The sandbox sees none of your Mac folders and none of your SSH keys. **It cannot show the agent's changes live in your project folder the way a Docker Compose bind mount does.** The docs say so on purpose: la boiste never mounts a folder of the Host, because the agent could write files there that run code on your Mac. The workflow is a Git round trip instead: your project goes in with `git push`, the agent's work comes back with `git fetch`, and you merge it when you have read it.

## What to install

On an Apple Silicon Mac, with about 12 GB of free disk space and an Internet connection (an 8 GB Mac is not known to work):

1. **msb 0.8.5**, the microVM engine. Verify and install it (the docs' verified route):

   ```sh
   cd "$(mktemp -d)"
   gh release download v0.8.5 -R superradcompany/microsandbox -p install.sh
   gh release verify-asset v0.8.5 install.sh -R superradcompany/microsandbox
   sh install.sh --version 0.8.5
   ```

   This needs the [GitHub CLI](https://cli.github.com) (`gh`). Without `gh`, use the `curl ... | sh -s -- --version 0.8.5` line of the README, after reading the script. The script puts `msb` in `~/.local/bin`. Add that folder to your `PATH` (`echo 'export PATH="$HOME/.local/bin:$PATH"' >> ~/.zprofile`), then open a new terminal.

2. **la boiste (the `la-boiste` command)**: download the latest `darwin-arm64` release from the [releases page](https://github.com/axnic/la-boiste/releases), check it against `checksums.txt` with `shasum -a 256 --ignore-missing -c checksums.txt` (the output must end with `OK`), and move the binary to `~/.local/bin/`. The README has the exact commands.

3. **git**, from the Xcode command line tools (`git --version` prompts you if missing). `ssh` is already on macOS.

4. A **Claude account** that can use Claude Code.

You do not install Node.js or npm on the Mac. The sandbox has them.

Check: `msb --version`, `la-boiste --version` and `git --version` each print a version.

## The configuration file

I wrote it to `assist/ana/Boistefile.cue`. Put your own copy in a **separate folder**, not in the project, so it never ends up in your Git history:

```sh
mkdir -p ~/fastify-sandbox
```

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
// npm reaches the public registry, which stays open with no #registries.
sandbox: mise.#Sandbox &
    (agentic.claude & {#state: volumes.claude}).#use &
    (lang.node & {#version: "24"}).#use &
{
    // Nothing of the Mac is mounted here: no folder, no file, no SSH key.
    mounts: "/home/agent/work": volumes.work

    #mise: {
        // The name and email of the commits made in the sandbox.
        git: {name: "Your Name", email: "you@example.com"}

        // Node.js 24 needs this apk package at run time (see boiste-library.md).
        packages: libatomic: true
    }
}
```

Replace `Your Name` and `you@example.com`. Use the Node version of your project in `#version` if it differs (the Node docs warn that a prefix such as `"24"` does not pin an exact version).

What this file does and does not give the sandbox:

- **Mounted from the Mac:** nothing. The sandbox gets two volumes that live under `~/.microsandbox/volumes/`, not your project.
- **Network:** Claude's hosts (`api.anthropic.com`, `claude.ai`, `platform.claude.com`) and `registry.npmjs.org`. Everything else does not resolve. `plan` confirms this list.
- **SSH:** no SSH agent and no signing key, so the sandbox cannot use your `~/.ssh` keys. The SSH connection that the commands below use is a key that la boiste creates in its own state folder.

## What to type, in order

Run these in the Mac Terminal. "In the sandbox" means the shell that `la-boiste ssh` opens.

1. Check the file, then read the plan. Neither starts anything:

   ```sh
   cd ~/fastify-sandbox
   la-boiste check
   la-boiste plan
   ```

   `check` should end with `fastify-api is ready: la-boiste start`. `plan` should end with `Plan: 3 to add, 0 to change, 0 to remove, 1 to build.` I ran both on the file: `check` passes, and `plan` shows the two volumes and the four hosts above (the offline run had no `start`).

2. Start the environment. Answer `y` to the question. The first build takes a few minutes:

   ```sh
   la-boiste start
   ```

3. Open a shell in the sandbox and check the isolation and Claude Code's sign-in:

   ```sh
   la-boiste ssh fastify-api
   curl -sS https://example.org/     # expect: Could not resolve host
   claude                            # open the URL in the Mac browser, paste the code
   /exit
   exit
   ```

4. Prepare the project on the Mac. Run these in your project folder (`~/my-api` here, use your own path). Git sends only **committed** files, so an uncommitted `.env` never reaches the sandbox:

   ```sh
   cd ~/my-api
   git init -b main                      # skip if it is already a repository
   printf 'node_modules/\n.env\n' >> .gitignore
   git add . && git commit -m "First version"
   git ls-files | grep -i -E '\.env|secret|token|\.pem$' || echo "nothing suspicious"
   ```

   If `git` asks who you are, run the two `git config --global` commands it shows.

5. Create the bare repository in the sandbox, then push the project to it:

   ```sh
   la-boiste ssh fastify-api -- git init --bare /home/agent/work/api.git
   cd ~/my-api
   GIT_SSH_COMMAND="ssh -F $HOME/.local/state/la-boiste/fastify-api/ssh_config" git push ssh://fastify-api/home/agent/work/api.git main
   ```

   If your branch is not `main`, use `git branch --show-current` and replace the name.

6. Clone it inside the sandbox, install the dependencies and start Claude Code:

   ```sh
   la-boiste ssh fastify-api
   git clone -b main ~/work/api.git ~/work/api
   cd ~/work/api
   npm install
   claude
   ```

   Ask Claude Code to work on a new branch, for example: `Create the branch agent-work. ... Commit your changes.`

7. Run the API and open it in the Mac browser. Open a **second** Mac Terminal window and forward the port. Then, in the sandbox of that window, start the server:

   ```sh
   la-boiste ssh fastify-api -L 3000:localhost:3000
   # in that sandbox shell:
   cd ~/work/api && npm run dev      # or the start script of your project
   ```

   Open `http://localhost:3000` on the Mac. Change `3000` in both places if your server uses another port. This port forward is verified with a Python server only; the Fastify case is not known.

8. Get the agent's work back. In the sandbox, in `~/work/api`, push the branch:

   ```sh
   git push origin agent-work
   ```

   On the Mac, fetch it into your project. **Stay on `main`** (`git fetch` refuses to update the checked-out branch):

   ```sh
   cd ~/my-api
   git switch main
   GIT_SSH_COMMAND="ssh -F $HOME/.local/state/la-boiste/fastify-api/ssh_config" git fetch --no-tags ssh://fastify-api/home/agent/work/api.git agent-work:agent-work
   git log -p main..agent-work
   ```

   Read the diff. Pay attention to changes in `package.json` (`scripts`, new dependencies), `.vscode/`, `.envrc` and Git hooks, since these can run code on the Mac. When you are satisfied, run `git merge agent-work`. Your changes then sit in your normal project, where you commit them with your own Git identity.

9. Stop when you are done:

   ```sh
   exit                              # leave the sandbox shell
   la-boiste stop fastify-api
   ```

   The next `la-boiste start` keeps the project and the Claude sign-in. Run `la-boiste remove fastify-api` only when you want the sandbox and its state gone; `remove` keeps the volumes, so `la-boiste volume rm` deletes those too.

Running `la-boiste ssh fastify-api -- ...` works from any folder, so step 5 and step 8 do not need the `~/fastify-sandbox` folder.

## Where your files live, and what you can see

- The agent's work lives in the volume `work`, under `~/.microsandbox/volumes/fastify-api_work/`. **Do not open that folder on the Mac** with Finder, `git`, or an editor. The docs call it out: a file the agent writes there can run code on your Mac.
- If you want a copy of the files without Git, the docs allow a tar copy into an **empty** folder, for example `la-boiste ssh fastify-api -- sh -c 'cd ~/work/api && tar -c .' | tar -x -C ~/api-preview`. Git fetch is preferred for untrusted code, because you get history and a reviewable diff.

## Known gaps and what I did not verify

- I did not run `la-boiste start`, the sign-in, `npm install`, or the Fastify server. I ran `check` and `plan` on the file only.
- Not known: that the `la-boiste ssh` shell gets the Node CA variable that `lang.node` sets. If `npm install` fails with a certificate error (`SELF_SIGNED_CERT_IN_CHAIN`), the library notes say the login shell lost that variable in a test. Check it before you rely on `npm install` inside `la-boiste ssh`.
- Not known: that the sign-in survives a new `la-boiste ssh`.
- The sandbox can send data to the four allowed hosts. The Claude sign-in token is readable by the agent (see the security model). Use a repository with no secret in it.
- Claude Code asks before it edits or runs commands by default. The docs do not choose a permission mode for you.
- This is pre-1.0 software tested on one Apple Silicon Mac.

--- LOG ---

Files read:
- /var/folders/.../round-1/repo/README.md (compatibility, requirements, install, quick start, what stays open, update)
- repo/docs/getting-started.md (all steps, 1-11)
- repo/docs/configuration.md (full)
- repo/docs/sandbox/how-to-work-on-a-project.md (full)
- repo/docs/security-model.md (volumes and Host files, configuration file, SSH key rows, persistence rows, grep of others)
- repo/docs/sandbox/reference.md (volume kinds, volume lifetime, Host files, Node.js of a harness; grep of others)
- repo/docs/cli/commands.md (check, plan, ssh, "Files and code in and out with no forge", build, rebuild, remove; grep of others)
- repo/docs/cli/how-to-install.md (verify the msb install script; update section)
- repo/docs/sandbox/how-to-sign-in-to-claude-code.md (permission modes)
- repo/docs/boiste-library.md (lang products table, lang.node notes, product rules)
- repo/docs/verification.md (grep for Node and CA rows only)
- repo/docs/agent-guide.md: not read in full; the pipe to `head -300` returned a saved file I did not open.
- bin/lb: ran `--version`, `--help`, `check` and `plan` on assist/ana/Boistefile.cue. No `start`.

Hesitations, guesses and corrections:
- Requested output path: the request asked for tmp.YOpCt2aXY8/assist/ana.md, but the operator's rule limits writes to round-1/assist/ana/. I wrote to round-1/assist/ana/ana.md and did not write to the tmp path.
- The binary is named `lb`, but its help and the docs say `la-boiste`. I used `lb` for my checks and `la-boiste` in the user's commands.
- My first idea was a live bind mount of a Mac folder. The docs (security-model, how-to-work-on-a-project) say la boiste never mounts a folder of the Host. I corrected the plan to a Git round trip and said so up front.
- I chose the lang.node product and `packages: libatomic: true` over the getting-started file. The docs say the Node image needs `libatomic` and that the CA variable is set in `env`. Whether the `la-boiste ssh` shell gets that variable is not known, so I flagged it.
- I guessed the Node version (24, the harness default) and the port (3000, the Fastify default). Both are placeholders for the user to change.
- The `check` command ran with `| head`, so `$?` showed head's exit code. I relied on the "Result" line instead.
- The Fastify port forward and the sign-in in an `ssh` session are untested; flagged as not known.

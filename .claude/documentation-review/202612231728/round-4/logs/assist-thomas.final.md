The setup is ready and checked. Nothing is started yet, and the sign-in, `npm install`, the preview and the Git transfers are not tested.

# Claude Code on your website, in a sandbox: setup

Claude Code runs in a small virtual machine (the sandbox). The sandbox cannot see your Mac folders. Your website goes in by Git, so your other files stay untouched.

The configuration file passed `la-boiste check` (8 checks passed, 1 skipped). `la-boiste plan` shows 3 things to add and 1 image to build. The file is at `assist/thomas/Boistefile.cue`.

## What you install

1. **msb 0.8.5**, the engine that runs the virtual machine (Apple Silicon Mac only).
2. **la-boiste**, the command you type.
3. **git**. macOS installs it with the command line developer tools. You do not need Node.js or npm on the Mac: they run in the sandbox.

Install them as described in the [README, section Install](../repo/README.md#install). At the end, `msb --version`, `la-boiste --version` and `git --version` must each print a version before you go on.

## The configuration file

It goes in its own folder, `~/mon-site-sandbox`, not in your website folder.

```cue
package lb

import (
    "list"
    "la-boiste.dev/boiste"
)

name: "mon-site"

volumes: {
    work:   {kind: "dir"} // a copy of the project, made with Git
    claude: {kind: "dir"} // sign-in and history of Claude Code
}

sandbox: {
    (boiste.claude.#use & {#state: volumes.claude}).out
    mounts: "/home/agent/work": volumes.work
    image: from: mise: git: {name: "Your Name", email: "you@example.com"}
    allowOutbound: list.Concat([boiste.claude.outbounds, boiste.mise.npm])
    image: build: allowOutbound: list.Concat([boiste.mise.base, boiste.mise.npm])
}
```

Before you start, replace `Your Name` and `you@example.com` with your own name and email. Otherwise the commits made by Claude Code carry these placeholders.

To create the file in Terminal, paste the block above between `cat > Boistefile.cue <<'EOF'` and `EOF`, after `mkdir -p ~/mon-site-sandbox && cd ~/mon-site-sandbox`. The same file, with comments, is at `assist/thomas/Boistefile.cue`.

## What to type, in order

**A. Put the website under Git (once, on the Mac)**

```sh
cd ~/my-site                       # replace with the folder of your website
git init -b main
printf 'node_modules/\n.env\n' >> .gitignore
git add . && git commit -m "First version"
```

If Git asks who you are, run the two `git config --global` commands it shows, then the commit again.

**B. Check, then start**

```sh
cd ~/mon-site-sandbox
la-boiste check                    # must end with "ready"
la-boiste plan                     # must end with "Plan: 3 to add, 0 to change, 0 to remove, 1 to build."
la-boiste start                    # read the changes, answer y
```

The first start builds the image, which takes some minutes. If macOS asks for the keychain password for `dev.microsandbox.managed-secret`, click **Always Allow**.

**C. Sign in to Claude Code (once)**

```sh
la-boiste ssh                      # you are now in the sandbox
claude                             # open the URL it shows in your browser, paste the code back
exit                               # back to the Mac
```

**D. Copy the website into the sandbox**

```sh
la-boiste ssh mon-site -- git init --bare /home/agent/work/site.git
cd ~/my-site
GIT_SSH_COMMAND="ssh -F $HOME/.local/state/la-boiste/mon-site/ssh_config" git push ssh://mon-site/home/agent/work/site.git main
la-boiste ssh mon-site
```

In the sandbox:

```sh
git clone ~/work/site.git ~/work/site
cd ~/work/site
npm install
claude
```

Ask Claude Code to work on a new branch, for example: `Create the branch agent-work. Make the title of the home page bigger. Commit your changes.`

**E. See the website in your browser (optional)**

In a second Terminal window on the Mac:

```sh
la-boiste ssh mon-site -L 5173:localhost:5173
```

In the sandbox: `cd ~/work/site && npm run dev`, then open `http://localhost:5173`. If the server shows another port, use it in both places of the `-L` option. Stop the server with Ctrl-C.

**F. Get the work back**

In the sandbox, in `~/work/site`: `git push origin agent-work`. On the Mac:

```sh
cd ~/my-site
GIT_SSH_COMMAND="ssh -F $HOME/.local/state/la-boiste/mon-site/ssh_config" git fetch --no-tags ssh://mon-site/home/agent/work/site.git agent-work:agent-work
git log -p main..agent-work        # read the changes first
git merge agent-work               # only if you want to keep them
```

Read the changes before you run them. A change to `package.json` can run code at the next `npm install`.

**G. Stop**

In the sandbox, run `exit`. On the Mac: `la-boiste stop mon-site`. The next `la-boiste start` in `~/mon-site-sandbox` does not rebuild the image, and the project stays.

## Things to know

- **Do not open the volume folder** `~/.microsandbox/volumes/mon-site_work/` on the Mac (Finder, an editor, Git). The agent can write files there that run code on your Mac.
- **Reachable hosts**: Claude (`api.anthropic.com`, `claude.ai`, `platform.claude.com`) and the npm registry. Anything else is refused. To add one, see [How to allow a domain](../repo/docs/sandbox/how-to-allow-a-domain.md).
- **Not tested**: the sign-in staying after a new `la-boiste ssh`, the port forward, and `npm install` of your packages. The docs expect the sign-in to stay; if Claude asks again, sign in again.
- **GitHub instead**: if your website is on GitHub, the steps change (a token and a credential helper). See [How to work on one of your projects](../repo/docs/sandbox/how-to-work-on-a-project.md). I did not set that up, since you did not say you use GitHub.

--- LOG ---

Files read (under `repo/` unless noted):
- `bin/lb` (wrapper script)
- `README.md` (Install, Quick start, What it protects, Requirements)
- `docs/getting-started.md` (full tutorial)
- `docs/sandbox/how-to-work-on-a-project.md` (full)
- `docs/configuration.md` (first ~300 lines)
- `docs/agent-guide.md` (lines 1-200)
- `docs/cli/commands.md` (lines 1-60 and 531-600)
- `docs/boiste-library.md` (grep for claude, npm, mise)
- `docs/sandbox/reference.md` (grep for Node, CA)
- `examples/quickstart/README.md`
- `internal/config/boiste/mise.cue` (grep for npm)
- `internal/config/boiste/claude.cue` (grep for outbounds)

Commands run: `bin/lb check` and `bin/lb plan` in `assist/thomas`, and `check` on a pasted copy of the compact config. Nothing was started or installed. The only file written in `assist/thomas` is `Boistefile.cue`. The answer was written to `/tmp/lb-dr-runner/out-202612231728-4/assist/thomas.md`.

Hesitations, guesses and corrections:
- Git identity: I wrote the placeholders `Your Name` and `you@example.com` because I could not ask you here; the answer says to replace them.
- The name `mon-site` and the folder `~/mon-site-sandbox` are my choices; the docs use `first-sandbox` as an example.
- I chose no forge (Git between your Mac and the sandbox) because you did not say you use GitHub; the GitHub path is noted, not set up.
- The `la-boiste ssh <name>` form comes from the no-forge section of `commands.md`; I used `mon-site` throughout, matching the config `name`.
- Port 5173 comes from the tutorial's Vite example; your site may use another port.
- My first draft of the paste block had a `...` placeholder; I replaced it with the full file and re-ran `check` on that pasted copy.
- The sign-in persistence and the port forward are documented as not verified; the answer keeps that caveat.
- I did not start the sandbox, so `npm install`, the sign-in, the preview and both Git transfers are untested.

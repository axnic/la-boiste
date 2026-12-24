# Claude Code on your website, in a sandbox: setup

Claude Code runs in a small virtual machine (the sandbox). The sandbox cannot see your Mac folders. Your website goes in by Git. Nothing else on your Mac is shared with it, so your other files stay untouched.

The configuration file is ready and checked: `la-boiste check` passed (8 checks, 1 skipped) and `la-boiste plan` shows 3 things to add and 1 image to build, with no change to your Mac files. It is in `assist/thomas/Boistefile.cue`. The steps below are not run yet: nothing is started, and the sign-in, `npm install`, the preview and the Git transfers are not tested here.

## What you install

1. **msb 0.8.5**, the engine that runs the virtual machine (Apple Silicon Mac only).
2. **la-boiste**, the command you type.
3. **git**. macOS installs it with the command line developer tools. You do not need Node.js or npm on the Mac: they run in the sandbox.

Install them as described in the [README, section Install](../repo/README.md#install). At the end, `msb --version`, `la-boiste --version` and `git --version` must each print a version before you go on.

## The configuration file

It goes in its own folder, not in your website folder. The folder `~/mon-site-sandbox` holds only this file.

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
    // Claude Code in the image. Its sign-in stays in the volume "claude".
    (boiste.claude.#use & {#state: volumes.claude}).out

    // Only the volume "work" is mounted. No folder of the Mac is visible.
    mounts: "/home/agent/work": volumes.work

    // Name and email of the commits made in the sandbox. Replace them.
    image: from: mise: git: {name: "Your Name", email: "you@example.com"}

    // The sandbox reaches only Claude, and the npm registry for "npm install".
    allowOutbound: list.Concat([boiste.claude.outbounds, boiste.mise.npm])

    // The image build reaches only the Wolfi base and npm.
    image: build: allowOutbound: list.Concat([boiste.mise.base, boiste.mise.npm])
}
```

Before you start, replace `Your Name` and `you@example.com` with your own name and email. Otherwise the commits made by Claude Code carry these placeholders.

Create the file with these commands in Terminal. Paste the whole block between the two `EOF` lines, with your name and email already replaced:

```sh
mkdir -p ~/mon-site-sandbox && cd ~/mon-site-sandbox
cat > Boistefile.cue <<'EOF'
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
EOF
```

The same file, with comments, is at `assist/thomas/Boistefile.cue`. The commands above drop the comments only.

## What to type, in order

**Part A: put the website under Git (once, on the Mac)**

```sh
cd ~/my-site                       # replace with the folder of your website
git init -b main
printf 'node_modules/\n.env\n' >> .gitignore
git add . && git commit -m "First version"
```

If Git asks who you are, run the two `git config --global` commands that it shows, then the commit again. `.env` (passwords) and `node_modules` stay out of Git.

**Part B: check, then start the sandbox**

```sh
cd ~/mon-site-sandbox
la-boiste check                    # must end with "ready"
la-boiste plan                     # must end with "Plan: 3 to add, 0 to change, 0 to remove, 1 to build."
la-boiste start                    # read the changes, answer y
```

The first start builds the image, which takes some minutes. If macOS asks for the keychain password for `dev.microsandbox.managed-secret`, click **Always Allow**.

**Part C: sign in to Claude Code (once)**

```sh
la-boiste ssh                      # you are now in the sandbox
claude                             # open the URL it shows in your browser, paste the code back
exit                               # back to the Mac
```

**Part D: copy the website into the sandbox**

```sh
la-boiste ssh mon-site -- git init --bare /home/agent/work/site.git
cd ~/my-site
GIT_SSH_COMMAND="ssh -F $HOME/.local/state/la-boiste/mon-site/ssh_config" git push ssh://mon-site/home/agent/work/site.git main
```

Then open a shell in the sandbox and get the copy, and install the packages:

```sh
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

**Part E: see the website in your browser (optional)**

Open a second Terminal window on the Mac:

```sh
la-boiste ssh mon-site -L 5173:localhost:5173
```

In the sandbox: `cd ~/work/site && npm run dev`, then open `http://localhost:5173` in your browser. If `npm run dev` shows another port, use that port in both places of the `-L` option. Stop the server with Ctrl-C.

**Part F: get the work back**

In the sandbox, in `~/work/site`: `git push origin agent-work`. On the Mac:

```sh
cd ~/my-site
GIT_SSH_COMMAND="ssh -F $HOME/.local/state/la-boiste/mon-site/ssh_config" git fetch --no-tags ssh://mon-site/home/agent/work/site.git agent-work:agent-work
git log -p main..agent-work        # read the changes first
git merge agent-work               # only if you want to keep them
```

Read the changes before you run them. A change to `package.json` can run code at the next `npm install`.

**Part G: stop**

In the sandbox, run `exit`. On the Mac: `la-boiste stop mon-site`. The next `la-boiste start` (in `~/mon-site-sandbox`) does not build the image again, and the project stays.

## Things to know

- **Do not open the volume folder** `~/.microsandbox/volumes/mon-site_work/` on the Mac (Finder, an editor, Git). The agent can write files there that run code on your Mac.
- **Hosts that the sandbox reaches** are Claude (`api.anthropic.com`, `claude.ai`, `platform.claude.com`) and the npm registry. Anything else is refused. To add one, see [How to allow a domain](../repo/docs/sandbox/how-to-allow-a-domain.md).
- **Not tested**: the sign-in staying after a new `la-boiste ssh`, the port forward, and `npm install` of your packages. Documentation says the sign-in should stay; if Claude asks you again, sign in again.
- **Using GitHub instead**: if your website is on GitHub, the steps change (a token and a credential helper). See [How to work on one of your projects](../repo/docs/sandbox/how-to-work-on-a-project.md). I did not set it up, since you did not say you use GitHub.

--- LOG ---

Files read (under `repo/` unless noted):
- `bin/lb` (wrapper script)
- `README.md` (Install, Quick start, What it protects, Requirements)
- `docs/getting-started.md` (full tutorial: config, check, plan, start, ssh, copy in and out)
- `docs/sandbox/how-to-work-on-a-project.md` (full)
- `docs/configuration.md` (first ~300 lines)
- `docs/agent-guide.md` (lines 1-200: protocol, rules, catalog, helpers)
- `docs/cli/commands.md` (lines 1-60 and 531-600: global options, environment name, ssh, files in and out with no forge)
- `docs/boiste-library.md` (grep for claude, npm, mise)
- `docs/sandbox/reference.md` (grep for Node, CA)
- `examples/quickstart/README.md`
- `internal/config/boiste/mise.cue` (grep for npm)
- `internal/config/boiste/claude.cue` (grep for outbounds)

Commands run: `bin/lb check` and `bin/lb plan` in `assist/thomas` (no start, no install, nothing written except `Boistefile.cue`).

Hesitations, guesses and corrections:
- Git identity: I wrote the placeholders `Your Name` and `you@example.com` because I could not ask you here; the answer says to replace them.
- The environment name `mon-site` and the separate folder `~/mon-site-sandbox` are my choices; the docs use `first-sandbox` as an example.
- I chose no forge (Git between your Mac and the sandbox) because you did not say you use GitHub; the GitHub path is noted, not set up.
- The `la-boiste ssh <name>` form is taken from the no-forge section of `commands.md`; I used the name `mon-site` throughout, matching the config `name`.
- Port 5173 comes from the tutorial's Vite example; your site may use another port, which the answer says to adjust.
- The sign-in persistence and the port forward are documented as not verified; I kept that in the answer instead of claiming them.
- I did not start the sandbox, so `npm install`, the sign-in, the preview and both Git transfers are untested.

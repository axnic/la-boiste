# Set up Claude Code on your website with la boiste

Claude Code will run in a sandbox: a small virtual machine on your Mac. The sandbox cannot see your Mac's folders. It gets a copy of your site through Git, and it reaches only Claude and the npm registry. Your other files are not touched.

Two things change in your site folder, and nothing else: a `.git` folder is created (the Git history), and a line is added to `.gitignore` if the file exists. Keep the configuration file in its own folder, as below, not inside your site.

## 1. What to install

You need an Apple Silicon Mac (M1, M2, M3 or later) with at least 8 GB of memory, about 12 GB of free disk space, and an internet connection. Check the chip with `uname -m`: it must print `arm64`. The project is tested on this kind of Mac only, with msb 0.8.5.

Install three things, in this order:

1. **msb 0.8.5**, the virtual-machine engine. Paste this in Terminal (Applications > Utilities > Terminal):

   ```sh
   curl -fsSL https://install.microsandbox.dev | sh -s -- --version 0.8.5
   ```

2. **Put msb in your PATH.** msb goes to `~/.local/bin`, which macOS does not add by itself:

   ```sh
   echo 'export PATH="$HOME/.local/bin:$PATH"' >> ~/.zprofile
   export PATH="$HOME/.local/bin:$PATH"
   ```

3. **la-boiste**, the command that runs the sandbox. Paste this block as one piece:

   ```sh
   cd "$(mktemp -d)"
   TAG=$(curl -fsSL -o /dev/null -w '%{url_effective}' https://github.com/axnic/la-boiste/releases/latest | sed 's#.*/##')
   curl -fsSLO https://github.com/axnic/la-boiste/releases/download/$TAG/la-boiste-$TAG-darwin-arm64.tar.gz
   curl -fsSLO https://github.com/axnic/la-boiste/releases/download/$TAG/checksums.txt
   shasum -a 256 --ignore-missing -c checksums.txt
   tar -xzf la-boiste-$TAG-darwin-arm64.tar.gz
   mkdir -p ~/.local/bin && mv la-boiste ~/.local/bin/ && cd
   ```

   The line `shasum ... -c` must end with `OK`. If it does not, stop and do not continue.

Check the three tools. Open a **new** Terminal window, then run:

```sh
msb --version
la-boiste --version
git --version
```

Each one must print a version. `msb` must say 0.8.5. If `git` opens a window asking to install developer tools, click **Install**, wait, then run it again.

You also need a Claude account that can use Claude Code.

## 2. The configuration file

Make a folder for the sandbox next to your site, not inside it, and write the file. Replace `Your Name` and `you@example.com` in the file first (they become the author of the commits the agent makes).

```sh
mkdir ~/my-site-sandbox && cd ~/my-site-sandbox
```

Then create `~/my-site-sandbox/Boistefile.cue` with this content. The complete file is also in `assist/thomas/Boistefile.cue`:

```cue
package lb

import (
    "list"
    "la-boiste.dev/boiste"
)

name: "my-site"

volumes: {
    work:   {kind: "dir"} // the copy of your site, made with Git
    claude: {kind: "dir"} // sign-in and history of Claude Code
}

sandbox: {
    // Claude Code in the image. Its sign-in stays in the volume "claude".
    (boiste.claude.#use & {#state: volumes.claude}).out
    mounts: "/home/agent/work": volumes.work

    // Name and email of the commits made in the sandbox. Replace them.
    image: from: mise: git: {name: "Your Name", email: "you@example.com"}

    // The sandbox reaches only Claude and the npm registry (for "npm install").
    allowOutbound: list.Concat([boiste.claude.outbounds, boiste.mise.npm])

    // The build of the image reaches only these hosts.
    image: build: allowOutbound: list.Concat([boiste.mise.base, boiste.mise.npm])
}
```

The easiest way: open TextEdit, choose **Format > Make Plain Text**, paste the content above, and save it as `Boistefile.cue` in the `my-site-sandbox` folder. Make sure it is not saved as `Boistefile.cue.txt`. Then, in the same folder, check that the file name is right with `ls`.

## 3. What to type, in order

Every command below runs in Terminal. Lines that start with `cd` change the folder.

**Step A: check the configuration (changes nothing).**

```sh
cd ~/my-site-sandbox
la-boiste check
```

The result must end with `my-site is ready: la-boiste start`. A `✗` line shows what to fix.

**Step B: read the plan (changes nothing).**

```sh
la-boiste plan
```

The last line must be `Plan: 3 to add, 0 to change, 0 to remove, 1 to build.` The list of hosts must be `api.anthropic.com`, `claude.ai`, `platform.claude.com` and `registry.npmjs.org`. If it differs, stop.

**Step C: start the sandbox.**

```sh
la-boiste start
```

Answer `y` when it asks `Validate ... [y/N]`. The first start builds the image and takes several minutes. If macOS asks for the keychain password of `dev.microsandbox.managed-secret`, click **Always Allow**.

**Step D: make your site a Git repository (in your site folder).**

```sh
cd ~/my-site
git init -b main
printf 'node_modules/\n.env\n' >> .gitignore
git add . && git commit -m "First version"
```

Replace `~/my-site` with your real folder name. If `git` asks who you are, run the two `git config --global user.name` and `git config --global user.email` commands it shows, then commit again. If the folder is already a Git repository, skip this step, and check that `node_modules/` is ignored.

`.env` (your passwords) and `node_modules` stay out of Git. Do not put a password in the site folder: the agent can read everything in it.

**Step E: send the copy into the sandbox.** This is the only way code goes in: the sandbox has no access to your Mac folders.

```sh
la-boiste ssh my-site -- git init --bare /home/agent/work/site.git
cd ~/my-site
GIT_SSH_COMMAND="ssh -F $HOME/.local/state/la-boiste/my-site/ssh_config" git push ssh://my-site/home/agent/work/site.git main
```

If your branch is not called `main`, replace `main` in both places (`git branch --show-current` shows it).

**Step F: open the sandbox and start Claude Code.**

```sh
la-boiste ssh my-site
```

Inside the sandbox (the prompt changes; you are now the user `agent`):

```sh
git clone -b main ~/work/site.git ~/work/site
cd ~/work/site
npm install
claude
```

The first time, Claude shows a web address. Open it in your Mac browser, accept, and paste the code it shows back into Terminal if asked. Then type `/exit` to leave Claude Code, and `exit` to leave the sandbox.

To ask Claude Code for changes, start it again with `claude` in `~/work/site`. A good first request: `Create the branch agent-work. Make the title of the home page bigger. Commit your changes.`

**Step G: see the website on your Mac (optional).** Open a second Terminal window:

```sh
la-boiste ssh my-site -L 5173:localhost:5173
```

In that session:

```sh
cd ~/work/site
npm run dev
```

Open `http://localhost:5173` in your browser. If `npm run dev` prints another port, use that port in the `-L` option and in the address. Stop the server with Ctrl-C.

**Step H: get the agent's work back to your Mac.** In the sandbox, in `~/work/site`:

```sh
git push origin agent-work
```

On your Mac, in `~/my-site`:

```sh
GIT_SSH_COMMAND="ssh -F $HOME/.local/state/la-boiste/my-site/ssh_config" git fetch ssh://my-site/home/agent/work/site.git agent-work:agent-work
git log -p main..agent-work
```

`git log -p` shows every change before you use it. Your site is not changed until you merge: `git switch agent-work` to try it, or `git switch main` then `git merge agent-work` to keep it. Read the changes to `package.json` (the `scripts` section and new dependencies) before you run `npm install` or `npm run` on your Mac: they can run code.

**Step I: stop the sandbox when you are done.** In the sandbox, `exit`. On your Mac:

```sh
cd ~/my-site-sandbox
la-boiste stop
```

Your copy in the sandbox and Claude's sign-in stay in place for the next `la-boiste start`.

## 4. Things to know

- **Do not open the sandbox folders on your Mac.** The sandbox keeps its volumes in `~/.microsandbox/volumes/`. Do not put them in a Finder window, and do not run a tool from them.
- **The Mac folder is never mounted.** This is a rule of la boiste, not a setting you can change: it protects your Mac from code that the agent writes.
- **Commands and files in the sandbox** do not reach your Mac except through Step H.
- **Permissions.** Claude Code asks before it edits files or runs commands. The sandbox does not change that. Keep it that way for your first sessions.
- **Not verified yet:** that Claude's sign-in survives a stop and start. If Claude asks you to sign in again, do it again.
- **To update la boiste later,** install the newest release again as in step 1.3. Your configuration file does not need to change.

If a command fails, see the troubleshooting page of the project: `docs/cli/troubleshooting.md` in the repository, or the `la-boiste logs` command.

--- LOG ---

Files read:
- repo/README.md
- repo/docs/getting-started.md
- repo/llms.txt
- repo/examples/README.md
- repo/docs/cli/commands.md (sections on ssh, and on files and code with no forge; read by sections)
- repo/docs/agent-guide.md (grep of fields and traps)
- repo/docs/security-model.md (grep for volumes and host folders)
- repo/docs/sandbox/how-to-work-on-a-project.md (grep only, the rule of no mounted folder)
- repo/docs/sandbox/how-to-sign-in-to-claude-code.md (section on permission modes)
- repo/docs/sandbox/reference.md (grep for Node.js and git identity)
- repo/docs/sandbox/secrets.md (grep only)
- repo/docs/verification.md (grep for platforms and the tested Host)
- repo/docs/technical-choices.md (grep only)
- repo/internal/config/schema.cue (volume, mount, file and host path definitions)
- repo/internal/config/boiste/mise.cue and claude.cue (helper definitions)
- bin/lb (run `--help`, `check` and `plan` in assist/thomas; `start` was not run)

Hesitations, guesses and corrections:
- The binary is named `lb` in the bin folder, but it prints the help of `la-boiste`. The commands in the answer use `la-boiste`, the name of the installed command.
- The request asks to work on a folder of the Mac. The docs say la boiste never mounts a Mac folder (`kind: "file"` is for single files only, and `check` refuses folders). I chose Git push and clone, as the tutorial does, and said so in the answer. This is the main place where the answer differs from what the user may expect.
- I named the environment `my-site` rather than the tutorial's `first-sandbox`, so the paths of the commands match the user's project. The paths of the state folder follow from that name; I did not test this name separately.
- I put the Boistefile in its own folder (`~/my-site-sandbox`), not in the site folder. The tutorial uses a separate folder too, but the reason (keeping the site free of extra files) is mine.
- The Boistefile in `assist/thomas/` passed `check` and its `plan` matched the tutorial's expected output (3 to add, 1 to build, the four hosts). Neither `start` nor a real Claude session was run: the instructions forbid starting a virtual machine.
- The port 5173 in step G comes from the Vite default and the tutorial. I do not know the user's dev server; the answer says to use the port that `npm run dev` prints.
- The Mac type is unknown. I asked the user to check with `uname -m`, because only Apple Silicon is tested.
- The sign-in staying after `stop` and `start` is listed as not verified, as the tutorial says. I did not claim it.
- I did not recommend `--dangerously-skip-permissions`: the docs warn about it, and the user is a beginner.
- `la-boiste check` reported `msb 0.8.5` on this machine, but this does not show that the user's Mac has it; the answer asks them to run `msb --version`.

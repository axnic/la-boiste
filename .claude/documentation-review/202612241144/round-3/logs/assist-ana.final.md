# Claude Code on your Node.js API with la boiste

## The short version

la boiste does **not** mount a folder of your Mac into the sandbox. There is no Docker Compose-style live volume of `~/my-api`. This is a design rule, not a missing option: the docs say a mounted Host folder would let the agent write files that the Mac later runs (`.git/hooks`, `.envrc`, `.vscode/tasks.json`, npm scripts). `la-boiste check` refuses a folder mount. I tested it: a folder given as a file mount fails with `is a directory; only a file of the Host can be mounted`.

What you get instead is a Git loop:

1. Your project is pushed into the sandbox, to a bare repository in the `work` volume.
2. The agent clones it, works, and commits on a branch `agent-work`.
3. You `git fetch` that branch on the Mac, read it, and merge it into `~/my-api` when you accept it.

So the agent's changes reach your folder only after that fetch. They are not live. The sandbox sees only what you pushed. It does not see `~/.ssh`, your other folders, or your local network.

## 1. What to install

| Item | Version | Note |
|---|---|---|
| Mac | Apple Silicon | The only tested platform. 8 GB of RAM is not known to work. Keep about 12 GB free for the first build. |
| msb (microsandbox) | 0.8.5 | Runs the MicroVM. |
| la-boiste | 0.1.0 or newer | The config below uses the set syntax of 0.1.0. |
| git, ssh | any | Already on macOS. If `git` asks to install developer tools, click Install. |

Run these in Terminal, in order:

```sh
# 1. msb 0.8.5 (you can read the script first, see docs/cli/how-to-install.md)
curl -fsSL https://install.microsandbox.dev | sh -s -- --version 0.8.5
echo 'export PATH="$HOME/.local/bin:$PATH"' >> ~/.zprofile
export PATH="$HOME/.local/bin:$PATH"

# 2. la-boiste, with checksum verification (the output ends with OK)
cd "$(mktemp -d)"
TAG=$(curl -fsSL -o /dev/null -w '%{url_effective}' https://github.com/axnic/la-boiste/releases/latest | sed 's#.*/##')
curl -fsSLO https://github.com/axnic/la-boiste/releases/download/$TAG/la-boiste-$TAG-darwin-arm64.tar.gz
curl -fsSLO https://github.com/axnic/la-boiste/releases/download/$TAG/checksums.txt
shasum -a 256 --ignore-missing -c checksums.txt
tar -xzf la-boiste-$TAG-darwin-arm64.tar.gz
mkdir -p ~/.local/bin && mv la-boiste ~/.local/bin/ && cd

# 3. Verify
msb --version && la-boiste --version && git --version
```

You should see msb 0.8.5 and la-boiste 0.1.0 or newer. If la-boiste reports 0.0.x, stop there: the README says 0.1.0 was not released when the docs were written, and the configuration below will not parse on 0.0.x.

## 2. Make your project a Git repository

la boiste moves code only through Git, so `~/my-api` must be a repository:

```sh
cd ~/my-api
git status                          # if this already works, skip git init
git init -b main                    # only if it is not a repository yet
printf 'node_modules/\n.env\n' >> .gitignore
git add . && git commit -m "First version"
```

Before you commit, check that no password or token is in the files. The agent can read everything in the repository.

## 3. Write the configuration in its own folder

Keep the configuration outside the project. If it sits in the repository, the agent can edit it through a push.

```sh
mkdir -p ~/first-sandbox && cd ~/first-sandbox
```

Save this as `~/first-sandbox/Boistefile.cue`. The same file is at `assist/ana/Boistefile.cue`:

```cue
package lb

import (
    "la-boiste.dev/boiste/mise/agentic"
    "la-boiste.dev/boiste/mise"
)

name: "first-sandbox"

volumes: {
    work:   {kind: "dir"} // your projects
    claude: {kind: "dir"} // sign-in and history of Claude Code
}

sandbox: mise.#Sandbox & (agentic.claude & {#state: volumes.claude}).#use & {
    mounts: "/home/agent/work": volumes.work

    // The name and email of the commits made in the sandbox.
    #mise: git: {name: "Your Name", email: "you@example.com"}

    // Node.js 24 is the default. For Node.js 22, remove the two // signs below.
    // #mise: tools: node: "22"
    // #mise: packages: {libatomic: true}

    // Claude is open already. npm needs its registry.
    allowOutbound: "registry.npmjs.org:443": true
}
```

Replace `Your Name` and `you@example.com`. Run `node --version` on your Mac: if your project needs Node 22, uncomment the two `#mise` lines.

## 4. Check, read the plan, start

```sh
cd ~/first-sandbox
la-boiste check     # checks the file and the Mac, starts nothing
la-boiste plan      # shows what start will do
la-boiste start     # answer y at the prompt; the first build takes minutes
```

I ran `check` on this exact file with the build in `bin/lb` and msb 0.8.5. It passed: 8 checks passed, 1 skipped, nothing started. I did not run `plan` or `start`, because I cannot start a VM here.

## 5. Sign in to Claude Code

```sh
la-boiste ssh
claude          # open the URL it shows in the Mac browser, paste the code back
exit            # /exit leaves Claude Code, exit leaves the sandbox
```

## 6. Push the project into the sandbox

```sh
la-boiste ssh first-sandbox -- git init --bare /home/agent/work/my-api.git
cd ~/my-api
GIT_SSH_COMMAND="ssh -F $HOME/.local/state/la-boiste/first-sandbox/ssh_config" \
  git push ssh://first-sandbox/home/agent/work/my-api.git main
```

If your branch is not `main`, use its name (`git branch --show-current`).

## 7. Work in the sandbox

```sh
la-boiste ssh first-sandbox
git clone -b main ~/work/my-api.git ~/work/my-api
cd ~/work/my-api
npm install
claude
```

Ask Claude Code to work on a new branch, for example: `Create the branch agent-work. <your task>. Commit your changes.` Then leave with `exit`. The repository and the clone stay in the `work` volume across stops.

## 8. Get the work back into your folder

In the sandbox, first send the branch out:

```sh
cd ~/work/my-api && git push origin agent-work
exit
```

On the Mac:

```sh
cd ~/my-api
GIT_SSH_COMMAND="ssh -F $HOME/.local/state/la-boiste/first-sandbox/ssh_config" \
  git fetch --no-tags ssh://first-sandbox/home/agent/work/my-api.git agent-work:agent-work
git log -p main..agent-work     # read every change first
git merge agent-work            # only when you accept them
```

Before you run anything from the branch on the Mac, read the changes to `package.json` (`scripts` and new dependencies), `.vscode/`, `.envrc` and any mise configuration. They can run code. The fetch does not run them, but `npm install` on the Mac does.

## 9. Stop

```sh
la-boiste stop first-sandbox
```

The next `la-boiste start` does not rebuild the image. The `work` volume keeps the repository and the clone.

## What is protected, and what is not

- **Your SSH keys and other files.** The sandbox does not see `~/.ssh`, your other folders or your local network. la boiste says it never edits `~/.ssh`. I did not check where the key that the sandbox uses is kept. The `ssh_config` used in the steps is in `~/.local/state/la-boiste/first-sandbox/`.
- **What stays open.** The sandbox reaches only Claude's hosts and `registry.npmjs.org`. An allowed host accepts data for any account, so a hostile agent could upload your code to one of them. The docs list this as a known limit.
- **The Claude sign-in** is readable by the agent. Use the fewest rights you can.
- **Do not open the volume folder on the Mac** (`~/.microsandbox/volumes/first-sandbox_work/`). Do not run `git`, an editor or Finder inside it.

## What I did not verify

- The VM: `start`, the sandbox, the sign-in, `npm install` and the Git steps (6 to 8) come from the docs. I did not run them here.
- Whether a released 0.1.0 accepts the same file. The binary I tested reports `dev`.

The answer is also saved at `$TMPDIR/tmp.gi4XtY0UFS/assist/ana.md`.

--- LOG ---

Files read:
- repo/README.md (full)
- repo/docs/getting-started.md (full)
- repo/docs/configuration.md (full)
- repo/docs/security-model.md (lines 96-114, the "Volumes and Host files" section, not the full file)
- repo/docs/agent-guide.md (the traps and mounts table, around lines 79-91 and 225-250; not the full file)
- repo/docs/sandbox/how-to-work-on-a-project.md (first 120 lines; the rest not read)
- repo/docs/sandbox/reference.md (search hits and the Storage section, not the full file)
- repo/docs/cli/commands.md (search hits for `check` and "files and code in and out with no forge", not the full file)
- repo/internal/config/schema.cue (the `#Volume`, `#File`, `#Mounts`, `#HostPath` definitions and the mount checks, not the full file)
- repo/docs grep for folder mounts and `kind: "file"` (results only)
- bin/lb: `--help`, `--version`, `ssh --help`, and `check` on two test configurations (`assist/ana/Boistefile.cue`, `assist/ana/bindtest/Boistefile.cue`)
- msb: `--version` (0.8.5)

Hesitations, guesses and corrections:
- The README and the docs name the tool `la-boiste`, but the file I was given is `bin/lb`. I ran it as `bin/lb` and wrote the install steps for `la-boiste`.
- The request (a live Mac folder, like a Docker Compose volume) conflicts with the design. I confirmed this in the docs and with `check`, and I did not propose a workaround such as mounting single files or opening the volume folder, because the docs warn against both.
- The README says 0.1.0 is unreleased, and the binary reports `dev`. I could not confirm that a released 0.1.0 accepts the same configuration, so I added a version check.
- I chose a separate `~/first-sandbox` folder for the Boistefile, outside the repository. This is my judgement from the security reasoning, not an instruction in the docs.
- I did not know the user's Node version. I used the sandbox default (Node 24) and gave the Node 22 option as commented lines.
- The docs mark sign-in persistence and the `~/.gitconfig` behaviour as not known. I left those as caveats rather than stating them as fact.
- I did not run `plan`, `start`, `ssh` or any of the Git steps, because there is no VM here. Those steps are from the docs, not tested.

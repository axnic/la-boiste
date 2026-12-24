# Answer to Thomas: set up la boiste for a small npm website

## What to install

On the Mac, three programs (all in the Terminal):

1. **msb 0.8.5** (the MicroVM engine).
2. **la-boiste** (the CLI), in `~/.local/bin`.
3. **git** (the Apple command line tools; if `git --version` opens a window, click Install).

You do not install Node.js or npm on the Mac. The sandbox has its own Node.js 24 and npm. The Mac folder of your website stays as it is.

## The configuration file

Your website is not mounted in the sandbox. The sandbox gets two managed volumes (`work` for projects, `claude` for the Claude Code sign-in), and it reaches only the hosts of Claude and of the npm registry. The file is in `assist/thomas/first-sandbox/Boistefile.cue` (the same content as Step 2 of the tutorial):

```cue
package lb

import (
    "list"
    "la-boiste.dev/boiste"
)

name: "first-sandbox"

volumes: {
    work:   {kind: "dir"} // your projects
    claude: {kind: "dir"} // sign-in and history of Claude Code
}

sandbox: {
    // Claude Code in the image. Its sign-in stays in the volume "claude".
    (boiste.claude.#use & {#state: volumes.claude}).out
    mounts: "/home/agent/work": volumes.work

    // The name and email of the commits in the sandbox.
    image: from: mise: git: {name: "Your Name", email: "you@example.com"}

    // The sandbox reaches only these hosts: Claude, and npm for "npm install".
    allowOutbound: list.Concat([boiste.claude.outbounds, boiste.mise.npm])

    // The build of the image reaches only these hosts.
    image: build: allowOutbound: list.Concat([boiste.mise.base, boiste.mise.npm])
}
```

Replace `Your Name` and `you@example.com` with your own values. Put the file in a new folder, for example `~/first-sandbox`. Do not put it in your website folder.

## What to type, in order

1. Install msb (Terminal):
   ```sh
   curl -fsSL https://install.microsandbox.dev | sh -s -- --version 0.8.5
   echo 'export PATH="$HOME/.local/bin:$PATH"' >> ~/.zprofile
   export PATH="$HOME/.local/bin:$PATH"
   ```
2. Install la-boiste: follow Install step 3 of the README (download, `shasum -a 256 --ignore-missing -c checksums.txt`, then move the binary to `~/.local/bin`). Open a new Terminal window.
3. Check the tools: `msb --version`, `la-boiste --version`, `git --version`. msb must print 0.8.5.
4. Create the configuration: `mkdir ~/first-sandbox && cd ~/first-sandbox`, then write `Boistefile.cue` (the block above, with your name and email).
5. `la-boiste check`. Expect `Result: 8 passed, 1 skipped`.
6. `la-boiste plan`. Expect `Plan: 3 to add, 0 to change, 0 to remove, 1 to build.`
7. `la-boiste start`, then answer `y` to the validation. The first build takes some minutes. Wait for `first-sandbox is running`.
8. Sign in to Claude Code: `la-boiste ssh`, then `claude`. Open the link it shows in your browser, paste the code if asked, then `/exit` and `exit`.
9. Make your website folder a Git repository, in `~/my-site`:
   ```sh
   cd ~/my-site
   git init -b main
   printf 'node_modules/\n.env\n' >> .gitignore
   git add . && git commit -m "First version"
   ```
   If git asks who you are, run the two `git config --global` commands it shows, then commit again.
10. Copy the project into the sandbox (replace `~/my-site` if your folder has another name):
    ```sh
    la-boiste ssh first-sandbox -- git init --bare /home/agent/work/site.git
    cd ~/my-site
    GIT_SSH_COMMAND="ssh -F $HOME/.local/state/la-boiste/first-sandbox/ssh_config" git push ssh://first-sandbox/home/agent/work/site.git main
    ```
11. Open a session in the sandbox and work on the project:
    ```sh
    la-boiste ssh first-sandbox
    ```
    Then, in the sandbox:
    ```sh
    git clone -b main ~/work/site.git ~/work/site
    cd ~/work/site
    npm install
    claude
    ```
    Ask Claude Code to work on a new branch, for example `Create the branch agent-work. Make the title of the home page bigger. Commit your changes.`
12. See the website: in a second Terminal window on the Mac, `la-boiste ssh first-sandbox -L 5173:localhost:5173`. In the sandbox, `cd ~/work/site && npm run dev`. Open `http://localhost:5173` in the Mac browser. If the server shows another port, use it in the `-L` option. Stop it with Ctrl-C.
13. Get the work back. In the sandbox: `git push origin agent-work`, then `exit`. On the Mac:
    ```sh
    cd ~/my-site
    GIT_SSH_COMMAND="ssh -F $HOME/.local/state/la-boiste/first-sandbox/ssh_config" git fetch ssh://first-sandbox/home/agent/work/site.git agent-work:agent-work
    ```
    Read the changes (`git log -p main..agent-work`), then merge them with `git merge agent-work` if you keep them. Before `npm install` or `npm run` on the Mac, read the changes to `package.json`, because they can run code.
14. Stop: `la-boiste stop first-sandbox`. The project and the sign-in stay in the volumes.

## What I checked, and what I could not

- Checked: `la-boiste check` on the exact Boistefile of Step 2 gives the output of Step 3 of the tutorial, line for line (8 passed, 1 skipped). `la-boiste plan` gives the same final line (3 to add, 1 to build) and the same `allow_outbound` list as the tutorial. The `ssh` options used (`-L`, `-- git ...`) match `la-boiste ssh --help`. The state path `~/.local/state/la-boiste/<name>/ssh_config` matches the code and the Daemon reference.
- Not checked: `start`, the sandbox, `npm install`, the port forward, the sign-in and the Git copy. I cannot start a MicroVM here. The tutorial says the Git copy in and out and the Claude sign-in were verified manually on 2026-12-23. The `npm run dev` step (Vite) is not verified: the tutorial only verified it with a Python web server.

## Points to know before you start

- The commit identity placeholders (`Your Name`, `you@example.com`) must be replaced if you want your name on the agent's commits. Without an identity, `git commit` in the sandbox fails with `Author identity unknown`.
- The sign-in of Claude Code is expected to stay after `exit` and a new `la-boiste ssh`. The verification page lists this as not verified. Test it after step 8.
- The project is copied in with Git. Commit your latest changes on the Mac first, or the agent does not see them.
- Do not commit `.env` or a password: the sandbox sees everything in the repository.

--- LOG ---

Files read:
- /var/folders/.../round-1/repo/docs/getting-started.md (full)
- /var/folders/.../round-1/repo/README.md (Install and Quick start sections)
- /var/folders/.../round-1/repo/docs/cli/how-to-install.md (first sections)
- /var/folders/.../round-1/repo/docs/cli/troubleshooting.md (npm install, Author identity, SSH, sign-in, ssh-add sections)
- /var/folders/.../round-1/repo/docs/cli/commands.md (Code in and out with no forge; build section)
- /var/folders/.../round-1/repo/docs/cli/host-integration.md (ssh_config row, files the CLI writes)
- /var/folders/.../round-1/repo/docs/daemon/reference.md (state directory, first lines)
- /var/folders/.../round-1/repo/docs/verification.md (grep for no-forge, sign-in, push-over-SSH rows)
- /var/folders/.../round-1/repo/docs/sandbox/how-to-sign-commits.md (push over SSH row)
- /var/folders/.../round-1/repo/docs/sandbox/reference.md (Node.js and Base rows)
- /var/folders/.../round-1/repo/internal/runtime/state/state.go (state directory default)
- /var/folders/.../round-1/repo/internal/render/environment.go, check.go and internal/cli/validate.go (output strings)
- `la-boiste --help`, `check`, `plan`, `ssh --help`, `stop --help` output (binary in round-1/bin)

Hesitations, guesses and corrections:
- Step 2 says to replace `Your Name` and `you@example.com` "if you want". In fact `git commit` in the sandbox fails without an identity (troubleshooting says so). I told Thomas to replace them, and I flagged the wording as unclear.
- Step 6 and Step 11 state flatly that the sign-in stays after a rebuild and after a stop. The verification page lists "stays after exit and a new `la-boiste ssh`" as not verified, and the tutorial banner says the same. This is a contradiction inside the tutorial. I reported it as not verified.
- Step 9 says the port forward is verified, but the verified run used a Python server, not `npm run dev`. I reported that the Vite step is not verified.
- The Step 5 expected line `first-sandbox is running` is a prefix of the real output (`first-sandbox is running (...)`). I did not treat it as an error.
- I could not run `start`, so the sandbox steps (curl example.org, Claude sign-in, npm install, port forward, Git copy) are not checked by me. I relied on the verification page for them.
- The output folder requested by the user is under `.claude/documentation-review/` in the la-boiste repo, while my instructions said to write only in `assist/thomas/`. I wrote the answer to the path requested in the task and kept my configuration file in `assist/thomas/first-sandbox/`.
- The Step 8 example uses the state path with `$HOME`; the doc writes `~/`. I kept `$HOME` in the commands because `~` does not expand inside `-F` options after `=`.

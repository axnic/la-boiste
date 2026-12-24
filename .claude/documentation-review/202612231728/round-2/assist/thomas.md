# Set up Claude Code on your website with la boiste

Claude Code runs in a sandbox (a small virtual machine). Your website is not mounted in it. The project goes in with Git, and the work comes back as a branch you review. Your other files on the Mac stay out of reach.

## What to install

1. **msb 0.8.5** and **la-boiste**: follow the four steps of the Install section of the README (`README.md#install`). Apple Silicon Mac only. Memory: the README says an 8 GB Mac is not tested.
2. Check that these print a version: `msb --version`, `la-boiste --version`, `git --version`.

If your Terminal runs **fish** (not zsh), type `zsh` first, then run the commands below in that zsh window. The commands use heredocs and `VAR=value command` syntax, which fish does not accept.

## The configuration file

The file is in `assist/thomas/first-sandbox/Boistefile.cue`. It declares two folders inside the sandbox and nothing else from your Mac:

- `work`: your project, copied in with Git.
- `claude`: the sign-in of Claude Code.

It lets the sandbox reach only Claude and npm (for `npm install`). Before you use it, replace `Your Name` and `you@example.com` with your own name and email.

Check it: `la-boiste check` in the folder of the file. It printed `Result: 8 passed, 1 skipped` on my test copy.

## What to type, in order

1. Create the sandbox folder and the file. Paste the block of step 2 of `docs/getting-started.md` (with your name and email), or copy `Boistefile.cue` from `assist/thomas/first-sandbox/`.
2. `la-boiste check`, then `la-boiste plan`. The last line of the plan must read `Plan: 3 to add, 0 to change, 0 to remove, 1 to build.`
3. `la-boiste start`, answer `y`. The first build takes some minutes.
4. Make your website a Git repository (step 7 of `docs/getting-started.md`): `cd ~/my-site`, `git init -b main`, add `node_modules/` and `.env` to `.gitignore`, `git add .`, `git commit -m "First version"`.
5. Send the project into the sandbox (step 8): create the bare repository with `la-boiste ssh first-sandbox -- git init --bare /home/agent/work/site.git`, then `git push` with the `GIT_SSH_COMMAND` line of step 8.
6. Open the sandbox with `la-boiste ssh first-sandbox`. Then `git clone -b main ~/work/site.git ~/work/site`, `cd ~/work/site`, `npm install`, `claude`. Sign in to Claude Code once.
7. To see the site: a second Terminal window, `la-boiste ssh first-sandbox -L 5173:localhost:5173`, then in the sandbox `npm run dev`, then open `http://localhost:5173` in your browser.
8. When Claude Code commits on a branch, come back to the Mac and `git fetch` it with the command of step 10. Read the changes before you merge them. A change to `package.json` can run code.
9. Stop: `exit`, then `la-boiste stop first-sandbox`.

## Notes

- Do not open the folder of the volume `work` on the Mac (`~/.microsandbox/volumes/...`). The agent can write files there that run code when you open them.
- Use only the Git flow of step 10 to get the work back.

--- LOG ---

Files read:
- `repo/docs/getting-started.md` (full)
- `repo/README.md` (Requirements, Install, Quick start)
- `repo/docs/cli/how-to-install.md` (shell table, lines 1-50)
- `repo/examples/quickstart/Boistefile.cue` (diffed with my file)
- `repo/docs/cli/host-integration.md` (ssh_config row, state dir)
- `repo/docs/cli/commands.md` (start validation, `#code-in-and-out-with-no-forge`, `ssh`/`stop` help)
- `repo/docs/sandbox/reference.md` (Node.js row, CA rows, volume paths)
- `repo/docs/sandbox/how-to-sign-commits.md` (lines 1-60)
- `repo/docs/security-model.md` (volume paths, line 93)
- `repo/docs/sandbox/how-to-work-on-a-project.md` (line 159)
- Binary `bin/lb`: `check`, `plan`, `--help`, `ssh --help`, `stop --help` (run in a private folder, no `start`)

Hesitations, guesses and corrections:
- The requested output path (under ~/.local/share/la-boiste/...) is outside the folder I am allowed to write to. I wrote the report to `assist/thomas/thomas.md` instead. Copy it to the requested path if you want it there.
- The binary is named `lb` in this environment; I used it in place of `la-boiste` for every command I ran, and wrote the answer with the name `la-boiste`.
- Getting-started says the Boistefile is the quickstart "with three changes". The diff shows more: the name, the removed GitHub hosts, the added npm host, the Git identity, and the comments. Reported as a doc gap.
- The fish shell: the tutorial's heredoc and inline `GIT_SSH_COMMAND=...` do not work in fish. The docs only give fish for the PATH. I told you to use zsh. This is my judgement, not tested.
- The 8 GB Mac: getting-started step 5 gives a workaround, while the README says 8 GB is not tested. I reported the conflict and did not pick one.
- `la-boiste start` prompt text (`Validate N change(s) ...? [y/N]`) and the `curl: (6)` error text in step 6 are not verified: I could not start a VM.
- `ssh_config` path and the `ssh://first-sandbox/...` push/fetch commands: consistent with `host-integration.md` and `commands.md`, but not run.
- Sign-in of Claude Code and the port forward: the docs mark them as verified or expected; I did not check them.

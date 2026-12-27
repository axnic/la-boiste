# Your first sandbox with Claude Code

> **In short.** In this tutorial, we install la boiste on a Mac, start a sandbox with Claude Code, and sign in. Then we copy a project of the Mac into the sandbox with Git and no forge, see its website in the browser of the Mac, and get the work of the agent back. It takes about 30 minutes after [Install](../README.md#install), the first build included. It is tested on macOS with Apple Silicon. The status of the steps is at the [end](#status-of-this-tutorial). To work through GitHub or another forge, see [How to work on one of your projects](sandbox/how-to-work-on-a-project.md).
>
> Steps: [1 Check the Host](#step-1-check-the-host) · [2 Write the configuration](#step-2-write-the-configuration) · [3 Check](#step-3-check-the-configuration) · [4 Plan](#step-4-read-the-plan) · [5 Start](#step-5-start-the-environment) · [6 Sign in](#step-6-open-a-session-and-sign-in-to-claude-code) · [7 Prepare the project](#step-7-make-the-project-a-git-repository) · [8 Copy it in](#step-8-copy-the-project-into-the-sandbox) · [9 See the site](#step-9-see-the-website-in-the-browser-of-the-mac) · [10 Get the work back](#step-10-get-the-work-back) · [11 Stop](#step-11-stop-the-environment)

The terms are in the [Glossary](glossary.md). The index of all the documents is in the [La boiste documentation](README.md).

## Before we start

We need these items:

- A Mac with Apple Silicon, with the memory and the disk space of [Requirements](../README.md#requirements).
- A Claude account that can use Claude Code.
- A project in a folder of the Mac, for example a website with `npm install` and `npm run dev` in `~/my-site`. [GitHub Desktop](https://desktop.github.com) helps in step 7, but it is optional.
- The Terminal application (Applications > Utilities > Terminal). We type each command in it. A command "in the sandbox" goes in the shell that `la-boiste ssh` opens.

## Step 1: Check the Host

Do the four steps of [Install](../README.md#install) first. Then run:

```sh
la-boiste doctor
```

On a ready Mac, the output is:

```text
Checking the Host

  ✓ Platform       darwin arm64
  ✓ msb            0.8.7
  ✓ ssh            installed
  ✓ git            installed
  ✓ Memory         24 GB
  ✓ Disk           86 GB free

Result: the Host is ready.
```

The values of `Memory` and `Disk` are those of your Mac. A line with `✗` or `!` has a `Fix:` line under it: do it, then run `la-boiste doctor` again (see [`doctor`](cli/commands.md#doctor)).

If the terminal or macOS stops you:

- `command not found`: the folder `~/.local/bin` is not in the `PATH`. Do step 2 of [Install](../README.md#install) again, then open a new terminal window.
- `doctor` says that the developer tools of macOS are not installed: run `xcode-select --install`, click **Install**, and wait for the end (this takes some minutes).
- macOS says that it cannot open `la-boiste` because Apple cannot verify it: you downloaded the archive with a web browser. Run `xattr -d com.apple.quarantine ~/.local/bin/la-boiste`. The binary is signed ad hoc and it is not notarized by Apple.

## Step 2: Write the configuration

An environment is one folder with one file, `Boistefile.cue`. Make both with [`init`](cli/commands.md#init), then go to the folder:

```sh
la-boiste init ~/first-sandbox --git-provider none
cd ~/first-sandbox
```

`init` says what it chose: the name `first-sandbox`, the agent Claude Code, no Git provider, and the name and email of your `git` configuration for the commits of the agent. With `--git-provider none`, no GitHub host is open, because our project goes in with no forge.

Make one edit in the file, so that `npm install` works in the sandbox. Open it with `open -e Boistefile.cue`. Find this line, and remove the two `//` signs:

```cue
// allowOutbound: "registry.npmjs.org:443": true
```

If `init` found no author, also remove the `//` signs of the `#mise: git:` line, and write your name and email in it.

Save the file. With TextEdit, keep the straight quotes, and keep the name `Boistefile.cue`, not `Boistefile.cue.txt`. To write your own file, see [About the configuration](configuration.md).

The sandbox has Node.js 24 by default. For Node.js 22, add the lines `#mise: tools: node: "22"` and `#mise: packages: {libatomic: true}` next to the `#mise: git:` line, before the build (see [Image](sandbox/reference.md#image)). The build list then has three more hosts: `mise-versions.jdx.dev`, `nodejs.org` and `tuf-repo-cdn.sigstore.dev`. Nothing runs yet.

## Step 3: Check the configuration

```sh
la-boiste check
```

The output is:

```text
Checking first-sandbox  Boistefile.cue

  ✓ Configuration  parsed, valid against the schema
  ✓ Volumes        2 declared, 2 mounted
  ✓ Network        4 rules, none opens the local network
  ✓ Secrets        none
  ✓ Commands       none
  ✓ Image          sandbox: Dockerfile
  ✓ MCP servers    none
  – Host keys      no "auto" host key

Result: 7 passed, 1 skipped. first-sandbox is ready: la-boiste start
```

If a check fails (`✗`), `check` shows the faulty line and the reason, for all the errors at once. Correct the file, then run `la-boiste check` again.

## Step 4: Read the plan

```sh
la-boiste plan
```

The plan shows what `start` will do: two volumes, then the sandbox with its image, its mounts, its two lists of hosts and the file `/etc/gitconfig` (the plan shows a hash of its content only). Find this part:

```text
      + allow_outbound       = [
          + "api.anthropic.com:443",
          + "claude.ai:443",
          + "platform.claude.com:443",
          + "registry.npmjs.org:443",
        ]
```

`allow_outbound` is the list of the hosts that the sandbox can reach. Each of them accepts data, so it is a place where the agent can send data. Other channels exist: see [Channels that are not in `allowOutbound`](security-model.md#channels-that-are-not-in-allowoutbound). `build_allow_outbound` lists the hosts of the build of the image only: the Wolfi base and its packages (Chainguard and its Cloudflare storage), mise (GitHub), and the npm packages. The agent does not reach them (see [Builder](sandbox/reference.md#builder)). The last line is `Plan: 3 to add, 0 to change, 0 to remove, 1 to build.`

## Step 5: Start the environment

```sh
la-boiste start
```

`start` shows the changes and asks `Validate N change(s) and 1 build(s)? [y/N]`. Answer `y`. The first start builds the image. On the test Mac, this build took about 1 minute (see [Measures](sandbox/reference.md#measures)). A slower network or Mac takes longer. The command returns when the environment runs: it prints `first-sandbox is running` and the way to connect.

This file has no `secrets`, so msb writes no item in your keychain. If you add a secret, see [Keychain item of msb](sandbox/secrets.md#keychain-item-of-msb).

La boiste is not known to work on a Mac with 8 GB of memory ([Requirements](../README.md#requirements)). If you try, close the other applications during the first build (see [Budget of the Host](sandbox/reference.md#budget-of-the-host)). The builder uses up to 4G during the build. It stops at the end of the build and gives the memory back.

## Step 6: Open a session and sign in to Claude Code

1. Open a shell in the sandbox:

   ```sh
   la-boiste ssh
   ```

   The prompt changes. We are now the user `agent` in the sandbox. Our files on the Mac are not here.

2. In the sandbox, try a host that is not in the list:

   ```sh
   curl -sS https://example.org/
   ```

   The output is `curl: (6) Could not resolve host: example.org`. A host that is not in `allow_outbound` does not resolve.

3. In the sandbox, start Claude Code:

   ```sh
   claude
   ```

   Claude Code shows a URL. Open it in the web browser of the Mac and accept the access. If the page shows a code, paste it in the terminal. Exit Claude Code with `/exit`. The sign-in should stay in the volume `claude`, also after a rebuild, but this is not tested. If Claude Code asks you to sign in again, do it again. If the sign-in fails, see [The sign-in of Claude Code fails](cli/troubleshooting.md#the-sign-in-of-claude-code-fails). The permission mode of Claude Code in a sandbox is in [How to sign in to Claude Code](sandbox/how-to-sign-in-to-claude-code.md#choose-a-permission-mode).

4. Run `exit` to go back to the Mac.

## Step 7: Make the project a Git repository

The sandbox does not see the folders of the Mac. The project goes in with Git, so it must be a Git repository. If it is one already, run `git status`, commit your changes, check that no commit holds a password, then go to step 8.

- With GitHub Desktop: **File > Add Local Repository**, and select the folder of the project. Desktop says that the folder is not a repository: click **create a repository**. In **Git ignore**, select **Node**, then click **Create Repository**. Desktop makes the first commit. Nothing goes to GitHub.
- With `git` in the terminal:

  ```sh
  cd ~/my-site
  git init -b main
  printf 'node_modules/\n.env\n' >> .gitignore
  git add . && git commit -m "First version"
  ```

  `site.git` is the exchange point: a bare repository in the sandbox. `site` is the clone where the agent works. Replace `~/my-site` with the folder of your project.

  If `git` asks who you are, run the two `git config --global` commands that it shows, then the commit again.

The `.gitignore` file keeps `node_modules` and `.env` (a file of passwords) out of the repository. Do not put a password or a token in the repository: the agent can read all of it.

## Step 8: Copy the project into the sandbox

The SSH configuration of the environment is in `~/.local/state/la-boiste/first-sandbox/ssh_config`. Git uses it to push to a repository in the sandbox. On the Mac:

```sh
la-boiste ssh first-sandbox -- git init --bare /home/agent/work/site.git
cd ~/my-site
GIT_SSH_COMMAND="ssh -F $HOME/.local/state/la-boiste/first-sandbox/ssh_config" git push ssh://first-sandbox/home/agent/work/site.git main
```

Replace `~/my-site` with the folder of your project. If a command fails, see [`no environment named`](cli/troubleshooting.md#la-boiste-ssh-says-no-environment-named) (a wrong name) or [SSH cannot connect](cli/troubleshooting.md#ssh-cannot-connect-and-the-daemon-is-dead) (the environment does not run). If the branch of your project is not `main`, use its name here and in the `git clone` below (`git branch --show-current` shows it). Then open a session, clone the project, and start Claude Code in it:

```sh
la-boiste ssh first-sandbox
```

In the sandbox:

```sh
git clone -b main ~/work/site.git ~/work/site
cd ~/work/site
npm install
node --version
claude
```

If `npm install` cannot reach a host, see [How to allow a domain](sandbox/how-to-allow-a-domain.md). The sandbox has Node.js 24 and `npm`. For another version of Node.js, see step 2. Ask Claude Code to work on a new branch, for example: `Create the branch agent-work. Make the title of the home page bigger. Commit your changes.` The project stays in the volume `work`, also after a stop.

## Step 9: See the website in the browser of the Mac

Open a second terminal window on the Mac. Connect with a port forward, then start the server of the website in the sandbox:

```sh
la-boiste ssh first-sandbox -L 5173:localhost:5173
```

In the sandbox:

```sh
cd ~/work/site
npm run dev
```

Open `http://localhost:5173` in the browser of the Mac. If `npm run dev` shows another port, use this port in the two places of the `-L` option. Stop the server with Ctrl-C. The port forward is verified with `la-boiste ssh` on a MicroVM (see [Verification status](verification.md#network)).

## Step 10: Get the work back

1. In the sandbox, in `~/work/site`, send the branch of the agent to the repository of step 8:

   ```sh
   git push origin agent-work
   ```

2. On the Mac, fetch the branch into your project:

   ```sh
   cd ~/my-site
   GIT_SSH_COMMAND="ssh -F $HOME/.local/state/la-boiste/first-sandbox/ssh_config" git fetch --no-tags ssh://first-sandbox/home/agent/work/site.git agent-work:agent-work
   ```

   Replace `~/my-site` with the folder of your project. To send later changes of the Mac into the sandbox, see [Files and code in and out with no forge](cli/commands.md#files-and-code-in-and-out-with-no-forge). To fetch again later, first select `main` in GitHub Desktop (or run `git switch main`): `git fetch` refuses to update the branch that is selected.

3. Read each change before you select the branch: in GitHub Desktop, use the branch compare view (**History** tab) to compare `agent-work` with `main`, or run `git log -p main..agent-work`. Then select the branch `agent-work` in **Current Branch** if you want to try it. To keep the changes, select `main` and use **Branch > Merge into Current Branch**, or run `git merge agent-work`.

Read the changes before you run them on the Mac. A change to `package.json` can run code at the next `npm install` or `npm run`, and the files in `.vscode/`, `.envrc` and the configuration of mise can also run code (see [Volumes and Host files](security-model.md#volumes-and-host-files)). In `package.json`, read each changed line of `scripts`, and each new dependency. Do not open the folder of a volume on the Mac, `~/.microsandbox/volumes/first-sandbox_work/` for the volume `work`.

## Step 11: Stop the environment

In the sandbox, run `exit`. On the Mac, from any folder:

```sh
la-boiste stop first-sandbox
```

With no name, `la-boiste stop` uses the `Boistefile.cue` of the current folder, so it works only in `~/first-sandbox`.

The next `la-boiste start` in `~/first-sandbox` does not build the image again. The volume `work` keeps the project. Claude Code should keep its sign-in, but this is not tested. If Claude Code asks you to sign in again, do it again.

## What we built

We installed la boiste and made an environment from one file. Its sandbox reaches only Claude and npm. We copied a project into it with Git and no forge, saw the website on the Mac, and got the work of the agent back as a branch to review.

## Next steps

- To work through GitHub or another forge: [How to work on one of your projects](sandbox/how-to-work-on-a-project.md).
- To give the sandbox one more host: [How to allow a domain](sandbox/how-to-allow-a-domain.md).
- If something fails: [How to troubleshoot la boiste](cli/troubleshooting.md).
- What the sandbox protects, and what it does not: [About the security model](security-model.md).
- To drive the agents from an ADE such as Orca or VS Code (VS Code: not known): [How to connect an ADE to a sandbox](sandbox/how-to-connect-an-ade.md).

## Status of this tutorial

The maintainer did the copy in and out with Git and no forge, the sign-in of Claude Code, and a session with a prompt once, and did not keep the commands of that run. The port forward of step 9 (with a Python web server) was tested, with its commands. Not known: that the sign-in stays after a new `la-boiste ssh`. See [Verification status](verification.md#agents-and-mcp).

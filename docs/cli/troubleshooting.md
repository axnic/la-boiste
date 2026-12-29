# How to troubleshoot la boiste

> **In short.** Find your symptom in the list below. Each entry gives the cause and the action. Start with [First checks](#first-checks). The most common problems of a first install: [`command not found`](#the-shell-says-la-boiste-command-not-found) (the `PATH`), [macOS refuses to open `la-boiste`](#macos-refuses-to-open-la-boiste), [`git` asks for the developer tools](#git-asks-to-install-the-developer-tools), [a keychain password](#macos-asks-for-the-keychain-password-at-each-start), and [`npm install` fails](#npm-install-fails-in-the-sandbox).
>
> - **Install and first run:** [no Boistefile](#check-says-that-there-is-no-boistefile), [the file does not parse](#check-says-that-the-file-does-not-parse), [msb not installed](#doctor-says-that-msb-is-not-installed), [file of a secret](#check-says-that-the-file-of-a-secret-does-not-exist), [Git identity](#git-commit-says-author-identity-unknown), [sign-in of Claude Code](#the-sign-in-of-claude-code-fails), [`import` fails](#import-la-boistedevboiste-fails), [`from: mise` removed](#check-says-that-from-mise-does-not-exist-any-more), [`image.from` with `mise.#Image`](#check-reports-an-error-on-imagefrom-of-a-sandbox-that-unifies-misesandbox).
> - **Build:** [first `start` is long](#the-first-start-takes-a-long-time), [build waits](#a-build-waits-before-it-starts), [full disk](#the-disk-of-the-host-is-full-or-almost-full), [`buildkitd not ready`](#a-build-fails-with-buildkitd-not-ready), [build exits with code 3](#a-build-exits-with-code-3).
> - **`start`, `stop` and the Daemon:** [Daemon not ready](#start-fails-the-daemon-is-not-ready), [another daemon](#the-log-says-another-daemon-runs-for-this-sandbox), [code 3](#start-exits-with-code-3-validation-needed), [name of another file](#start-refuses-the-name-belongs-to-another-file), [volume kind or size](#start-refuses-a-volume-cannot-change-its-kind-or-its-size), [stale image](#status-reports-a-stale-image-or-a-stale-sandbox), [failed setup or service](#status-shows-a-failed-setup-a-failed-service-or-an-mcp-server-that-is-down), [restart after `msb stop`](#the-sandbox-restarts-after-msb-stop), [`stop` fails](#stop-fails), [keychain password](#macos-asks-for-the-keychain-password-at-each-start), [sleep or reboot](#after-a-sleep-or-a-reboot-of-the-host).
> - **SSH:** [host identification changed](#ssh-says-that-the-remote-host-identification-changed), [Daemon dead](#ssh-cannot-connect-and-the-daemon-is-dead), [no sandbox named](#la-boiste-ssh-says-no-sandbox-named), [`ssh --` and tools](#a-command-with-la-boiste-ssh----cmd-does-not-find-a-tool-or-ssh_auth_sock), [`ssh --` not found](#la-boiste-ssh----command-line-fails-with-not-found), [ADE server](#an-ade-server-does-not-start-after-a-rebuild), [signed commit](#a-signed-commit-fails).
> - **Network and registries:** [a domain](#the-sandbox-cannot-reach-a-domain), [`git push` over SSH](#git-push-over-ssh-fails), [pulls hang](#image-pulls-hang-for-a-short-time-then-fail), [no credential](#a-pull-or-push-to-a-registry-fails-with-no-credential), [`407`](#a-pull-through-the-registry-proxy-fails-with-407-or-fails-for-every-image), [MCP server with no tool](#an-mcp-server-shows-no-tool).
> - **Memory and files:** [out of memory](#the-agent-process-stops-with-an-out-of-memory-error), [corrupt volume](#a-volume-is-corrupt), [file lost after a rebuild](#a-file-in-the-sandbox-disappeared-after-a-rebuild), [bug report](#what-to-attach-to-a-bug-report).

This guide helps you find the cause of a problem and fix it. Find your symptom in the list. Each entry gives the cause and the action.

## First checks

1. Check the Host. Do the `Fix:` line of each `✗`.

   ```text
   la-boiste doctor
   ```

2. Check the state.

   ```text
   la-boiste status
   ```

3. Read the logs.

   ```text
   la-boiste logs
   ```

4. Check the configuration.

   ```text
   la-boiste check
   ```

If a crash is the cause, see [How to recover after a crash](../sandbox/how-to-recover-after-a-crash.md).

## After a sleep or a reboot of the Host

- Cause: the Daemon is not a system service. After a reboot, the Daemon and the MicroVMs do not run.
- Action: follow [The Host restarted](../sandbox/how-to-recover-after-a-crash.md#the-host-restarted). An SSH connection can also start the Daemon again: see [SSH cannot connect and the Daemon is dead](#ssh-cannot-connect-and-the-daemon-is-dead).
- Not known: the effect of a sleep of the Host on a running sandbox. If `la-boiste status` shows a problem after a sleep, run `la-boiste stop`, then `la-boiste start`.

## What to attach to a bug report

Attach the output of these commands, run in the folder of the configuration file:

```text
la-boiste --version
msb --version
la-boiste doctor
la-boiste check
la-boiste status --format json
la-boiste logs -n 200
```

Add the operating system and the processor of the Host. The Daemon log (`la-boiste logs`) holds no real value of a secret (see [Secrets reference](../sandbox/secrets.md)). It can hold names of sandboxes and services, paths, domains and fingerprints of SSH keys. Read it before you share it. For a vulnerability, do not open a public issue: see [SECURITY.md](../../SECURITY.md).

## The shell says `la-boiste: command not found`

- Cause: the folder of the `la-boiste` binary is not in the `PATH` of the shell. The install steps put it in `~/.local/bin`, and a new Mac does not have this folder in the `PATH`.
- Action: check that the file is there: `ls -l ~/.local/bin/la-boiste`. For `zsh`, the shell of macOS, run `echo 'export PATH="$HOME/.local/bin:$PATH"' >> ~/.zprofile`, then open a new terminal. The commands for `bash` and `fish` are in [Add `~/.local/bin` to the `PATH`](how-to-install.md#add-localbin-to-the-path). With mise, check that the shell activates mise (`mise doctor`).

## macOS refuses to open `la-boiste`

- Symptom: macOS says that it cannot open `la-boiste`, because Apple cannot verify it.
- Cause: a web browser downloaded the archive and marked it with the quarantine attribute. The binary is signed ad hoc and it is not notarized by Apple.
- Action: run `xattr -d com.apple.quarantine ~/.local/bin/la-boiste`. See [How to install la boiste](how-to-install.md#install-la-boiste-from-a-release-archive).

## macOS asks for the keychain password at each `start`

- Symptom: at each `start`, macOS asks for the keychain password, for `la-boiste` and the item `dev.microsandbox.managed-secret`.
- Cause: macOS, on the Host and not the sandbox, asks for access to an item that msb writes in the login keychain. msb writes an item only for a Boistefile with `secrets` (see [Keychain item of msb](../sandbox/secrets.md#keychain-item-of-msb)). There are two cases:
  - You clicked **Allow**, which gives one access only: macOS asks at each `start`.
  - This is a new binary of la boiste, with a new code signature: one prompt for each version (cause given by the maintainer, not verified).
- Action: click **Always Allow**, once for each version of la boiste. This binary then reads the msb item with no prompt. **Allow** asks again at each `start`.
- If the prompt comes back after **Always Allow** with the same version, attach `daemon.log` to a bug report (see [What to attach](#what-to-attach-to-a-bug-report)).
- If you refuse the access, the Daemon tries again, and each try can ask again. The delay is in [Supervision loop](../daemon/reference.md#supervision-loop).

## `git` asks to install the developer tools

- Symptom: on macOS, `git --version` opens a window that asks to install the command line developer tools, or `doctor` shows `the developer tools of macOS are not installed`.
- Cause: macOS has no `git` until these tools are installed. `/usr/bin/git` is only a stub.
- Action: click **Install**, or run `xcode-select --install`. Then run `la-boiste doctor` again.

## `doctor` says that msb is not installed

- Symptom: `doctor` shows `✗ msb            not installed`, or `installed in ~/.local/bin, which is not in the PATH`.
- Cause: the shell does not find `msb`.
- Action: do the `Fix:` line under it, open a new terminal, then run `la-boiste doctor` again.

## `check` says that there is no Boistefile

- Symptom: `Error: no Boistefile or Boistefile.cue in this folder`.
- Cause: the terminal is not in the folder of the sandbox, or the file has another name, for example `Boistefile.cue.txt`.
- Action: go to the folder (`cd ~/first-sandbox`), and run `ls` to see the name of the file. Rename it with `mv Boistefile.cue.txt Boistefile.cue`. `la-boiste list` shows the sandboxes that already started.

## `check` says that the file does not parse

- Symptom: `✗ Configuration  the file does not parse`, with a line such as `{\rtf1` and `illegal character`.
- Cause: an editor saved the file as rich text, for example TextEdit, or a paste cut a line.
- Action: write the file again with `curl` or with the block of [the tutorial](../getting-started.md#step-2-write-the-configuration). With TextEdit, select **Format > Make Plain Text** first.

## `check` says that the file of a secret does not exist

- Symptom: `✗ Secrets` with `# the file does not exist` under the `from` of a secret.
- Cause: `check` reads each source of a secret on the Host. The file of the token is missing, or its path is wrong.
- Action: create the file as [Give a token for a private repository and a push](../sandbox/how-to-work-on-a-project.md#give-a-token-for-a-private-repository-and-a-push) says, then run `check` again.

## `npm install` fails in the sandbox

- Symptom: `npm install` in the sandbox fails with an error that names `registry.npmjs.org`, for example `ENOTFOUND` or `could not resolve`.
- Cause: `registry.npmjs.org` is not in `allowOutbound`.
- Action: add `registry.npmjs.org:443` to `allowOutbound`, for example `allowOutbound: "registry.npmjs.org:443": true`. Then run `la-boiste start`: it creates a new main MicroVM, and the volumes stay.

## `git commit` says `Author identity unknown`

- Cause: the sandbox has no Git identity (`/etc/gitconfig`). `~/.gitconfig` is not in a volume, so a `git config --global` in the sandbox is lost at a rebuild.
- Action: add the identity to the file: `git: {name: "Your Name", email: "you@example.com"}` in `#mise` of the sandbox, then run `la-boiste start`. See [How to sign commits from the sandbox](../sandbox/how-to-sign-commits.md).

## The first `start` takes a long time

- Cause: the first `start` builds the image. It also creates the builder MicroVM, which downloads BuildKit. The next starts use the built image.
- Action: wait. `start` shows a spinner with the step in progress and the time in a terminal. The measured build times are in [Sandbox reference](../sandbox/reference.md#measures). If the build stops, read the log: `start` prints its path.

## A build waits before it starts

- Symptom: the build log shows `builder: still short of memory, starting anyway`, or `start` or `rebuild` stays a long time before the first step.
- Cause: the builder waits for free memory (see the row `Lock` of [Builder](../sandbox/reference.md#builder)). When the sandbox runs, its main MicroVM uses memory during the build.
- Action: wait, or close other applications. To free the memory of the sandbox, run `la-boiste stop` first, then the command again.

## The disk of the Host is full or almost full

- Symptom: a build fails with an error that does not name the disk.
- Cause: the disk of the Host is full. A full disk makes builds fail with errors that do not name the disk. The disks of the builder grow and do not shrink (see [Builder](../sandbox/reference.md#builder)).
- Action: free disk space on the Host. La boiste needs about 12 GB. Then run `start` again. These items take space:
  - Find what uses the space: [`la-boiste system df`](commands.md#system).
  - Volumes (they hold your data): `la-boiste volume ls` lists them. `la-boiste volume prune` removes the volumes that no sandbox declares, with their data.
  - Images (can be made again): `la-boiste image prune` removes the images that no sandbox uses.
  - The build cache (can be made again): `msb remove --force lb-builder`, then `msb volume rm lb-builder-cache`. The next build creates both again and runs every step. See [Builder](../sandbox/reference.md#builder).
  - Other data of msb: `msb df` shows the space that msb uses, and `msb image prune` removes the images that no sandbox uses. Warning: both act on the images of msb that la boiste did not make (see [Clean the Host fully](../sandbox/how-to-remove-a-sandbox.md#clean-the-host-fully)). Not known: that a `disk` volume gives space back when its data shrinks. `du -sh ~/.microsandbox` gives the total. See [Files of msb](host-integration.md#files-of-msb).

## A build fails with `buildkitd not ready`

- Symptom: after one minute, a build fails with `buildkitd not ready: ...`. The error holds the end of the log of `buildkitd`.
- Cause: the build cache can be broken. A new builder takes the same cache.
- Action: run `msb remove --force lb-builder`, then `msb volume rm lb-builder-cache`. Then run `la-boiste start`. The build creates both again and runs every step.

## `uv` fails with `UnknownIssuer`, or `uv python install` fails with a DNS error

- Symptom 1: `uv pip install` fails with `invalid peer certificate: UnknownIssuer`.
- Cause 1: `uv` does not use the system store, and `SSL_CERT_FILE` is not set. msb sets it in the MicroVM (seen with a closed network). A shell that clears it does not have it. An image of your own gets it too (see [Environment variables](../sandbox/reference.md#environment-variables)).
- Action 1: set `SSL_CERT_FILE=/etc/ssl/certs/ca-certificates.crt`, or run `uv` with `--tls-ca-store system`. `pip` is not affected.
- Symptom 2: `uv python install 3.13` fails with "Name or service not known".
- Cause 2: `github.com` or `release-assets.githubusercontent.com` is not in `allowOutbound`.
- Action 2: add `github.com:443` and `release-assets.githubusercontent.com:443`. See [Python tools in the sandbox reference](../sandbox/reference.md#environment-variables).

## `ssh-add -L` says `Permission denied` after `stop` and `start`

- Seen once: `/run/lb/ssh-agent.sock` was owned by root with mode 0600. The cause is known: the socket of the previous boot stayed on the disk of the MicroVM. The code now removes it at the start of the relay. The fix was checked in a MicroVM (5 `stop` and `start` cycles, 2026-12-23) and the defect did not come back. If it comes back, report it. To continue, run `la-boiste stop` and `la-boiste start` again. See [How to sign commits](../sandbox/how-to-sign-commits.md#limits).

## The sign-in of Claude Code fails

- Cause 1: the URL does not open. The sandbox has no web browser, so Claude Code cannot open the URL itself.
- Action 1: copy the whole URL from the terminal and open it in the web browser of the Host. A long URL can wrap on several lines: copy all of it.
- Cause 2: the code is refused. The code can be incomplete or too old.
- Action 2: copy the code again, with no space. If it is still refused, exit Claude Code, run `claude` again and use the new URL.
- Cause 3: Claude Code shows a connection error. A domain that Claude Code needs is not in the allow list.
- Action 3: see [How to allow a domain](../sandbox/how-to-allow-a-domain.md#diagnose-a-denied-request).

The sign-in of Claude Code in a sandbox was seen in the quickstart (no command recorded). See [How to sign in to Claude Code in a sandbox](../sandbox/how-to-sign-in-to-claude-code.md).

## `start` fails: the Daemon is not ready

- With `sandbox not ready: <error> (see <path of daemon.log>)`, the Daemon got the same error three times: correct the cause that the error names. A command of a secret that fails with `exit status 127` did not find a program.
- Cause: the Daemon did not make the sandbox ready in 180 seconds. The error is `daemon not ready after 180s (see <path of daemon.log>)`. The sandbox can be slow to boot, or a step of the set-up failed.
- Action: run `la-boiste logs`. Look for the line `sandbox not ready`. It gives the reason of the last failed step. The Daemon tries the set-up again after a delay that grows (see [Supervision loop](../daemon/reference.md#supervision-loop)). If the log shows the same error again and again, fix that error. If the reason is the container engine, check that the registry credentials are available. The Daemon waits up to 90 seconds for the engine. Then run `la-boiste start` again.

`la-boiste logs` shows the log of the Daemon (`daemon.log` in the state directory). `la-boiste logs -f` follows it: the options go to `tail`.

## The log says `another daemon runs for this sandbox`

- Cause: another process holds the lock file of the state directory. It can be a second user who runs the same sandbox, or a process that is not the Daemon.
- Action: find the process that holds the lock file of the state directory (for example with `lsof` on the file). If it is the Daemon of this sandbox, nothing is wrong: `start` is idempotent and does not start a second Daemon. If it is another process, stop it, then run `la-boiste start` again.

## SSH says that the remote host identification changed

- Cause: the client has an old key for this host. A rebuild keeps the host key, so this happens only for a sandbox that was created before the `host_key` file existed (its first rebuild gives one new key), after `remove` then `start`, when the Daemon could not copy the key (the log has the warning `keep the SSH host key`), or when the client does not use the SSH configuration of the state directory.
- Action: make the client use the `ssh_config` of the state directory. Do not edit `~/.ssh/known_hosts`: the CLI does not write there. For the rule, see [Daemon reference](../daemon/reference.md#state-directory).
- Case: an ADE says that it is not the same machine, or loses the connection after a rebuild. The ADE keeps its own record of the host. This is expected after the first rebuild that follows an upgrade, and after `remove`. Action: see [After a rebuild](../sandbox/how-to-connect-an-ade.md#after-a-rebuild).

## SSH cannot connect and the Daemon is dead

- Cause: the Daemon stopped while the sandbox runs.
- Action: connect again. The `ProxyCommand` restarts the Daemon (see [Daemon reference](../daemon/reference.md#process)). If the message says that the file changed, run `la-boiste start` to apply the change. If the message says that the sandbox never started, run `la-boiste start`. To restart the Daemon at once, see [How to check and restart the Daemon](../daemon/how-to-operate.md). If the connection still fails, run `la-boiste logs`.

## `la-boiste ssh` says `no sandbox named`

- Symptom: `error: no sandbox named '<name>'`, then a `tip:` line and the usage line. The exit code is 2.
- Cause: no sandbox of this Host has this name. The name is the `name` field of the Boistefile, not the name of its folder.
- Action: run `la-boiste list`, and use a name that it shows. If the name is not in the list, run `la-boiste start` in the folder of the Boistefile first. The path of the `ssh_config` file also contains the name: `~/.local/state/la-boiste/<name>/ssh_config`.

## `start` exits with code 3: validation needed

- Cause: something must be validated (a new or changed command, an image to build, a change of the plan) and there is no terminal to ask. The command printed `Validation needed (no terminal)` (or `ASK THE USER` for an AI agent), the changes and one ID for each thing. It did nothing. If a command was not validated, the builds are not listed yet: validate the commands, then run `start` again to get the build IDs (see [the two rounds](commands.md#two-rounds-when-a-command-feeds-an-image)).
- Symptom of a loop: the line that the second round printed exits with code 3 again and lists the `change` IDs of the first round. Give the `change` IDs of the first round again, with the IDs of the second round. See [the two rounds](commands.md#two-rounds-when-a-command-feeds-an-image).
- Action: read the changes. Run the `la-boiste start --allow-<id> ...` line that the command printed, or run `la-boiste start` in a terminal. There is no `--yes`: each ID must be named. If you pass only some IDs, the command lists the remaining ones. See [Validation of changes](commands.md#validation-of-changes).

## `start` refuses: the name belongs to another file

- Cause: another configuration file already owns a sandbox with this `name`. The error names that file.
- Action: run `la-boiste remove` with that file, or rename the sandbox in the new file. See [CLI commands](commands.md#start).

## `start` refuses: a volume cannot change its kind or its size

- Symptom: `start` or `rebuild` fails with `a volume cannot change its kind or its size: '<name>@<volume>' is dir on the Host, the file declares disk 512 MiB`. `status` shows `! Volume <name>@<volume> changed`.
- Cause: the Boistefile changed the kind or the size of a volume that exists on the Host. msb keeps a volume as it created it, and `rebuild` keeps the volumes. Nothing was changed.
- Action: copy the data of the volume that you must keep (see [Files and code in and out with no forge](commands.md#files-and-code-in-and-out-with-no-forge)). Then run `la-boiste stop`, `la-boiste volume rm <name>@<volume>` and `la-boiste start`. `start` creates the volume again with the declared kind and size. To keep the old volume, put back its kind and size in the Boistefile. See [Volume lifetime](../sandbox/reference.md#volume-lifetime).

## `status` reports a stale image or a stale sandbox

- Cause: an input of an image changed, or the network, the resources, the mounts or the file changed. `status` shows each stale item and its reason, for example `! Sandbox ... its configuration changed: start recreates it` or `! Config the file changed since the start`.
- Action: run `la-boiste start`. It rebuilds the images or recreates the main MicroVM. Until then, the old rules stay. See [How to change a sandbox](how-to-change-a-sandbox.md).

## `status` shows a failed setup, a failed service or an MCP server that is down

- Symptom: `status` shows `✗ Sandbox running setup failed: <error>`. Cause: the Daemon could not set up the sandbox, for example the container engine did not start. The Daemon tries again after a delay that grows (see [Supervision loop](../daemon/reference.md#supervision-loop)). Action: read the error and `la-boiste logs`. If the problem stays, run `la-boiste stop`, then `la-boiste start`.
- Symptom: the Daemon tree of `status` shows `✗ <name> failed <error>`. Cause: the Daemon could not provision this service in the sandbox, for example the guest relay did not start. The Daemon tries again after a delay that grows (see [Supervision loop](../daemon/reference.md#supervision-loop)). Action: read the error and `la-boiste logs`. If the problem stays, run `la-boiste stop`, then `la-boiste start`.
- Symptom: the Daemon tree of `status` shows `✗ <name> no answer`. Cause: the Daemon runs but did not answer in 2 seconds. It is stuck, or it is a Daemon of an older version of la boiste, with no control socket. Action: run `la-boiste logs`, then `la-boiste stop` and `la-boiste start`. If `stop` fails, see [`stop` fails: the Daemon does not stop](#stop-fails-the-daemon-does-not-stop).
- Symptom: `status` shows `✗ unreadable answer` in the Daemon tree. Cause: the Daemon answered, but it is of another version of la boiste than the CLI, for example after an update of la boiste. See [Control socket](../daemon/reference.md#control-socket). Action: run `la-boiste stop`, then `la-boiste start`. The new Daemon has the version of the CLI.
- Symptom: `status` shows `✗ <server> down` in the `MCP servers` box. Cause: the server did not start, or it stopped. The Daemon does not start an HTTP server again. Action: run `la-boiste logs` and look for the lines of the server, for example a missing image, a bad secret or a command that is not approved. Then run `la-boiste stop` and `la-boiste start`. See also [An MCP server shows no tool](#an-mcp-server-shows-no-tool).
- `idle` in the `MCP servers` box is not a problem: a stdio server has a process only while an agent is connected.

## `git push` over SSH fails

- Symptom: in the sandbox, `git push` to a forge over SSH fails, for example with `Connection closed`.
- Cause: the [quickstart file](../../examples/quickstart/Boistefile.cue) opens GitHub on port 443 only. SSH needs a `github.com:22` rule, which turns [strict mode](../sandbox/network-reference.md#strict-mode) off, and a key that is registered on the forge (see [Push the commit](../sandbox/how-to-sign-commits.md#push-the-commit)).
- Action: push over HTTPS with a token. See [Give a token for a private repository and a push](../sandbox/how-to-work-on-a-project.md#give-a-token-for-a-private-repository-and-a-push). For an existing clone with an SSH remote, also run `git remote set-url origin https://github.com/<owner>/<project>.git` in the clone.

## The sandbox restarts after `msb stop`

- Cause: the Daemon starts a stopped MicroVM again.
- Action: use `la-boiste stop`. Do not stop the MicroVM with another tool.

## The sandbox cannot reach a domain

- Cause: the domain is not in the allow list, or the rule does not open its port. msb refuses it outside the sandbox. There is no Host log of the refusals.
- Action: see [How to allow a domain](../sandbox/how-to-allow-a-domain.md). For the signs inside the sandbox, see [Network reference](../sandbox/network-reference.md).

## Image pulls hang for a short time, then fail

- Cause: the Daemon died, or the route of the registry proxy reached its limit of 256 connections.
- Action: run `la-boiste start`. Try again.

## A pull or push to a registry fails with no credential

- Cause: the Daemon skipped the registry. The credential came from an environment variable. The Daemon read the variable at the first start. After a reboot of the Host, `la-boiste connect` restarted the Daemon with the environment of the SSH client, and the variable was not set. The Daemon logs that it skips the registry.
- Action: set the variable in your shell, then run `la-boiste stop` and `la-boiste start`. For a durable fix, use a `command` source or a `file` source. See [CLI and the Host](host-integration.md#value-sources).

## The agent process stops with an out-of-memory error

- Cause: the sandbox has too little memory. The default of la boiste is 2G. An ADE server or an agent CLI in a build can need more than 2G.
- Action: raise `sandbox.resources.memory` in the configuration of the sandbox, for example `sandbox: resources: memory: "3G"`. Then run `la-boiste start`: it creates a new main MicroVM with the new memory. See [How to change a sandbox](how-to-change-a-sandbox.md).

## An ADE server does not start after a rebuild

- Cause: the processes of the old main MicroVM did not stop cleanly. The lock of the old server stayed in a volume. `rebuild` reports this failure, as `stop` does.
- Action: see [How to recover after a crash](../sandbox/how-to-recover-after-a-crash.md).

## `stop` fails

- Cause: a process did not stop, or an engine did not stop cleanly. The Daemon stops the MicroVM anyway. `stop` fails by design, so that you can see the problem.
- Action: read the names of the processes in the output of `stop`. Close the ADE and the IDE that connect to the sandbox (see [Before a rebuild](../sandbox/how-to-connect-an-ade.md#before-a-rebuild)), then run the command again. If the Daemon is dead, `stop` runs the same sequence itself. The next start can find a stale lock in a volume. See [How to recover after a crash](../sandbox/how-to-recover-after-a-crash.md). For the sequence, see [Daemon reference](../daemon/reference.md#stop-sequence).

## `stop` fails: the Daemon does not stop

- Symptom: after 3 minutes, `stop` fails with `the daemon does not stop (see <state directory>/daemon.log)`.
- Cause: the Daemon did not exit after the request to stop. Read the log with `la-boiste logs`. The line `signal` shows that the Daemon got the request. The line `stop failed` gives an error of the stop sequence.
- Action (read in the code, not tested): get the pid of the Daemon from `la-boiste status`, run `kill <pid>`, then run `la-boiste stop` again. With no Daemon, `stop` stops the sandbox itself.
- If `kill <pid>` has no effect (read in the code, not tested): the Daemon is in its stop sequence and does not read the signal. Run `kill -9 <pid>`, then run `la-boiste stop`. Risk: `kill -9` cuts the stop sequence, so a step of it can stay undone. `stop` then stops the sandbox itself. Run `la-boiste status` to check the result.
- If the problem stays, or to report it, see [What to attach to a bug report](#what-to-attach-to-a-bug-report).

## `import "la-boiste.dev/boiste"` fails

- Cause: a `cue.mod` folder above the folder of the configuration, for example `/tmp/cue.mod`, could break the import of the helpers.
- Action: the CLI embeds the helpers and does not read a `cue.mod` above the configuration. Update the CLI. If the error stays, move the stray `cue.mod` away.

## An MCP server shows no tool

- Cause 1: the agent does not declare the server. Action 1: run `lbguest mcp list` in the sandbox and declare each server: see [Connect the agent](../../examples/mcp-servers/README.md#connect-the-agent).
- Cause 2: the server is an HTTP server in a MicroVM that listens on `127.0.0.1`. The Daemon cannot reach it.
- Action 2: make the server listen on `0.0.0.0`. See the example [mcp-servers](../../examples/mcp-servers/README.md).
- Cause 3: the server does not start, or it needs a file of the sandbox that it cannot see. Action 3: run `la-boiste logs` and look for the lines of the server. See [Differences from a local run](../architecture.md#differences-from-a-local-run).

## A pull through the registry proxy fails with `407`, or fails for every image

- Cause 1: a `registry:2` in the sandbox listens on `localhost:5000`. This is an expected constraint: the relay of the registry proxy uses this port in the sandbox.
- Action 1: make your registry listen on another port.
- Cause 2: a bad registry token. It breaks every pull through the proxy, public images included. The message "upstream registry did not answer" can hide a refusal of the registry.
- Action 2: fix the token, then run `la-boiste stop` and `la-boiste start`.

## A command with `la-boiste ssh -- <cmd>` does not find a tool or `SSH_AUTH_SOCK`

- Cause: `ssh -- <cmd>` runs `sh -c`, with no login shell. There is no `SSH_AUTH_SOCK` and no alias. The `PATH` has the mise shims (the image sets `ENV PATH`).
- Action: run `la-boiste ssh -- zsh -lic '<command line>'`. Use the `shell` of the image in place of `zsh`.

## `la-boiste ssh -- '<command line>'` fails with `not found`

- Cause: each argument after `--` reaches the sandbox as one word. A command line in one argument is the name of one command. See [ssh](commands.md#ssh).
- Action: give the command line to a shell: `la-boiste ssh -- sh -c '<command line>'`.

## A signed commit fails

- Cause: the signing tool is missing in the image. `git` fails with "cannot run ssh-keygen".
- Action: add the package that holds `ssh-keygen` to the image. Then run `la-boiste rebuild`. See [How to sign commits from the sandbox](../sandbox/how-to-sign-commits.md).

## A volume is corrupt

- Cause: two sandboxes used the same disk volume, or a crash corrupted the engine cache.
- Action: use one disk volume for one sandbox only. For the recovery of an engine volume, see [How to recover after a crash](../sandbox/how-to-recover-after-a-crash.md). For the volumes, see [Sandbox reference](../sandbox/reference.md).

## `check` says that `"from: mise"` does not exist any more

- Symptom: the `Image` line of `check` shows `"from: mise" does not exist any more: import "la-boiste.dev/boiste/mise" and unify mise.#Sandbox & {#mise: {...}} into sandbox`.
- Cause: the file uses the old form `image: from: mise: {...}`. The managed image is now a library.
- Action: follow [Upgrade from lists to sets](../configuration.md#the-managed-image-is-a-library).

## `check` reports an error on `image.from` of a sandbox that unifies `mise.#Sandbox`

- Symptom: the `Image` line of `check` shows `invalid image reference` on `from` and `field not allowed` on `build`.
- Cause: `mise.#Sandbox` sets `image.from` to a Dockerfile and `image.build`. The sandbox also sets `image.from` to a reference. The two values conflict.
- Action: keep one of the two. For an image of your own, remove `mise.#Sandbox`. Set `#install: false` on the products (or leave it: without `mise.#Sandbox`, `#mise` is not read). Install the harness in your image yourself. See [Reference of the boiste library](../boiste-library.md#harnesses).

## A build exits with code 3

- Symptom: `build` printed `Validation needed (no terminal)` with a line of kind `build`.
- Cause: an image is to build and there is no terminal to validate it. This happens in a script or in CI.
- Action: run the `la-boiste build --allow-<id> ...` line, or run the command in a terminal. See [Validation of changes](commands.md#validation-of-changes).

## A file in the sandbox disappeared after a rebuild

- Cause: the file was not in a declared volume. The root file system is new after a rebuild.
- Action: declare a volume for the path. See [Sandbox reference](../sandbox/reference.md).

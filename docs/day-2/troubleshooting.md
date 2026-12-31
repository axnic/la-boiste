# Troubleshooting

Search your message below. If it is not there, run these commands and read each `✗`.

```sh
la-boiste doctor
la-boiste check
la-boiste status
la-boiste logs -n 200
```

For a bug report, add the output of these commands, `la-boiste --version`, `msb --version` and your system. The log
can hold names, paths and domains: read it before you share it. For a vulnerability,
[report it](../security/README.md#report) in private.

## Install

| Message | Cause | What to do |
|---|---|---|
| `command not found: la-boiste` | The folder is not in the `PATH`. | [Add it](../other-installs.md#path), or activate mise. |
| macOS cannot verify `la-boiste` | A web browser downloaded the archive. | `xattr -d com.apple.quarantine ~/.local/bin/la-boiste` |
| `not installed` (msb line) | msb is missing. | [Install](../getting-started.md#install) msb. |
| `installed in ~/.local/bin, which is not in the PATH` | The shell does not see msb. | [Add the folder](../other-installs.md#path). |
| `the runtime that creates the sandboxes is not in` | msb is installed in another way. | Run the command of the `Fix:` line. |
| `0.8.7 is tested` | Another msb version. A warning only. | Keep it. [Go back](update.md#msb) only if a sandbox fails. |
| `/dev/kvm is missing, and msb needs KVM` | No virtualization. | Turn it on in the firmware or in the VM. |
| `the developer tools of macOS are not installed` | `git` is only a stub. | `xcode-select --install` |

## Start

| Message | Cause | What to do |
|---|---|---|
| `no Boistefile or Boistefile.cue in this folder` | Wrong folder or file name. | `cd` to the folder, or give a name from `la-boiste list`. |
| `the file does not parse` | Syntax error, or a rich text file. | Fix the line that `check` shows. Save as plain text. |
| `the file does not exist` | A source of a secret or a mounted file is missing. | Create it, then run `check`. |
| `is not set` | A `from: env:` variable is missing. | Set it, then `stop` and `start`. |
| `"from: mise" does not exist any more` | Old form of the file. | Use `mise.#Sandbox & {#mise: {...}}`, with no `image.from`. |
| `Validation needed (no terminal)` | Exit code 3: nobody can answer. | [Approve](../cli/changes.md#approval) with a terminal or with the IDs. |
| `cancelled: nothing was started` | You answered `no`. | Run `start` again. |
| `the name "<name>" belongs to <file>` | Another file uses this `name`. | Rename, or run `la-boiste remove` with that file. |
| `a volume cannot change its kind or its size` | msb keeps a volume as it was made. | Restore the old value, or copy the data and `volume rm` it. |
| `no sandbox named` | The name is the `name` field, not the folder. | `la-boiste list` |
| `daemon not ready after 180s` | The set-up of the sandbox does not end. | `la-boiste logs`, find `sandbox not ready`, then `start`. |
| `sandbox not ready:` | The set-up fails each time. | Fix the cause that the message gives. |
| `another daemon runs for this sandbox` | A Daemon already holds the lock. | `la-boiste stop`, then `start`. |
| `still running after the stop:` | A process did not stop. The MicroVM is stopped. | Close the editors that connect to it. |
| `the daemon does not stop` | The [Daemon](../architecture/daemon.md#daemon) hangs. | Kill the PID of `status`, then `stop` again. |
| Keychain password at each `start` (macOS) | You chose Allow, or the binary is new. | Click Always Allow. |

## After a crash

After a crash or a reboot of your computer, set the variables that your secrets read, then run `la-boiste start`. The
files [are kept](../architecture/lifecycle.md#what-is-kept), except the last writes. Then, only if it fails:

1. `another daemon runs for this sandbox`: run `la-boiste stop`, then `la-boiste start`.
2. `the daemon does not stop`: kill the PID that `la-boiste status` shows, then run `stop` and `start`.
3. A container says `exec format error`: see [Inside the sandbox](#inside-the-sandbox).
4. The editor does not connect: see [SSH and editor](#ssh-and-editor).

## Network

The rules are in [network](../security/network.md#network).

| Message | Cause | What to do |
|---|---|---|
| `Could not resolve host` | The domain is not allowed, or has a private address. | Add it to `allowOutbound`. See `allowPrivateDomains`. |
| `ENOTFOUND registry.npmjs.org` | npm is not allowed. | `sandbox: allowOutbound: "registry.npmjs.org:443": true` |
| curl error 35 on an IP address | The address is not allowed. | Use the domain, or add a rule for the address. |
| Connection reset when you send a secret | The host is not in `sendTo`. | Add the host to `sendTo`. |
| `invalid peer certificate: UnknownIssuer` | `uv` does not use the system certificates. | `export SSL_CERT_FILE=/etc/ssl/certs/ca-certificates.crt` |
| `strict is true, so these rules do not work` | A port other than 443, or UDP. | Remove `strict: true`. |
| `no rule opens HTTPS (port 443, tcp) to it` | A `sendTo` host is not allowed. | Add `"<host>:443": true`. |
| `407` from the registry proxy, or all pulls fail | Port 5000 is taken in the sandbox, or a bad token. | Free the port or fix the token, then `stop` and `start`. |
| `push refused:` | The repository matches no `push` rule. | Add it to the registry in your file. |
| `registry skipped: no password` (in the log) | The Daemon did not get the variable. | Set it, then `stop` and `start`. |

## Build

| Message | Cause | What to do |
|---|---|---|
| `Could not resolve host` in a build step | The build has its own list. | `sandbox: #mise: buildOutbound: "<host>:443": true` |
| `the build network is closed: its list is build.allowOutbound` | A build needs another host. | The same. |
| A `# syntax=` line in the Dockerfile | It fetches from Docker Hub. | Remove the line, or allow the hosts that the message gives. |
| `buildkitd not ready` | The build cache is broken. | [Delete the cache](clean-up.md). |
| `builder: still short of memory, starting anyway` | The Host has little free memory. | Close applications, or `stop` the sandbox first. |
| A build fails with no clear reason | The disk can be full. | [Free space](clean-up.md). |
| The first `start` is long | It creates the builder and the image. | Wait. |
| `is not built yet: nothing to start with` | `--skip-build` needs each image. | Run `la-boiste start`. |

For a Dockerfile of your own, add the host to `sandbox.image.build.allowOutbound`.

## SSH and editor

| Message | Cause | What to do |
|---|---|---|
| `REMOTE HOST IDENTIFICATION HAS CHANGED` | The client has an old key. | Use the `ssh_config` that `start` prints. |
| `remote port forwarding failed` | `-R` does not work. | Use `-L`, or `port-forward`. |
| `ssh -- '<command line>'` says `not found` | One argument is one command name. | `la-boiste ssh -- sh -c '<command line>'` |
| A tool or `SSH_AUTH_SOCK` is missing after `ssh --` | No login shell. | `la-boiste ssh -- zsh -lic '<command line>'` |
| `the sandbox started with an older la-boiste` | The CLI is newer than the sandbox. | `la-boiste stop`, then `start`. |
| `git push` over SSH says `Connection closed` | Port 22 is not open. | Add it, or push over HTTPS. |
| The editor server does not start after a rebuild | An old lock file in a volume. | Stop its old processes, then remove the lock file: the documentation of the editor names it. |

## Inside the sandbox

A new main MicroVM keeps only [the volumes](../architecture/lifecycle.md#what-is-kept).

| Message | Cause | What to do |
|---|---|---|
| `Author identity unknown` | No Git name and email. | `#mise: git: {name: "...", email: "..."}`, then `start`. |
| `cannot run ssh-keygen` | The signing tool is missing. | Add `#mise: packages: {"openssh-keygen": true}`, then `start`. |
| A file is gone after a rebuild | It was not in a volume. | Declare a volume for its folder. |
| Claude Code cannot open the sign-in URL | The sandbox has no browser. | Copy the whole URL to the browser of the Host. |
| A process is killed: out of memory | The default is 2G. | `sandbox: resources: memory: "3G"`, then `start`. |
| An MCP server shows no tool | The agent does not declare it. | Run `lbguest mcp list`, then add each server to the agent. |
| `exec format error` in a container | The engine cache is corrupt. | `stop`, `volume rm` its storage volume, `start`. |

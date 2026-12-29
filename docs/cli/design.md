# About the design of the CLI

This document explains why the CLI works as it does. The terms are in the [Glossary](../glossary.md). The commands are in [CLI commands](commands.md). The Host facts are in [CLI and the Host](host-integration.md).

> **In short.** The CLI reads one strict file, writes only in its state directory, and gives every SSH client the same path. `check` and `plan` come before `start`, and `start` asks before it runs a command or builds an image: no flag approves everything. Secrets have a name and a source, never a value in the output. `stop` is strict, and a rebuild gives a new main MicroVM identity. The output style and the exit codes are fixed here and in [CLI commands](commands.md).

The CLI is the part of la boiste that the user touches. It has one job: it makes the sandbox match the configuration, and it never reaches outside its own area.

## One file, read strictly

The configuration is one CUE file, `Boistefile.cue`. The CLI is in Go, uses the CUE library and embeds the schema. So the user needs no CUE tool and no `cue.mod`. The format is in [About the configuration](../configuration.md).

The CLI is strict. An unknown field is an error. CUE checks the shape of the file. `check` does the remaining work. It turns each rule of the schema into a readable message. It also makes sure that the Host files, the Dockerfiles and the build contexts exist.

## The CLI writes in one directory

The CLI writes the state of a sandbox only in its state directory. It never edits `~/.ssh`. It writes no `launchd` or `systemd` file. Next to the configuration, it writes only one file: `Boistefile.lock`. It never writes the configuration.

The reason is trust. A tool that edits `~/.ssh/config` can break the SSH access of the user to every other machine. A tool that installs a system service stays on the Host after the user stops using it. With one directory, the user can read everything that the CLI did.

This rule covers the CLI only. msb keeps its own state under `~/.microsandbox`: images, volumes, snapshots and the disks of the builder. A full cleanup of the Host also needs msb. See [CLI and the Host](host-integration.md#files-of-msb).

The cost: the SSH client does not know the sandbox by default. The user, or the ADE, must use the `ssh_config` of the state directory. If a client uses another configuration, it cannot find the sandbox.

## One path for every SSH client

The `ssh_config` of the state directory sets a `ProxyCommand`. The command is `la-boiste connect`. The ADE, the `la-boiste ssh` command and a plain `ssh` use the same path.

The sandbox has no network route to the Host, and the CLI opens no port. The `ProxyCommand` gives the SSH client a stream through msb. La boiste publishes no SSH port, and the authentication is by key. The loopback ports of a sandbox are in [No route to the Host](../security-model.md#no-route-to-the-host). The CLI generates one login key for each sandbox. See [ADE login key](host-integration.md#ade-login-key).

The path has one more use. Before it opens the stream, `connect` checks the Daemon, and restarts a dead Daemon (the rule is in [Daemon reference](../daemon/reference.md#process)). A dead Daemon does not stop the ADE for long. The restarted Daemon reads the frozen copy of the last `start`, also when the file changed. Thus the connection still works after an edit, and the edit never reaches the Daemon without `start` and its approval.

## Start is idempotent and uses locks

`start` can run twice with no harm. The reason is a lock. The Daemon holds a lock on a file in the state directory for as long as it lives. The kernel frees the lock when the process dies.

The CLI reads the lock to know if the Daemon is alive. A process number in a file is less reliable. A system can give the number of a dead process to a new process. A lock cannot have this problem.

The same rule serves `connect`. `connect` runs the same check as `start`. It does not create a second Daemon.

## The Daemon starts detached

`start` runs the Daemon in its own session, with no terminal. If the user closes the terminal, the Daemon stays alive. A signal to the terminal does not reach it.

The Daemon exists only while the sandbox runs. There is one Daemon for each sandbox. See [About the components and how they communicate](../architecture.md) for the reasons. For the Daemon itself, see [About the Daemon](../daemon/about.md).

## Check and plan come before start

`check` and `plan` start nothing. They exist because a start is slow and has effects: an image build, a sandbox, a Daemon.

- `check` finds an error in the configuration. The CLI refuses an unknown field. This catches a typing error before it becomes a silent default.
- `plan` shows what `start` will do. It shows the changes since the last start as one block for each resource, in the style of `terraform plan` (`plan --all`: everything), each value by name and by source, and each command as written. It runs no command and never shows a secret value.

A plan that shows no secret value is a security property. The user can paste a plan in a ticket or a chat.

## Start asks before it runs a command

A `from: command:` value runs on the Host with the rights of the user. A file from a repository is enough to add one. So the CLI asks before it runs one.

`start`, `build` and `rebuild` ask the user to validate what changes: a new or changed command, an image to build, a change of the plan. In a terminal they ask. With no terminal they print one ID for each thing and exit with code 3; the builds are listed in the next run when a command is not validated yet. The user validates with `--allow-<id>`. There is no `--yes` and no flag that validates everything, on purpose: a script cannot start the sandbox with changes that nobody validated. The rules are in [CLI commands](commands.md#validation-of-changes). The rationale is in [About the security model](../security-model.md#validation-of-changes).

The approved set depends on the configuration only. `stop` does not end it. The reason is the Daemon. The Daemon has no terminal and cannot ask a question. It runs an approved command again after its restart, or to renew a credential. It runs no command that is not in the approved set.

`start` also saves a frozen copy of the resolved configuration, with no secret value. The Daemon reads this copy only. A later edit of the file has no effect until the next `start`. The resolved values stay in memory only.

## Secrets have a name, not a value

The configuration holds the name of a value and its source: `env`, `command` or `file`. It does not hold the value. The registry proxy adds a registry credential on the Host. For a value in `secrets`, the MicroVM holds a placeholder, and msb sends the real value to the hosts in `sendTo`. A value in `env` enters the MicroVM. See [Secrets reference](../sandbox/secrets.md).

A `command` source lets the registry proxy renew a credential that expires. The `env` source cannot do this. A variable of the Host is gone after a reboot. For this reason, the `env` source is the weakest source. See [CLI and the Host](host-integration.md#value-sources).

## `start` follows the configuration

The CLI computes a hash of all inputs of each image: the image and build configuration, the Dockerfile and the context. The lock file and the sandbox fields that the CLI writes at each start (`knownHosts`, `files`, `sshAgent`, `provision`) are not inputs. When the inputs change, `status` reports a stale image, `plan` shows it as the change of the `hash` of the image (the first 12 hex digits), and `start` rebuilds it. A change of the network, the resources or the mounts makes the main MicroVM stale. msb applies these values when it creates the main MicroVM.

The context is the folder less the files that its `.dockerignore` excludes, with the Docker syntax (`*`, `**`, a folder, `!` to keep a file again). The build sends this filtered context, and the hash reads the same files: a change of an excluded file does not make the image stale. With no `.dockerignore`, the context is the whole folder.

The user does not need to remember `rebuild`: a stale image or a stale sandbox is a change that the user made in the file, so `start` applies it. The cost is that `start` can remove all that is not in a volume. The CLI asks the approval of the commands first, and it keeps the volumes. A change upstream, for example a new commit on the dotfiles branch, does not change the hash. For this case, `rebuild` is the explicit forced rebuild.

## The build comes before the stop

`rebuild`, and a `start` that follows a changed image, build first. The sandbox runs and accepts SSH connections during the build. Then the CLI stops it, replaces the main MicroVM when it must, and starts. The connections are refused only from the end of the build to the end of the command. A build is slow and can fail, so a failed build must not leave the user with a stopped sandbox.

The new image needs no temporary name. The tag of an image is the hash of its inputs, so the old image and the new image exist together. A forced rebuild with unchanged inputs gives the same tag: it replaces the image while the old main MicroVM runs, and this works.

The cost is memory: the sandbox and the builder run at the same time (see [Budget of the Host](../sandbox/reference.md#budget-of-the-host)).

## Stop is strict

`la-boiste stop` asks the Daemon to stop the sandbox. The Daemon runs a fixed sequence. The sequence is in [Daemon reference](../daemon/reference.md#stop-sequence).

Two facts drive this design:

- A stop without a sync can corrupt the cache of the container engine.
- After a rebuild, the lock of an ADE server stayed in a volume when its processes did not stop cleanly.

So `stop` reports a failure, with a non-zero exit code, if a process survives or an engine does not stop cleanly. The Daemon stops the MicroVM anyway. A reported failure is better than a quiet corruption. The Daemon never kills the container engine processes. It only kills the processes of the agent user, after a grace period.

## Rebuild gives a new main MicroVM identity

A rebuild creates a new main MicroVM. The new main MicroVM has the same name, the same SSH host key and the same volumes. The new root file system, the new MicroVM and the new image are the only changes.

msb keeps the SSH host key of a MicroVM as a file in the sandbox folder on the Host, and `msb remove` deletes that folder. So `start` makes one host key for the sandbox, in the state directory, and the Daemon copies it into each new main MicroVM before the first `ssh serve`. The SSH client and the ADE see the same key after a rebuild. The key stays on the Host: the agent cannot read it. `remove` of the sandbox deletes the state directory, and the key with it. See [Daemon reference](../daemon/reference.md#state-directory).

The `known_hosts` file of the state directory is still deleted at each new main MicroVM. The client uses `accept-new` and accepts the same key again, so there is no false alarm.

A sandbox that was created before this change keeps its msb key until it is created again. The first rebuild after the upgrade gives one new key. If the copy fails, the Daemon logs a warning and the sandbox works with a new msb key. See [Verification](../verification.md#daemon-storage-and-ade).

## The CLI builds the image on its own

The Host needs no `mise` and no container engine. The CLI builds a Dockerfile, inline or from a file, and does not know what it holds. For a managed image, the CUE library `mise` writes the Dockerfile from the inputs. A builder MicroVM runs BuildKit and does the build. The build itself installs the tools of the image.

The build has its own network, separate from the sandbox network. With no build list, the build reaches the public Internet. With a list, the list is the whole list: the CLI adds no domain. A build secret exists only in the one step that needs it. It is not in the image. A rebuild runs again only the steps that changed.

## Output style

The output follows the style of `msb`, `docker compose`, `clap` and `terraform plan`, so that a user of these tools reads it at once.

- Colours use the 16 ANSI colours, so the theme of the terminal applies. Titles are bold, comments and legends are dim. There is no emoji. A tree glyph shows only what belongs to the line above it: the tree of `plan`, the services of the Daemon and the push repositories of a registry in `status`.
- In `status`, the frame of a box has no colour. The words have the colour: bold green for a good state (`running`, `up to date`, `pulled`; good information that is not a state, such as `up to date` in the verdict, is normal green), grey for what waits (`idle`), yellow for what needs a look (`starting`, and `Host` for a server with no sandbox), red for what failed (`down`).
- A yes/no question is one line, redrawn in place, with all its choices on it, as in Pulumi. The question is bold, the selected choice is black on a colour, the other choices and the hint are dim. With no colour, brackets show the selection. The keys are in [The selector](commands.md#the-selector).
- A usage error shows the error and the wrong word in bold red, the tip in bold green, `Usage:` in bold yellow and the command in bold blue. A tip names the similar names whose Jaro similarity is above 0.7, three at most.
- The diagram of `plan --format mermaid|html` uses one shape for each kind of item: ADE (stadium), Daemon process (shaded rectangle), sandbox (framed rectangle), MCP server (horizontal cylinder, in the group "Host" when it runs there), folder volume (stack of documents), disk volume (disk cylinder), Host file mount (document), registry (database cylinder, with its push rules in a node next to it, shaped like a network target), secret (parallelogram), network target (curved trapezoid, small font) and the whole public Internet (cloud: an open build or `"@public"`). A rule set to `false` is a dotted line with the label `✕ deny` (red when unchanged, else the colour of the change). A network target has one node for each domain, which holds its subdomains and ports, and one node "local network" for every address, range or local domain that opens the local network. A node lists its rules. It lists a `sendTo` host only when no rule names that host. An edge names its rules only when the source uses a part of them.
- The labels of the diagram are Mermaid markdown strings (bold type word, italic note). A mount shows its mode in bold before its path, "(RW)" or "(RO)". The sandbox name is not bold. An edge of the image builder names the images that it downloads for: the images with the same target, the same rules and the same change share one edge.
- In the diagram, green is added, orange is changed (the node or what it holds differs: a stale image turns its node orange) and red with a dashed line is removed. Edges follow the same colours. A thick line is a volume, a dotted line is a secret, and a plain line is the rest. The width of a line to the network shows how much it opens: normal for names and addresses, wide for a CIDR block, very wide for a whole network (`"@public"`, `"@private"` or an open build). In the HTML page, the arrowhead grows with the line; with `--format mermaid`, the program that draws the text sets its size. With no previous `start`, everything is green.

## Exit codes

The CLI has four exit codes, listed in [CLI commands](commands.md#exit-codes). A code for each failure type is not in the design: the error text on `stderr` gives the cause.

## Limits

- The first connection to a sandbox accepts its host key without a check (`accept-new`).

# Command line

The commands of `la-boiste`, and what each one is for.

- [Changes](changes.md): read `check` and `plan`, and approve what `start` asks.

## Commands

`la-boiste <command> --help` gives the options of a command.

| Command | What it does |
|---|---|
| `init [folder]` | Writes a first `Boistefile.cue`. It takes your Git name and email from the Host. |
| `doctor` | Checks that the Host can run a sandbox. |
| `check` | Checks the file. See [check and plan](changes.md#check-and-plan). |
| `plan` | Shows what `start` changes. |
| `start` | Asks your approval, builds, then creates or updates the sandbox. See [lifecycle](../architecture/lifecycle.md#lifecycle). |
| `stop` | Stops the sandbox. |
| `rebuild` | Builds all the images again and replaces the main MicroVM. |
| `build` | Builds the missing and stale images, and starts nothing. See [images](#data). |
| `remove`, `rm` | Removes a stopped sandbox, its images and its state. It keeps the volumes and does not ask. |
| `status`, `list`, `logs` | Show [the state and the log](../day-2/observe.md#status-and-logs). |
| `ssh`, `port-forward` | [Enter the sandbox](#access) and reach its ports. |
| `volume`, `image`, `system`, `lock`, `completion` | Manage [the data on the Host](#data). |

## Name

A command on one sandbox takes its name, from any folder (`check` and `lock` do not). Without a name, it uses the
`Boistefile` or `Boistefile.cue` of the current folder, or the file of `--config`.

```sh
la-boiste stop my-project
la-boiste plan --config ~/my-project/Boistefile.cue
```

Give a name or `--config`, not both. `--color auto|always|never` and `NO_COLOR` set the colors.

## Exit codes

| Code | Meaning |
|---|---|
| `0` | Done. |
| `1` | The command failed, or `check` or `doctor` found a `✗`. |
| `2` | Wrong command line: unknown command, option or sandbox name. |
| `3` | `start`, `build` or `rebuild` needs your [approval](changes.md#approval) and has no terminal. |

`ssh`, `port-forward` and `logs` return the code of `ssh` or `tail`.

Without a terminal, `volume rm`, `volume prune` and `system prune` fail unless you add `-y`.

## Access

```sh
la-boiste ssh
la-boiste ssh my-project -- ls /home/agent/work
la-boiste port-forward 5173 8080:80
```

`ssh` opens a shell, and starts a stopped sandbox as the last `start` left it. The options before `--` go to `ssh`.
For the connection itself, see [SSH](../architecture/connections.md#ssh).

- Each word after `--` stays one word. For a pipe or `&&`, use `la-boiste ssh -- sh -c '<command line>'`.
- A command after `--` runs without a login shell: no alias, no `SSH_AUTH_SOCK`. Use `zsh -lic '<command line>'`.
- `port-forward 8080:80` opens `localhost:8080` of the Host on port 80 of the sandbox, until Ctrl-C. Every local
  process of the Host can use it. `port-forward find` lists the ports that listen in the sandbox, `port-forward list`
  the ports that are open.
- `la-boiste ssh -L 5173:localhost:5173` does the same with a shell. Remote forwarding (`-R`) does not work.

Without a forge, move code with Git over SSH or with `tar`. `ssh_config` is in the
[state folder](../architecture/daemon.md#host-files), and its host name is the name of the sandbox.

```sh
CONFIG=~/.local/state/la-boiste/my-project/ssh_config
la-boiste ssh my-project -- git init --bare /home/agent/work/project.git
GIT_SSH_COMMAND="ssh -F $CONFIG" git push ssh://my-project/home/agent/work/project.git main
```

The agent clones `~/work/project.git`, commits and pushes a branch such as `agent-work`. Then fetch it on the Host:

```sh
GIT_SSH_COMMAND="ssh -F $CONFIG" git fetch ssh://my-project/home/agent/work/project.git agent-work:agent-work
```

To copy a folder in, then out into an empty folder:

```sh
tar -c -C project . | ssh -F $CONFIG my-project 'mkdir -p ~/work/project && tar -x -C ~/work/project'
mkdir out && ssh -F $CONFIG my-project 'tar -c -C ~/work/project .' | tar -x -C out
```

> [!WARNING]
> What comes out of the sandbox is untrusted. Read it before you run it. Prefer `git fetch` to `tar`: an archive can
> hold links and file modes that the agent chose.

## Data

| Command | What it does |
|---|---|
| `build [--all] [--no-cache]` | Builds images while the sandbox runs. The next `start` uses them. |
| `image ls`, `rm`, `prune` | Lists or removes images. `rm` and `prune` do not ask: an image can be built again. |
| `volume ls`, `rm`, `prune` | Lists or removes [volumes](../configuration/resources-and-storage.md#storage). They hold your data. |
| `system df`, `prune [--volumes]` | Measures the disk space, or removes what no sandbox uses. |
| `lock [--update]` | Writes the `auto` host keys to [`Boistefile.lock`](../configuration/at-each-start.md#start-files). |

`build --no-cache` does not change a running sandbox: use `rebuild --no-cache` to [update](../day-2/update.md). `image`,
`volume` and `system` act on all the sandboxes, from any folder. Images are made by
[the builder](../architecture/builder.md). See [clean up](../day-2/clean-up.md).

## Completion

```sh
source <(la-boiste completion zsh)
```

Put this line in `~/.zshrc`, after `compinit`. For `bash`, `fish` and `powershell`, `la-boiste completion <shell> --help`
gives the line.

---
titre: Your first sandbox with Claude Code
statut: draft
date: 2026-12-20
auteur: Alexandre
---

# Your first sandbox with Claude Code

The index of all the documents is in the [La boiste documentation](README.md).

In this tutorial, we make one environment on the Host and start its sandbox. We open a session in the sandbox, find Claude Code in it, and see a domain that the sandbox cannot reach. At the end, we stop the environment.

Along the way, we meet the CLI, the configuration of an environment, the Daemon, the sandbox and its egress allow list. The terms are in the [Glossary](glossary.md).

## Before we start

We need these items:

- A Host from [Platforms](platforms.md#host). This tutorial is tested on macOS with Apple Silicon only.
- msb (microsandbox) 0.8.5. To install it, follow the [msb install guide](https://github.com/superradcompany/microsandbox).
- An SSH client (`ssh`) in the `PATH`.
- The `la-boiste` command in the `PATH` of the terminal. To build it, run `mise run build` in the repository. The task cross-compiles the guest program `lbguest` into `internal/runtime/sandbox/lbguest`, then builds `bin/la-boiste`. It needs Go, which mise installs. Copy `bin/la-boiste` to a folder of your `PATH`.
- An Internet connection, and about 12 GB of free disk space on the Host.

Open a terminal on the Host. We type all the commands of this tutorial in this terminal, except where the text says "in the sandbox".

## Step 1: Make a folder for the environment

Make a new folder and go into it:

```text
mkdir ~/first-sandbox
cd ~/first-sandbox
```

We stay in this folder until the end.

## Step 2: Write the configuration

Copy the [quickstart example](../examples/quickstart/Boistefile.cue) into the folder, with the name `Boistefile`:

```text
cp <path to la-boiste>/examples/quickstart/Boistefile.cue Boistefile
```

The file describes one environment. It is in CUE. Notice that nothing runs yet. To write your own file, see [About the configuration](configuration.md).

## Step 3: Add Claude Code to the image

Open `Boistefile` in your text editor. Find this line in `sandbox`:

```cue
sandbox: {
	(boiste.claude.#use & {#state: volumes.claude}).out
}
```

This line installs Claude Code in the managed image. It also keeps the sign-in and the history of Claude Code in the volume `claude`. The other lines of the file stay as they are in the example. Save the configuration.

## Step 4: Check the configuration

Run this command:

```text
la-boiste check
```

The command prints a checklist: a `✓` for each check that passes, and a recap `Result: ... quickstart is ready: la-boiste start`. If a check fails (`✗`), the command shows the faulty line and the reason, for all the errors at once. Correct the file, then run `la-boiste check` again.

## Step 5: Look at the plan

Run this command:

```text
la-boiste plan
```

The plan shows what `start` will do. The environment never started, so everything is new (`+`): the image (a managed image, with its structure and `hash = "..."   # to build`), the volumes, the sandbox and the egress allow list, in one block for each resource. A command that `start` will run on the Host shows as a `from = command` line, with `# needs approval` until you approve it. After a start, `plan` shows only what changed since then (`plan --all` shows everything). Notice Claude Code in the image. Notice also that `example.org` is not in the allow list. Nothing starts yet.

## Step 6: Start the environment

Run this command:

```text
la-boiste start
```

If the configuration holds a command that runs on the Host, a `from: command:` value, `start` shows the command and asks you to approve it. A file from another person can hold such a command, so read it before you approve. Our file holds no command, so `start` asks nothing. A command runs only after you approved its exact string. See [When a command runs](cli/commands.md#when-a-command-runs).

The first start builds the image, so it takes some minutes. Before it builds, `start` shows the changes and the image to build, then asks `Validate N change(s) and 1 build(s)? [y/N]`. Answer `y`. With no terminal, `start` prints one ID for each thing and exits with code 3: see [Validation of changes](cli/commands.md#validation-of-changes). The CLI then starts the Daemon, and the Daemon starts the sandbox. The command returns when the environment runs: it prints `<name> is running` with the time, and the way to connect.

Now run this command:

```text
la-boiste status
```

The first line of the status says `running, up ..., up to date`. The status shows with a `✓` that the Daemon runs and that the sandbox is `running`. No line starts with `!`.

## Step 7: Open a session in the sandbox

Run this command:

```text
la-boiste ssh
```

The prompt changes. We are now in the sandbox. In the sandbox, run this command:

```text
whoami
```

The output is:

```text
agent
```

Notice that we are not our Host user. In the sandbox, the agents run as the user `agent`.

## Step 8: See Claude Code in the image

In the sandbox, run this command:

```text
claude --version
```

The output is one line with a version number and the words `Claude Code`.

## Step 9: See a domain that the sandbox cannot reach

In the sandbox, run this command:

```text
curl -sS https://example.org/
```

The output is:

```text
curl: (6) Could not resolve host: example.org
```

We did not declare `example.org`, so the sandbox cannot reach it. The sandbox can reach only the domains of its egress allow list. A domain that is not in the list does not resolve. The reason for the allow list is in [About the security model](security-model.md).

## Step 10: Stop the environment

In the sandbox, run `exit`. The prompt of the Host comes back.

On the Host, run this command:

```text
la-boiste stop
```

The CLI asks the Daemon to stop the environment. The full stop sequence is in [Daemon reference](daemon/reference.md#stop-sequence). Now run this command:

```text
la-boiste status
```

The status shows that the Daemon does not run and that the sandbox is not `running`.

To do the tutorial again, run `la-boiste start` and continue from step 6. The second start does not build the image again.

## What we built

We made an environment from one configuration. We started its sandbox, a MicroVM on the Host. We opened a session in it as the user `agent` and found Claude Code in the image. The sandbox did not reach a domain that we did not declare.

## Next steps

- To sign in to Claude Code and give it a first task, read [How to sign in to Claude Code in a sandbox](sandbox/how-to-sign-in-to-claude-code.md).
- To see how the parts work together, read [About the components and how they communicate](architecture.md).
- To give the sandbox access to one more domain, read [How to allow a domain](sandbox/how-to-allow-a-domain.md).
- For the daily commands, read [How to start and stop a sandbox](sandbox/how-to-start-and-stop-a-sandbox.md).
- To drive the agents from your ADE, read [How to connect an ADE to a sandbox](sandbox/how-to-connect-an-ade.md).
- For your own tools in the sandbox, read [Building a sandbox with your own dotfiles](sandbox/tutorial-import-dotfiles.md).
- For what the sandbox protects, read [About the security model](security-model.md).
- For the reasons behind the main technologies, read [About the technical choices](technical-choices.md).

# Your first sandbox with Claude Code

The index of all the documents is in the [La boiste documentation](README.md).

In this tutorial, we make one environment on the Host and start its sandbox. We open a session in the sandbox, find Claude Code in it, see a domain that the sandbox cannot reach, and sign in to Claude Code. At the end, we stop the environment.

Along the way, we meet the CLI, the configuration of an environment, the Daemon, the sandbox and its egress allow list. The terms are in the [Glossary](glossary.md).

## Before we start

We need these items:

- A Host from [Compatibility](../README.md#compatibility). This tutorial is tested on macOS with Apple Silicon only.
- msb (microsandbox), an SSH client and the `la-boiste` command in the `PATH` of the terminal. The [README](../README.md#install) gives the install steps.
- An Internet connection, and about 12 GB of free disk space on the Host.
- A Claude account that can use Claude Code, and a web browser on the Host.

Open a terminal on the Host. We type all the commands of this tutorial in this terminal, except where the text says "in the sandbox".

## Step 1: Make a folder for the environment

Make a new folder and go into it:

```text
mkdir ~/first-sandbox
cd ~/first-sandbox
```

We stay in this folder until the end.

## Step 2: Write the configuration

Save the [quickstart example](../examples/quickstart/Boistefile.cue) in the folder, with the name `Boistefile.cue`. It is the same file as the example of the [README](../README.md).

Open `Boistefile.cue` in your text editor and read it. Notice this line in `sandbox`:

```cue
(boiste.claude.#use & {#state: volumes.claude}).out
```

This line installs Claude Code in the managed image. It also keeps the sign-in and the history of Claude Code in the volume `claude`. Notice also the two lists: `allowOutbound` is what the sandbox can reach, and `image: build: allowOutbound` is what the build of the image can reach. Nothing runs yet. To write your own file, see [About the configuration](configuration.md).

## Step 3: Check the configuration

Run this command:

```text
la-boiste check
```

The command prints a checklist: a `✓` for each check that passes, and a recap `Result: 8 passed, 1 skipped. quickstart is ready: la-boiste start`. If a check fails (`✗`), the command shows the faulty line and the reason, for all the errors at once. Correct the file, then run `la-boiste check` again.

## Step 4: Look at the plan

Run this command:

```text
la-boiste plan
```

The plan shows what `start` will do. The environment never started, so everything is new (`+`): the two volumes, then the sandbox with its image, its mounts and its two allow lists. Notice `"claude"` in the `harness` of the image, and `hash = "..."   # to build`: the image is not built yet. Notice also that `example.org` is not in `allow_outbound`. Nothing starts yet.

## Step 5: Start the environment

Run this command:

```text
la-boiste start
```

The first start builds the image, so it takes some minutes. Before it builds, `start` shows the changes and the image to build, then asks `Validate N change(s) and 1 build(s)? [y/N]`. Read the changes and answer `y`. The CLI then starts the Daemon, and the Daemon starts the sandbox. The command returns when the environment runs: it prints `quickstart is running` with the time, and the way to connect.

If a file holds a command that runs on the Host (a `from: command:` value), `start` asks you to approve it first. Our file holds none. See [When a command runs](cli/commands.md#when-a-command-runs).

Now run this command:

```text
la-boiste status
```

The first line of the status says `running, up ..., up to date`. The status shows with a `✓` that the Daemon runs and that the sandbox is `running`. No line starts with `!`.

## Step 6: Open a session in the sandbox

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

## Step 7: See Claude Code in the image

In the sandbox, run this command:

```text
claude --version
```

The output is one line with a version number and the words `Claude Code`.

## Step 8: See a domain that the sandbox cannot reach

In the sandbox, run this command:

```text
curl -sS https://example.org/
```

The output is:

```text
curl: (6) Could not resolve host: example.org
```

We did not declare `example.org`, so the sandbox cannot reach it. The sandbox can reach only the domains of its egress allow list. A domain that is not in the list does not resolve. The reason for the allow list is in [About the security model](security-model.md).

## Step 9: Sign in to Claude Code

In the sandbox, start Claude Code:

```text
claude
```

Claude Code asks you to connect your account and shows a URL. Open this URL in the web browser of the Host and accept the access. If the page shows a code, copy it and paste it in the sandbox terminal. Claude Code then shows its prompt. Exit it with `/exit`.

The sign-in is now in the volume `claude`. It stays after a stop and after a rebuild. If the URL does not open or the code is refused, see [How to troubleshoot la boiste](cli/troubleshooting.md#the-sign-in-of-claude-code-fails).

Not verified: a real sign-in of Claude Code in a sandbox. See [Verification status](verification.md#agents-and-mcp).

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

To do the tutorial again, go back to step 5. The second start does not build the image again, and Claude Code keeps its sign-in.

## What we built

We made an environment from one configuration. We started its sandbox, a MicroVM on the Host. We opened a session in it as the user `agent`, found Claude Code in the image and signed in. The sandbox did not reach a domain that we did not declare.

## Next steps

- To bring one of your projects into the sandbox, read [How to work on one of your projects](sandbox/how-to-work-on-a-project.md).
- To give Claude Code a first task, read [How to sign in to Claude Code in a sandbox](sandbox/how-to-sign-in-to-claude-code.md#check-the-result).
- To see how the parts work together, read [About the components and how they communicate](architecture.md).
- To give the sandbox access to one more domain, read [How to allow a domain](sandbox/how-to-allow-a-domain.md).
- For the daily commands, read [How to start and stop a sandbox](sandbox/how-to-start-and-stop-a-sandbox.md).
- To drive the agents from your ADE, read [How to connect an ADE to a sandbox](sandbox/how-to-connect-an-ade.md).
- For your own tools in the sandbox, read [Building a sandbox with your own dotfiles](sandbox/tutorial-import-dotfiles.md).
- For what the sandbox protects, read [About the security model](security-model.md).
- For the reasons behind the main technologies, read [About the technical choices](technical-choices.md).

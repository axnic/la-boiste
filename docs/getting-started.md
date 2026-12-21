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

- A Mac with Apple Silicon. The other platforms are in [Platforms](platforms.md).
- msb (microsandbox) 0.8.5. To install it, run `brew install superradcompany/tap/microsandbox` in a terminal.
- The `la-boiste` command in the `PATH` of the terminal.
- An Internet connection, and about 12 GB of free disk space on the Host.

Open a terminal on the Host. We type all the commands of this tutorial in this terminal, except where the text says "in the sandbox".

## Step 1: Make a folder for the environment

Make a new folder and go into it:

```text
mkdir ~/first-sandbox
cd ~/first-sandbox
```

We stay in this folder until the end.

## Step 2: Write the default configuration

Run this command:

```text
la-boiste init
```

The CLI writes a small configuration for one environment in the file `la-boiste.cue`. The file is in CUE. Notice that nothing runs yet. `init` only writes the configuration, and it never overwrites a file.

## Step 3: Add Claude Code to the image

Open `la-boiste.cue` in your text editor. Find the managed image of the sandbox, in `sandbox: image: from: mise:`. Make sure that its `harness` list holds `"claude"`:

```cue
sandbox: {
	image: from: mise: {
		harness: ["claude"]
	}
}
```

The other lines of the file stay as `init` wrote them. Save the configuration.

## Step 4: Check the configuration

Run this command:

```text
la-boiste check
```

The command reports no error. If it reports an error, the error names the field and the reason. Correct the field, then run `la-boiste check` again.

## Step 5: Look at the plan

Run this command:

```text
la-boiste plan
```

The plan shows what `start` will do: the image, the volumes, the sandbox and the egress allow list. It also shows each command that `start` will run on the Host. Notice Claude Code in the image. Notice also that `example.org` is not in the allow list. Nothing starts yet.

## Step 6: Start the environment

Run this command:

```text
la-boiste start
```

If the configuration holds a command that runs on the Host, a `from: command:` value, `start` shows the command and asks you to approve it. A file from another person can hold such a command, so read it before you approve. Our file holds no command, so `start` asks nothing.

The first start builds the image, so it takes some minutes. The CLI then starts the Daemon, and the Daemon starts the sandbox. The command returns when the environment is ready.

Now run this command:

```text
la-boiste status
```

The status shows that the Daemon and the sandbox run.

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

The status shows that the environment does not run.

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

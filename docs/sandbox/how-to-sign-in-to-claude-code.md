# How to sign in to Claude Code in a sandbox

> **Note:** Verified on 2026-12-23: the sign-in with the pasted code and a session with a prompt, in the quickstart. The daemon log showed no refused host. Not known: that the sign-in stays after `exit` and a new `la-boiste ssh`, and the API key mode. The three Claude domains come from the documentation of Claude Code. If a step fails, the cause can be a missing domain. See [Verification status](../verification.md#agents-and-mcp).

This guide shows how to connect Claude Code in the sandbox to your Claude account, and how to check it with a first task.

## Before you start

- You have an environment with Claude Code in its image. See [Your first sandbox with Claude Code](../getting-started.md).
- You have a Claude account that can use Claude Code.
- You have a web browser on the Host.

## Allow the Claude domains and keep the sign-in

If your `Boistefile.cue` comes from the [quickstart example](../../examples/quickstart/Boistefile.cue), it already holds these lines. Go to [Sign in](#sign-in).

1. In `Boistefile.cue`, declare a volume for Claude Code, and use the helpers of the package `la-boiste.dev/boiste/mise/agentic`:

   ```cue
   package lb

   import (
       "la-boiste.dev/boiste/mise/agentic"
       "la-boiste.dev/boiste/mise"
       "la-boiste.dev/boiste/mise/scm"
   )

   name: "claude"

   volumes: {
       work:   {kind: "dir"}
       claude: {kind: "dir"}
   }

   // Claude Code in the managed image. Its sign-in and history survive a rebuild.
   sandbox: mise.#Sandbox &
       (agentic.claude & {#state: volumes.claude}).#use &
       scm.github.#use &
   {
       mounts: "/home/agent/work": volumes.work
   }
   ```

   `agentic.claude.#use` takes the volume in `#state`. It mounts the volume on `/home/agent/.claude`, sets `CLAUDE_CONFIG_DIR`, and opens the three hosts `api.anthropic.com`, `claude.ai` and `platform.claude.com`, each limited to port 443. It also adds Claude Code to the managed image that `mise.#Sandbox` builds. The volume keeps the sign-in after a rebuild. If the image of the sandbox is a Dockerfile image or a reference image, do not write `mise.#Sandbox`, and install Claude Code in that image. See the [reference of the boiste library](../boiste-library.md#harnesses) for the other harnesses.

2. Check the configuration:

   ```text
   la-boiste check
   ```

3. Read the plan. Make sure that the plan shows the three domains and the volume:

   ```text
   la-boiste plan
   ```

4. Apply the change:

   ```text
   la-boiste start
   ```

   `start` builds the image again and creates a new sandbox. Only the declared volumes keep their files. See [How to change an environment](../cli/how-to-change-an-environment.md).

## Sign in

1. Open a session in the sandbox:

   ```text
   la-boiste ssh
   ```

2. In the sandbox, start Claude Code:

   ```text
   claude
   ```

3. Claude Code asks you to connect your account and shows a URL. Open this URL in the web browser of the Host and accept the access.
4. If the page shows a code, copy it and paste it in the sandbox terminal.

Claude Code shows its prompt. Exit it with `/exit`. Expected, not known: the sign-in is in the volume, so a rebuild keeps it.

The sign-in token is in the files of the volume `claude`. The agent and each process in the sandbox can read it. See [Sign-in of an agent CLI](secrets.md#sign-in-of-an-agent-cli) for the risk and for an alternative with an API key.

## Check the result

1. In the sandbox, make a folder and start Claude Code in it:

   ```text
   mkdir ~/hello
   cd ~/hello
   claude
   ```

2. At the Claude Code prompt, type this request:

   ```text
   Create the file hello.sh with exactly these two lines and nothing more:
   #!/bin/sh
   echo "Hello from the sandbox"
   ```

3. Accept the permission to write the file. When Claude Code stops its work, exit it with `/exit`.
4. Run the script:

   ```text
   sh hello.sh
   ```

   The output is `Hello from the sandbox`. Claude Code wrote this file in the sandbox, not on the Host.

## Choose a permission mode

By default, Claude Code asks you before it edits a file or runs a command. La boiste does not change this: the sandbox sets no permission mode and no option of Claude Code.

The [documentation of Claude Code on permission modes](https://code.claude.com/docs/en/permission-modes), read on 2026-12-23, says this:

- `--dangerously-skip-permissions` (the mode `bypassPermissions`) turns off most permission prompts and safety checks. Use it "only in isolated environments like containers, VMs, or dev containers without internet access", and as a user that is not root.
- For fewer prompts with checks in the background, it proposes the auto mode. It says that the auto mode does not guarantee safety.

What this means in a sandbox:

- The sandbox is a MicroVM, and Claude Code runs as the user `agent`, not as root.
- The sandbox is not "without internet access": it reaches the hosts of `allowOutbound`. In each mode, the agent can send data to these hosts, use the declared secrets with their hosts, and read its sign-in token. See [What stays open](../../README.md#what-stays-open).
- So the mode changes what the agent does with no question to you. It does not change what the sandbox can reach.

La boiste does not choose a mode for you. Not known: a session of Claude Code with `--dangerously-skip-permissions` in a sandbox.

## If the sign-in fails

- If Claude Code shows a connection error, read [How to allow a domain](how-to-allow-a-domain.md#diagnose-a-denied-request). Claude Code can use more domains than these three.
- If the URL does not open or the code is refused, read [How to troubleshoot la boiste](../cli/troubleshooting.md#the-sign-in-of-claude-code-fails).

## Related

- [Secrets reference](secrets.md): where the secrets of the sandbox live.
- [How to connect an ADE to a sandbox](how-to-connect-an-ade.md)

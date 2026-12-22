---
titre: How to sign in to Claude Code in a sandbox
statut: draft
date: 2026-12-20
auteur: Alexandre
---

# How to sign in to Claude Code in a sandbox

> **Note:** These steps are not tested. Nobody signed in to Claude Code in a sandbox or did a real agent session in it. The three Claude domains come from the documentation of Claude Code, not from a test. If a step fails, the cause can be a missing domain.

This guide shows how to connect Claude Code in the sandbox to your Claude account, and how to check it with a first task.

## Before you start

- You have an environment with Claude Code in its image. See [Your first sandbox with Claude Code](../getting-started.md).
- You have a Claude account that can use Claude Code.
- You have a web browser on the Host.

## Allow the Claude domains and keep the sign-in

1. In `Boistefile`, declare a volume for Claude Code, and use the helpers of the package `la-boiste.dev/boiste`:

   ```cue
   import (
   	"list"
   	"la-boiste.dev/boiste"
   )

   volumes: claude: {kind: "dir"}

   sandbox: {
   	// Claude Code in the managed image. Its sign-in and history survive a rebuild.
   	(boiste.claude.#use & {#state: volumes.claude}).out

   	allowOutbound: list.Concat([boiste.claude.outbounds, [
   		"github.com",
   	]])
   }
   ```

   `boiste.claude.outbounds` holds the three hosts `api.anthropic.com`, `claude.ai` and `platform.claude.com`, each limited to port 443. `boiste.claude.#use` takes the volume in `#state`. Its `out` installs Claude Code in the managed image, mounts the volume on `/home/agent/.claude` and sets `CLAUDE_CONFIG_DIR`. The volume keeps the sign-in after a rebuild. If the image of the sandbox is a Dockerfile image or a reference image, add `#install: false` to the parameters, and install Claude Code in that image. See the [reference of the boiste library](../boiste-library.md#harnesses) for the other harnesses. The [quickstart example](../../examples/quickstart/Boistefile.cue) holds these lines.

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
   la-boiste rebuild
   ```

   A rebuild keeps only the declared volumes. See [How to change an environment](../cli/how-to-change-an-environment.md) before you rebuild.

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

Claude Code shows its prompt. Exit it with `/exit`. The sign-in is in the volume, so a rebuild keeps it.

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

## If the sign-in fails

- If Claude Code shows a connection error, read [How to allow a domain](how-to-allow-a-domain.md#diagnose-a-denied-request). Claude Code can use more domains than these three.
- For other problems, read [How to troubleshoot la boiste](../cli/troubleshooting.md).

## Related

- [Secrets reference](secrets.md): where the secrets of the sandbox live.
- [How to connect an ADE to a sandbox](how-to-connect-an-ade.md)

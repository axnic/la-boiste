# Quickstart

Claude Code in an isolated sandbox. This is the smallest useful file.

## What it shows

- A managed image (`from: mise`) with one agent CLI.
- Two volumes: one for your clones, one for the sign-in of Claude Code.
- A closed network: the three Claude domains and GitHub.

## Run

```sh
la-boiste check
la-boiste plan
la-boiste start
la-boiste ssh
```

In the sandbox, clone your project and sign in:

```sh
git clone https://github.com/me/my-project ~/work/my-project
cd ~/work/my-project
claude
```

To drive the agent from your ADE, see [How to connect an ADE](../../docs/sandbox/how-to-connect-an-ade.md).

Stop with `la-boiste stop`.

## Not tested

No one signed in to Claude Code in a sandbox yet. The three domains come from the Claude Code documentation. See [How to sign in](../../docs/sandbox/how-to-sign-in-to-claude-code.md).

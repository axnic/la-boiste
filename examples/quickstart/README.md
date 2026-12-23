# Quickstart

Claude Code in an isolated sandbox. This is the smallest useful file, and the example of the [README](../../README.md).

## What it shows

- A managed image (`mise.#Sandbox`) with one agent CLI.
- Two volumes: one for your clones, one for the sign-in of Claude Code.
- A closed network: the three Claude hosts (`agentic.claude.#use`) and the GitHub hosts (`scm.github.#use`), each on port 443.
- A closed build: the library `mise` sets the build list: the build reaches only the hosts of a harness-only managed image.

## Run

```sh
la-boiste check
la-boiste plan
la-boiste start
la-boiste ssh
```

In the sandbox, clone a public project and sign in:

```sh
git clone https://github.com/me/my-project ~/work/my-project
cd ~/work/my-project
claude
```

For a private project and a push, see [How to work on one of your projects](../../docs/sandbox/how-to-work-on-a-project.md).

To drive the agent from your ADE, see [How to connect an ADE](../../docs/sandbox/how-to-connect-an-ade.md).

Stop with `la-boiste stop`.

## Limits

The three Claude hosts come from the Claude Code documentation. The sign-in and a session with a prompt are verified. See [How to sign in](../../docs/sandbox/how-to-sign-in-to-claude-code.md).

GitHub and the Claude hosts accept data for any account. See [Hosts that any third party can use](../../docs/security-model.md#hosts-of-the-helpers-that-any-third-party-can-use).

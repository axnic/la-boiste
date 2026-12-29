# Reminders design

> **In short.** A new sandbox needs some actions from a person, for example a sign-in. The sandbox declares them in `sandbox.reminders`. At the end of `start` and `rebuild`, la boiste shows each reminder that is to do. It runs none of them. The same change gives each line of `start` its mark in one column.

## Decision

A first design (onboarding) asked questions and ran the commands with the terminal. It needed a state file, a command, lines in `status` and a rule for each way a command can end. `la-boiste ssh -- <command>` already runs a command. What la boiste adds is the reminder, so it does only that.

## Configuration

| Field | Rule |
|---|---|
| `title` | Required. One line, 60 characters maximum. |
| `on` | Required. `check: "<command>"` or `firstStart: true`. |
| `message` | Required. What to do: a command to copy, a link. |

```cue
sandbox: reminders: {
	tailscale: {
		title: "Connect the sandbox to your tailnet"
		on: check: "tailscale status"
		message: "la-boiste ssh -- tailscale up --operator=agent --hostname=arcane-sandbox"
	}
	"github-key": {
		title: "Add the signing key to GitHub"
		on: firstStart: true
		message: "https://github.com/settings/ssh/new"
	}
}
```

## Behaviour

- The reminders show in the sorted order of their names.
- `check` runs through SSH, in the login shell of the SSH user, with no input and no output, for 30 seconds maximum. The reminder shows while it fails.
- `firstStart` shows one time. The file `reminded.json` of the state directory records it.
- The reminders are not in the sandbox hash: a change does not recreate the MicroVM.
- A reminder never makes `start` fail.
- A rebuild holds a lock that refuses an SSH connection. The reminders thus come after the operation ends, before the lines that say that the sandbox runs.

## Render

```text
 [+] Starting arcane
  ✔ Sandbox  arcane         Created
  ✔ Daemon   arcane         Ready      0.9s

 [+] Reminders
  ✧ Connect the sandbox to your tailnet
        la-boiste ssh -- tailscale up --operator=agent --hostname=arcane-sandbox

arcane is running (3.1s).
```

The mark `✧` is cyan and the title is bold. The message is dimmed. La boiste does not wrap it: write the line breaks in `message`.

In `start` and `rebuild`, `✔` (green), `!`, `✗`, `–` and the spinner are all in the same column. `status` does not change.

## Out of scope

- A command that la boiste runs, a question, a command `onboard`, lines in `status`.
- Reminders that a library `#use` product provides.

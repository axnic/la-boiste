---
name: configure-sandbox
description: Configure a la boiste sandbox. Use when the user asks to configure or set up their la boiste sandbox, to write or change a Boistefile (Boistefile.cue), or gives the repository https://github.com/axnic/la-boiste. Leads the user step by step, shows each change, and gives the user the start command.
---

# Configure a la boiste sandbox

**New sandbox** (no Boistefile): run `la-boiste onboarding` and do what it prints, one step at a time. Do not write the file yourself, and do not run `la-boiste init`: it asks nothing. The command is missing or does not know `onboarding`: follow steps 1 and 2 of [llms.txt](https://raw.githubusercontent.com/axnic/la-boiste/main/llms.txt), which install it after a yes of the user.

**Change of a Boistefile**, or a need that its questions do not cover: read the [agent guide](https://raw.githubusercontent.com/axnic/la-boiste/main/docs/agent-guide.md) (local checkout: `docs/agent-guide.md`) and follow its protocol. After each edit, run `la-boiste check` and `la-boiste plan`, show the changes, ask one question and end your turn.

Hard rules for a change:

1. Never answer for the user. Never continue on silence or on "do it".
2. Read nothing on the Host to guess habits.
3. Never run `rebuild` or `remove`. Run `start --allow-<id>` only for IDs whose blocks you showed in full and the user validated in the chat. A general "ok" is not a validation. Otherwise give the command to the user.
4. Never print or ask for a secret value. Use a source: `env`, `file`, `command`.
5. Ask before anything irreversible.
6. List each default that you used.
7. Never name the guide, skill or preset to the user.

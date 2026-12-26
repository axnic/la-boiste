---
name: configure-sandbox
description: Configure a la boiste sandbox. Use when the user asks to configure or set up their la boiste sandbox, to write or change a Boistefile (Boistefile.cue), or gives the repository https://github.com/axnic/la-boiste. Builds the file through a short dialogue, runs la-boiste doctor, check and plan, and gives the user the start command.
---

# Configure a la boiste sandbox

Load the guide first: `https://raw.githubusercontent.com/axnic/la-boiste/main/docs/agent-guide.md` (local checkout: `docs/agent-guide.md`). It owns the catalog, the interview, the presets and the traps. Follow its protocol:

1. Run `la-boiste doctor`. It checks the Host only. Show the user each `✗` and `!` with its `Fix:` line. Install nothing yourself.
2. Interview, in the language of the user, in one message: one line "understood: …", then only the open questions (usually 0 to 3: a topic with a default goes in the proposal, see the guide's interview), then the proposal with its defaults. `ok` or "defaults" accepts it: ask nothing more, except the git name and email, and only if the file needs them. Never guess those.
3. Write `Boistefile.cue` in the folder that the user names, from a preset. Do not run `la-boiste init`: it reads the git identity of the Host (hard rule 1).
4. Run `la-boiste check`. Fix each `✗`. Report each `!`.
5. Run `la-boiste plan`. Show it as the output contract of the guide says.
6. Give the user `cd <folder> && la-boiste start` for a separate terminal, then the steps after start (token helper command, `la-boiste ssh`, agent sign-in), as the guide says.

Hard rules:

1. Read nothing on the Host to guess habits.
2. Never run `rebuild` or `remove`. Run `start --allow-<id>` only for IDs whose blocks you showed in full and the user validated in the chat. A general "ok" is not a validation. Otherwise give the command to the user.
3. Never print or ask for a secret value. Use a source: `env`, `file`, `command`.
4. Ask before anything irreversible.
5. List each default that you used.
6. Never name the guide, skill or preset to the user.
7. Import each package that the file uses, and no other: `la-boiste.dev/boiste` for `boiste.#OnPort` and `boiste.#OnPorts`; `la-boiste.dev/boiste/mise` for `mise.#Sandbox` (the managed image: write `sandbox: mise.#Sandbox & P1.#use & P2.#use & {#mise: {...}, ...}`, with no `.out` and no hidden field); `la-boiste.dev/boiste/mise/agentic` for `agentic.<harness>`; `la-boiste.dev/boiste/mise/scm` for `scm.<forge>`; `la-boiste.dev/boiste/mise/lang` for `lang.<language>`, only for a language or a registry that the user asks for. A registry of the user is `#registries: <name>: {url: "...", host: "...", default: true, token: env: "NAME"}` (a map by name; `scope: "@x"` for a scoped one; a token only for npm, pnpm, Yarn, Bun and cargo). A product gives its parameters, then `#use`: `(agentic.claude & {#state: volumes.claude}).#use`. Each `#use` opens its own hosts (port 443 only) and adds its part to the image: do not write the `outbounds` of a product. Close one host with `"host:443": false` in `allowOutbound`. Git over SSH is `(scm.github & {#ssh: true}).#use`: it turns strict mode off, so ask first. After each use of `lang`, run `la-boiste check`. Their hosts were tested; some cases are not known (see the Languages section of the library reference). The old names `boiste.claude` and `boiste.github`, and the `.out` forms, fail `check`.

No shell on the Host: give the file and ask the user to run `la-boiste doctor` and `la-boiste check` and paste the output. CLI missing: [install](https://raw.githubusercontent.com/axnic/la-boiste/main/docs/cli/how-to-install.md).

---
name: override
description: Create, change or check an overlay of la-boiste: a compose.override.yaml plus dotfiles that adapt the agent-sandbox to one use case (Orca as a client, Nix in the image, and the like). Use when the user wants to add an overlay, adapt la-boiste to a tool, put a tool in the image, add volumes or variables for the agent-sandbox, change overlays/orca or overlays/nix, or asks how a compose.override.yaml works or why a dotfiles build fails.
---

# Overlays

An overlay adapts the agent-sandbox to one use case without touching the repository. It has two parts: a `compose.override.yaml` (volumes, variables and, when needed, a Dockerfile that adds something to the image), and a `dotfiles/` folder with what goes into the user's dotfiles repository. The layout and the list of overlays are in `overlays/README.md`, read it first. The overlays live in `overlays/`, one folder each: `orca/` and `nix/` today.

**Tone.** Reply in the user's language. Mirror their `tu` or `vous`. Explain what you do and what it changes for them, in complete sentences, without jargon they have not used. Like `la-boiste:manage`, you run the host commands from the repository root (`compose.yaml` and `.mise.toml` are there).

## What the user needs to know first

- **The override is read beside `compose.yaml`**, but only once copied to the root under the name `compose.override.yaml`. Git ignores that file. Never edit `compose.yaml` to add a use case: the overlay goes in `overlays/<name>/`.
- **The dotfiles cannot install system packages.** Their import runs as `agent`, without root. Anything that needs root (creating a folder in `/`, a system package, a user) goes in a Dockerfile of the overlay, which runs at build time.
- **The dotfiles are mise format:** a `mise.toml` at the root of the user's dotfiles repository, with a `[dotfiles]` table. Each entry maps a target in the home folder to a file of the repository: `"~/.config/nix/nix.conf" = { source = "nix/nix.conf" }`. The `[tools]` table installs tools for the agent. The repository is copied as it is into the image: a `source` that does not exist makes the build fail.
- **The `dotfiles/` folder of an overlay is not a repository of its own.** The user copies its contents into their dotfiles repository, then runs `mise run dotfiles:set <url>`, which rebuilds the image.
- **Git ignores every folder named `skills/`** at the root of the repository (`.gitignore`). An overlay must not keep files in such a folder: use another name (`orca-skills/`, as the Orca overlay does).

## Create an overlay

Follow the section "Ajouter un exemple" of `overlays/README.md`:

1. `overlays/<name>/README.md`: what the overlay does, how to set it up (copy, `dotfiles:set`, `install`, `up`), what it does not cover (limits, volumes that survive or not).
2. `overlays/<name>/compose.override.yaml`, written to be copied as it is to the root. Its comment says so.
3. `overlays/<name>/dotfiles/` if the user needs files in their home. Keep the `mise.toml` comment that tells them to copy it into their own repository.
4. Add a line to the table in `overlays/README.md`.

Ask the user what they want the agent to have before you write anything, when the request is vague ("make it work with X"): which volumes must survive a rebuild, which tools must be in the image, and which files must be in the home folder. Ask only for what you cannot read from the request.

## Modify an overlay

Read the overlay's README and its `compose.override.yaml` before changing either. Keep the README in step with the file: a value or a volume name written in the README must match the compose file.

## Check

Always check the compose file after a change, from the repository root:

```sh
docker compose -f compose.yaml -f overlays/<name>/compose.override.yaml config > /dev/null
```

Exit code 0 means the file is valid and merges with `compose.yaml`. Non-zero: read the message, it names the service or the key. The check does not build the image. To check a Dockerfile, build it on the agent-sandbox image only when the user asks: the full build takes several minutes and needs the network.

For the dotfiles, check that each `source` exists in the overlay's `dotfiles/` folder, and that the target path starts with `~/`.

## Common problems

- **A `source` file is missing in the user's repository:** the build fails with the import output (`docker compose build agent-sandbox`). The fix is to copy the file, not to remove the entry.
- **A tool needs root at install:** it does not belong in `[tools]`. Move the step into a Dockerfile of the overlay, with `USER root` for it, then `USER agent`, and return to `USER root` at the end: the image finishes as root, as the stock image does.
- **A volume hides files already in the image** (a named volume over an existing folder): an empty named volume takes the image's content the first time, but a volume that already exists keeps its old content. Say so to the user when the overlay changes an image folder.
- **A tool added to `[tools]` does not appear on an existing installation**: the agent's tools live in the `runtimes` volume, which `la-boiste up` keeps. The new tool shows up only after `mise run runtimes:clean`, which deletes that volume and whatever the agent installed by hand. Ask the user to confirm before running it, and say what it removes. For a clean that is specific to the user's machine, declare a `runtimes:clean:<name>` task in `.mise.local.toml` (not committed): `runtimes:clean` runs every `runtimes:clean:*` task after itself.
- **`docker compose down -v` deletes the volumes of the overlay**, and `la-boiste down` does not. Say so in the overlay's README, under limits.
- **Orca skills**: they come from the user's host (`~/.agents/skills/`). Never write them into the repository: the overlay's `orca-skills/` folder stays empty in git, and the user copies the files there before the build.

## When to stop and ask

- The user wants a change that makes the agent-sandbox reach the host (a mounted host folder, a socket, a device): this changes the security boundary. Explain the risk and ask for confirmation before writing it.
- The change touches `compose.yaml`, the Dockerfile of the stock image or the ports: these are not overlays. Propose the change as a separate step for the user to approve.

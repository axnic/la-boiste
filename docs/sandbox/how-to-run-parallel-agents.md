# How to run parallel agents

This guide shows how to run several agents at the same time in one sandbox. Not known: no run used two agents at once. Each agent works in its own git worktree. The ADE creates the worktrees and the sessions. La boiste gives the SSH target and nothing more.

## Before you start

- You connected the ADE to the sandbox. See [How to connect an ADE to a sandbox](how-to-connect-an-ade.md).
- The worktrees are in a declared volume, so that a rebuild keeps them. See [Sandbox reference](reference.md#storage).
- The sandbox has enough memory for the ADE server and for each agent. The measures are in the [Sandbox reference](reference.md#resources). To change the memory, follow [How to change an environment](../cli/how-to-change-an-environment.md).

## Create one worktree for each agent

1. In the ADE, add the repository.
2. Create one worktree for each agent. Give each worktree its own branch.
3. Start one agent session in each worktree.

### Without an ADE

1. In the sandbox, in the repository, run `git worktree add ../<name> -b <branch>` for each agent.
2. Open one terminal for each agent, run `la-boiste ssh` in it, go to the worktree with `cd`, and start the agent.

## Give each worktree its own compose project

If the agents use `docker compose`, give each worktree its own project name. Two worktrees with the same project name share the same containers and volumes.

- Run compose with the option `-p <worktree name>`, for example `docker compose -p feature-a up -d`.
- Use the name of the worktree, so that each agent finds its own project.

## Check the result

- In the sandbox, `git worktree list` shows one worktree for each agent.
- `docker compose ls` shows one project for each worktree that uses compose.

## Limits

All agents of one sandbox share the files, the network rules and the secrets. They also share the MCP servers: each stdio connection has its own process, but the processes of a server share its storage.

## Keep two projects apart

To keep two projects apart, for example two clients, use one environment for each project, not two agents in one sandbox. For the second project:

1. Make a second folder with its own `Boistefile.cue`.
2. In that file, give another `name`.
3. In `secrets`, give the sources of this project only, for example the file of a token for its repository only.

If you sign in to the same agent account in the two environments, read the row "Two environments at the same time" of [Known limits](../security-model.md#known-limits).

Several environments can run at the same time. The code gives each environment its own parts, from its `name`:

- Its own state directory, its own Daemon and its own approved commands.
- Its own MicroVMs: the sandbox, and one MicroVM for each MCP server with an image (`<name>-mcp-<server>`).
- Its own volumes (`<name>_<volume>`) and its own images (`lb-<name>-...`).
- Two files with the same `name` are one environment: `start` refuses the second file.

Shared by all environments: the builder and its layer cache. It builds one image at a time, and a different build list makes the CLI create it again. The cache stays (see [Builder](reference.md#builder)).

Verified (verified 2026-12-23, msb 0.8.5): two environments, `quickstart` and `second`, in two folders, ran at once with the same volume names (`work` and `claude`). The files were isolated (the `~/work` of the second was empty while the first held its files). The networks were isolated (the first reached GitHub over SSH and not PyPI, the second reached PyPI and not GitHub). The host names differed, there was one Daemon for each environment, and a stop of the first left the second running. Not known: the memory pressure of two machines of 2G (the default), the same Boistefile name in two folders, and a hostile agent that tries to reach the other environment (the MicroVMs share the Host). A sandbox cannot reach an MCP Toolset MicroVM of its own environment (verified). The reasons for one sandbox for all agents are in [About the sandbox and its ecosystem](composition.md#how-many-microvms-and-why).

## Related

- [How to connect an ADE to a sandbox](how-to-connect-an-ade.md)
- [About the sandbox and its ecosystem](composition.md)

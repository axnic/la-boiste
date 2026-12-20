---
titre: How to run parallel agents
statut: draft
date: 2026-12-20
auteur: Alexandre
---

# How to run parallel agents

> **Note:** These steps are not tested. The tests used one worktree and one compose project. Nobody ran several agents at the same time in a sandbox.

This guide shows how to run several agents at the same time in one sandbox. Each agent works in its own git worktree. The ADE creates the worktrees and the sessions. La boiste gives the SSH target and nothing more.

## Before you start

- You connected the ADE to the sandbox. See [How to connect an ADE to a sandbox](how-to-connect-an-ade.md).
- The worktrees are in a declared volume, so that a rebuild keeps them. See [Sandbox reference](reference.md#storage).
- The sandbox has enough memory for the ADE server and for each agent. The measures are in the [Sandbox reference](reference.md#resources). To change the memory, follow [How to change an environment](../cli/how-to-change-an-environment.md).

## Create one worktree for each agent

1. In the ADE, add the repository.
2. Create one worktree for each agent. Give each worktree its own branch.
3. Start one agent session in each worktree.

## Give each worktree its own compose project

If the agents use `docker compose`, give each worktree its own project name. Two worktrees with the same project name share the same containers and volumes.

- Run compose with the option `-p <worktree name>`, for example `docker compose -p feature-a up -d`.
- Use the name of the worktree, so that each agent finds its own project.

## Check the result

- In the sandbox, `git worktree list` shows one worktree for each agent.
- `docker compose ls` shows one project for each worktree that uses compose.

## Limits

All agents of one sandbox share the files, the network rules and the secrets. Several environments that run at the same time are not defined yet. The reasons for one sandbox for all agents are in [About the sandbox and its ecosystem](composition.md#how-many-microvms-and-why).

## Related

- [How to connect an ADE to a sandbox](how-to-connect-an-ade.md)
- [About the sandbox and its ecosystem](composition.md)

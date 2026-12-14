# Reset and uninstall

This page explains what `la-boiste down` keeps, how to reset the agent-sandbox, and how to remove the *la-boiste* with `mise run uninstall`.

Related pages: [the state files](../reference/fichiers-d-etat.md), [the compose file](../reference/compose.md), [update](mettre-a-jour.md).

## What is stored where

| Data                                         | Where                                        | Kept by `la-boiste down` |
| -------------------------------------------- | -------------------------------------------- | --------------------- |
| Agent repositories and worktrees             | volume `agent-work` (`/home/agent/work`)     | yes                   |
| Claude login, settings, history              | volume `claude-home` (`/home/agent/.claude`) | yes                   |
| sshd host key and machine identity           | volume `ssh-hostkeys`                        | yes                   |
| zot cache                                    | volume `registry-data`                       | yes                   |
| BuildKit cache                               | volume `buildkit-cache`                      | yes                   |
| *la-boiste* config, zot tokens, personal tokens | `~/.config/boiste`                           | yes (on the host)     |
| Sockets, logs, CAs, certificates             | `~/.local/state/boiste`                      | yes (on the host)     |
| Git config of the agent                      | volume `git-config` (`/home/agent/.config/git`) | yes                |
| Dotfiles repository                          | `.env` of the repository                     | yes                   |

`la-boiste down` stops the supervisor, then shuts down all the services of the project: agent-sandbox, vMCP (if present), `guard`, `registry` and `buildkit`. No volume is deleted.

No host secret is in the agent-sandbox: no registry token, no SSH private key. The key of the gRPC CA is not readable by the agent. The zot tokens (`credentials.json`) are only mounted in the `registry` service.

## Reset the agent-sandbox

This command deletes the project volumes: agent repositories, Claude login, host key, caches. It is irreversible.

```sh
docker compose down -v
```

Run it from the repository, after `la-boiste down`. Then `la-boiste up` recreates everything. You must log in to Claude again, and the host key changes: your SSH client flags it.

## Uninstall

Uninstalling is a mise task.

```sh
mise run uninstall
```

The task first lists the volumes that will disappear, `agent-work` included (the agent's work: repositories, unpushed branches), then asks you to type `yes`. Any other answer cancels it. It deletes:

- the containers, the volumes and the local images of the project;
- the state (`~/.local/state/boiste`): the SSH CA, the gRPC link CA and the certificates;
- the config (`~/.config/boiste`): `mcp.json`, `config.json`, the zot files, `buildkit/` (`buildkitd.toml`) and the personal tokens;
- the ssh block `~/.ssh/config.d/la-boiste`.

The repository and `.env` stay. The `Include config.d/*` line of `~/.ssh/config` also stays.

If you set `BOISTE_STATE`, `XDG_STATE_HOME` or `XDG_CONFIG_HOME`, the task deletes those folders instead of the default ones. The variables `BOISTE_MCP_CONFIG`, `BOISTE_CONFIG`, `BOISTE_ZOT_DIR`, `BOISTE_BUILDKIT_DIR` and `BOISTE_CREDS_DIR` are not read by the task: delete their paths by hand.

# Connect Orca or VS Code

Open the sandbox in your editor over SSH.

## Add the volumes

Add `"la-boiste.dev/boiste/mise/ade"` (Orca) or `"la-boiste.dev/boiste/mise/ide"` (VS Code) to the `import` block.
Then add at the end of `Boistefile.cue` the block of your editor:

```cue
// Orca
volumes: {
	orca:     {kind: "dir"}
	orcadata: {kind: "disk", size: "2G"}
	orcarun:  {kind: "disk", size: "2G"}
}
sandbox: (ade.orca & {#workspaces: volumes.orca, #data: volumes.orcadata, #runtime: volumes.orcarun}).#use
sandbox: resources: memory: "3G"
```

```cue
// VS Code
volumes: vscode: {kind: "dir"}
sandbox: (ide.vscode & {#server: volumes.vscode}).#use
sandbox: resources: memory: "3G"
```

The default memory is 2G: see [resources](../configuration/resources-and-storage.md#resources).

## Connect

```sh
la-boiste start
```

The last line gives the SSH file, `~/.local/state/la-boiste/first-sandbox/ssh_config`. The host name is the name of the
sandbox and the user is `agent`. No key to add.

- **Orca**: Settings > Hosts, add an SSH remote with this config file and host.
- **VS Code**: set `remote.SSH.configFile` to this file, then run Remote-SSH: Connect to Host. Open the folder
  `/home/agent/work`.
- **Another SSH client**: `ssh -F ~/.local/state/la-boiste/first-sandbox/ssh_config first-sandbox`.

The editor shows a session as `agent`. To open a web server of the sandbox, use `la-boiste port-forward 5173`.
More on [SSH](../architecture/connections.md#ssh).

> [!WARNING]
> Do not add this file to `~/.ssh/config`. A `ForwardAgent yes` there would give the sandbox your whole SSH agent.

Disconnect the editor before `la-boiste rebuild`, then connect again. The volumes and the SSH host key stay.

## Several agents

Give each agent its own git worktree and branch. Orca creates them. Without it, in the repository in the sandbox:

```sh
git worktree add ../task-a -b task-a
```

Run one `la-boiste ssh` per agent. With `docker-compose`, give each worktree its own project: `-p task-a`.

Agents of one sandbox share files, rules and secrets. To keep two projects apart, use
[two sandboxes](../configuration/README.md#name).

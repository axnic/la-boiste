# Configuration

One file, `Boistefile.cue`, describes the sandbox.

- [Image](image.md): use an existing image or your own Dockerfile.
- [mise and the managed image](mise.md): the image that la boiste writes for you.
- [Library](library.md): agents, languages, forges, presets, package registries and containers.
- [Resources and storage](resources-and-storage.md): CPUs, memory, disks and volumes.
- [Network](network.md): what the sandbox can reach.
- [Values and secrets](values-and-secrets.md): what comes from the Host.
- [At each start](at-each-start.md): files, commands and reminders.
- [Toolsets](toolsets.md): MCP servers and container registries.
- [Fields](fields.md): every field, with its type and default.

## File

The file is written in [CUE](https://cuelang.org/docs/). It starts with `package lb`, and it needs `name` and
`sandbox.image`. An unknown field is an error.

```cue
package lb

import (
	"la-boiste.dev/boiste/mise"
	"la-boiste.dev/boiste/mise/agentic"
)

name: "example"

// A name that starts with "_" is a variable of yours.
_work: "/home/agent/work"

volumes: {
	work:   {kind: "dir"}
	claude: {kind: "dir"}
}

sandbox: mise.#Sandbox &
	(agentic.claude & {#state: volumes.claude}).#use &
{
	mounts: (_work): volumes.work
}
```

- `&` joins two values. CUE has no override: two different values for one field are an error.
- The `la-boiste.dev/boiste/...` imports come with the CLI. See the [library](library.md#library).
- To use the same rules in several files, [import your own CUE files](#your-own-files).
- `schema: 1` is optional. It names [the version of the format](../compatibility.md#boistefile-format).

Relative paths start at the folder of the Boistefile.

Run `la-boiste check` after a change. The other commands are in the [CLI pages](../cli/README.md#data).

## Your own files

A Boistefile can import your own CUE packages. The folder that holds them all needs a `cue.mod/module.cue`:

```text
sandboxes/
├── cue.mod/module.cue
├── shared/net.cue
└── api/Boistefile.cue
```

`cue.mod/module.cue` names your module. Write the CUE version of the library, 0.18:

```text
module: "corp.example@v0"
language: version: "v0.18.0"
```

`shared/net.cue` is a package. Use plain fields: a `#Definition` is closed, and refuses the rules of the library.

```text
package shared

net: allowOutbound: "git.corp.example:443": true
```

`api/Boistefile.cue` imports it with the path of the module and the folder:

```text
package lb

import (
	"corp.example/shared"
	"la-boiste.dev/boiste/mise"
)

name: "api"

sandbox: mise.#Sandbox & shared.net
```

- A shared package can import the library too.
- Only the imported packages are read. A second `.cue` file next to the Boistefile is not.
- `la-boiste plan` lists each file with the fields that it sets. You approve the result, whatever the file.
- A relative path in a shared file starts at the folder of the Boistefile.
- CUE can also download a module that `cue.mod/module.cue` names with its version. This is not tested.

## Share

Commit `Boistefile.cue` and `Boistefile.lock`, which records the SSH host keys that the CLI resolved for `"auto"`. Keep
the secrets out: a [source](values-and-secrets.md#sources) names a variable or a file that each person has.

Each person runs `la-boiste plan`, then `la-boiste start`, and [approves](../security/README.md#approval) on their own
computer. Approvals are not shared.

There is no common base for several projects, and no file of personal changes: copy the file.

## Sets

> [!NOTE]
> CUE cannot merge or deduplicate lists, so rules and packages are sets: `{"example.com": true}`. In a network rule,
> `true` allows, `false` denies, and `null` removes a rule that the library or another level set.

Use the same key to change a rule. This line closes a host that an agent opens:

```cue
package lb

import (
	"la-boiste.dev/boiste/mise"
	"la-boiste.dev/boiste/mise/agentic"
)

name: "sets"

volumes: claude: {kind: "dir"}

sandbox: mise.#Sandbox &
	(agentic.claude & {#state: volumes.claude}).#use &
{
	allowOutbound: "claude.ai:443": null
}
```

The rules are in [Network](network.md).

## Name

`name` is the identity of the sandbox: lowercase letters, digits and `-`.

> [!WARNING]
> Two files with the same `name` are the same sandbox. Give each project its own name.

To keep two projects or two clients apart, make a folder, a `Boistefile.cue` and a `name` for each. Each sandbox has its
own MicroVM, volumes, sign-in and secrets. Also use one token file for each client.

The [files of the Host](../architecture/daemon.md#host-files) are stored under this name.

## Examples

Each folder of [`examples/`](../../examples/README.md) is a sandbox to copy.

| Folder | What it shows |
|---|---|
| [quickstart](../../examples/quickstart) | The smallest file: Claude Code, driven from an ADE |
| [custom-dockerfile](../../examples/custom-dockerfile) | Your own Dockerfile and its build network |
| [python-client](../../examples/python-client) | Secrets, a narrow network and a private repository |
| [mcp-servers](../../examples/mcp-servers) | MCP servers with their own network and secrets |
| [daily-driver](../../examples/daily-driver) | Dotfiles, two agents and signed commits |
| [open-internet](../../examples/open-internet) | Every public site except a few |
| [full-reference](../../examples/full-reference) | Every option in one file |
| [host-engine](../../examples/host-engine) | A test of the CLI: a container engine in an image that is not managed |
| [smoke](../../examples/smoke) | A test of the CLI: a plain image |

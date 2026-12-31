# Fields of the Boistefile

<!-- Generated from internal/config/schema.cue. Do not edit: go test ./internal/config -run TestFieldsDoc -update-fields -->

Each section is an object of the file. A name in **bold** is required. `<…>` is a key that you choose.

## Top level

The whole file.

| Field | Type | Default | Description |
|---|---|---|---|
| `schema` | `1` |  | Version of the format of this file. Without it, the version that the CLI reads. |
| **`name`** | `Name` |  | Name of the sandbox. |
| `allowOutbound` | [Outbound](#allowoutbound) |  | Outbound rules for every machine of the sandbox. Without any rule, nothing leaves. |
| `volumes` | object |  | Volumes that machines can mount. The key is the volume name: it fills the "name" field of the volume. |
| `volumes.<Name>` | [Volume](#volumesname) |  |  |
| **`sandbox`** | [Sandbox](#sandbox) |  | The machine where the agent runs. |
| `toolset` | object |  | What the agent can use from outside of its machine. |
| `toolset.registries` | object |  | Registries that the Host proxy authenticates to. The key is the registry host, with an optional port. |
| `toolset.registries.<Registry>` | [RegistryAccess](#toolsetregistriesregistry) |  |  |
| `toolset.mcp` | object |  | MCP servers that the agent reaches through one URL. |
| `toolset.mcp.allowOutbound` | [Outbound](#allowoutbound) |  | Outbound rules for every MCP server. |
| `toolset.mcp.servers` | object |  | The key is the name of the server. |
| `toolset.mcp.servers.<Name>` | [MCPServer](#toolsetmcpserversname) |  |  |

## `allowOutbound`

The outbound rules of a machine. Each rule: target\[:port]\[/udp]. A value: true allows it, false denies it (a deny wins over an allow), null removes the rule that a level above or a library set. The key "@public" opens every public address, with the names that resolve; "@private" opens the local network. The rules refine them, like {"@public": true, "evil.example.org": false}. An IP or CIDR rule without a port opens all ports. A domain rule without a port does not turn strict mode off. A set, not a list: two sets merge with "&". "null" removes a rule that a library opened by default; "false" denies it.

| Field | Type | Default | Description |
|---|---|---|---|
| `<Rule \| @public \| @private>` | `bool \| null` |  |  |

## `sandbox`

The machine where the agent runs.

| Field | Type | Default | Description |
|---|---|---|---|
| `env` | [Env](#sandboxenv) |  | Plain variables of the machine. |
| `secrets` | [Secrets](#sandboxsecrets) |  | Secrets of the machine. A name is in "env" or in "secrets", not in both. |
| `mounts` | [Mounts](#sandboxmounts) |  | What is mounted in the machine, by path. |
| `allowOutbound` | [Outbound](#allowoutbound) |  | Outbound rules for this machine only. They add to the rules above it. |
| `strict` | `bool` |  | How the filter treats a rule with a domain. true: a domain rule applies only to a request where the filter can read the name: HTTPS on port 443 and HTTP. A domain rule with another port or with "/udp" then does not work. false: a domain rule applies to the addresses of the domain, for every protocol, and a name that shares an address with it passes too. Default (not set): true, and false only when a rule needs it. |
| `allowPrivateDomains` | `bool` |  | true: a declared name can have a private address (a server of the local network or of a VPN). Default (false): such a name does not resolve in the machine. A name that no rule declares stays closed. |
| **`image`** | [SandboxImage](#sandboximage) |  | Image of the sandbox: an existing image, or one that the CLI builds. |
| `user` | [User](#sandboxuser) |  | The user that the agent works as: the SSH login, and the owner of the files, the volumes and the processes under its home. The image must have it. Default: "agent", "/home/agent", 1000. The login is then "root" for an existing image. |
| `resources` | [Caps](#sandboxresources) |  | Default: 2 CPUs and 2G of memory. |
| `knownHosts` | object |  | SSH host keys to trust, by domain, written in /etc/ssh/ssh_known_hosts at each start. "auto": the CLI reads the key once and records it in Boistefile.lock. |
| `knownHosts.<Domain>` | `"auto" \| PublicKey` |  |  |
| `files` | object |  | Files that the CLI writes in the MicroVM at each start, by path. |
| `files.<MountPath>` | [GuestFile](#sandboxfilesmountpath) |  |  |
| `sshAgent` | object |  | The Host SSH agent signs with this public key only: the private key stays on the Host. Without it, the MicroVM has no agent. |
| **`sshAgent.key`** | PublicKey \| [FromSource](#sandboxsshagentkey) |  |  |
| `containerEngine` | `"docker" \| "podman"` |  | The container engine that the image holds. The CLI starts it behind the registry proxy of the Host. |
| `provision` | object |  | Shell commands that run as root in the MicroVM at each start, in the order of their names. |
| `provision.<Name>` | [ProvisionStep](#sandboxprovisionname) |  |  |
| `reminders` | object |  | What a person has to do: start shows each reminder that is to do, in the order of their names. la boiste runs none of it. |
| `reminders.<Name>` | [Reminder](#sandboxremindersname) |  |  |

## `sandbox.env`

Plain variables. A value from a source enters the MicroVM and the agent can read it.

| Field | Type | Default | Description |
|---|---|---|---|
| `<EnvName>` | `Value` |  |  |

## `sandbox.files.<MountPath>`

A file of the MicroVM. "content" is the text; "{{name}}" in it is replaced by the value "name" of "values", read on the Host at the start. A value has no control character, no double quote and no backslash.

| Field | Type | Default | Description |
|---|---|---|---|
| **`content`** | `string` |  |  |
| `values.<EnvName>` | `Value` |  |  |
| `mode` | `=~"^0[0-7]{3}$"` |  | Four octal digits. Default: 0644. |

## `sandbox.image`

An image is an existing image or a Dockerfile.

| Field | Type | Default | Description |
|---|---|---|---|
| **`from`** | `ImageRef` |  | (one of) |
| **`from`** | object |  | (one of) |
| **`from.dockerfile`** | [Dockerfile](#sandboximagefromdockerfile) |  |  |
| `build` | [Build](#sandboximagebuild) |  | (one of) |

## `sandbox.image.build`

How an image is built.

| Field | Type | Default | Description |
|---|---|---|---|
| `resources` | [Caps](#sandboxresources) |  | Default: 2 CPUs and 4G of memory. |
| `allowOutbound` | [BuildOutbound](#sandboximagebuildallowoutbound) |  | Outbound rules of the build. Without it, the build reaches the whole public Internet. |
| `secrets` | object |  | Secrets of the build, by name. The source is "env" only. |
| `secrets.<EnvName>` | `{from!: env!: EnvName}` |  |  |

## `sandbox.image.build.allowOutbound`

The rules of a build: no "@public", no "@private" (a build with no rule is open).

| Field | Type | Default | Description |
|---|---|---|---|
| `<Rule>` | `bool \| null` |  |  |

## `sandbox.image.from.dockerfile`

A Dockerfile to build, from a file ("path") or written here ("inline").

| Field | Type | Default | Description |
|---|---|---|---|
| **`path`** | `NonEmpty` |  | (one of) |
| **`inline`** | `NonEmpty` |  | (one of) |
| `context` | `NonEmpty` |  | Build context directory. |
| `target` | `NonEmpty` |  | Stage of a multi-stage Dockerfile to build. |
| `args` | object |  | Build arguments, as plain strings. |
| `args.<EnvName>` | `string` |  |  |

## `sandbox.mounts`

What is mounted, by path in the MicroVM.

| Field | Type | Default | Description |
|---|---|---|---|
| `<MountPath>` | [Volume](#volumesname) \| [File](#sandboxmountsmountpath) |  |  |

## `sandbox.mounts.<MountPath>`

One file of the Host, mounted in a machine. Read only by default.

| Field | Type | Default | Description |
|---|---|---|---|
| **`kind`** | `"file"` |  |  |
| **`path`** | `HostPath` |  |  |
| `mode` | `"rw"` | `"ro"` |  |

## `sandbox.provision.<Name>`

A shell command of the MicroVM. "optional": a failure is a warning, not an error.

| Field | Type | Default | Description |
|---|---|---|---|
| **`run`** | `NonEmpty` |  |  |
| `optional` | `bool` | `false` |  |

## `sandbox.reminders.<Name>`

| Field | Type | Default | Description |
|---|---|---|---|
| **`title`** | `NonEmpty & strings.MaxRunes(60) & !~"\n"` |  | What is to do, in one short line. |
| **`on`** | `{check!: NonEmpty} \| {firstStart!: true}` |  | "check": shown while the command fails in the sandbox. "firstStart": shown one time. |
| **`message`** | `NonEmpty` |  | How to do it: a command to copy, a link. |

## `sandbox.resources`

Resources of a machine.

| Field | Type | Default | Description |
|---|---|---|---|
| `cpus` | `int & >=1 & <=8` |  | Number of CPUs, from 1 to 8. |
| `memory` | `Size` |  | Memory, like "512M" or "3G". |
| `disk` | `Size` |  | Size of the root disk. Without it, the runtime default. In "build": the size of the build cache, "32G" at least. |

## `sandbox.secrets`

msb secrets, by variable name. The MicroVM holds a placeholder. Only the hosts in "sendTo" receive the real value, so each one must be open in the outbound rules.

| Field | Type | Default | Description |
|---|---|---|---|
| `<EnvName>` | [Secret](#sandboxsecretsenvname) |  |  |

## `sandbox.secrets.<EnvName>`

One secret. "sendTo" is a set of domains, not empty.

| Field | Type | Default | Description |
|---|---|---|---|
| **`from`** | [Source](#toolsetregistriesregistrypasswordfrom) |  |  |
| `sendTo.<Domain>` | `true` |  |  |

## `sandbox.sshAgent.key`

A value read from a source on the Host.

| Field | Type | Default | Description |
|---|---|---|---|
| **`from`** | [Source](#toolsetregistriesregistrypasswordfrom) |  |  |

## `sandbox.user`

A user of the image, not root.

| Field | Type | Default | Description |
|---|---|---|---|
| **`name`** | `=~"^[a-z_][a-z0-9_-]{0,31}$" & !="root"` |  |  |
| **`home`** | `=~"^(/[A-Za-z0-9_-][A-Za-z0-9._-]*)+$" & !~"^/(bin\|boot\|dev\|etc\|lib\|lib64\|proc\|run\|sbin\|sys\|tmp\|usr)(/\|$)"` |  | Absolute, and not in a folder of the system. |
| `uid` | `int & >=1 & <=2147483647` | `1000` |  |
| `gid` | `int & >=1 & <=2147483647` | `uid` | Default: the uid. |

## `toolset.mcp.servers.<Name>`

An MCP server. With "image", it runs in its own MicroVM. Without "image", "command" runs on the Host. The daemon carries its bytes and does not read them: the agent talks to it as if it ran next to it.

| Field | Type | Default | Description |
|---|---|---|---|
| `env` | [Env](#sandboxenv) |  | Plain variables of the machine. |
| `secrets` | [Secrets](#sandboxsecrets) |  | Secrets of the machine. A name is in "env" or in "secrets", not in both. |
| `mounts` | [Mounts](#sandboxmounts) |  | What is mounted in the machine, by path. |
| `allowOutbound` | [Outbound](#allowoutbound) |  | Outbound rules for this machine only. They add to the rules above it. |
| `strict` | `bool` |  | How the filter treats a rule with a domain. true: a domain rule applies only to a request where the filter can read the name: HTTPS on port 443 and HTTP. A domain rule with another port or with "/udp" then does not work. false: a domain rule applies to the addresses of the domain, for every protocol, and a name that shares an address with it passes too. Default (not set): true, and false only when a rule needs it. |
| `allowPrivateDomains` | `bool` |  | true: a declared name can have a private address (a server of the local network or of a VPN). Default (false): such a name does not resolve in the machine. A name that no rule declares stays closed. |
| `image` | [ServerImage](#sandboximage) |  | Image of the server: an existing image, or one that the CLI builds. |
| `transport` | `=~"^(stdio\|streamable-http)$"` |  | "stdio" (the default): the server talks on its standard input and output. "streamable-http": the server answers HTTP requests on a port. |
| **`port`** | `Port` |  | (`transport == "streamable-http"`) Port of the server: in its MicroVM, or on the Host. |
| `path` | `=~"^/[^ ]*$"` | `"/mcp"` | (`transport == "streamable-http"`) URL path of the MCP endpoint. Default: "/mcp". |
| `command` | `NonEmpty` |  | (with `image`) Replaces the command of the image. The CLI splits it into arguments, with no shell. |
| `resources` | [Caps](#sandboxresources) |  | (with `image`) Default: 1 CPU and 512M of memory. |
| **`command`** | `NonEmpty` |  | (without `image`) Command that the Host runs with /bin/sh, in the folder of the file. |

## `toolset.registries.<Registry>`

Credentials of one registry.

| Field | Type | Default | Description |
|---|---|---|---|
| **`username`** | `NonEmpty` |  | Login name. |
| **`password`** | object |  | Password or token, read from a source on the Host. |
| **`password.from`** | [Source](#toolsetregistriesregistrypasswordfrom) |  |  |
| `push` | object |  | Repositories that accept a push. |
| `push.<NonEmpty>` | `true` |  |  |

## `toolset.registries.<Registry>.password.from`

A value that comes from the Host, never written in the file. "command" runs in a shell on the Host. The user approves each new or changed command: an approved command is not asked again while its string stays the same.

| Field | Type | Default | Description |
|---|---|---|---|
| **`env`** | `EnvName` |  | (one of) |
| **`command`** | `NonEmpty` |  | (one of) |
| **`file`** | `HostPath` |  | (one of) |

## `volumes.<Name>`

A volume: a shared directory ("dir"), or a disk image ("disk") with a size. "name" is filled from the key in "volumes".

| Field | Type | Default | Description |
|---|---|---|---|
| **`name`** | `Name` |  |  |
| **`kind`** | `"dir"` |  | (one of) |
| **`kind`** | `"disk"` |  | (one of) |
| **`size`** | `Size` |  | (one of) |
| `mode` | `"ro" \| "rw"` |  | Access mode of the mount. |

## Value types

| Type | Description |
|---|---|
| `EnvName` | Name of an environment variable: letters, digits and "_", no leading digit. |
| `HostPath` | A file of the Host: starts with "~/", "/" or "./", and does not end with "/". |
| `ImageRef` | Reference of an existing image, like "alpine:3" or "ghcr.io/org/app:1": the grammar of an OCI reference, \[host\[:port]/]path\[:tag]\[@digest]. Only the form is checked, offline: the registry tells whether the image exists. A placeholder like "app:\<version>" is refused. |
| `Name` | Lowercase letters, digits and "-", not at the ends. Like a DNS label. |
| `NonEmpty` | A string with at least one character. |
| `Port` | A TCP port, from 1 to 65535. |
| `PublicKey` | A public SSH key in the "authorized_keys" format: type, then the key. |
| `Size` | A size with a unit: "M" (megabytes) or "G" (gigabytes), like "512M". |
| `Value` | A value: written in the file, or read from a source on the Host. |

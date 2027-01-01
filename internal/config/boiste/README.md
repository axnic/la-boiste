# boiste

The CUE helpers that a `Boistefile.cue` imports. The CLI embeds them. This page is for someone who writes a helper or a
preset. To use them, see [The library](../../../docs/configuration/library.md#library).

| Folder                   | Content                                                                      | Shape of a product         |
| ------------------------ | ---------------------------------------------------------------------------- | -------------------------- |
| `.`                      | `#IsPublic`, `#OnPort`, `#OnPorts`, `#Registries`                            | functions                  |
| `mise/`                  | The managed image: `#Sandbox`, and its pins and build hosts in `catalog.cue` |                            |
| `mise/agentic/`          | Harnesses, one file for each                                                 | `#Harness` (`harness.cue`) |
| `mise/lang/`             | Languages and their tools, one file for each                                 | `#Product` (`use.cue`)     |
| `mise/scm/`              | Git forges, one file for each                                                | a struct, as `github.cue`  |
| `mise/preset/`           | Bundles of tools: `container.cue`, `dev.cue`, `devops_<category>.cue`        | `#Preset` (`preset.cue`)   |
| `mise/ade/`, `mise/ide/` | ADEs and IDEs, one file for each                                             | `#Preset`                  |
| `mise/hosts/`            | The hosts of all products, read from them                                    | no product                 |

## Write a product

A product is a field with a `#use` that a user unifies into `sandbox`. Copy a file of the same folder. For a language:

```cue
package lang

// Zig. Add the link to the documentation that gives the hosts.
zig: #Product & {
	outbounds: {}
	buildOutbounds: {"ziglang.org:443": true, "mise-versions.jdx.dev:443": true}
	#version: *"latest" | string
	#tools:   {zig: #version}
}
```

Rules:

- `#use` holds no parameter, so that several `#use` unify into one `sandbox`.
- A product keeps its hosts in its own file: `outbounds` at run time, `buildOutbounds` in the build.
- `#use` opens a host as `*true | bool | null`: the user removes it with `null` or denies it with `false`.
- Open `:443` rules only. A rule on another port turns strict mode off: put it behind a parameter, as `#ssh` of a forge.
- With `"@public": true`, `#use` opens none of its `:443` hosts (`boiste.#IsPublic`).
- `#mise` gets the tools and the packages. `#install: false` leaves it out, for an image that is not managed.

## Parameters

`la-boiste init` and `la-boiste onboarding` write every product from its parameters, with no Go code:

| Parameter            | Write it as                                     |
| -------------------- | ----------------------------------------------- |
| A volume of any kind | `#state: _`                                     |
| A volume of one kind | `#state: {kind: "disk", ...}`                   |
| Anything else        | with a default: `#version: *"latest" \| string` |

Mount a volume parameter in `#use.mounts`. A product with another parameter that has no default is refused.

`#aliases: ["golang"]` lists the other names that users type. An alias is not the name or the alias of another product
of the package.

## Add a preset

Add a field to `container` (`container.cue`), to `dev` (`dev.cue`), or to `devops` in the file of its category:

```cue
devops: example: #Preset & {
	#free: _
	#tools: {
		if #free {opentofu: *"latest" | string}
		if !#free {terraform: *"latest" | string}
	}
	buildOutbounds: {"releases.hashicorp.com:443": true}
}
```

- Give each tool a default version, `*"latest" | string`, so that the user can set it.
- `#requires: [kubernetes]` names the presets that it needs. `#free` and `#install` go to them.
- `#free: true` selects the open-source tool.
- `#caEnv` holds the variables that make a tool trust the CA of msb (`lang.#msbCA`).
- Open only the fixed public service of the tool. The servers of the user go in their own `allowOutbound`.

## Package hosts

`mise/hosts/hosts.cue` lists the hosts of all products. Add a line for each new product: a test fails without it.
No product reads this package.

## A new package

A new folder in `mise/` needs its category in `Library` ([`library.go`](../library.go)).

## Check

```sh
mise run docs:library
go test ./internal/config ./internal/cli
```

The first command writes the generated list of the products again.

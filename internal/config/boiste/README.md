# boiste

CUE packages of the helpers that a `Boistefile.cue` file imports. The CLI embeds them. Each folder is one package, and each package is its own import:

```cue
import (
	"la-boiste.dev/boiste"
	"la-boiste.dev/boiste/mise/agentic"
	"la-boiste.dev/boiste/mise/lang"
	"la-boiste.dev/boiste/mise"
	"la-boiste.dev/boiste/mise/scm"
)
```

| Folder | Import | Content |
|---|---|---|
| `.` | `la-boiste.dev/boiste` | `boiste.cue`: `#OnPort`, `#OnPorts`, `#IsPublic` and `#Registries`. |
| `mise/agentic/` | `la-boiste.dev/boiste/mise/agentic` | The harnesses, one file for each: `auggie.cue`, `claude.cue`, `codex.cue`, `gemini.cue`, `copilot.cue`, `qwen.cue`, `opencode.cue`, `goose.cue`, and more agents of Orca (see [the list](../../../docs/boiste-library.md#the-other-agents-of-orca)). |
| `mise/preset/` | `la-boiste.dev/boiste/mise/preset` | Bundles of tools (see "Presets" in the reference), one file for each category: `dev.cue`, and for `devops` one file for each category (`devops_iac.cue`, `devops_k8s.cue`, `devops_cloud.cue`, `devops_secrets.cue`, `devops_container.cue`, `devops_ci.cue`; `devops.cue` holds what they share). `preset.cue`: `#Preset`, the shape that all share. A preset of `dev.cue` with a language holds the `#use` of its `lang` product. |
| `mise/scm/` | `la-boiste.dev/boiste/mise/scm` | The Git forges, one file for each: `github.cue`, `gitlab.cue`, `bitbucket.cue`, `codeberg.cue`, `azuredevops.cue`, `sourcehut.cue`. |
| `mise/ade/` | `la-boiste.dev/boiste/mise/ade` | The ADEs (see the glossary), one file for each: `orca.cue`, `cursor.cue`, `devin.cue`, `codex.cue`, `warp.cue`. |
| `mise/ide/` | `la-boiste.dev/boiste/mise/ide` | The IDEs, one file for each: `vscode.cue`, `jetbrains.cue`, `zed.cue`, `neovim.cue`, `emacs.cue`. `ide.cue`: the package comment. |
| `mise/hosts/` | `la-boiste.dev/boiste/mise/hosts` | A list of the outbound hosts of all products, in `hosts.cue`. It reads them from `agentic`, `scm`, `lang`, `preset`, `ade` and `ide`: the hosts of a product are in its own file. |
| `mise/` | `la-boiste.dev/boiste/mise` | The managed image. `image.cue`: `#Sandbox` (unified into `sandbox` with the `#use` of the products) makes the Dockerfile, the closed build network and the sandbox fields that the image needs; `#Image` is the function that it calls. `catalog.cue`: the data (the pinned mise release, the container engines, the build hosts; the install data of a harness is in its product). The CLI does not know what an image holds. |
| `mise/lang/` | `la-boiste.dev/boiste/mise/lang` | The programming languages, one file for each: `node.cue` (with pnpm, yarn, bun, deno, aube), `python.cue` (uv, poetry), `go.cue`, `rust.cue`, `java.cue` (maven, gradle), `dotnet.cue`, `php.cue`, `ruby.cue`, `kotlin.cue`, `scala.cue`, `clojure.cue` (lein), `groovy.cue`, `perl.cue`, `dart.cue`, `elixir.cue`, `erlang.cue`, `haskell.cue`, `julia.cue`, `ocaml.cue`, `r.cue`, `lua.cue`, `crystal.cue`, `zig.cue`, `swift.cue`, `nim.cue`, `cpp.cue` (conan), `bash.cue`, `typescript.cue`, `racket.cue`. `use.cue`: the product shape that all share, and what builds `#registries` (`#RegistryTool`). The file of a product holds its `#registryTool` and the function that writes its format. `#runtime` keeps the downloaded packages in a volume. |

The reference of every name is in `docs/boiste-library.md` (Reference of the boiste library).

## Aliases of a product

A product lists in `#aliases` the other names that users give to it, for example `#aliases: ["golang"]` in `go`. `la-boiste init` and `la-boiste onboarding` accept these names, with no change of the code. An alias is not the name or the alias of another product of the package: `TestAliases` checks it.

## Parameters of a product

`la-boiste init` and `la-boiste onboarding` write every product with no code for it. They read its parameters from CUE: write a volume parameter as `#name: _` (a `dir` volume) or `#name: {kind: "disk", ...}`, mount it in `#use.mounts`, and give a default to every other parameter. A product with a parameter that has no default is refused, with the name of the parameter.

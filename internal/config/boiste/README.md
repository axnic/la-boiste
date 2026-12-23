# boiste

CUE packages of the helpers that a `Boistefile.cue` file imports. The CLI embeds them. Each folder is one package, and each package is its own import:

```cue
import (
	"la-boiste.dev/boiste"
	"la-boiste.dev/boiste/agentic"
	"la-boiste.dev/boiste/lang"
	"la-boiste.dev/boiste/mise"
	"la-boiste.dev/boiste/scm"
)
```

| Folder | Import | Content |
|---|---|---|
| `.` | `la-boiste.dev/boiste` | `boiste.cue`: `#OnPort`, `#OnPorts` and `#Registries`. |
| `agentic/` | `la-boiste.dev/boiste/agentic` | The harnesses, one file for each: `claude.cue`, `codex.cue`, `gemini.cue`, `copilot.cue`, `qwen.cue`, `opencode.cue`, `goose.cue`. |
| `scm/` | `la-boiste.dev/boiste/scm` | The Git forges, one file for each: `github.cue`, `gitlab.cue`, `bitbucket.cue`, `codeberg.cue`, `azuredevops.cue`, `sourcehut.cue`. |
| `mise/` | `la-boiste.dev/boiste/mise` | The managed image. `image.cue`: `#Sandbox` (unified into `sandbox` with the `#use` of the products) makes the Dockerfile, the closed build network and the sandbox fields that the image needs; `#Image` is the function that it calls. `catalog.cue`: the data (the pinned mise release, the harnesses, the container engines, the build hosts). The CLI does not know what an image holds. |
| `lang/` | `la-boiste.dev/boiste/lang` | The programming languages, one file for each: `node.cue` (with pnpm, yarn, bun), `python.cue` (uv, poetry), `go.cue`, `rust.cue`, `java.cue` (maven, gradle). `use.cue`: the product shape that all share. |

The reference of every name is in `docs/boiste-library.md` (Reference of the boiste library).

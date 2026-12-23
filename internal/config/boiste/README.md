# boiste

CUE packages of the helpers that a `Boistefile.cue` file imports. The CLI embeds them. Each folder is one package, and each package is its own import:

```cue
import (
	"la-boiste.dev/boiste"
	"la-boiste.dev/boiste/agentic"
	"la-boiste.dev/boiste/scm"
	"la-boiste.dev/boiste/lang"
)
```

| Folder | Import | Content |
|---|---|---|
| `.` | `la-boiste.dev/boiste` | `boiste.cue`: `#OnPort` and `#OnPorts`. `mise.cue`: the build hosts `boiste.mise.base`, `.tools` and `.npm`. |
| `agentic/` | `la-boiste.dev/boiste/agentic` | The harnesses, one file for each: `claude.cue`, `codex.cue`, `gemini.cue`, `copilot.cue`, `qwen.cue`, `opencode.cue`, `goose.cue`. |
| `scm/` | `la-boiste.dev/boiste/scm` | The Git forges, one file for each: `github.cue`, `gitlab.cue`, `bitbucket.cue`, `codeberg.cue`, `azuredevops.cue`, `sourcehut.cue`. |
| `mise/` | `la-boiste.dev/boiste/mise` | The managed image: `#Image` makes the Dockerfile (`.out.dockerfile`) and the build hosts (`.out.allowOutbound`). Phase A: not used by the CLI yet. |
| `lang/` | `la-boiste.dev/boiste/lang` | The programming languages, one file for each: `node.cue` (with pnpm, yarn, bun), `python.cue` (uv, poetry), `go.cue`, `rust.cue`, `java.cue` (maven, gradle). `use.cue`: the function that all share. |

The reference of every name is in `docs/boiste-library.md` (Reference of the boiste library).

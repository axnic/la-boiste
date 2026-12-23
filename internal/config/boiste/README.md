# boiste

CUE packages of the helpers that a `Boistefile.cue` file imports. The CLI embeds them. Each folder is one package, and each package is its own import:

```cue
import (
	"la-boiste.dev/boiste"
	"la-boiste.dev/boiste/agentic"
	"la-boiste.dev/boiste/csm"
)
```

| Folder | Import | Content |
|---|---|---|
| `.` | `la-boiste.dev/boiste` | `boiste.cue`: `#OnPort` and `#OnPorts`. `mise.cue`: the build hosts `boiste.mise.base`, `.tools` and `.npm`. |
| `agentic/` | `la-boiste.dev/boiste/agentic` | The harnesses, one file for each: `claude.cue`, `codex.cue`, `gemini.cue`, `copilot.cue`, `qwen.cue`, `opencode.cue`, `goose.cue`. |
| `csm/` | `la-boiste.dev/boiste/csm` | The Git forges, one file for each: `github.cue`, `gitlab.cue`, `bitbucket.cue`, `codeberg.cue`, `azuredevops.cue`, `sourcehut.cue`. |

The reference of every name is in `docs/boiste-library.md` (Reference of the boiste library).

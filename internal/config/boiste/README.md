# boiste

CUE package `la-boiste.dev/boiste`: the helpers that a `Boistefile.cue` file imports. The CLI embeds it. `examples/boiste` is a link to this folder.

```cue
import "la-boiste.dev/boiste"
```

One file for each product: `boiste.<product>`. Forges: `github.cue`, `gitlab.cue`, `bitbucket.cue`, `codeberg.cue`, `azuredevops.cue`, `sourcehut.cue`. Harnesses: `claude.cue`, `codex.cue`, `gemini.cue`, `copilot.cue`, `qwen.cue`, `opencode.cue`, `goose.cue`. Build hosts: `mise.cue`. `boiste.cue` holds `#OnPort` and `#OnPorts`.

The reference of every name is in `docs/boiste-library.md` (Reference of the boiste library).

# boiste

Helpers that a `la-boiste.cue` file can import. The draft plan is that the CLI carries this package, so that the import works with no file to copy.

| Name | Value |
|---|---|
| `boiste.outbounds.Anthropic` | The domains of Claude Code |
| `boiste.outbounds.GitHub` | `github.com` and `api.github.com` |
| `boiste.outbounds.mise.base` | Build domains: Wolfi packages, mise, Node |
| `boiste.outbounds.mise.github` | Build domains: tools that mise downloads from GitHub |
| `boiste.outbounds.mise.npm` | Build domains: agent CLIs from npm |
| `boiste.#ClaudeCode` | The variable and the mount that keep the sign-in of Claude Code |
| `boiste.#OnPort` | A list of hosts, each one limited to one port |

```cue
import (
	"list"
	"la-boiste.dev/boiste"
)

sandbox: allowOutbound: list.Concat([boiste.outbounds.Anthropic, boiste.outbounds.GitHub, ["registry.npmjs.org"]])
```

The `mise` helpers come from one test of a first build. Not all of their domains are proved necessary. A helper lists a source: take only the ones that your image needs.

A helper opens network access. Read `la-boiste plan` to see the final list.

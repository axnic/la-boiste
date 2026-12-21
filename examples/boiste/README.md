# boiste

Helpers that a `Boistefile.cue` file can import. The draft plan is that the CLI carries this package, so that the import works with no file to copy.

| Name | Value |
|---|---|
| `boiste.outbounds.Anthropic` | The hosts of Claude Code, on port 443 |
| `boiste.outbounds.GitHub` | `github.com:443` and `api.github.com:443` |
| `boiste.outbounds.mise.base` | Build hosts (port 443, and 80 for the Alpine mirrors): Wolfi packages, mise, Node |
| `boiste.outbounds.mise.github` | Build hosts (port 443): tools that mise downloads from GitHub |
| `boiste.outbounds.mise.npm` | Build hosts (port 443): agent CLIs from npm |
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

# Full reference

Every option in one file. This is not a scenario: start with [quickstart](../quickstart).

It uses the products of the library (`agentic`, `scm`, `lang`, `mise`) with `#use`, `#ssh`, `#registries`, a rule set to `false`, and the fields `files`, `provision` and `knownHosts` of the sandbox. The comments in `Boistefile.cue` give the limits of each part.

```sh
la-boiste check
la-boiste plan
```

The `check` command shows errors for the files of the Host that do not exist on your machine (`~/.kube/mcp-readonly`, `~/.config/myapp/region`, `~/.ssh/lb_signing.pub`). This is expected.

## Not in the file

- `dotfiles`: it conflicts with `tools` and `aliases`. See [daily-driver](../daily-driver).

# Examples

Each folder is one sandbox: a `Boistefile.cue` and its companion files. The comments of each file give the steps and
the traps of that example.

| Example | What it shows |
|---|---|
| [quickstart](quickstart/Boistefile.cue) | The smallest useful file: Claude Code and GitHub |
| [custom-dockerfile](custom-dockerfile/Boistefile.cue) | Your own Dockerfile as the image, with a closed build network |
| [python-client](python-client/Boistefile.cue) | Two agents, a private repository and an API key, a narrow network |
| [mcp-servers](mcp-servers/Boistefile.cue) | MCP servers in their own MicroVMs, with their secrets |
| [daily-driver](daily-driver/Boistefile.cue) | Your dotfiles, shell, two agents and signed commits |
| [open-internet](open-internet/Boistefile.cue) | Every public site except a few |
| [full-reference](full-reference/Boistefile.cue) | Every option in one file, not a scenario |
| [host-engine](host-engine/Boistefile.cue) | Test fixture: a container engine behind the registry proxy, with `acceptance.sh` |
| [smoke](smoke/Boistefile.cue) | Test fixture: a plain image, one volume, one domain |

## Try one

[Install la boiste](../docs/getting-started.md#install), then run these commands:

```sh
cd examples/quickstart
la-boiste check
la-boiste plan
la-boiste start
la-boiste ssh
la-boiste stop
```

## Traps

- Replace each repository, domain, name and credential source with your own values.
- `check` fails until the Host files of an example exist. This is the case of `daily-driver`, `python-client` and
  `full-reference`.
- `full-reference` and `mcp-servers` read secrets with `fnox` from a `fnox.toml` of dummy values. Run them from their
  folder.
- `start` runs each `command:` source on your computer, after [your approval](../docs/cli/changes.md#approval). Read a
  file that you did not write before you start it.
- The folders of your computer are not in the sandbox. Clone your code there, in a volume.

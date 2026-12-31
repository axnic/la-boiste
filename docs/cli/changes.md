# Changes

Edit `Boistefile.cue`, then run `la-boiste check`, `la-boiste plan` and `la-boiste start`.

## Check and plan

`check` marks each subject: `✔` passed, `!` warning, `✗` error, `–` skipped. An `✗` gives exit code 1. For the fields,
see the [field reference](../configuration/fields.md).

`plan` shows the changes since the last `start`, and `plan --all` shows everything. Neither command runs a command of
your file. A shortened first plan:

```text
┌ Plan · demo · + add  ~ change  - remove
│   + sandbox {
│       + env              = {
│           + "TZ" = command "cat /etc/timezone"   # needs approval
│         }
│       + secrets          = {
│           + "API_TOKEN" = {
│               + from    = file "/home/you/token"
│               + send_to = ["api.example.com"]
│             }
│         }
│       + allow_outbound   = [
│           + "api.example.com:443",
│           + "db.example.com:5432",   # needs strict off
│         ]
│       + strict_hostnames = false
│     }
└─ Plan: 2 to add, 0 to change, 0 to remove, 0 to build.
```

| Line | Read it as |
|---|---|
| `+`, `~`, `-` | Added, changed (`old -> new`), removed. |
| `# needs approval` | A command that runs on your Host. Read it. |
| `send_to` | The hosts that receive the real secret. |
| `allow_outbound` | The hosts that the agent can reach, and can send data to. |
| `strict_hostnames = false` | A rule weakens [the name filter](../security/network.md#strict-mode). |
| `# opens the local network` | The agent can reach machines of your network. |
| `# the value changed` | A hidden literal has a new value. Read it in the file. |
| `hash`, `# to build` | An image that `start` builds. |

For a diagram, run `la-boiste plan --format html > plan.html` and open the file, or use `--format mermaid`.
`--dark` or `--light` sets the background.

## Approval

`start` asks before it changes anything. [Why](../security/README.md#approval).

1. One question for each new or changed command that runs on the Host.
2. The plan, then one question: `Validate 2 changes and 1 build?`. Choose `yes`, `no` or, when offered, `skip build`.

With `no`, nothing is built, stopped or started. Only the SSH keys of the `auto` hosts are in `Boistefile.lock`. A command stays approved until its text changes. To remove an approval,
delete it from `approved-commands.json` in the [state folder](../architecture/daemon.md#host-files).
`skip build`, or `start --skip-build`, keeps the current images. `build` asks about commands and builds only.

Without a terminal, the command changes no sandbox, prints one ID for each thing to approve and exits with code 3:

```sh
la-boiste start --allow-3fa91c0b5d7e2a84 --allow-0c5e7b21d9a4f386
```

There is no `--yes`: give each ID. A changed thing has a new ID. When a command feeds an image, you need two runs: the
first lists the commands and the changes, the second lists the builds.

> [!WARNING]
> Approved changes and builds are not saved. On the run after the second one, give the change IDs of the first run
> again with the build IDs. The printed line alone fails again.

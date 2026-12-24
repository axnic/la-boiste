# Answer: status "no answer", keychain prompt, JupyterLab, 20 GB dataset

I did not start a VM and I changed nothing in the repository. The edited Boistefile is at
`$TMPDIR/lb-documentation-review/202612231728/round-1/assist/nadia/Boistefile.cue`.
`la-boiste check` passes on it, and `la-boiste plan` shows the new volume, the mount, the two PyPI rules and the image rebuild.

## 1. `status` shows "no answer" for registry, ssh-agent and mcp

Each of these services shows `no answer` when the Daemon's control socket does not answer within 2 seconds. Three services failing together points to the Daemon as a whole, not to one service. The docs give two causes: the Daemon is stuck, or it is a Daemon from an older version with no control socket. (`unreadable answer` is a different symptom: a version mismatch.)

1. `la-boiste logs -n 200`, and read the last error.
2. `la-boiste stop`, then `la-boiste start`. Do not use `msb stop`, and do not kill the Daemon.

If the Daemon is stuck, the keychain prompt (section 2) is a possible cause. This is an inference, not verified: a command that waits on a dialog could block the Daemon. Check it in the log.

## 2. macOS asks for the keychain password at each start

The repository has no keychain code. The only Host read that runs at each Daemon start is a registry password from a `command` source (the Daemon reads it at start; `readPassword` in `internal/toolset/registry/service.go`). A `command` such as `security find-generic-password ...` would trigger the prompt at each start. The CLI and the Daemon each run an approved command once, so the prompt could appear twice per start. I could not see your own Boistefile, so this is a hypothesis.

To confirm: `la-boiste plan` shows each `command` as written. Look for `from: command` under `toolset.registries`. The SSH agent filter reads the Host agent and does not run a command. If you find a `command` source that reads the keychain, the options are:
- keep the `command` and accept the prompt, or
- use a `file` source (the token then sits in a file that only you can read), or
- use an `env` source (lost after a reboot of the Host; see `host-integration.md#value-sources`).

I have not chosen one for you.

## 3. JupyterLab on port 8888, open in the Mac browser

Changes in the Boistefile (see the file for the full text):
- `image: from: mise: tools: {python: "3.13", uv: "latest"}`, with `boiste.mise.tools` added to the build list.
- `allowOutbound`: `pypi.org:443` and `files.pythonhosted.org:443`, for pip and uv. JupyterLab is installed at run time, so the install needs these.

The docs have no port publish field. The only port forward is `la-boiste ssh <name> -L`, and it exists only while the SSH session is open (`commands.md`, `-L` section). So you run the server inside an SSH session that forwards the port. Keep the terminal open:

```text
la-boiste ssh quickstart -L 8888:localhost:8888 -- sh -c 'cd ~/work && uv venv -q .venv-jupyter && uv pip install -q --python .venv-jupyter jupyterlab && .venv-jupyter/bin/jupyter lab --ip=127.0.0.1 --port=8888 --no-browser'
```

Then copy the URL with the token that Jupyter prints (`http://localhost:8888/lab?token=...`) into the browser of the Mac.

- The venv is in `~/work`, which is a volume, so it survives a rebuild.
- Closing the terminal ends the forward and the server.
- Port 8888 must be free on the Mac.
- Not verified: the `-L` combined with `-- sh -c` form. The docs show `-L` and `--` separately. If `la-boiste ssh` rejects the combined form, run `la-boiste ssh quickstart -L 8888:localhost:8888` first, then start Jupyter in that shell.

## 4. Dataset volume of 20 GB

```cue
volumes: dataset: {kind: "disk", size: "24G"}
mounts: "/home/agent/dataset": volumes.dataset
```

- I chose `disk` because it has a fixed capacity. `dir` has no size. I chose 24G, not 20G, as headroom for the ext4 filesystem. This is my choice, not from the docs.
- A disk is a sparse file on the Host, so it takes only the space it uses.
- Copy the data in with tar over the SSH config of the state directory, the method in `commands.md`:

```text
tar -c -C /path/to/dataset . | ssh -F ~/.local/state/la-boiste/quickstart/ssh_config quickstart 'tar -x -C /home/agent/dataset'
```

  The docs verify this path for code. A 20 GB copy is not verified. There is no rsync in the image.

## 5. Apply the change without losing data

Named volumes (`work`, `claude`, `dataset`) survive `start`. Files outside the volumes do not. The tools change rebuilds the image and recreates the sandbox, so anything in the sandbox that is not in a volume is lost (for example `~/.gitconfig` or a `pip install --user`).

1. `la-boiste status`. Note the current state.
2. `la-boiste volume ls`. Check that `quickstart_work` and `quickstart_claude` exist.
3. Replace `examples/quickstart/Boistefile.cue` in your project with the file above, or merge it. Then `la-boiste check`.
4. `la-boiste plan`. In your own project, the plan shows only your changes. (On this Host, the plan also showed removals of `GH_TOKEN` and `github.com:22`. They come from a last-start state of another environment named `quickstart`, not from your file.)
5. Optional: copy the data that you cannot get back out of `work` and `claude` (`tar` as in section 4). The docs have no snapshot command.
6. `la-boiste start`. It rebuilds the image and asks `Validate N change(s) and N build(s)? [y/N]`. Answer `y` in a terminal.
7. `la-boiste status`. It should show no stale item and no `no answer`. If `no answer` stays, see section 1.
8. Copy the dataset in (section 4), then run the JupyterLab command (section 3).

Do not use `la-boiste remove` (it removes the state) or `la-boiste volume rm` (it removes the data). Do not change the kind or size of `work` or `claude`: `start` refuses that change.

## Open points

- Keychain source: I need your Boistefile (or `la-boiste plan`) to confirm it.
- Whether the Daemon is stuck or old: `la-boiste status --format json` and `la-boiste logs` will tell.
- Python from mise to build: `boiste-library.md` says it is not verified. The agent guide (preset 3) uses the same tools, so I followed it.
- The combined `-L ... -- sh -c` form and the 20 GB tar copy: not verified.

--- LOG ---

Files read (repository, read-only):
- examples/quickstart/Boistefile.cue
- docs/cli/troubleshooting.md (status: no answer, daemon not ready, volume changed, keychain-adjacent registry sections)
- docs/daemon/how-to-operate.md
- docs/daemon/reference.md (services, registry proxy, MCP, SSH agent filter, control socket, supervision loop)
- docs/cli/host-integration.md (files written, value sources)
- docs/cli/how-to-change-an-environment.md
- docs/cli/commands.md (ssh, -L, volume, status, tar copy, when a command runs; sections seen through grep)
- docs/sandbox/reference.md (volume kinds, volume lifetime, python tools, builder; sections seen through grep)
- docs/boiste-library.md (#OnPort, mise build hosts, image.from.mise)
- docs/agent-guide.md (python preset)
- docs/security-model.md, docs/sandbox/network-reference.md, docs/verification.md, docs/cli/design.md (grep only)
- internal/config/schema.cue (volumes, #Size, #SandboxImage; grep)
- internal/toolset/registry/service.go (readPassword, Start; excerpt)
- internal/config/commands.go, internal/config/spec.go (grep only)
- CLI help: `bin/lb --help`, `bin/lb ssh --help`, `bin/lb status --help`
- Commands run: `bin/lb check` and `bin/lb plan` in a private folder with the edited Boistefile. No `start`.

Places I hesitated, guessed or corrected:
- The first grep failed under zsh (glob with `--include`), so I reran it under bash. Correction of my own command.
- "no answer" for all services: I read it as a Daemon-level problem from the 2-second control socket rule. The docs do not say which cause applies here.
- Keychain source: I guessed the registry password `command` source. No keychain code exists in the repository; this is unverified.
- Keychain prompt twice per start (CLI and Daemon each run a command once): from the docs, not tested.
- JupyterLab: the docs have no recipe. I chose a uv venv in the `work` volume, installed at run time, with the PyPI rules. Unverified end to end.
- Combined `ssh -L ... -- sh -c '...'`: the docs show the two forms separately. I guessed it works and marked it unverified.
- Python from mise in the build: `boiste-library.md` says not verified; I followed the agent guide preset anyway.
- Dataset size 24G (not 20G): my choice for ext4 headroom, not from the docs.
- `disk` rather than `dir` for the dataset: from the volume-kind table and the capacity requirement.
- The `plan` on this Host showed removals of `GH_TOKEN` and `github.com:22`. I did not attribute them to your file; they come from another environment's last-start state.
- 20 GB tar copy: the docs verify tar only for code; I marked it unverified.
- I did not run `start`, `rebuild` or any VM command, as instructed.

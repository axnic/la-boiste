# La boiste: fix the "no answer" services, the keychain prompt, JupyterLab and a 24G dataset

I could not run a VM here, and I did not run `status` or `start`, so nothing below is tested on your Mac. The diagnosis comes from the docs and the code. The proposed Boistefile passes `la-boiste check`; it is in `assist/nadia/Boistefile.cue`. Your repository is unchanged.

## 1. Why `registry`, `ssh-agent` and `mcp` show "no answer"

- `no answer` means the Daemon did not reply to `status` within 2 seconds. The docs give two causes: the Daemon is stuck, or it is a Daemon of an older version. The docs' fix is `la-boiste stop`, then `la-boiste start`.
- Your file does not need these services. Per the daemon reference, the registry proxy exists only when the image has a container engine or registries are declared. The SSH agent filter exists only with `git.sign`. The MCP aggregator exists only with MCP servers. `examples/quickstart/Boistefile.cue` declares none of them. So three "no answer" lines suggest the running Daemon is not the one this file describes: an older build, or a different Boistefile. Check that `status` runs against the same file and the same binary that started the Daemon.

Steps (no data is lost: `stop` and `start` keep the volumes and the root-disk files; only running processes end):

1. `la-boiste logs`. Look for errors and the version line.
2. `la-boiste stop`, then `la-boiste start`.
3. If `stop` says the Daemon does not stop: get its pid from `la-boiste status`, run `kill <pid>`, then `la-boiste stop` again. The docs mark this step untested.
4. `la-boiste status`. If `registry`, `ssh-agent` or `mcp` still show `no answer`, report it with the output of `la-boiste --version`, `la-boiste status --format json` and `la-boiste logs -n 200`.

## 2. The keychain prompt at each start

- The docs say to click **Always Allow**, not **Allow**. **Allow** gives one access only, so macOS asks at each `start`. Do it once per version of la boiste. The docs also say a new build has a new signature, so one prompt per build is expected (both not verified).
- Caveat: the docs tie this prompt to the `dev.microsandbox.managed-secret` item, which holds a sandbox's `secrets`. Your file declares no `secrets`. If the prompt returns after **Always Allow**, read the item name in the prompt and report it.

## 3. Change the Boistefile

The proposal in `assist/nadia/Boistefile.cue` adds:

- a volume `dataset: {kind: "disk", size: "24G"}`, mounted at `/home/agent/data`;
- `python`, `uv` and `pipx:jupyterlab` in `image.from.mise.tools`, with PyPI added to the build allow list (`pypi.org:443`, `files.pythonhosted.org:443`).

My choices, to redirect if you want:

- **24G, not 20G.** 20 GB of files need a little more than 20 GB of ext4 (metadata and reserved blocks). A `disk` volume's size is fixed; changing it later means removing the volume and its data. Pick the size now.
- **Version pins** (`python 3.13.1`, `uv 0.5.11`, `jupyterlab 4.3.4`) come from the docs' example, not verified. Check they exist, or pick newer ones.
- **No runtime network for JupyterLab.** The change touches only the build allow list, not `allowOutbound`.

Apply it:

1. Keep a copy: `cp Boistefile.cue Boistefile.cue.bak`. Put the new content in place, keeping `name: "quickstart"`.
2. `la-boiste check`, then `la-boiste plan`. Expect a new volume `quickstart_dataset`, a new mount, and an image rebuild, which means `start` recreates the sandbox.
3. **Save what is at risk.** `start` and `rebuild` keep your `work` and `claude` volumes. The root disk is not kept: anything you installed or wrote outside those volumes is lost. Copy it out first. Look with `la-boiste ssh quickstart -- ls -la ~`, then copy with `ssh -F <state directory>/ssh_config quickstart 'tar -c -C /home/agent <dir>' | tar -x -C <empty folder>`. Optionally copy `work` out too. Do not run `la-boiste volume rm`, `volume prune` or `remove` on these volumes; they delete data.
4. `la-boiste start`, then answer `y` to the validation. The `Volume` line should show `quickstart_dataset` created. The sandbox gets a new SSH host key; the CLI handles it through the state directory's `ssh_config`.
5. Copy the dataset in. The source stays on the Mac, which needs room for up to 24 GB:

   ```sh
   tar -c -C <dataset folder on the Mac> . | ssh -F <state directory>/ssh_config quickstart 'tar -x -C /home/agent/data'
   ```

   Verify with `la-boiste ssh quickstart -- du -sh /home/agent/data` against the source. Copy speed is not measured.

## 4. JupyterLab in the Mac browser

The file has no `ports` field, so forward the port with `ssh -L`, as the docs do for a web server:

```sh
la-boiste ssh quickstart -L 8888:localhost:8888
```

In that session:

```sh
cd ~/work
jupyter lab --ip=127.0.0.1 --port=8888 --no-browser
```

Open the URL with the token printed in the terminal, `http://localhost:8888/lab?token=...`, in the Mac browser. Keep the session open; the forward closes with it. If port 8888 is taken on the Mac, use `-L 8889:localhost:8888` and open 8889. If `jupyter` is not found, use `python -m jupyterlab --ip=127.0.0.1 --port=8888 --no-browser`. JupyterLab was not run here, and the 8888 forward is not tested.

## Summary

1. Fix the services with the current file first: `logs`, `stop`, `start`, `status`. Click **Always Allow** on the keychain prompt.
2. Then edit the file as in step 3, then `check`, `plan`, save what is on the root disk, `start`.
3. Copy the dataset in, then run JupyterLab with `-L 8888`.

Do not run `volume rm`, `volume prune` or `remove`: they delete data.

--- LOG ---

Files read:
- `bin/lb` (wrapper; sets `XDG_RUNTIME_DIR` to the `state` folder)
- `repo/examples/quickstart/Boistefile.cue`
- `repo/AGENTS.md`
- `repo/docs/cli/troubleshooting.md` (keychain, `no answer`, `stop`, `volume`)
- `repo/docs/cli/commands.md` (`start`, `status`, `ssh`, `build`, `rebuild`, `remove`)
- `repo/docs/cli/how-to-change-an-environment.md`
- `repo/docs/sandbox/reference.md` (volume kinds, lifetime, what survives, image `tools`)
- `repo/docs/daemon/reference.md` (control socket, services, stop sequence)
- `repo/docs/getting-started.md` (step 9 port forward, keychain)
- `repo/docs/cli/host-integration.md` (grep for `ssh_config`)
- `repo/docs/agent-guide.md`, `repo/docs/boiste-library.md` (grep for ports, volumes, `tools`)
- `repo/internal/config/schema.cue` (grep for volumes, mounts, `#Mise`)
- `repo/internal/config/boiste/mise.cue`, `repo/internal/config/boiste/claude.cue`
- `repo/internal/runtime/daemon/daemon.go` (lines 100-130)
- `repo/internal/plan/diagram.go` (grep for registry conditions)
- Commands: `bin/lb --version`, `bin/lb --help`, `bin/lb check --help`, and `bin/lb check` in `assist/nadia` (read-only; no writes seen).

Hesitations, guesses and corrections:
- The binary is `bin/lb`, not `la-boiste` as the docs and your message say. It reports itself as `la-boiste`, version `dev`. I used `la-boiste` in the commands.
- I did not run `status` or `start`: the wrapper points `XDG_RUNTIME_DIR` at `state`, outside my writable folder, and I cannot start a VM.
- The "no answer" cause is a guess from the docs. Per the docs your file should produce no registry, ssh-agent or mcp service, so the running Daemon may be stale or belong to another file. Not confirmed.
- The docs' keychain explanation (the `secrets` item) may not apply: your file declares no secrets. Unverified.
- The 24G size is my choice over the 20 GB you asked for; I reasoned about ext4 overhead and did not measure it.
- The version pins for python, uv and jupyterlab come from the docs' example, marked "not verified". I did not check they exist.
- The `-L` forward is verified in the docs with a Python web server, not JupyterLab. The mise path for `jupyter` is not checked.
- The docs' step to kill a stuck Daemon is untested, per the code.
- Copy speed of 20 GB over SSH is unknown.
- The `/home/agent/data` mount path is my choice; the docs' ownership rule (under `/home/agent` belongs to `agent`) supports it.

# Answer for Nadia: status "no answer", keychain prompt, JupyterLab and a 20 GB dataset

## 1. `status` shows registry, ssh-agent and mcp with "no answer"

All three services show `no answer` at once. That means the whole Daemon did not answer the status request within 2 seconds. It is one problem, not three. The docs say `no answer` is a stuck Daemon or a Daemon of an older version with no control socket (troubleshooting, "Service <name> no answer"; daemon reference, control socket).

Do this, in order:

1. Look for a macOS password dialog that is hidden behind other windows. The Daemon reads the keychain at start. If it waits on the dialog, it cannot answer. This is a hypothesis, not verified. It fits the keychain prompt (section 2).
2. Run `la-boiste logs` and read the last lines.
3. Run `la-boiste stop`, then `la-boiste start`. `stop` removes no volume.

If `status` shows `unreadable answer` instead, the Daemon is of another version of la boiste. The action is the same: `stop`, then `start`. The two messages are different: `unreadable answer` is a version mismatch, `no answer` is silence.

## 2. macOS asks for the keychain password at each start

The troubleshooting entry gives the action: click **Always Allow**, not **Allow**. The cause in the docs is "not verified": each new binary has a new code signature, so macOS asks again. Always Allow holds until the next version of la boiste.

Your case is different from the docs: you get the prompt at each start, not at each version. If you already clicked Always Allow and it still asks at the same version, the signature changes between starts. Check it:

```text
codesign -dv --verbose=4 "$(which la-boiste)" 2>&1 | grep -E 'Identifier|CDHash'
```

Run it before and after a `start`. If the CDHash changes with no update, the binary is re-signed or rebuilt, and macOS does not match the access. This is not verified here.

Do not click **Deny**. The Daemon retries the read, and each try asks again. The retry delay grows up to 1 minute (daemon reference, supervision loop).

I have no better approach that is verified. The real fix is product work: sign the release binary with a stable identity, so the access survives an update. I did not change the docs for this.

## 3. JupyterLab on port 8888, opened in the browser of the Mac

The Boistefile cannot publish a port of the sandbox. The schema of the sandbox has no ports field. Only an HTTP MCP server publishes a port, on `127.0.0.1` of the Host, and the Daemon chooses the port. So the Boistefile does not change for port 8888.

Use the local port forward, as step 9 of the getting-started tutorial does. Open a second terminal on the Mac:

```text
la-boiste ssh quickstart -L 8888:localhost:8888
```

Keep that terminal open. In the sandbox, install and start JupyterLab in a shell (`la-boiste ssh quickstart`):

```text
pip install jupyterlab
jupyter lab --ip=127.0.0.1 --port=8888 --no-browser
```

Open the URL that Jupyter prints, with the token, in the browser of the Mac. Use `http://localhost:8888/lab?token=...`.

Not verified: JupyterLab itself. The docs verified the forward with `python -m http.server` only. The `pip` install lives in the root file system, so it is lost at a rebuild. Run `pip install` again after a rebuild.

## 4. The 20 GB dataset volume

I changed a copy of the quickstart file: `assist/nadia/quickstart/Boistefile.cue`. The repository is not changed.

- A new volume `dataset` of kind `disk`, size `24G`, mounted at `/home/agent/data`. A `dir` volume has no size, so a `disk` is the only kind with a fixed capacity. The size is my choice: 24 GB instead of 20 GB, so that the ext4 overhead and your outputs fit. If you want exactly 20G, use `"20G"`. A disk volume can be mounted by one sandbox only.
- The image has Python for `pip`: `image: from: mise: tools: python: "3.12"`. The version is not pinned: `3.12` is a prefix, and the build takes the newest 3.12.
- `pypi.org:443` and `files.pythonhosted.org:443` are in the sandbox allow list, for `pip`. The build list is unchanged, so the build is not known to reach the Python download hosts. It is not built here.

`check` passes on the copy: 8 passed, 1 skipped. `plan` shows the new volume, the mount and the new image hash. I did not run `start`: there is no environment on this machine.

## 5. Apply the change without losing data

Only the declared volumes keep their files when the sandbox is recreated. Your `work` and `claude` volumes are declared, so they keep their data. The new `tools` line changes the image, so `start` rebuilds the image and creates a new sandbox. Files outside the volumes are lost in that step.

1. Check that your work is pushed. The `work` volume is in the sandbox. Use `la-boiste ssh quickstart -- git -C /home/agent/work status` to see any uncommitted change.
2. Copy the edited file over your Boistefile after you review it. Run `la-boiste check`, then `la-boiste plan`. On your Host, `work` and `claude` should show no change. The plan I ran on a new state shows them as created, because this machine has no state.
3. Run `la-boiste stop`, then `la-boiste start`. Answer `y` at the validation. With no terminal, run the `--allow-<id>` line that `start` prints.
4. Run `la-boiste status`. No line should say `no answer`, and `Volume quickstart_dataset` should be listed with no `changed`.

Do not run `la-boiste remove`, `la-boiste volume rm` or `la-boiste volume prune`. `remove` keeps the volumes in principle, but I did not verify it on your Host, and `volume rm` and `prune` delete data. `rebuild` alone is not needed: `start` does the rebuild.

Open: the docs I read do not say how to copy 20 GB into the new `dataset` volume. The copy-in is the Git flow for code only. Check it with a small file first.

## Documentation gaps found on the way

- The keychain entry says "at each version". It does not cover a prompt at each start with a new Always Allow. It should say what to check.
- The `no answer` entry does not mention a hidden keychain dialog as a cause.
- No page explains how to run a web app with a second port, or JupyterLab, besides the getting-started step 9.
- No page explains how to copy a large dataset into a `disk` volume.

--- LOG ---

Files read (in the repo, $TMPDIR/lb-documentation-review/202612231728/round-2/repo):
- examples/quickstart/Boistefile.cue
- docs/cli/troubleshooting.md (keychain, "no answer", "unreadable answer", MCP down entries)
- docs/cli/commands.md (status, start, rebuild, remove, volume, ssh -L)
- docs/cli/how-to-change-an-environment.md
- docs/sandbox/reference.md (volume lifetime, image pins, Python tools, builder)
- docs/sandbox/how-to-allow-a-domain.md
- docs/sandbox/how-to-connect-an-ade.md (port forward, line 46)
- docs/daemon/reference.md (control socket, supervision loop)
- docs/getting-started.md (step 9, port forward)
- docs/verification.md (rows on ssh -L and -R)
- internal/config/schema.cue (volumes, #Volume, #Sandbox, #Build, #Mise, tools)
- internal/config/boiste/boiste.cue, internal/config/boiste/claude.cue (#use, #OnPort)
- internal/runtime/daemon/daemon.go (lines 104-118, Keychain retry)
- internal/runtime/msb/config.go and internal/toolset/mcp/vm.go (published ports: MCP only)
- CLI run in /tmp: `lb -v`, `lb status`, `lb status quickstart`, `lb check` and `lb plan` on the copy. `lb start` was not run.

Hesitations, guesses and corrections:
- Output path: the task said to write only in assist/nadia/, and also named a path under .local/share/la-boiste/.claude. I wrote the report in both places.
- Port 8888: no sandbox ports field exists. I used `ssh -L` and did not add a Boistefile field.
- I first thought `no answer` meant a version mismatch. The docs say a version mismatch is `unreadable answer`. Corrected.
- The keychain cause: the docs say "not verified". I added the Daemon-blocked-on-dialog idea and the CDHash check as hypotheses, not facts.
- The keychain symptom ("each start") does not match the docs' explanation ("each version"). I flagged it and did not resolve it.
- Dataset size: I chose 24G rather than 20G (ext4 overhead). Stated as my choice.
- Python version: "3.12" is a prefix, not a pin. I did not invent an exact patch version.
- pip install of JupyterLab: I guessed it is lost at a rebuild. The docs say the root file system is new at a rebuild, so this follows from that, not from a test.
- The build allow list may not reach the Python download hosts. Not verified; check passes but no build ran.
- The copy-in of the 20 GB dataset: the docs I read do not cover it. Left open.
- `remove` keeping volumes: the docs say so, I did not verify it here.

# la boiste: keychain prompt, "no answer" services, JupyterLab and a 20 GB dataset

## Summary

- **Keychain prompt at each start:** you probably clicked **Allow**. Click **Always Allow** once (the prompt names `la-boiste` and `dev.microsandbox.managed-secret`). This is in the troubleshooting guide. No config change.
- **`registry`, `ssh-agent`, `mcp` show "no answer":** the Daemon did not answer its control socket within 2 s. It is stuck, or it is an older build. I could not reproduce this: no environment is running on this machine. Fix: read `la-boiste logs`, stop, start. Details below.
- **Those three services do not come from `examples/quickstart/Boistefile.cue`.** That file declares no registry, no signing key and no MCP server, so `status` would not list them for it. Your real Boistefile is somewhere else. Send me its path or its content if the problem persists.
- **Boistefile change:** a `disk` volume `dataset` of **24G** (not 20G), mounted at `/home/agent/data`, and JupyterLab in the image. Written to `assist/nadia/quickstart/Boistefile.cue`. I did not edit the repository, as the instructions for this task require. Copy the file over your Boistefile after reading it.
- **JupyterLab in the browser:** the Boistefile cannot publish a port. You open it with an SSH forward at `start` time (command below).
- **Apply without losing data:** the two volumes `work` and `claude` keep their data. Only the root file system of the sandbox is recreated (new image, because `tools` changes). Anything you installed outside a volume is lost. Steps below.

## 1. Keychain prompt at each start

Cause: the prompt is for the login keychain item `dev.microsandbox.managed-secret`. A plain **Allow** grants access once, so macOS asks again at each start. **Always Allow** keeps the access.

Action: at the next prompt, click **Always Allow** (not Allow), for `la-boiste` and the item. The guide says once per version of la boiste: a new binary may prompt once more. The guide notes this second cause is not verified.

## 2. `registry`, `ssh-agent`, `mcp`: "no answer"

What `no answer` means (`docs/daemon/reference.md`, control socket; `docs/cli/troubleshooting.md`): `status` waits 2 s for the Daemon's answer. No answer means the Daemon runs but is stuck, or it is an older build without a control socket. Each service then shows `no answer`, because they all come from that one Daemon.

Possible cause (hypothesis, not verified): a keychain prompt that waits for a click blocks the Daemon. This would also explain why the prompt comes back. Fix item 1 first.

Steps, in your environment folder:

1. `la-boiste status`. Confirm that the Daemon line is `running` and that the services are `no answer`.
2. `la-boiste logs`. Look for the last error.
3. Stop your work: Ctrl-C in JupyterLab and in the agent. If SSH answers, flush the disk: `la-boiste ssh quickstart -- sync`. A kill can lose the last seconds of writes that were not synced (`docs/sandbox/reference.md`, effects of a kill).
4. `la-boiste stop`. It keeps the volumes. If it names processes that survive, that is expected: the MicroVM is stopped anyway.
5. Apply the configuration change below with `la-boiste start`.
6. `la-boiste status`: no `no answer` line should remain.

If `status` shows `unreadable answer`, the Daemon is of another version: step 4 and step 5 fix it.

Do not run `la-boiste remove`, `la-boiste volume rm` or `la-boiste volume prune` for this: they delete data.

## 3. The Boistefile change

File: `assist/nadia/quickstart/Boistefile.cue`. Changes against `examples/quickstart/Boistefile.cue`:

```cue
volumes: {
	work:    {kind: "dir"}
	claude:  {kind: "dir"}
	dataset: {kind: "disk", size: "24G"}
}

sandbox: {
	mounts: {
		"/home/agent/work": volumes.work
		"/home/agent/data": volumes.dataset
	}
	image: from: mise: tools: {
		python:           "3.13"
		"pipx:jupyterlab": "latest"
	}
	image: build: allowOutbound: list.Concat([
		boiste.mise.base,
		boiste.mise.tools,
		boiste.mise.npm,
		(boiste.#OnPort & {#port: 443, #hosts: ["pypi.org", "files.pythonhosted.org"]}).out,
	])
}
```

Why these choices:

- **`disk`, not `dir`.** A `dir` volume has no capacity limit and is a folder shared by virtiofs. A `disk` is an ext4 image with a fixed capacity, which suits a fixed dataset.
- **24G, not 20G.** A 20 GB ext4 file system holds less than 20 GB of data after its metadata. 24G leaves room. The Host only uses the space that is written (sparse file), but it must have that free space when full. The first build also needs about 12 GB free.
- **A disk cannot grow in place.** Changing its size later means: copy the data out, `la-boiste volume rm quickstart_dataset`, `start`, copy back. Choose the size now.
- **JupyterLab via `tools`.** `"pipx:jupyterlab"` is the example that the schema doc gives for the `tools` key (`docs/sandbox/reference.md`, Image). Not verified on a MicroVM.
- **PyPI hosts in the build list.** The doc says a PyPI tool needs `pypi.org:443` and `files.pythonhosted.org:443` in the build list (not verified).

`la-boiste check` on this file: `8 passed, 1 skipped`. `la-boiste plan` (no existing state, so it shows a fresh environment): 4 to add, 1 to build, the three volumes and the sandbox with `/home/agent/data` mounted.

Open choices for you (defaults used):

- `python: "3.13"` and `jupyterlab: "latest"` are **not pinned** (`docs/sandbox/reference.md`: only an exact version pins). Give me exact versions, or accept the newest matching ones.
- The dataset size: 24G is my choice, not 20G. Say so if you want 20G.

## 4. Start JupyterLab and open it on the Mac

The Boistefile does not publish ports. SSH does the forward, and it stays open as long as the session does (`docs/cli/commands.md`, ssh; verified form `-L <local>:127.0.0.1:<remote>`):

```sh
la-boiste ssh quickstart -L 8888:127.0.0.1:8888 -- zsh -lic 'jupyter lab --no-browser --ip=127.0.0.1 --port=8888'
```

- The terminal prints a URL with a token: `http://127.0.0.1:8888/lab?token=...`. Open it in the browser of the Mac. Use `127.0.0.1` in the URL, or `localhost`.
- Ctrl-C stops JupyterLab and closes the forward.
- Save notebooks in `~/work` (the `work` volume). Files outside a volume do not survive a rebuild.
- The dataset is in `~/data` in the sandbox.

Not verified: that JupyterLab starts with `zsh -lic` from the mise shims, and that the forward works with it. The test is the first run.

## 5. Load the dataset (20 GB)

Copy from the Mac, with the environment running (`docs/cli/commands.md`, files in and out; shape verified, speed not measured):

```sh
tar -c -C <folder of the dataset> . | ssh -F ~/.local/state/la-boiste/quickstart/ssh_config quickstart 'tar -x -C ~/data'
```

Replace `<folder of the dataset>` with the folder. Check the free space on the Mac first, and check that `df -h ~/data` in the sandbox shows about 24 GB.

## 6. Apply the change without losing data

1. Keychain prompt: click **Always Allow** (section 1).
2. Copy the file: `cp assist/nadia/quickstart/Boistefile.cue <your folder>/Boistefile.cue`. Make a backup of your current file first.
3. In your folder: `la-boiste check`. Fix any `✗`.
4. `la-boiste plan`. Expect: `+ volume dataset`, the sandbox recreated with `/home/agent/data`, and the image to build (`tools` changed).
5. `la-boiste status`, `la-boiste logs`: note the state now.
6. Stop your work and flush (section 2, steps 3 to 4): `la-boiste stop`.
7. `la-boiste start`. Answer `y` at the validation prompt. It creates the `dataset` volume, rebuilds the image, recreates the sandbox and starts it.
8. `la-boiste status`: no `no answer`, no `changed` volume.
9. Load the dataset (section 5) and start JupyterLab (section 4).

What survives: the `work` and `claude` volumes (`quickstart_work`, `quickstart_claude`), so the Claude Code sign-in and your clones. What is lost: everything in the sandbox outside those volumes, for example packages you installed by hand, shell history outside `~/work`, and the old root file system. Copy anything you need first.

Do not run: `la-boiste remove`, `la-boiste volume rm`, `la-boiste volume prune`, `la-boiste image prune`. Do not change the `name` (`quickstart`): a new name is a new environment.

If `start` refuses with "a volume cannot change its kind or its size", stop and read the error: it means a volume with this name already exists with other values. Nothing is changed by the refusal.

## 7. What I checked and what I did not

- I did not run `start`, `stop`, `rebuild` or any command that changes a sandbox or a volume. No VM is started (as the task requires).
- `la-boiste status` on the quickstart file: `stopped`, `Daemon not running`. So I could not see the `no answer` state.
- `la-boiste check` and `la-boiste plan` on my new file: pass (section 3).
- The binary in `bin/` is a wrapper, `bin/lb`, around `lb.real`, and reports `la-boiste version dev`. The docs use the name `la-boiste`. I used `lb` on this machine; use `la-boiste` on yours.

--- LOG ---

Files read (paths relative to `round-3/repo` unless absolute):

- `AGENTS.md`
- `docs/agent-guide.md` (full)
- `docs/cli/troubleshooting.md` (full)
- `docs/cli/how-to-change-an-environment.md` (full)
- `docs/cli/commands.md` (sections start, stop, status, list, ssh, files in and out, build, rebuild; the rest by grep)
- `docs/sandbox/reference.md` (image, storage, volume kinds and lifetime, budget, measures, reserved paths, engine storage; the rest by grep)
- `docs/daemon/reference.md` (services, control socket, process, locks; by grep)
- `docs/sandbox/how-to-recover-after-a-crash.md` (headings and the Host-restart section)
- `docs/sandbox/how-to-connect-an-ade.md` (port forwarding section)
- `docs/boiste-library.md` (mise hosts table, `#OnPort`; by grep)
- `docs/configuration.md` (first 60 lines)
- `docs/getting-started.md` (step 9, by grep)
- `docs/verification.md`, `docs/sandbox/network.md`, `docs/sandbox/secrets.md`, `docs/security-model.md`, `README.md`, `docs/technical-choices.md` (grep only, for ports, `-L`, Jupyter, browser)
- `examples/quickstart/Boistefile.cue` (full)
- `internal/config/schema.cue` (grep: size format, volume kinds)
- `bin/lb` (wrapper script)
- Command output read: `bin/lb --help`, `bin/lb --version`, `bin/lb check` and `bin/lb status` on the quickstart file, `bin/lb check` and `bin/lb plan` on the new file

Hesitations, guesses and corrections:

1. Keychain cause: I took "Allow vs Always Allow" from the troubleshooting guide, not from a test. The second cause (new binary) is marked "not verified" in the guide, and I say so.
2. "no answer" cause: the link to the keychain prompt blocking the Daemon is my hypothesis. Not verified, not reproduced.
3. Services in your status: I first assumed your file was the quickstart. The quickstart declares no registry, signing key or MCP server, and the docs say those services exist only when declared. I corrected this and asked for your real file.
4. Size: I wrote 24G, not the 20G you asked for. ext4 overhead on a 20G image would leave less than 20 GB usable. This is a deliberate change, flagged for you to accept or revert.
5. Volume kind: I chose `disk` over `dir`, from the kind table (fixed capacity, ext4) and not from a test with 20 GB data.
6. Pins: `"3.13"` and `"latest"` do not pin (docs), and I kept them. Open choice flagged for you.
7. JupyterLab install through `tools` and `pipx:`: the example comes from the docs (`docs/sandbox/reference.md`, Image), marked as not verified on a MicroVM. PyPI build hosts: docs say "not verified", I added them anyway.
8. Port forward form `127.0.0.1:8888` on both sides: copied from the verified example (`-L 18080:127.0.0.1:8000`), not from a Jupyter test.
9. Repository: you asked me to add the change to `examples/quickstart/Boistefile.cue`, but the task rules say to change nothing in the repository. I wrote the file in `assist/nadia/quickstart/` and gave you the copy step.
10. Binary name: the request says `la-boiste`; the folder has `bin/lb` (a wrapper) and reports version `dev`. I used `lb` for read-only checks and wrote the commands with `la-boiste`.
11. Data-loss advice: `tar` over SSH for the dataset is from the docs' example (shape verified). Its speed for 20 GB is not measured.
12. Apply order: I put `stop` before `start` for the stuck-Daemon case, though `start` can stop a running environment itself. I kept `stop` because a stuck Daemon may not do this cleanly. The docs say `start` handles it; this is a judgment call.

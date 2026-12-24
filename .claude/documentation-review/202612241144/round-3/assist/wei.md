# la boiste: status "no answer", keychain prompt, Go + golangci-lint, 10 GB cache, port 8080

Nothing was started, stopped, rebuilt or changed. The repository is untouched. The draft is `assist/wei/Boistefile.cue`. I could not check the real Host, so the diagnosis below is from the code and docs, not from your machine.

## 1. `status` shows registry, ssh-agent and mcp as "no answer"

What the code does (`internal/environment/status.go`, `health`): when the CLI gets no reply from the Daemon's control socket (dial error, timeout, or cut connection), it marks every service the Daemon should run as "no answer". Those services are listed in `serviceNames` (`internal/environment/daemon.go`): `registry` (if the file has registries or a container engine), `ssh-agent` (if the SSH agent is set) and `mcp` (if the file has MCP servers). The three names you see match that list exactly.

So the problem is almost certainly the Daemon itself, not three services failing one by one. The docs (`docs/cli/troubleshooting.md`, "status shows … no answer") give two causes: the Daemon is stuck, or it is a Daemon of an older la boiste with no control socket. A third cause, not in the docs, is a keychain dialog that waits for you while the Daemon runs. This is a hypothesis. I could not reproduce it.

Steps, in order:

1. `la-boiste --version` and `la-boiste status --format json` (note the `pid`). Then `la-boiste logs -n 200`.
2. Look for a macOS keychain window hidden behind other windows. If one is there, click **Always Allow** (see section 2).
3. Run `la-boiste stop`, then `la-boiste start`. `stop` ends the processes of the sandbox; it does not remove volumes. If `stop` does not finish, the docs say: `kill <pid>` (plain TERM first), then `la-boiste stop` again.
4. If "no answer" stays, attach `la-boiste logs -n 200` and the JSON status to a bug report.

## 2. macOS asks for the keychain password at each `start`

- The docs (`docs/cli/troubleshooting.md`, `docs/sandbox/secrets.md`) say **Allow** asks again at each `start`. **Always Allow** stops the prompt, once for each la boiste version. That is the documented fix.
- There is a conflict with your file. `la-boiste check` on the quickstart says `Secrets none`, and the docs say a file with no `secrets` writes no keychain item. So for the quickstart file, the prompt should not come from msb. Read the prompt text: if it names `dev.microsandbox.managed-secret`, your real Boistefile declares `secrets` or registry tokens. If it names only `la-boiste`, it is the code-signature case the docs describe (cause not known).
- Your status lists `mcp` and `registry`. By the code, the quickstart as published has no MCP server, no registry and no container engine, so it would not list them. This is an inference from the code. It suggests your real Boistefile is not the quickstart file. Merge the changes below into your own file; do not replace it with the quickstart.

## 3. Go, golangci-lint, 10 GB Go cache, port 8080

Draft: `assist/wei/Boistefile.cue`. The changes against `examples/quickstart/Boistefile.cue`:

- `lang.go` helper with `#version: "1.27.5"`. Your request gave no version. I took it from the `go` line of `go.mod` in this repository. Change it if your project needs another.
- `#mise: tools: "golangci-lint": "2.16.0"`. Same reason: the version from `.mise.toml`. The key format is in `docs/sandbox/reference.md` (`tools` row). The name is checked only at build time.
- A volume `gomod: {kind: "disk", size: "10G"}`, mounted at `/home/agent/go`. I used a `disk` because a `dir` has no size limit. I mounted the whole GOPATH, not `/home/agent/go/pkg/mod`, because the docs say the owner of folders created by a mount is not known (`docs/sandbox/reference.md`, Ownership). A `disk` under `/home/agent` is owned by `agent`, so the module cache (`pkg/mod`) sits inside it and is writable.
- Port 8080 is **not a Boistefile setting**. There is no field for it. The docs give a CLI command: `la-boiste ssh quickstart -L 8080:localhost:8080`. Then open `http://localhost:8080` on the Mac. The forward lasts while that SSH session is open. The server in the sandbox must listen on `127.0.0.1:8080`. If port 8080 is already used on the Mac, change the left number, for example `18080:localhost:8080`.

Checks I ran (binary `bin/lb`, which is the `la-boiste` binary):

- `check` on the draft: 8 passed, 1 skipped (`Host keys` has no `auto` key). Same as the original.
- `plan` on the draft: it shows creation of all volumes and the sandbox, because this machine has no state for this file. It is not a diff against your Host.
- Not verified: the download of golangci-lint and the Go build. I cannot start a VM here. The hosts are in the image (GitHub release, `dl.google.com`, module proxy), by reading the code.

## 4. Snapshot before the change

La boiste has no snapshot command (`docs/cli/commands.md`, "Deferred"). Copy the data out of the volumes that you cannot get back, with the environment running:

```sh
STATE="$HOME/.local/state/la-boiste/quickstart"        # state folder on macOS (docs)
DEST="$HOME/la-boiste-backup/quickstart-$(date +%Y%m%d-%H%M)"
mkdir -p "$DEST/work" "$DEST/claude" && chmod 700 "$DEST"
ssh -F "$STATE/ssh_config" quickstart 'tar -c -C /home/agent/work .'   | tar -x -C "$DEST/work"
ssh -F "$STATE/ssh_config" quickstart 'tar -c -C /home/agent/.claude .' | tar -x -C "$DEST/claude"
du -sh "$DEST"/*
cp Boistefile.cue Boistefile.cue.bak                   # in the folder of the file
la-boiste volume ls                                    # keep this output
```

- The `claude` copy holds your Claude Code sign-in. Keep `$DEST` private.
- If `ssh` fails because of the status problem in section 1, fix that first. The copy needs the Daemon.
- The copy needs free space on the Host equal to the data size.
- Not known: that a copy of the folder `~/.microsandbox/volumes/...` is a supported backup. Do not use it.

## 5. Apply the change with no data loss

1. Merge the draft into your Boistefile (section 2). Keep `name: "quickstart"` and the names `work` and `claude`. Renaming a volume creates a new one, and the old one becomes `undeclared`.
2. `la-boiste check`, then `la-boiste plan`. Expected:
   - `+ volume gomod` (10G disk), plus its mount `/home/agent/go`;
   - the image to build (new hash) and a new sandbox;
   - `work` and `claude`: no change.
   If the plan shows `work` or `claude` changed, removed or re-sized, stop. Do not run `start`.
3. `la-boiste start`. It asks for each validation: read each block, answer `y` only for the changes you expect. Nothing is removed.
4. Check: `la-boiste status` (no stale item), then `la-boiste ssh quickstart -- sh -c 'go version; golangci-lint version; df -h /home/agent/go'`.

What is lost, and what is not:

- `work` and `claude` keep their files: same name, kind and no size change (`docs/cli/how-to-change-an-environment.md`).
- The sandbox is recreated and the image rebuilt. Any file in the sandbox outside the declared volumes is lost: global `npm`/`pip` installs, edits to `~/.bashrc`, files in `/home/agent` outside `work` and `claude`. Copy them into `work` first.
- Anything already in `/home/agent/go` in the old sandbox is hidden by the new mount, not deleted.

## 6. Go back

1. `cp Boistefile.cue.bak Boistefile.cue`, then `la-boiste check`, `la-boiste plan`, `la-boiste start`. The image is built again; this needs the network.
2. `quickstart_gomod` stays on the Host as `undeclared`. It is only a cache: remove it by name with `la-boiste volume rm quickstart_gomod`. Do not use `la-boiste volume prune` to clean up: it removes the volumes of every environment that is not in use.
3. Only if data was lost: `tar -c -C "$DEST/work" . | ssh -F "$STATE/ssh_config" quickstart 'tar -x -C /home/agent/work'`. The docs say no run of this restore was recorded.

The 10 GB size cannot be changed later without removing the volume: a size change is refused (`docs/cli/troubleshooting.md`). That removes the cache, which can be downloaded again.

## Decisions for you

- Go version (1.27.5) and golangci-lint version (2.16.0): from this repository. Give me the versions you want.
- Whether your real Boistefile is the quickstart: if not, I merge the draft into it.
- The keychain prompt: tell me the exact text, or whether it names `dev.microsandbox.managed-secret`.

--- LOG ---

Files read:
- repo/examples/quickstart/Boistefile.cue
- repo/AGENTS.md (first lines)
- repo/docs/agent-guide.md
- repo/docs/cli/how-to-change-an-environment.md
- repo/docs/cli/troubleshooting.md (first checks, keychain, ssh-add, volume kind, status sections; grep for "no answer", keychain, status)
- repo/docs/cli/commands.md (sections start, validation, stop, status, ssh, build, deferred, files in and out; grep for volume and forward)
- repo/docs/sandbox/reference.md (tools row, mount ownership, volume lifetime)
- repo/docs/sandbox/secrets.md (keychain item section)
- repo/docs/daemon/reference.md (2-second timeout row, grep)
- repo/docs/getting-started.md (lines 218-228), repo/docs/verification.md (lines 132, 161-163), repo/docs/code-layout.md (line 110)
- repo/.mise.toml (golangci-lint and go pins), repo/go.mod (go line)
- repo/internal/config/schema.cue (grep: volume kinds, size format, mount checks)
- repo/internal/config/boiste/mise/lang/go.cue, use.cue, registries.cue (heads)
- repo/internal/config/boiste/mise/hosts/hosts.cue (go and scm hosts), repo/internal/config/boiste/mise/catalog.cue (base build hosts), repo/internal/config/boiste/mise/agentic/claude.cue (mounts)
- repo/internal/runtime/daemon/control.go (Ask, askTimeout), repo/internal/runtime/daemon/daemon.go (retry comment)
- repo/internal/environment/status.go (health), repo/internal/environment/daemon.go (serviceNames, needsRegistry), repo/internal/render/environment.go (serviceStep), repo/internal/toolset/mcp/service.go (Needed)
- bin/lb (commands run: --version, --help, ssh --help, volume --help, status --help; check on the original and the draft; plan on the draft; status; volume ls; list). None of them starts, stops or changes anything.

Hesitations, guesses and corrections:
- The binary is `bin/lb` but its help says `la-boiste`: I ran `bin/lb` and wrote the commands as `la-boiste`.
- The request put port 8080 "in the Boistefile": corrected. There is no field; it is the CLI command `la-boiste ssh -L`.
- The Go version (1.27.5) was my guess from go.mod; the user gave none.
- The golangci-lint version (2.16.0) was my choice from .mise.toml; the user gave none.
- The Go cache mount: I chose `/home/agent/go` over `/home/agent/go/pkg/mod`, because the docs say the owner of parent folders made by a mount is not known.
- The keychain prompt conflicts with the docs: the quickstart has no secrets, yet the docs say no keychain item is written without secrets. Not resolved; flagged.
- "no answer": the docs say a 2-second timeout; the code marks every service "no answer" for any failed reach of the control socket, including a dial error. I corrected my reading to the code.
- My first `status` run had no `-c` and picked up my draft `Boistefile.cue`, so it reported "config changed". It changed nothing, but I should have passed `-c`.
- The `plan` on the draft shows creation of everything (no state for this file here), so it is not a diff against the user's Host. Stated in the answer.
- The inference that the user's real Boistefile is not the quickstart (MCP, registry) is from the code, not verified on the Host. Stated as an inference.
- The output path: the request named `tmp.gi4XtY0UFS/assist/wei.md`, while the working rules say to write only in `round-3/assist/wei/`. I wrote the answer to the requested path and a copy in `assist/wei/`.
- I did not verify the golangci-lint download or the Go build: no VM can be started here. Stated.
- The docs' copy of the `~/.microsandbox/volumes` folder is marked "not known" as a backup: I did not recommend it.

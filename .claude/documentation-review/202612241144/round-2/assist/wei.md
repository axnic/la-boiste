# la boiste: sandbox problems, Go + golangci-lint, port 8080

Proposed file: `round-2/assist/wei/Boistefile.cue`. Nothing in `repo/` was changed, and nothing was started. `check` and `plan` pass on the proposed file. Your command is `la-boiste`; this Host has the binary as `lb`, and I used it.

## Short answers

- **No snapshot command exists** (docs: "La boiste has no snapshot command"). The way back is a copy of your Boistefile plus a copy of the volume folders on the Host, taken while the environment is stopped.
- **Port 8080 cannot go in the Boistefile.** The schema has no port field, and `check` rejects one (`ports: [8080]   # field not allowed`). The documented way is an SSH forward per session: `la-boiste ssh quickstart -L 8080:localhost:8080`. Details in section 5.
- **Go, golangci-lint and the 10 GB Go module cache** are in the proposed file (section 3).
- **"no answer" on registry, ssh-agent and mcp** is a Daemon that did not answer in 2 s. The docs' action is logs, then stop and start (section 1).
- **Keychain prompt:** the quickstart file has no secrets, so msb should write no keychain item for it. The docs do not explain your prompt (section 6).

## 1. Fix the "no answer" first, with the current file

The docs (`docs/cli/troubleshooting.md`, "status shows a failed setup, a failed service or an MCP server that is down") say `Service <name> no answer` means the Daemon runs but did not answer in 2 s: it is stuck, or it is an older Daemon. The services you see match `AGENTS.md`: the SSH agent, the MCP aggregator and the registry proxy.

```sh
cd <folder of Boistefile.cue>
la-boiste logs -n 200
la-boiste stop quickstart        # if it fails after 3 min: see "stop fails" in troubleshooting
la-boiste start quickstart       # same file: it restarts the Daemon, changes nothing
la-boiste status quickstart      # registry, ssh-agent and mcp should answer
```

If `stop` fails, the docs say to `kill <pid>` (from `status`), then `la-boiste stop` again. `kill -9` is the last resort: it can leave a stop step undone. Volumes are not touched by any of these commands.

I could not reproduce your state. On this Host, `status` shows `Daemon not running` and a stale sandbox for the quickstart, so the "no answer" lines are not visible here.

## 2. Snapshot before the change

Dir volumes live on the Host at `~/.microsandbox/volumes/<env>_<volume>/` (`docs/security-model.md`, `docs/sandbox/reference.md`). The quickstart has two: `quickstart_work` (your clones) and `quickstart_claude` (Claude Code sign-in and history). Copy while stopped, so the copy is consistent.

```sh
cd <folder of Boistefile.cue>
la-boiste volume ls                              # confirm the names and paths
la-boiste stop quickstart
SNAP=~/la-boiste-snapshots/$(date +%Y%m%d-%H%M%S)
mkdir -p "$SNAP"
cp -p Boistefile.cue "$SNAP"/
[ -f Boistefile.lock ] && cp -p Boistefile.lock "$SNAP"/
cp -Rp ~/.microsandbox/volumes/quickstart_work   "$SNAP"/
cp -Rp ~/.microsandbox/volumes/quickstart_claude "$SNAP"/
du -sh "$SNAP"                                   # check the sizes against the volume folders
```

Not tested: the Host path copy. The documented method is `tar` over SSH while the environment runs (`docs/cli/commands.md`, "Files and code in and out"). Use it if you prefer the documented route.

Restoring data: stop the environment, then copy back from the snapshot. Overwriting a live volume folder is destructive, so look at the target first. The documented restore is `tar -C <snapshot> . | ssh -F <state dir>/ssh_config quickstart 'tar -x -C ~/work'`.

## 3. Apply the change without data loss

The proposed file adds:

- `volumes.gomod: {kind: "disk", size: "10G"}`, mounted at `/home/agent/go/pkg/mod`. It is new, so no existing volume is changed. Only declared volumes keep their data.
- `(lang.go & {#version: "1.26"}).#use`, the Go product (`docs/boiste-library.md`).
- `#mise: tools: {"golangci-lint": "2.16.0"}`, the same pin as `.mise.toml`.

```sh
cd <folder of Boistefile.cue>
cp ~/path/to/round-2/assist/wei/Boistefile.cue ./Boistefile.cue
la-boiste check
la-boiste plan                # expect: 4 to add, 1 to build, sandbox recreated
la-boiste start               # answer y at the validation prompt
```

Expected from `plan`: `volume.gomod` created, the image rebuilt (the tools changed), the sandbox recreated. `quickstart_work` and `quickstart_claude` are kept. `start` refuses before it changes anything if a declared volume has a different kind or size, so a refusal is safe.

Files outside the volumes are lost when the image is rebuilt (`/home/agent/.npm`, shell history, anything under `/home/agent` that is not mounted). If you have such files, copy them first.

The first start is long: the image is built (`troubleshooting.md`, "The first start takes a long time").

Verify:

```sh
la-boiste status
la-boiste ssh quickstart -- 'go version && golangci-lint version && go env GOMODCACHE && df -h /home/agent/go/pkg/mod && ls ~/work'
la-boiste volume ls
```

## 4. Go back

```sh
cp "$SNAP"/Boistefile.cue ./Boistefile.cue
la-boiste check && la-boiste plan && la-boiste start
```

Then copy the data back if needed (section 2). The `gomod` volume stays on the Host after you go back. Remove it with `la-boiste volume rm quickstart_gomod` once you no longer need it (`docs/sandbox/reference.md`, "Volume lifetime"). Do not run `volume prune` before you have checked what it lists.

## 5. Port 8080 in the browser of the Mac

Not possible as a Boistefile field. The CLI does not publish ports (`docs/sandbox/network.md`, "Port forwarding": the ADE does it, or plain SSH). The proposed file was checked with `check`: the `ports` field is refused.

What works, verified by the docs:

```sh
la-boiste ssh quickstart -L 8080:localhost:8080
```

Keep that terminal open. Start a server on port 8080 in the sandbox, then open `http://localhost:8080` in the Mac browser. The forward stops when the session closes.

If you want it persistent, a shell alias on the Mac is the simplest option. That is not in the Boistefile. Tell me if you want an alias, or a feature request to the maintainers.

## 6. Keychain password at each start

- The quickstart has no `secrets`: `check` says `Secrets none`, and `plan --all` shows no secret. The docs say msb writes a keychain item only for secrets (`docs/cli/troubleshooting.md`, "macOS asks for the keychain password at each start").
- The docs' fix: click **Always Allow**, not **Allow**. **Allow** asks at each start.
- The docs also say a new binary, with a new code signature, can ask once per version. The docs mark that cause as "not known".
- If the prompt comes back after **Always Allow** with the same version, attach `la-boiste logs -n 200` and the output of `la-boiste check` to a bug report. Do not share the logs publicly without reading them first.

## Files

- `round-2/assist/wei/Boistefile.cue`: the proposed change. `check` passes; `plan --all` shows 4 to add, 1 to build.
- `round-2/assist/wei/Boistefile.port-attempt.cue`: a test file with `ports: [8080]`, kept as evidence. `check` refuses it.

## Not verified

- Build of `golangci-lint` 2.16.0 through the mise aqua backend. The build hosts include `github.com` and `release-assets`. The aqua backend may also need `api.github.com`, which is not in the build hosts. If the build fails on a host, add it with `#mise.buildOutbound`.
- Go 1.26 is the version in `examples/full-reference`. I did not check it against the current Go release.
- The Go module cache mount at `/home/agent/go/pkg/mod`: the parent folder creation and the ownership of the disk volume are not tested. Check with `go env GOMODCACHE` and `ls -ld` after the first start.
- No `start`, `build` or `rebuild` was run, as required: the build and VM need a real start.

--- LOG ---

Files read:
- round-2/repo/examples/quickstart/Boistefile.cue
- round-2/repo/internal/config/schema.cue (volumes, #Sandbox, #Port, #Size, mounts, network)
- round-2/repo/internal/config/boiste/boiste.cue (grep lines)
- round-2/repo/internal/config/boiste/mise/lang/go.cue
- round-2/repo/internal/config/boiste/mise/lang/use.cue
- round-2/repo/internal/config/boiste/mise/catalog.cue (build hosts, tools)
- round-2/repo/internal/config/boiste/mise/hosts (lang.go run/build hosts, via grep)
- round-2/repo/internal/config/boiste/mise/scm/github.cue
- round-2/repo/internal/config/boiste/mise/image.cue (grep lines)
- round-2/repo/docs/cli/troubleshooting.md (First checks, keychain, status, stop, daemon sections)
- round-2/repo/docs/cli/commands.md (status, start, rebuild, remove, volume, plan, copy-out, ssh -L)
- round-2/repo/docs/cli/how-to-change-an-environment.md
- round-2/repo/docs/sandbox/reference.md (tools row, Volume lifetime, volume paths)
- round-2/repo/docs/sandbox/network.md (port forwarding)
- round-2/repo/docs/sandbox/how-to-connect-an-ade.md (port forward section)
- round-2/repo/docs/security-model.md (dir volume path, port forwarding grep)
- round-2/repo/docs/getting-started.md (step 9 grep)
- round-2/repo/docs/boiste-library.md (products table, #mise examples, grep)
- round-2/repo/docs/verification.md (keychain row, grep)
- round-2/repo/docs/agent-guide.md (grep of product and #mise forms)
- round-2/repo/examples/full-reference/Boistefile.cue (grep: tools: {go: "1.26"})
- round-2/repo/examples/daily-driver/Boistefile.cue (grep)
- round-2/repo/AGENTS.md (service names)
- round-2/repo/.mise.toml and mise.lock (golangci-lint pin, grep)
- round-2/repo/docs/experimentations/14-keychain-item/README.md (grep only)
- Commands run: `bin/lb --help`, `lb plan --help`, `lb volume --help`, `lb status` (with and without -c), `lb check` and `lb plan --all` on the quickstart and on the proposed file. No start, build, rebuild or ssh.

Hesitations, guesses and corrections:
- The request says `la-boiste`; the binary here is `bin/lb`. Used `lb`, noted in the answer.
- `lb status` with no `-c` failed (no Boistefile in the folder). Reran with `-c`. It showed `Daemon not running`, not the "no answer" lines you see; I could not reproduce your state.
- The request assumes a snapshot exists; the docs say there is none. Answered with a manual copy and labelled the Host-path copy as untested.
- The request asks for port 8080 in the Boistefile; no such field exists. Confirmed with `check` on a test file. Did not invent a field.
- golangci-lint is not a product. Used `#mise tools` with the pin from `.mise.toml`. The build through the aqua backend is unverified and may need `api.github.com`.
- Go version `1.26` is taken from `examples/full-reference`, not checked against current releases.
- Mount path `/home/agent/go/pkg/mod` assumes the default GOMODCACHE; parent folder and ownership not verified.
- Dir volume Host path (`~/.microsandbox/volumes/<env>_<volume>`) comes from the docs, not from this Host (no volume exists for quickstart here). Flagged in the answer.
- The "no answer" fix: followed the docs (logs, stop, start); noted the `kill` and `kill -9` risks from the docs.
- Keychain: the docs' cause does not match a file with no secrets. Left it as "not known" and gave the docs' action; did not guess further.
- The status line ordering in the request ("registry, ssh-agent, mcp") matches the service names in `AGENTS.md`; no correction needed, but noted.

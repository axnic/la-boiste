Done. The answer and log are in `$TMPDIR/tmp.NmZgDldkKH/assist/wei.md`. Nothing in `repo/` changed, and I did not run `start`, `build` or `rebuild`.

# la boiste: sandbox problems, Go + golangci-lint, port 8080

Proposed file: `round-2/assist/wei/Boistefile.cue`. Your command is `la-boiste`; this Host has the binary as `lb`, and I used it. `check` and `plan` pass on the proposed file.

## Short answers

- **There is no snapshot command** (the docs say so). The way back is a copy of your Boistefile plus a copy of the volume folders on the Host, taken while the environment is stopped.
- **Port 8080 cannot go in the Boistefile.** The schema has no port field, and `check` rejects one (`ports: [8080]   # field not allowed`). The documented way is an SSH forward per session: `la-boiste ssh quickstart -L 8080:localhost:8080`.
- **Go, golangci-lint and the 10 GB Go module cache** are in the proposed file.
- **"no answer" on registry, ssh-agent and mcp** means the Daemon did not answer within 2 s. The docs say: read the logs, then stop and start.
- **Keychain prompt:** the quickstart has no secrets, so msb should write no keychain item for it. The docs do not explain your prompt.

## 1. Fix "no answer" first, with the current file

```sh
cd <folder of Boistefile.cue>
la-boiste logs -n 200
la-boiste stop quickstart        # if it fails after 3 min: see "stop fails" in troubleshooting
la-boiste start quickstart       # same file: restarts the Daemon, changes nothing
la-boiste status quickstart      # registry, ssh-agent and mcp should answer
```

If `stop` fails, the docs say `kill <pid>` (pid from `status`), then `stop` again. `kill -9` is the last resort, since it can leave a stop step undone. None of these commands touch volumes.

I could not reproduce your state. On this Host, `status` shows `Daemon not running`, so the "no answer" lines are not visible here.

## 2. Snapshot before the change

Dir volumes live on the Host at `~/.microsandbox/volumes/<env>_<volume>/`. The quickstart has `quickstart_work` (your clones) and `quickstart_claude` (sign-in and history).

```sh
cd <folder of Boistefile.cue>
la-boiste volume ls                              # confirm names and paths
la-boiste stop quickstart
SNAP=~/la-boiste-snapshots/$(date +%Y%m%d-%H%M%S)
mkdir -p "$SNAP"
cp -p Boistefile.cue "$SNAP"/
[ -f Boistefile.lock ] && cp -p Boistefile.lock "$SNAP"/
cp -Rp ~/.microsandbox/volumes/quickstart_work   "$SNAP"/
cp -Rp ~/.microsandbox/volumes/quickstart_claude "$SNAP"/
du -sh "$SNAP"
```

The Host-path copy is **not tested**. The documented method is `tar` over SSH while the environment runs (`docs/cli/commands.md`, "Files and code in and out").

To restore, stop the environment and copy back from the snapshot. Overwriting a live volume is destructive, so look at the target first.

## 3. Apply without data loss

The proposed file adds:

- `volumes.gomod: {kind: "disk", size: "10G"}`, mounted at `/home/agent/go/pkg/mod`. It is new, so no existing volume changes.
- `(lang.go & {#version: "1.26"}).#use`, the Go product.
- `#mise: tools: {"golangci-lint": "2.16.0"}`, the same pin as `.mise.toml`.

```sh
cd <folder of Boistefile.cue>
cp ~/path/to/round-2/assist/wei/Boistefile.cue ./Boistefile.cue
la-boiste check
la-boiste plan                # expect: 4 to add, 1 to build, sandbox recreated
la-boiste start               # answer y at the validation prompt
```

`start` refuses before changing anything if a declared volume has a different kind or size. `quickstart_work` and `quickstart_claude` are kept.

Files outside the volumes are lost when the image is rebuilt (for example `/home/agent/.npm`, shell history). Copy them first if you need them. The first start is long because the image is built.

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

The `gomod` volume stays on the Host. Remove it with `la-boiste volume rm quickstart_gomod` when you no longer need it. Check what `volume prune` would remove before you run it.

## 5. Port 8080 in the Mac browser

Not possible as a Boistefile field. The CLI does not publish ports; the docs say an ADE or plain SSH does it. What works:

```sh
la-boiste ssh quickstart -L 8080:localhost:8080
```

Keep that terminal open, start a server on 8080 in the sandbox, and open `http://localhost:8080` on the Mac. The forward ends with the session. A Mac shell alias would make it persistent, but that is outside the Boistefile. Tell me if you want the alias, or a feature request to the maintainers.

## 6. Keychain password at each start

- The quickstart has no `secrets` (`check` says `Secrets none`). The docs say msb writes a keychain item only for secrets.
- The docs' fix: click **Always Allow**, not **Allow**.
- The docs also say a new binary with a new signature can ask once per version; that cause is "not known".
- If the prompt returns after **Always Allow** with the same version, attach `la-boiste logs -n 200` and `la-boiste check` output to a bug report, after reading them.

## Files

- `round-2/assist/wei/Boistefile.cue`: the proposed change.
- `round-2/assist/wei/Boistefile.port-attempt.cue`: a test file with `ports: [8080]`, kept as evidence. `check` refuses it.

## Not verified

- The `golangci-lint` build through the mise aqua backend. It may need `api.github.com`, which is not in the build hosts. If the build fails, add it with `#mise.buildOutbound`.
- Go 1.26 comes from `examples/full-reference`; I did not check it against current releases.
- The mount path `/home/agent/go/pkg/mod` assumes the default GOMODCACHE. Check with `go env GOMODCACHE` after the first start.

--- LOG ---

Files read:
- round-2/repo/examples/quickstart/Boistefile.cue
- round-2/repo/internal/config/schema.cue
- round-2/repo/internal/config/boiste/boiste.cue (grep)
- round-2/repo/internal/config/boiste/mise/lang/go.cue
- round-2/repo/internal/config/boiste/mise/lang/use.cue
- round-2/repo/internal/config/boiste/mise/catalog.cue
- round-2/repo/internal/config/boiste/mise/hosts (via grep)
- round-2/repo/internal/config/boiste/mise/scm/github.cue
- round-2/repo/internal/config/boiste/mise/image.cue (grep)
- round-2/repo/docs/cli/troubleshooting.md
- round-2/repo/docs/cli/commands.md
- round-2/repo/docs/cli/how-to-change-an-environment.md
- round-2/repo/docs/sandbox/reference.md
- round-2/repo/docs/sandbox/network.md
- round-2/repo/docs/sandbox/how-to-connect-an-ade.md
- round-2/repo/docs/security-model.md
- round-2/repo/docs/getting-started.md (grep)
- round-2/repo/docs/boiste-library.md (grep)
- round-2/repo/docs/verification.md (grep)
- round-2/repo/docs/agent-guide.md (grep)
- round-2/repo/examples/full-reference/Boistefile.cue (grep)
- round-2/repo/examples/daily-driver/Boistefile.cue (grep)
- round-2/repo/AGENTS.md
- round-2/repo/.mise.toml and mise.lock (grep)
- round-2/repo/docs/experimentations/14-keychain-item/README.md (grep only)
- Commands run: `bin/lb --help`, `plan --help`, `volume --help`, `status` (with and without `-c`), `check` and `plan --all` on the quickstart and the proposed file. No start, build, rebuild or ssh.

Hesitations, guesses and corrections:
- The request says `la-boiste`; the binary here is `bin/lb`. Used `lb`.
- `lb status` without `-c` failed; reran with `-c`. It showed `Daemon not running`, not the "no answer" lines; could not reproduce.
- The request assumes a snapshot exists; the docs say none. Answered with a manual copy and labelled the Host-path copy as untested.
- The request asks for port 8080 in the Boistefile; no such field exists. Confirmed with `check` on a test file; did not invent one.
- golangci-lint is not a product. Used `#mise tools` with the `.mise.toml` pin; the aqua build is unverified.
- Go `1.26` is from `examples/full-reference`, not checked against current releases.
- Mount path `/home/agent/go/pkg/mod` assumes the default GOMODCACHE; parent folder and ownership not verified.
- Dir volume Host path comes from the docs; no quickstart volume exists on this Host to check.
- "no answer" fix follows the docs; noted the `kill` and `kill -9` risks.
- Keychain: the docs' cause does not fit a file with no secrets; left as "not known" and gave the docs' action.

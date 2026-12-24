# la boiste: status errors, keychain prompt, Go, golangci-lint, 10 GB cache, port 8080

## Summary

- **Done, not applied:** the edited Boistefile is in `assist/wei/Boistefile.cue`, with a diff in `assist/wei/Boistefile.cue.diff`. It adds Go 1.26, golangci-lint 2.16.0, a 10 GB `disk` volume for the Go module cache, and documents port 8080. `la-boiste check` passes on it. I did not touch `repo/`, and I did not run `start`, `stop`, `rebuild` or `remove`.
- **Port 8080 is not a Boistefile setting.** la boiste has no port publishing. You open it with an SSH forward that you keep running in a terminal (see below).
- **The `no answer` and keychain problems are not fixed by the Boistefile.** They are Daemon and macOS issues. I could not reproduce them here.
- **There is no snapshot command.** The snapshot is a copy of your Boistefile plus the data in your volumes.

## 1. `status` shows registry, ssh-agent and mcp with "no answer"

The docs (`docs/cli/commands.md#status`, `docs/cli/troubleshooting.md`) say `no answer` means the Daemon is running but did not answer its control socket within 2 seconds. Either it is stuck, or it is a Daemon from an older la boiste with no control socket. The documented fix:

```sh
la-boiste logs
la-boiste stop
la-boiste start
```

`stop` and `start` keep the volumes. If `stop` fails with "the daemon does not stop", kill the pid shown by `la-boiste status`, then run `la-boiste stop` again.

Two things don't add up, so check them first:

- The docs say a service line (`registry`, `ssh-agent`, `mcp`) appears only when the configuration needs it. The quickstart needs none of them: no registry, no `sshAgent`, no MCP server. Your running environment must use a different Boistefile. Run `la-boiste list` to see which file owns each environment.
- On this Mac, `la-boiste list` shows an environment named `quickstart` that is **Stopped** and owned by `/tmp/lbverify/Boistefile.cue`, a file that no longer exists. I could not reproduce the `no answer` symptom from here. If that environment is not yours, rename `name:` before you `start`, or `start` will refuse the second file with that name.

Adding Go will not change this symptom.

## 2. macOS asks for the keychain password at each start

The docs (`troubleshooting.md#macos-asks-for-the-keychain-password-at-each-start`, `secrets.md#keychain-item-of-msb`) say:

- The prompt is for `la-boiste` and the item `dev.microsandbox.managed-secret`.
- msb writes that item only for a Boistefile with `secrets`. The quickstart has none. Check your real file with `grep -n secrets <file>`.
- **Allow** gives one access only, so macOS asks at each start. **Always Allow** stops the prompts for that binary.
- Each new la boiste binary has a new signature, so it asks once more per version.

Click **Always Allow** once. If the prompt still returns on the same version, attach `daemon.log` to a bug report.

## 3. What changed in the Boistefile

| Change | Why |
|---|---|
| `import ".../mise/lang"` and `(lang.go & {#version: "1.26"}).#use` | The Go product (`lang/go.cue`). It adds `go` to the image and opens `proxy.golang.org` and `sum.golang.org`. The build reaches `dl.google.com`, which the product adds. `1.26` is the version `examples/full-reference` uses. |
| `#mise: tools: {"golangci-lint": "2.16.0"}` | The version in the repo's `.mise.toml`. |
| `gomod: {kind: "disk", size: "10G"}` | A `disk` has a fixed capacity. A `dir` has no size, so `disk` is the only kind that gives you 10 GB. |
| `mounts: "/home/agent/go": volumes.gomod` | Go's default GOPATH is `/home/agent/go`, and the module cache is `pkg/mod` under it. A disk under `/home/agent` is owned by `agent`. |
| Port 8080, as a comment | See below. |

`la-boiste check` on the new file: 8 passed, 1 skipped ("no auto host key").

**Port 8080.** Open a server in the sandbox in your Mac's browser with a local SSH forward. Keep this running in a terminal:

```sh
la-boiste ssh quickstart -L 8080:localhost:8080
```

Then open `http://localhost:8080` on the Mac. The forward closes when the session closes. The server in the sandbox must listen on `localhost:8080` or `0.0.0.0:8080`. `-R` does not work.

## 4. Snapshot before you apply

The docs say "La boiste has no snapshot command." Make one by copying the Boistefile and the volume data you need. The environment must be running.

```sh
cd ~/quickstart                                  # folder of your Boistefile.cue
STAMP=$(date +%Y%m%d-%H%M%S)
B=~/la-boiste-backup/quickstart-$STAMP
mkdir -p "$B/work" "$B/claude"
cp Boistefile.cue "$B/Boistefile.cue"
SSH="$HOME/.local/state/la-boiste/quickstart/ssh_config"
ssh -F "$SSH" quickstart 'tar -c -C ~/work .'     | tar -x -C "$B/work"
ssh -F "$SSH" quickstart 'tar -c -C ~/.claude .'  | tar -x -C "$B/claude"
chmod -R go-rwx "$B"                             # the .claude copy holds your sign-in token
find "$B" -type f | wc -l                        # compare with the sandbox:
la-boiste ssh quickstart -- sh -c 'find ~/work ~/.claude -type f | wc -l'
```

Adjust the `quickstart` host name if your environment has another name.

Anything outside a declared volume is lost when the sandbox is recreated: `~/.config`, `~/.bashrc` edits, `mise` installs, global npm packages. Copy those too if you need them. A Go module cache already in `/home/agent/go` is also lost, but it downloads again.

## 5. Apply the change without data loss

1. Take the snapshot in section 4.
2. Put the new file in place, keeping the old one:
   ```sh
   cp Boistefile.cue Boistefile.cue.before
   cp "<work folder>/assist/wei/Boistefile.cue" Boistefile.cue
   ```
3. Run `la-boiste check`, then `la-boiste plan`. Expect:
   - `+ volume gomod` (10G disk), with no change to `work` or `claude`
   - sandbox recreated, with `/home/agent/go` added to its mounts
   - image rebuilt, with Go and golangci-lint
   - `proxy.golang.org:443` and `sum.golang.org:443` added to the network

   Don't trust the plan on this Mac yet. It lists `work` and `claude` as "will be created", which contradicts `status`. The likely cause is the stale `quickstart` state. Resolve the name first, then re-run the plan.
4. Run `la-boiste start` and answer `y`. The image builds first, which takes minutes. Then the sandbox is recreated. `work` and `claude` keep their files, because declared volumes survive.
5. Verify:
   ```sh
   la-boiste status
   la-boiste ssh -- zsh -lic 'go version; golangci-lint version; df -h ~/go'
   ```
   `status` should show no stale item. The `-- zsh -lic` form gets the mise PATH.
6. Run a server on port 8080 in the sandbox, then `la-boiste ssh quickstart -L 8080:localhost:8080` and open the URL on the Mac.

**Don't run `la-boiste volume prune`.** It removes every undeclared or orphan volume of every environment.

**Rollback.** Put the old file back and run `la-boiste plan`, then `la-boiste start`. `work` and `claude` are kept. `gomod` becomes `undeclared` and keeps its data until you run `la-boiste stop` and then `la-boiste volume rm quickstart_gomod`. The old image was removed when the new one was built, so the rollback rebuilds it. That needs the network, and the agent CLI versions are not pinned. If you need to restore data from the snapshot: `tar -c -C "$B/work" . | ssh -F "$SSH" quickstart 'mkdir -p ~/work && tar -x -C ~/work'`.

## 6. Not verified

- **golangci-lint build hosts.** The image's build allows `github.com` but not `api.github.com`. The aqua backend may need it. If the build fails on that lookup, add `#mise: buildOutbound: {"api.github.com:443": true}`. I did not add it, because I could not test the build.
- **Go 1.26** comes from the example, not from a check of the current release.
- **The plan and the `quickstart` name** on this Mac are unresolved (section 5, step 3).
- **Nothing was built or started here.** Everything above comes from the docs and the schema, plus `check`, `plan`, `status` and `list`, which are read-only.

--- LOG ---

Files read:
- repo/examples/quickstart/Boistefile.cue
- repo/examples/quickstart/README.md
- repo/README.md (quick start, what it protects, status)
- repo/docs/cli/troubleshooting.md (first checks, keychain, status symptoms, stop fails, volume size, bug report)
- repo/docs/cli/how-to-change-an-environment.md
- repo/docs/sandbox/secrets.md (keychain item, sign-in of an agent CLI)
- repo/docs/sandbox/reference.md (volume kinds, lifetime, ownership, reserved paths; partial)
- repo/docs/cli/commands.md (start, ssh, files in and out, build, rebuild, remove, volume, status)
- repo/docs/sandbox/how-to-connect-an-ade.md and network.md / network-reference.md (port forwarding, grep excerpts)
- repo/internal/config/schema.cue
- repo/internal/config/boiste/mise/lang/go.cue, lang/use.cue, lang/registries.cue (partial), image.cue, catalog.cue, hosts/hosts.cue
- repo/internal/config/boiste/mise/agentic/claude.cue
- repo/examples/full-reference/Boistefile.cue
- repo/examples/daily-driver/Boistefile.cue (head)
- repo/.mise.toml, repo/mise.lock, repo/.golangci.yml (grep excerpts, for the golangci-lint version)
- repo/docs/code-layout.md, repo/CONTRIBUTING.md (grep excerpts)
- ~/.local/state/la-boiste/quickstart (directory listing and config_file only)
- `la-boiste --help`, `list`, `status`, `plan`, `check` (read-only)

Hesitations, guesses and corrections:
- First "snapshot" search used a zsh glob that failed; re-ran without it. (tool error, corrected)
- Port 8080: hesitated over a Boistefile field; none exists, so the `ssh -L` command is documented as a comment.
- Snapshot: I guessed the CLI might have one; the docs say it does not, so the answer is a manual copy.
- Keychain: the quickstart has no `secrets`, which contradicts the docs' cause; reported the docs' cause and asked you to check your real file.
- Status services: the docs say a service appears only when configured, which conflicts with the symptom; flagged, not resolved.
- golangci-lint version 2.16.0 is from `.mise.toml`; whether the build needs `api.github.com` is a guess, and I did not add the host.
- Go 1.26 is from `full-reference`, not a version check.
- Mount path `/home/agent/go` is from Go's GOPATH default; the ownership rule is from the docs.
- `/home/agent/.claude` is from `claude.cue` (CLAUDE_CONFIG_DIR), used in the backup commands.
- The plan lists existing volumes as "will be created", which contradicts `status`. I guessed the stale `/tmp/lbverify` state is the cause; not confirmed.
- The `quickstart` name is owned by a stopped environment whose file is gone; I did not remove or rename it.

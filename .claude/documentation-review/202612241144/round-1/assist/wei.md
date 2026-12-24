# la boiste: status errors, keychain prompt, Go, golangci-lint, 10 GB cache, port 8080

## Summary

- **Done (in your work folder, not applied):** the edited Boistefile, with Go 1.26, golangci-lint 2.16.0, a 10 GB `disk` volume for the Go module cache, and port 8080 documented. `la-boiste check` passes on it. The file is `assist/wei/Boistefile.cue`, with a diff in `assist/wei/Boistefile.cue.diff`. I did not touch `repo/`, and I did not run `start`, `stop`, `rebuild`, or `remove`.
- **Port 8080 is not a Boistefile setting.** la boiste has no port publishing. It is an SSH forward that you run from a terminal and keep open (see below).
- **The `no answer` and keychain problems are not fixed by the Boistefile.** They are Daemon and macOS issues. Steps are below. I could not reproduce them here.
- **There is no snapshot command.** The snapshot is a copy of your Boistefile and of the data in the volumes. Steps are below.

## 1. `status` shows registry, ssh-agent and mcp with "no answer"

What the docs say (`docs/cli/commands.md#status`, `docs/cli/troubleshooting.md`): `no answer` means the Daemon is running but did not answer the control socket in 2 seconds. Either it is stuck, or it is a Daemon from an older la boiste with no control socket. The documented action is:

```sh
la-boiste logs
la-boiste stop
la-boiste start
```

`stop` and `start` keep the volumes. If `stop` fails with "the daemon does not stop", the doc says: take the Daemon pid from `la-boiste status`, run `kill <pid>`, then `la-boiste stop` again.

Two things do not add up, so check them before you trust this:

- The docs say a service line (`registry`, `ssh-agent`, `mcp`) appears only when the configuration needs it. The quickstart file needs none of them: no registry, no `sshAgent`, no MCP server. Your running environment therefore uses a Boistefile other than this one. Find which one with `la-boiste list` (it shows the file that owns each environment) and compare it with the file you edit.
- On this Mac, `la-boiste list` shows an environment named `quickstart` that is **Stopped**, owned by `/tmp/lbverify/Boistefile.cue`, and that file is gone. `status` for it reports `stopped`, `Config changed`, and no Daemon. I could not reproduce the `no answer` symptom from here. If that environment is not yours, rename `name:` before you `start`, or `start` will refuse the second file with that name.

Adding Go will not change this symptom.

## 2. macOS asks for the keychain password at each start

What the docs say (`docs/cli/troubleshooting.md#macos-asks-for-the-keychain-password-at-each-start`, `docs/sandbox/secrets.md#keychain-item-of-msb`):

- The prompt is for `la-boiste` and the item `dev.microsandbox.managed-secret`.
- msb writes that item only for a Boistefile with `secrets`. The quickstart has none, so if your running file has none either, the item is not the cause. Check with `grep -n secrets <your Boistefile>`.
- **Allow** gives one access only, so macOS asks again at each start. **Always Allow** stops the prompts for that binary.
- Each new la boiste binary has a new signature, so it asks once more for each version.

Action: click **Always Allow** once. If the prompt still comes back on the same version after that, attach `daemon.log` to a bug report.

## 3. What changed in the Boistefile

File: `assist/wei/Boistefile.cue` (diff: `assist/wei/Boistefile.cue.diff`).

| Change | Why |
|---|---|
| `import ".../mise/lang"` and `(lang.go & {#version: "1.26"}).#use` | The Go product (`repo/internal/config/boiste/mise/lang/go.cue`). Adds `go` to the image and opens `proxy.golang.org` and `sum.golang.org`. The build reaches `dl.google.com`, which the product adds. `1.26` is the version that `examples/full-reference` uses. |
| `#mise: tools: {"golangci-lint": "2.16.0"}` | The version in the repo's `.mise.toml`. |
| `gomod: {kind: "disk", size: "10G"}` | A `disk` has a fixed capacity (`#Size`: `10G`). A `dir` has no size, so `disk` is the only kind that gives you 10 GB. |
| `mounts: "/home/agent/go": volumes.gomod` | Go's default GOPATH is `/home/agent/go`, and the module cache is `pkg/mod` under it. A disk under `/home/agent` is owned by `agent`. |
| Port 8080 as a comment | See below. |

`la-boiste check` on the new file: 8 passed, 1 skipped ("no auto host key"). Nothing was started.

**Port 8080.** The docs say `la-boiste` has no port publishing: `repo/docs/sandbox/how-to-connect-an-ade.md` and `repo/docs/cli/commands.md#ssh`. The way to open a server in the sandbox in your Mac's browser is a local SSH forward. Keep this running in a terminal:

```sh
la-boiste ssh quickstart -L 8080:localhost:8080
```

Then open `http://localhost:8080` on the Mac. The forward closes when the session closes. Run the server in the sandbox on `localhost:8080` (or `0.0.0.0:8080`). `-R` does not work.

## 4. Snapshot before you apply

There is no snapshot command (`docs/cli/how-to-change-an-environment.md`: "La boiste has no snapshot command"). Make one by copying the Boistefile and the data of the volumes that you need. Your environment must be running.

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

The `work` path comes from `mounts` (`/home/agent/work`). The `.claude` path comes from `repo/internal/config/boiste/mise/agentic/claude.cue` (`CLAUDE_CONFIG_DIR`). The copy method is the one in `docs/cli/commands.md#files-and-code-in-and-out-with-no-forge`. Adjust the `quickstart` host name if your environment has another name.

Things that are **not** in a declared volume are lost when the sandbox is recreated (`docs/cli/how-to-change-an-environment.md`). Examples: `~/.config`, `~/.bashrc` edits, `mise` installs and global npm packages. Copy those too if you need them. Your Go module cache, if you already have one in `/home/agent/go`, is also lost; it downloads again.

## 5. Apply the change without data loss

1. Do the snapshot in section 4.
2. Put the new file in place, keeping the old one:
   ```sh
   cp Boistefile.cue Boistefile.cue.before
   cp "<work folder>/assist/wei/Boistefile.cue" Boistefile.cue
   ```
3. `la-boiste check`, then `la-boiste plan`. Expect:
   - `+ volume gomod` (10G disk), and no change to `work` or `claude`
   - sandbox recreated, with `/home/agent/go` added to its mounts
   - image rebuilt, with Go and golangci-lint
   - `proxy.golang.org:443` and `sum.golang.org:443` added to the network
   - "Plan: ... to build"

   Do not trust the plan on this Mac for `quickstart` yet: it lists `work` and `claude` as "will be created", which contradicts `status`. That is probably because the `quickstart` state belongs to the deleted `/tmp/lbverify` file. Resolve the name conflict first (section 1), then re-run the plan.
4. `la-boiste start`, then answer `y`. The image builds first, which takes minutes. Then the sandbox is recreated. `work` and `claude` keep their files (declared volumes survive, per the docs).
5. Verify:
   ```sh
   la-boiste status
   la-boiste ssh -- zsh -lic 'go version; golangci-lint version; df -h ~/go'
   ```
   `status` should show no stale item. The `-- zsh -lic` form is needed for the mise PATH and the aliases (`docs/cli/commands.md#ssh`).
6. Run a server on port 8080 in the sandbox, then `la-boiste ssh quickstart -L 8080:localhost:8080` and open the URL on the Mac.

**Do not run** `la-boiste volume prune`. It removes every undeclared or orphan volume of every environment, not only this one.

**Rollback.** Put back the old file and run `la-boiste plan` then `la-boiste start`. `work` and `claude` are kept. `gomod` becomes `undeclared` and keeps its data until you remove it: `la-boiste stop`, then `la-boiste volume rm quickstart_gomod`. The old image was removed when the new one was built, so the rollback rebuilds it. That needs the network, and the agent CLI versions are not pinned, so they may differ. If you copied data out in step 1 and something was lost, restore it: `tar -c -C "$B/work" . | ssh -F "$SSH" quickstart 'mkdir -p ~/work && tar -x -C ~/work'`.

## 6. Not verified

- **golangci-lint build hosts.** The image's build allows `github.com`, but not `api.github.com`. The aqua backend (`aqua:golangci/golangci-lint`, in `mise.lock`) may need it. If the build fails on a `api.github.com` lookup, add `#mise: buildOutbound: {"api.github.com:443": true}`. I did not add it, because I could not test the build.
- **Go 1.26** is taken from the example, not checked against the current release.
- **The plan and the `quickstart` name** on this Mac (section 5, step 3) are unresolved.
- **Nothing was built or started here.** Everything above is from the docs and the schema, plus `check`, `plan`, `status` and `list`, which are read-only.

--- LOG ---

Files read:
- $TMPDIR/lb-documentation-review/202612241144/round-1/repo/examples/quickstart/Boistefile.cue
- repo/examples/quickstart/README.md
- repo/README.md (quick start, what it protects, status)
- repo/docs/cli/troubleshooting.md (sections: first checks, keychain, status symptoms, stop fails, volume size, bug report)
- repo/docs/cli/how-to-change-an-environment.md
- repo/docs/sandbox/secrets.md (keychain item, sign-in of an agent CLI)
- repo/docs/sandbox/reference.md (volume kinds, volume lifetime, ownership, reserved paths, engine storage; partial)
- repo/docs/cli/commands.md (start, ssh, files in and out, build, rebuild, remove, volume, status)
- repo/docs/sandbox/how-to-connect-an-ade.md (port forwarding section, via grep excerpt)
- repo/docs/sandbox/network.md and network-reference.md (port forwarding, via grep excerpt)
- repo/internal/config/schema.cue
- repo/internal/config/boiste/mise/lang/go.cue, lang/use.cue, lang/registries.cue (partial), image.cue, catalog.cue, hosts/hosts.cue
- repo/internal/config/boiste/mise/agentic/claude.cue
- repo/examples/full-reference/Boistefile.cue
- repo/examples/daily-driver/Boistefile.cue (head)
- repo/.mise.toml, repo/mise.lock, repo/.golangci.yml (grep excerpts, for the golangci-lint version)
- repo/docs/code-layout.md, repo/CONTRIBUTING.md (grep excerpts)
- ~/.local/state/la-boiste/quickstart (directory listing and config_file only)
- `la-boiste --help`, `la-boiste list`, `la-boiste status`, `la-boiste plan`, `la-boiste check` (read-only, on the files shown)

Hesitations, guesses and corrections:
- I first searched for "snapshot" with a zsh glob (`--include`) that failed; I re-ran it without the glob. (tool error, corrected)
- Port 8080: I hesitated whether to add a Boistefile field; none exists, so I documented the `ssh -L` command as a comment instead.
- Snapshot: I guessed the phrase "snapshot" might be in the CLI; the docs say it is not, so the answer is a manual copy.
- Keychain: the quickstart has no `secrets`, which contradicts the doc's cause for the prompt; I report the doc's cause and ask you to check your real file.
- Status services: the docs say a service appears only when configured, which conflicts with the status symptom; I flag it rather than resolve it.
- golangci-lint version: I took 2.16.0 from `.mise.toml`. Whether the build needs `api.github.com` is a guess; I did not add the host.
- Go version: I took 1.26 from `full-reference`, not from a version check.
- Mount path `/home/agent/go`: chosen from Go's GOPATH default; the ownership rule is from the docs.
- Claude config path `/home/agent/.claude`: from `claude.cue` (CLAUDE_CONFIG_DIR), used in the backup commands.
- `plan` on the new file lists existing volumes as "will be created", which contradicts `status`. I guessed it is caused by the `quickstart` state pointing at the deleted `/tmp/lbverify` file; I did not confirm it.
- The `quickstart` name is owned by a stopped environment on this Mac whose file is gone; I did not remove or rename it.

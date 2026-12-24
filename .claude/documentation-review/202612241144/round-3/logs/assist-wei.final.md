The answer is in `$TMPDIR/tmp.gi4XtY0UFS/assist/wei.md`, with a copy at `assist/wei/answer.md`. I changed nothing in the repo, and I did not start, stop, rebuild or touch any volume. The draft Boistefile is `assist/wei/Boistefile.cue`, and it passes `check`.

**Status "no answer" (registry, ssh-agent, mcp).** The CLI marks all of these as "no answer" when it gets no reply on the Daemon's control socket. The three names are exactly the services the Daemon runs for a file with an SSH agent, an MCP server and a registry or container engine. So I think the Daemon itself is not answering. Likely causes: an older Daemon still running after an update, a stuck Daemon, or a keychain dialog waiting out of sight. I could not reproduce it. Try `la-boiste logs -n 200`, look for a hidden keychain window, then `la-boiste stop` and `la-boiste start`.

**Keychain prompt.** The docs say "Always Allow" stops the prompt, once per version. But the quickstart file has no secrets, and the docs say that writes no keychain item. Your real Boistefile probably differs from the quickstart: the status lists `mcp` and `registry`, which the published quickstart would not produce. Please send the exact prompt text, or your Boistefile.

**Go, golangci-lint, 10 GB, port 8080.**
- Go 1.27.5 and golangci-lint 2.16.0 come from this repo's `go.mod` and `.mise.toml`. You gave no versions, so tell me if you want others.
- The 10 GB cache is a `disk` volume mounted at `/home/agent/go` (the whole GOPATH, so `pkg/mod` sits inside it).
- Port 8080 is not a Boistefile setting. Run `la-boiste ssh quickstart -L 8080:localhost:8080` while the session is open, then open `http://localhost:8080`.
- I could not verify the golangci-lint download or the Go build, because I cannot start a VM.

**Snapshot.** There is no snapshot command. With the environment running, copy `work` and `claude` out with `tar` over `ssh -F <state>/ssh_config`. The answer has the exact commands. The `claude` copy holds your sign-in, so keep it private.

**Apply with no data loss.** Merge the draft into your own file, then run `check`, `plan`, `start`. `work` and `claude` keep their name, kind and size, so they are kept. The plan should show only `gomod` as new. The sandbox is recreated, so files outside the volumes are lost: global npm or pip installs, and edits to `~/.bashrc`. Copy those first.

**Go back.** Restore the `.bak` file and run `start`. Remove `quickstart_gomod` by name with `volume rm`. Do not use `volume prune`, which removes volumes of every environment that is not in use.

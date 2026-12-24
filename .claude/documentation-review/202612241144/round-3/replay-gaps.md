# Replay gaps of run 202612241144, round 3

`<WS>/replays/` was empty again, so each stage B step of each persona is a gap. This list merges the "Replay gaps" sections of the 8 reports and their `replay-gap` findings with the list of round 2. The names of the earlier rounds are kept. No run of the earlier lists was recorded.

Record each run with `scripts/capture.sh` (see `references/replays.md` in the skill). For a sequence, use `sh -c '...'`. Replace the `<...>` values. "Fix now", "Backlog" and "Question" are items of `consolidation.md` of this round.

If only three runs are possible, record 1, 2 and 3. Run 1 alone settles the doubt that six personas have.

## Priority 1: the run settles an important finding, or blocks a decision of a persona

| # | Name | Command | Situation before the command | Personas, and what they need to see |
|---|---|---|---|---|
| 1 | `ssh-env-variables` | `la-boiste ssh <env> -- env`, then `env` in an interactive `la-boiste ssh`. If `GH_TOKEN` is missing: `export GH_TOKEN=LB_PH_GH_TOKEN`, then a clone | Managed image with `lang.python.uv.#use`, one `env` value, one secret. Second capture: an own Dockerfile | daniel, ines, kenji, lukas, priya, sofia, wei: `LB_PH_<NAME>`, `PGPASSWORD`, `SSL_CERT_FILE`, `NODE_EXTRA_CA_CERTS`, `UV_PYTHON_DOWNLOADS`, and if the `export` works. Settles Fix now 3 and 12 |
| 2 | `start-first-tutorial` | `la-boiste start` in `~/first-sandbox`, then steps 6 to 11 of the tutorial | First start, empty image cache, Node.js 22 lines enabled. Second capture on a Mac with 8 GB | ana: the question, the duration, the peak memory, each output. Settles Fix now 13 |
| 3 | `ssh-claude-signin-new-session` | `la-boiste ssh <env>`, `claude`, sign in, `exit`, then `la-boiste ssh <env> -- claude -p "say ok"` | After the first `start`. Again after a `rebuild` | ana, kenji, sofia, priya: the screens, and no new sign-in. Settles Fix now 13 |
| 4 | `ssh-no-forge-push`, `git-fetch-no-forge` | The `git init --bare`, `git push`, `git push origin agent-work` and `git fetch --no-tags` commands of the tutorial. Then a new commit on the Host, a second `git push`, and `git pull` in the sandbox | A project of the Host, no forge | ana, ines, kenji: the output of both sides, any host key question, the second round. Settles Fix now 4 |
| 5 | `start-debian-dockerfile` | `la-boiste start`, then `claude --version` and `pnpm install` in `la-boiste ssh` | The `agent` stage on `node:22-bookworm`, closed build list, one secret | daniel: the build passes (also `apt` over plain HTTP), no certificate error, the duration |
| 6 | `canary-strict-on` | `la-boiste ssh <env> -- sh -c '<canary script>'`: the cases T6 and T7 of experiment 09, and the no-route tests (gateway, private addresses, metadata, MCP MicroVM) | A sandbox made by `la-boiste start`, `strict: true`, one MCP server. As the agent and as root. Second capture `canary-strict-off` | ines: the same refusals as with the prototype. It blocks her decision. Settles Fix now 1 |
| 7 | `ssh-private-address-rule` | `la-boiste ssh <env> -- sh -c 'curl -m 5 http://192.168.1.20:3000; curl -m 5 http://192.168.1.20:<other port>; curl -m 5 http://<second machine>'` | One rule for a private address, strict mode on, a second machine on the same network | kenji: an answer from the first only, and any macOS question about the local network. Settles Fix now 1 |
| 8 | `ssh-gitea-http-clone-push` | `git clone`, a commit on `agent/test`, then `git push origin agent/test`, with `http://192.168.1.20:3000/<owner>/<project>.git` | A Gitea server over plain HTTP, the token in `env`, the credential helper set | kenji: the clone and the push, or the exact error |
| 9 | `ssh-uv-sync` | `la-boiste ssh <env> -- sh -c 'cd ~/work/<project> && uv sync && uv run pytest'` | The python-client file, only the PyPI hosts and `github.com` open | kenji, lukas, sofia: success, or the missing host or certificate error |
| 10 | `start-python-client` | `la-boiste start` | The python-client example, first start, two secrets | kenji, lukas, sofia: the questions, the keychain dialogs, the duration, the closed build with Python |
| 11 | `ssh-postgres-domain-rule`, `ssh-postgres-ip-rule` | `la-boiste ssh <env> -- psql "host=<db> port=5432 sslmode=verify-full user=<u> dbname=<d>" -c 'select 1'`. For the IP rule, add `hostaddr=<ip>` | A server that requires TLS, a PostgreSQL client in the image. First a domain rule (strict off), then an IP rule with `strict: true` | lukas: the TLS handshake, the login, one query. Settles Backlog 34 |
| 12 | `ssh-github-fine-grained-token` | `git clone`, then `git push origin agent/x`, `git push origin HEAD:main` and `git push origin HEAD:other` | A private repository, a fine-grained token, `api.github.com` closed. One ruleset for `main`, one for all the branches except `agent/**`. With and without the owner on the bypass list | daniel, lukas, sofia, wei: success for `agent/x`, and the refusal messages. Settles Fix now 9 and Backlog 26 |
| 13 | `ssh-agent-calls-api-with-placeholder` | A real agent calls the API with `$API_KEY`, then sends the same header to another allowed host | Claude Code signed in, one API key in `secrets`. Again from Codex | sofia, ines: the API answers, the other host is refused |
| 14 | `ssh-codex-login` | `codex login --device-auth`, then one prompt. Again after a `rebuild` | Only the Codex hosts open | priya, sofia: the code, the end of the sign-in |
| 15 | `start-two-harnesses` | `la-boiste start` | `daily-driver`: Claude Code and Codex, with node, go, neovim, tmux, ripgrep, gh, chezmoi and the `memory` server | priya: the build passes with the closed list, the duration, the missing hosts. Settles a part of Fix now 6 |
| 16 | `start-provision-chezmoi` | `la-boiste start`, twice | A `provision` step that runs `chezmoi init --apply` as `agent`, a public repository | priya: the owner of the files, the second start, the message when it fails. Settles Fix now 7 |
| 17 | `two-agents-worktrees` | Two `git worktree`, one agent in each, one shared `memory` server | One sandbox of 8G, Claude Code and Codex | priya: no conflict, the memory |

## Priority 2: the other steps

| # | Name | Command | Situation before the command | Personas, and what they need to see |
|---|---|---|---|---|
| 18 | `install-msb-fresh-mac`, `install-la-boiste-release` | The install blocks of the README, then `la-boiste check` in the tutorial folder | A clean macOS account, after the release of 0.1.0 | ana, kenji: each macOS window, the version that `releases/latest` gives. Checks the result of Question 1 |
| 19 | `start-node22-libatomic` | `la-boiste start`, then `la-boiste ssh <env> -- node --version`, then `npm install` | `#mise: tools: node: "22"` with `libatomic`, a Fastify and TypeScript project | ana: version 22 and a successful install |
| 20 | `ssh-port-forward` | `la-boiste ssh <env> -L 3000:localhost:3000`, then `npm run dev`. The same with a Go server on 8080 | A server on its default address | ana, wei: the page in the browser of the Mac |
| 21 | `mcp-claude-add-tool-call` | `claude mcp add --transport http --scope user boiste http://127.0.0.1:4483/mcp`, a tool call, then the same after a `rebuild`. The same from Codex and with `curl` | An MCP server that runs | ines, priya: a result, and that the declaration stays |
| 22 | `mcp-hosted-oauth-signin` | `claude mcp add --transport http --scope user tracker https://<host>/mcp`, then the sign-in | The domain of a hosted server in `allowOutbound` | priya: the callback of the browser, the hosts that it needs |
| 23 | `ssh-header-echo-check` | `curl -sS -i -H "X-Lb-Check: $NAME" https://<host>/<path> \| grep -i x-lb-check` | One host that echoes the headers, and one that does not | ines, sofia: both outputs |
| 24 | `msb-logs-secret-violation` | `sh -c 'la-boiste ssh <env> -- curl -sS -H "X-K: $NAME" https://<other allowed host>/; msb logs <vm> --source all --debug \| tail'` (quote `$NAME` for the sandbox shell) | One secret, two allowed hosts. Also after a request to a host that is not allowed | ines: which attempts leave a line. Her assistant gave a wrong answer on this point |
| 25 | `start-keychain-prompt` | `la-boiste start`, with **Allow**, then **Always Allow**, then a new binary | One secret in the file. Again with no secret | ines, lukas, sofia, wei, kenji: when the dialog comes, and that it does not come with no secret |
| 26 | `host-listening-ports` | `lsof -nP -iTCP -sTCP:LISTEN` on the Host | An environment, an HTTP MCP server and a builder that run | ines: each listening address. It checks the `LoopbackPorts` change |
| 27 | `remove-volume-rm` | `la-boiste remove <env>`, `la-boiste volume rm ...`, `la-boiste volume ls` | An environment with secrets | ines: the dialogs, and the keychain items that stay |
| 28 | `audit-untrusted-full` | The steps of the guide for untrusted repositories, from `start` to `volume rm` | `strict: true`, one secret, one MCP server, the test dependencies in the image | ines: the questions, the builds, the test suite with no registry |
| 29 | `start-after-change` | `la-boiste plan`, then `la-boiste start` | An environment with clones and two sign-ins. The new file adds a tool and a volume | priya, wei: the diff, the duration, the clones and the sign-ins kept |
| 30 | `change-and-go-back` | `sh -c 'cp Boistefile.cue.bak Boistefile.cue; la-boiste plan; la-boiste start; la-boiste volume ls'`, then the restore of a volume with `tar` | A copy of `work` and `claude` was made, then a change with a new volume and a new tool was applied | wei: the rebuild, the owners and the modes of the files after the restore |
| 31 | `rebuild-keeps-volumes` | `la-boiste rebuild`, then `la-boiste ssh -- ls /home/agent/work` | A clone in `work` | lukas: the clone stays, the duration |
| 32 | `start-go-golangci` | `la-boiste start`, then `go mod download`, `go install`, `golangci-lint run` and `ls -ld ~/go ~/go/pkg` in the sandbox | `lang.go.#use`, `golangci-lint`, a `disk` volume on `/home/agent/go/pkg/mod`, the default 2G | wei: no permission error, the owner of the parent folders, the memory. Settles Fix now 17 |
| 33 | `start-tools-go-no-lang` (new) | `la-boiste start` | `#mise: tools: go: "latest"`, with no `lang.go.#use` | wei, priya: if the build fails, and its message. Confirms Fix now 6 |
| 34 | `start-harness-exact-version` (new) | `la-boiste start`, then `la-boiste ssh <env> -- claude --version` | `#mise: harness: claude: {npm: ["@anthropic-ai/claude-code@<version>"], cmds: []}` | priya: if the version is pinned. Useful for the planned version field |
| 35 | `stop-daemon-stuck` | `sh -c 'la-boiste stop; kill <pid>; sleep 5; ps -p <pid>; kill -9 <pid>; la-boiste stop; la-boiste status'` | A Daemon that got the stop request and does not end | wei: the message after 3 minutes, the effect of each `kill`, the state of a `disk` volume. Settles a part of Fix now 13 |
| 36 | `status-no-answer` | `sh -c 'la-boiste status; la-boiste logs \| tail -20; la-boiste stop; la-boiste start; la-boiste status'` | A Daemon that does not answer | wei: the output before and after |
| 37 | `disk-cleanup-full` | `la-boiste volume ls`, `image ls`, `image prune`, `volume prune`, `msb df`, with `du -sh ~/.microsandbox` before and after. Also `du` of a `disk` volume after files were deleted | A Host with several environments and one `undeclared` volume | wei: the space that comes back. Settles Backlog 32 |
| 38 | `update-cli-and-back` | Install the new CLI, `check`, `plan`, `rebuild`. Then the same with the previous version | An environment that runs with the older Daemon | wei: the messages, and if a `stop` is needed first |
| 39 | `two-envs-at-once`, `two-envs-hostile-agent` | `la-boiste start` in a second folder, `la-boiste stop` of one, then a probe of the other environment | Two client environments that run | sofia: the memory of the two, one stop leaves the other running, each probe fails |
| 40 | `stop-with-open-session` | `la-boiste stop <env>`, then a second `start` | An agent session or VS Code is open | ana, daniel, kenji: the output and the duration, no new build at the second start |
| 41 | `ssh-tmux-nvim` | `la-boiste ssh <env>`, then `tmux`, `nvim`, `echo $TERM $GH_TOKEN` | A modern terminal on the Host | priya: colours, plugins, and the placeholder in tmux |
| 42 | `start-linux-kvm` | `la-boiste start` | Fedora x64 with KVM | kenji: any result |

## Not possible with `capture.sh` (a graphical interface)

| # | Name | Step | Situation | Personas, and what they need to see |
|---|---|---|---|---|
| 43 | `vscode-remote-ssh-connect` | VS Code Remote-SSH with `remote.SSH.configFile` and `remote.SSH.localServerDownload: always` | The `ssh_config` of the state directory. Managed image, then a Debian image | daniel (it decides if he uses the tool), priya: the connection, the memory, an extension |

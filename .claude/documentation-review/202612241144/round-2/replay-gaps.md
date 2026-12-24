# Replay gaps of run 202612241144, round 2

`<WS>/replays/` was empty again, so each stage B step of each persona is a gap. This list merges the "Replay gaps" sections of the 8 reports and their `replay-gap` findings. The names of round 1 are kept. No run of the round 1 list was recorded.

Record each run with `scripts/capture.sh` (see `references/replays.md` in the skill). For a sequence, use `sh -c '...'`. Replace the `<...>` values. "Fix now", "Backlog" and "Question" are items of `consolidation.md` of this round.

If only three runs are possible, record 1, 2 and 3: they settle the facts that the most personas need.

## Priority 1: the run settles an important finding, or blocks a decision of a persona

| # | Name | Command | Situation before the command | Personas, and what they need to see |
|---|---|---|---|---|
| 1 | `ssh-env-variables` | `la-boiste ssh <env> -- env`, then `env` in an interactive `la-boiste ssh` | Managed image with `lang.python.uv.#use`, one `env` value, one secret. Second capture: an own Dockerfile | daniel, ines, kenji, lukas, priya, sofia: `LB_PH_<NAME>`, `GITEA_TOKEN`, `PGPASSWORD`, `SSL_CERT_FILE`, `NODE_EXTRA_CA_CERTS`, `UV_PYTHON_DOWNLOADS`. Settles Fix now 2 and 7 |
| 2 | `ssh-claude-signin-new-session` | `la-boiste ssh <env>`, `claude`, sign in, `exit`, then `la-boiste ssh <env> -- claude -p "say ok"` | After the first `start`. Again after a `rebuild` | ana, kenji, priya, sofia, daniel: the screens, and no new sign-in. Settles Backlog 20 |
| 3 | `start-first-tutorial` | `la-boiste start` in `~/first-sandbox`, then steps 6 to 11 of the tutorial | First start, empty image cache. Second capture on a Mac with 8 GB | ana: the full output, the question, the duration, the memory and the swap. Settles Fix now 13 |
| 4 | `start-debian-dockerfile` | `la-boiste start`, then `claude --version` and `pnpm install` in `la-boiste ssh` | The `agent` stage of Fix now 3 on `node:22-bookworm`, closed build list, one secret | daniel: the build passes, the user is accepted, `claude` is there, no certificate error, the duration |
| 5 | `canary-strict-on` | `la-boiste ssh <env> -- sh -c '<canary script>'`: the cases T6 and T7 of experiment 09 | A sandbox made by `la-boiste start`, `strict: true`, one MCP server. As the agent and as root. Second capture `canary-strict-off` | ines: the same refusals as with the prototype. Settles Fix now 17 |
| 6 | `msb-logs-secret-violation` (new) | `sh -c 'la-boiste ssh <env> -- curl -sS -H "X-K: $NAME" https://<other allowed host>/; msb logs <vm> --source all --debug \| tail'` (quote `$NAME` for the sandbox shell) | One secret, two allowed hosts. Also after a request to a host that is not allowed | ines: which attempts leave a line. Settles Fix now 18 |
| 7 | `ssh-private-address-rule` | `la-boiste ssh <env> -- sh -c 'curl -m 5 http://192.168.1.20:3000; curl -m 5 http://192.168.1.20:<other port>; curl -m 5 http://<second machine>'` | One rule for a private address, strict mode on, a second machine on the same network | kenji: an answer from the first only, and any macOS question about the local network |
| 8 | `ssh-gitea-http-clone-push` | `git clone`, a commit on `agent/test`, then `git push origin agent/test`, with `http://192.168.1.20:3000/<owner>/<project>.git` | A Gitea server over plain HTTP, the token in `env`, the credential helper set | kenji: the clone and the push, or the exact error |
| 9 | `ssh-postgres-domain-rule`, `ssh-postgres-ip-rule` | `la-boiste ssh <env> -- psql "host=<db> port=5432 sslmode=verify-full user=<u> dbname=<d>" -c 'select 1'`. For the IP rule, add `hostaddr=<ip>` | A server that requires TLS. First a domain rule (strict off), then an IP rule with `strict: true` | lukas: the server answers `S`, the TLS handshake, the login, one query. Settles Fix now 21 |
| 10 | `ssh-uv-sync` | `la-boiste ssh <env> -- sh -c 'cd ~/work/<project> && uv sync && uv run pytest'` | The python-client file with `UV_PYTHON_DOWNLOADS=never`, only the PyPI hosts and `github.com` open | kenji, lukas, sofia: success, and which Python `uv` selects. Settles Fix now 12 |
| 11 | `start-python-client` | `la-boiste start` | The python-client example, first start, two secrets | kenji, lukas, sofia: the questions, the keychain dialogs, the duration, the closed build with Python |
| 12 | `start-two-harnesses` | `la-boiste start` | `daily-driver`: Claude Code and Codex. Second capture with node, go, neovim, tmux, gh and the `memory` server | priya: the build passes with the closed list, the duration, the image size. Settles Backlog 23 |
| 13 | `two-agents-worktrees` | Two `git worktree`, one agent in each, one shared `memory` server | One sandbox of 8G | priya: no conflict, the memory. Settles Fix now 20 |
| 14 | `change-and-go-back` | `sh -c 'cp Boistefile.cue.bak Boistefile.cue; la-boiste plan; la-boiste start; la-boiste volume ls'`, then the restore of a volume with `tar` | A copy of `work` and `claude` was made, then a change with a new volume and a new tool was applied | wei: the rebuild, the versions of the tools, the owners of the files, the state after the restore. Settles Fix now 11 |
| 15 | `ssh-agent-calls-api-with-placeholder` | A real agent calls the API with `$API_KEY`, then sends the same header to another allowed host | Claude Code signed in, one API key in `secrets`. Again from Codex | sofia, ines: the API answers, the other host is refused |

## Priority 2: the other steps

| # | Name | Command | Situation before the command | Personas, and what they need to see |
|---|---|---|---|---|
| 16 | `install-msb-fresh-mac`, `install-la-boiste-release` | The install blocks of the README, then `la-boiste check` in the tutorial folder | A clean macOS account | ana, kenji: each macOS window, the version that `releases/latest` gives. Settles Fix now 4 |
| 17 | `ssh-no-forge-push`, `git-fetch-no-forge` | The `git init --bare`, `git push`, `git push origin agent-work` and `git fetch --no-tags` commands of the tutorial | A project of the Host, no forge | ana, ines: the output of both sides, any host key question |
| 18 | `start-node22-libatomic` | `la-boiste start`, then `la-boiste ssh <env> -- node --version`, then `npm install` | `#mise: tools: node: "22"` with `libatomic`, inside `sandbox` | ana: version 22 and a successful install |
| 19 | `ssh-port-forward` | `la-boiste ssh <env> -L 3000:localhost:3000`, then `npm run dev`. The same with a Go server on 8080 | A server on its default address | ana, wei: the page in the browser of the Mac. Settles Backlog 4 |
| 20 | `ssh-github-fine-grained-token` | `git clone`, then `git push origin agent/x`, then a push to `main` | A private repository, a fine-grained token, `api.github.com` closed, a branch rule on GitHub. Managed image, then an own Dockerfile | daniel, lukas, sofia: success, then the refusal message for `main`. Helps Fix now 10 |
| 21 | `ssh-codex-login` | `codex login --device-auth`, then one prompt | Only the Codex hosts open | priya, sofia: the code, the end of the sign-in |
| 22 | `mcp-claude-add-tool-call` | `claude mcp add --transport http --scope user boiste http://127.0.0.1:4483/mcp`, a tool call, then the same after a `rebuild`. The same from Codex and with `curl` | An MCP server that runs | ines, priya: a result, and that the declaration stays. Settles Backlog 21 |
| 23 | `mcp-hosted-oauth-signin` (new) | `claude mcp add --transport http --scope user tracker https://<host>/mcp`, then the sign-in | The domain of a hosted server in `allowOutbound` | priya: the callback of the browser, and if it needs `-L` |
| 24 | `ssh-header-echo-check` (new) | `curl -sS -i -H "X-Lb-Check: $NAME" https://<host>/<path> \| grep -i x-lb-check` | One host that echoes the headers, and one that does not | ines, sofia: both outputs |
| 25 | `start-keychain-prompt` | `la-boiste start`, with **Allow**, then **Always Allow**, then a new binary | One secret in the file | daniel, ines, lukas, sofia, wei: when the dialog comes |
| 26 | `host-listening-ports` | `lsof -nP -iTCP -sTCP:LISTEN` on the Host | An environment, an HTTP MCP server and a builder that run | ines, lukas: each listening address. Helps Question 1 |
| 27 | `remove-volume-rm` | `la-boiste remove <env>`, `la-boiste volume rm ...`, `la-boiste volume ls` | An environment with secrets | ines: the dialogs, and the keychain items that stay |
| 28 | `audit-untrusted-full` (new) | The steps of the guide for untrusted repositories, from `start` to `volume rm` | `strict: true`, one secret, one MCP server, the test dependencies in the image | ines: the questions, the two builds, the test suite with no registry |
| 29 | `start-after-change` | `la-boiste plan`, then `la-boiste start` | An environment with clones and two sign-ins. The new file adds a tool and a volume | priya, wei: the diff, the duration, the clones, the sign-ins and the MCP declarations kept |
| 30 | `rebuild-keeps-volumes` | `la-boiste rebuild`, then `la-boiste ssh -- ls /home/agent/work` | A clone in `work` | lukas: the clone stays, the credential helper is gone |
| 31 | `start-go-golangci` | `la-boiste start`, then `go mod download` and `ls -ld ~/go ~/go/pkg` in the sandbox | `lang.go.#use`, `golangci-lint`, a `disk` volume on `/home/agent/go/pkg/mod` | wei: no permission error, the owner of the parent folders, the cache kept after a rebuild. Settles Fix now 16 |
| 32 | `stop-daemon-stuck` | `sh -c 'la-boiste stop; kill <pid>; sleep 5; ps -p <pid>; kill -9 <pid>; la-boiste stop; la-boiste status'` | A Daemon that got the stop request and does not end | wei: the message after 3 minutes, the effect of each `kill`, the final state |
| 33 | `status-no-answer` | `sh -c 'la-boiste status; la-boiste logs \| tail -20; la-boiste stop; la-boiste start; la-boiste status'` | A Daemon that does not answer | wei: the output before and after |
| 34 | `disk-cleanup-full` | `la-boiste volume ls`, `image ls`, `image prune`, `volume prune`, with `du -sh ~/.microsandbox` before and after | A Host with several environments and one `undeclared` volume | wei: the lists and the space that comes back |
| 35 | `update-cli-and-back` | Install the new CLI, `check`, `plan`, `rebuild`. Then the same with the previous version | An environment that runs with the older Daemon | wei: `rebuild` stops the older Daemon, and if the older CLI reads the state. Settles Fix now 22 |
| 36 | `two-envs-at-once`, `two-envs-hostile-agent` | `la-boiste start` in a second folder, `la-boiste stop` of one, then a probe of the other environment | Two client environments that run | sofia: the memory of the two, one stop leaves the other running, each probe fails |
| 37 | `stop-with-open-session` | `la-boiste stop <env>`, then a second `start` | An agent session or VS Code is open | ana, daniel, kenji: the output and the duration |
| 38 | `ssh-tmux-nvim` | `la-boiste ssh <env>`, then `tmux`, `nvim`, `echo $TERM`; close the terminal, connect again, `tmux attach` | A modern terminal on the Host | priya: colours, keys, and that the session is still there. Settles Backlog 27 |
| 39 | `start-provision-chezmoi` | `la-boiste start` | A `provision` step that runs `chezmoi init --apply` as `agent` | priya: the network of the step, the owner of the files. Helps Fix now 14 |
| 40 | `start-linux-kvm` | `la-boiste start` | Fedora x64 with KVM | kenji: any result |

## Not possible with `capture.sh` (a graphical interface)

| # | Name | Step | Situation | Personas, and what they need to see |
|---|---|---|---|---|
| 41 | `vscode-remote-ssh-connect` | VS Code Remote-SSH with `remote.SSH.configFile` and `remote.SSH.localServerDownload: always` | The `ssh_config` of the state directory. Managed image, then a Debian image. Again with `ForwardAgent yes` in `Host *` and an `Include` | daniel (it decides if he uses the tool), priya: the connection, the memory, an extension, and if the SSH agent of the Host is forwarded. Settles Fix now 19 |

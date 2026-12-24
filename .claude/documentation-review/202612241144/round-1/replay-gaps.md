# Replay gaps of run 202612241144, round 1

`<WS>/replays/` was empty, so each stage B step of each persona is a gap. This list merges the "Replay gaps" sections of the 8 reports and their `replay-gap` findings. Names that existed in the last run are kept.

Record each run with `scripts/capture.sh` (see `references/replays.md` in the skill). For a sequence, use `sh -c '...'`. Replace the `<...>` values.

## Priority 1: the run settles an important finding, or blocks a decision of a persona

| # | Name | Command | Situation before the command | Personas, and what they need to see |
|---|---|---|---|---|
| 1 | `ssh-env-variables` | `la-boiste ssh <env> -- env`, then `env` in an interactive `la-boiste ssh` | Managed image with `lang.python.uv.#use`, one `env` value, one secret. Second capture: an own Dockerfile | lukas, daniel, priya, sofia: `SSL_CERT_FILE`, `NODE_EXTRA_CA_CERTS`, `PGPASSWORD`, and `LB_PH_<NAME>` for the secret. Settles Fix now 7 |
| 2 | `ssh-uv-sync` | `la-boiste ssh <env> -- sh -c 'cd ~/work/<project> && uv sync && uv run pytest'` | The python-client file, only the PyPI hosts and `github.com` open. Second capture with `UV_PYTHON_DOWNLOADS=never` | kenji, lukas, sofia: success, or the exact missing host; which Python `uv` selects. Settles Fix now 4 |
| 3 | `start-node22-libatomic` | `la-boiste start`, then `la-boiste ssh <env> -- node --version` | `#mise: tools: node: "22"` with Claude Code, first without `libatomic`, then with it | ana, priya: if Node.js works without the package. Settles Fix now 5 and Question 1 |
| 4 | `start-debian-dockerfile` | `la-boiste start`, then `pnpm install` in `la-boiste ssh` | Own Dockerfile on `node:22-bookworm`, the user of uid 1000 renamed to `agent`, closed build list, one secret | daniel: `apt-get` and `npm` through the filter, the user accepted, no certificate error, the duration. Settles Fix now 9 |
| 5 | `stop-daemon-stuck` | `sh -c 'la-boiste stop; kill <pid>; sleep 5; ps -p <pid>; kill -9 <pid>; la-boiste stop; la-boiste status'` | A Daemon that got the stop request and does not end | wei: if `kill <pid>` has an effect, and the state after `kill -9`. Settles Fix now 15 and Question 2 |
| 6 | `canary-strict-on` | `la-boiste ssh <env> -- sh -c '<canary script>'`: direct IP, changed `/etc/resolv.conf` and `/etc/hosts`, forged `Host`, domain fronting, UDP, QUIC, the gateway, `169.254.169.254`, a private address, the MicroVM of an MCP server | A sandbox made by `la-boiste`, `strict: true`, one MCP server. As the agent and as root. Second capture `canary-strict-off`, with one rule on port 22 | ines: each path refused, with its error. It replaces the result of the prototype |
| 7 | `ssh-private-address-rule` | `la-boiste ssh <env> -- sh -c 'curl -m 5 http://192.168.1.20:3000; curl -m 5 http://<second machine>'` | One rule for a private address, a second machine on the same network | kenji: an answer from the first, a refusal from the second, and any macOS question about the local network. Settles Fix now 23 |
| 8 | `ssh-gitea-http-clone-push` | `la-boiste ssh <env> -- sh -c 'git clone http://192.168.1.20:3000/<owner>/<project>.git ~/work/p && cd ~/work/p && git switch -c agent/test && git commit --allow-empty -m test && git push origin agent/test'` | A Gitea server over plain HTTP, the token in `env`, the credential helper set | kenji: the clone and the push. Settles Fix now 13 |
| 9 | `ssh-postgres-domain-rule`, `ssh-postgres-ip-rule` | `la-boiste ssh <env> -- psql "host=<db> port=5432 sslmode=verify-full user=<u> dbname=<d>" -c 'select 1'`. For the IP rule, add `hostaddr=<ip>` | A server that requires TLS. First a domain rule (strict off), then an IP rule with `strict: true` | lukas: the TLS handshake with the real certificate, the login, one query |
| 10 | `start-python-client` | `la-boiste start` | The python-client example, first start, two secrets | sofia, lukas: the questions, the keychain dialogs, the duration, the closed build with Python |
| 11 | `two-envs-hostile-agent` | `la-boiste ssh acme -- sh -c '<probe of the other environment>'` | Two client environments that run | sofia: each probe fails; the memory of the two |
| 12 | `start-first-tutorial` | `la-boiste start` in `~/first-sandbox` | First start, empty image cache. Second capture on a Mac with 8 GB | ana: the full output, the question, the duration, the memory of the builder. kenji: the same |
| 13 | `start-two-harnesses` | `la-boiste start` | Claude Code and Codex, node, go, neovim, tmux, gh, the `memory` server, one secret | priya: the questions, the build time, if tmux and neovim install with the closed list |
| 14 | `change-and-go-back` | `sh -c 'cp Boistefile.cue.bak Boistefile.cue; la-boiste plan; la-boiste start; la-boiste volume ls'`, then the restore of a volume with `tar` | A change with a new volume was applied | wei: the plan of the return, `undeclared` for the new volume, the data restored. Settles Fix now 16 |

## Priority 2: the other steps

| # | Name | Command | Situation before the command | Personas, and what they need to see |
|---|---|---|---|---|
| 15 | `install-msb-fresh-mac`, `install-la-boiste-release` | The install blocks of the README, then `la-boiste check` in the tutorial folder | A clean macOS account | ana, kenji: the value of `$TAG`, the `OK` line, each macOS window, and that the released binary accepts the set syntax (Fix now 6) |
| 16 | `ssh-claude-signin-new-session` | `la-boiste ssh <env>`, `claude`, `exit`, then `la-boiste ssh <env> -- claude -p "say ok"` | After the first `start`. Again after `stop` and `start` | ana, kenji, sofia: the screens, and no new sign-in |
| 17 | `ssh-no-forge-push`, `git-fetch-no-forge` | The `git init --bare`, `git push`, `git push origin agent-work` and `git fetch --no-tags` commands of the tutorial | A project of the Host, no forge | ana, ines: the output of both sides, any host key question, no tag. Settles the status in Fix now 21 |
| 18 | `ssh-npm-install-session` | `la-boiste ssh <env> -- sh -c 'cd ~/work/site && npm install'` | A Fastify and TypeScript project, only `registry.npmjs.org` open | ana: success |
| 19 | `ssh-port-forward` | `la-boiste ssh <env> -L 3000:localhost:3000`, then `npm run dev`. The same with a Go server on 8080 | A server that runs in the sandbox | ana, wei: the page in the browser of the Mac |
| 20 | `ssh-github-fine-grained-token` | `git clone`, then `git push origin agent/x`, then a push to `main` | A private repository, a fine-grained token, `api.github.com` closed, a branch rule on GitHub | daniel, lukas, sofia: success, `$GH_TOKEN` is the placeholder, and GitHub refuses the push to `main` |
| 21 | `ssh-git-push-ssh-refused` | `git push` with an SSH remote, then the change to HTTPS with a token | The quickstart file, port 443 only | wei: the exact error, then success |
| 22 | `ssh-codex-login` | `codex login --device-auth`, then one prompt | Only the Codex hosts open | priya, sofia: the code, the end of the sign-in, no refused host |
| 23 | `mcp-claude-add-tool-call` | `claude mcp add --transport http --scope user boiste http://127.0.0.1:4483/mcp`, then a tool call. The same from Codex | An MCP server that runs | ines, priya: a tool call that returns a result; the hosts of the server stay out of reach |
| 24 | `ssh-agent-calls-api-with-placeholder` | A real agent calls the API with `$API_KEY`, then sends the same header to another allowed host | Claude Code signed in, one API key in `secrets` | ines, sofia: the API answers, the other host is refused, root finds no real value |
| 25 | `ssh-claude-api-key-placeholder` | `la-boiste ssh <env> -- claude -p "say ok"` | `ANTHROPIC_API_KEY` in `secrets`, `api.anthropic.com` only | ines: one prompt works |
| 26 | `start-keychain-prompt` | `la-boiste start`, with **Allow**, then **Always Allow**, then a new binary | One secret in the file | wei, daniel, ines: when the dialog comes |
| 27 | `host-listening-ports` | `lsof -nP -iTCP -sTCP:LISTEN` on the Host | An environment, an HTTP MCP server and a builder that run | ines: each listening address |
| 28 | `remove-volume-rm` | `la-boiste remove <env>`, `la-boiste volume rm ...`, `la-boiste volume ls`, `msb volume ls` | An environment with secrets | ines: the keychain items, the volumes and the builder that stay |
| 29 | `start-after-change` | `la-boiste plan`, then `la-boiste start` | An environment with clones. The new file adds a tool and a volume | wei, priya: the diff, the question, the duration, the clones and the sign-ins kept |
| 30 | `rebuild-keeps-volumes` | `la-boiste rebuild`, then `la-boiste ssh -- ls /home/agent/work` | A clone in `work` | lukas: the prompts, the duration, the clone and the sign-in kept |
| 31 | `start-go-golangci` | `la-boiste start`, then `go mod download` in the sandbox | `lang.go.#use`, `golangci-lint`, a `disk` volume on `/home/agent/go` | wei: the build with the closed list, the owner of the folder, the cache kept after a rebuild |
| 32 | `status-no-answer` | `sh -c 'la-boiste status; la-boiste logs \| tail -20; la-boiste stop; la-boiste start; la-boiste status'` | A Daemon that does not answer | wei: the lines, then the correct state |
| 33 | `plan-colleague-adds-domain` | `la-boiste plan`, then `la-boiste start` | The file of another person adds one domain | wei: the diff and the question |
| 34 | `disk-cleanup-full` | `la-boiste volume ls`, `la-boiste volume prune`, `la-boiste image prune`, with `du -sh ~/.microsandbox` before and after | Several environments, one `undeclared` volume | wei: the space that each step gives back |
| 35 | `update-cli-and-back` | Install the new CLI, `check`, `plan`, `rebuild`. Then the same with the previous version | An environment that runs | wei: the messages, and if the older CLI reads the state |
| 36 | `stop-with-open-session` | `la-boiste stop <env>` from another folder | An agent session or VS Code is open | ana, daniel, kenji, sofia: the output and the duration. kenji: the next `start` |
| 37 | `ssh-tmux-nvim` | `la-boiste ssh <env>`, then `tmux`, `nvim`, `echo $TERM $GH_TOKEN` | A modern terminal on the Host | priya: colours, `TERM`, the placeholder in tmux |
| 38 | `start-provision-chezmoi` | `la-boiste start` | A `provision` step that runs chezmoi as `agent` | priya: the network and the `PATH` of the step, and its message on failure |
| 39 | `two-agents-worktrees` | Two `git worktree`, one agent in each | One sandbox of 8G | priya: the memory, any conflict |
| 40 | `start-linux-kvm` | `la-boiste start` | Linux x64 with KVM | kenji: any result |

## Not possible with `capture.sh` (a graphical interface)

| # | Name | Step | Situation | Personas, and what they need to see |
|---|---|---|---|---|
| 41 | `vscode-remote-ssh-connect` | VS Code Remote-SSH with `remote.SSH.configFile` and `remote.SSH.localServerDownload: always` | The `ssh_config` of the state directory | daniel (it decides if he uses the tool), priya: the server install, the window, the memory, an extension |

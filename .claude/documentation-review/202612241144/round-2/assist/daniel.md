# la boiste for your dev container

## What it adds (five lines)

- **A MicroVM with its own kernel** for the agent. It does not see your Mac's files, SSH keys or local network, only the volumes and files you mount.
- **A deny-by-default network.** The agent reaches only the hosts you list. The filter runs outside the VM, so root in the sandbox cannot change it.
- **Secrets as placeholders.** The GitHub token stays on the Mac. The sandbox holds a placeholder, and the real value goes only to `github.com`.
- **A plan before every change.** `la-boiste plan` lists the image build, hosts and secrets. `start` asks you to approve them.
- **It does not replace your dev container or editor.** It runs the agent in its own VM. The project is "pre-1.0", tested only on one Apple Silicon Mac with msb 0.8.5. Linux is not known, and VS Code Remote-SSH is not known.

## The Boistefile

Written to `assist/daniel/Boistefile.cue`, with `assist/daniel/agent-stage.Dockerfile`. It uses your dev container's Dockerfile as the image, adds one stage named `agent`, and keeps Claude Code, GitHub (HTTPS, private repo) and npm. `check` passes except for the GitHub token file, which is on your Host and which I could not create. `plan` shows the expected result: one image to build, six allowed hosts, and five build hosts. Nothing was started.

What the file does:

- `image.from.dockerfile` points at `./devcontainer/Dockerfile`, target `agent`. The build list has five hosts: Docker Hub (`registry-1.docker.io`, `auth.docker.io`, `production.cloudfront.docker.com`), `deb.debian.org` for apt, and `registry.npmjs.org` for npm.
- `agentic.claude` with `#install: false`: the Dockerfile installs Claude Code, so its hosts stay open: `api.anthropic.com`, `claude.ai`, `platform.claude.com`.
- `scm.github.#use` opens `github.com:443` and `api.github.com:443`. `secrets.GH_TOKEN` is sent only to `github.com`.
- `allowOutbound` at run time: `registry.npmjs.org:443`, for `pnpm install` in the sandbox.
- `resources`: 4 CPUs and 8G. That is my choice, not a documented default. Your Mac needs more than 8 GB for that: the sandbox takes 8G and the builder takes 4G during a build. The docs say an 8 GB Mac is not known to work.

## Steps

1. Replace `devcontainer/Dockerfile` (a stand-in I wrote for testing) with your own. Keep its last stage name as `devcontainer`, or edit the `FROM` line in `agent-stage.Dockerfile`. Append `agent-stage.Dockerfile` to it.
2. Create the token on GitHub: a fine-grained token, one repository, **Contents** read and write. Save it with `pbpaste > ~/.config/la-boiste/github-token && chmod 600 ~/.config/la-boiste/github-token`. **The docs say a fine-grained token was not tested yet**: they tested a broad token.
3. Run `la-boiste check`, then `la-boiste plan`, then `la-boiste start`, and approve with `y`.
4. Run `la-boiste ssh`. Then:
   - `git config --global credential.https://github.com.helper '!f() { echo username=YOUR_GH_USER; echo "password=$GH_TOKEN"; }; f'`. It is not kept across a rebuild, so run it again after each rebuild.
   - `git clone https://github.com/<owner>/<repo> ~/work/<repo>`, then `pnpm install`.
   - `claude auth login`, then `claude`.

## Things to check in your Dockerfile

- **The user.** The sandbox needs a user `agent` with uid 1000. `node:22-bookworm` already has `node` at uid 1000, so the stage renames it. The renaming works from the docs; I have not run it.
- **`USER root`.** Your Dockerfile probably ends with `USER node`. The stage starts with `USER root`, because `apt` and `usermod` need root. The docs' snippet does not have this line.
- **Paths.** Any `ENV` or `PATH` that points to `/home/node` (for example `PNPM_HOME` or `NVM_DIR`) must point to `/home/agent` after the rename. I did not see your Dockerfile, so I could not check this.
- **Git identity.** `#mise.git` only works with the managed image. Set `user.name` and `user.email` in the sandbox with `git config --global`, as you do for the credential helper.
- **Private npm packages.** Not covered. The Boistefile opens only `registry.npmjs.org`. A private npm registry needs its host in `allowOutbound` and its token in `secrets`. The `#registries` helper does not work with a custom Dockerfile.
- **Syntax line.** If your Dockerfile starts with `# syntax=docker/dockerfile:1`, the build list also needs `registry-1.docker.io` and `auth.docker.io`, which it already has.

## Corporate HTTP proxy: no

The README says so in its Requirements section: "A corporate HTTP proxy is not supported." I found no setting for a proxy, or for a corporate CA, in the Boistefile schema or the code. The filter sits outside the VM and does its own TLS interception. My inference, not tested: on a laptop whose proxy inspects HTTPS, the build will fail at `npm`, `apt` or the Docker Hub pull, and the sandbox will fail at `pnpm install` or the Claude sign-in. I could not test this here. Before you rely on it, check whether your company proxy rewrites HTTPS certificates. If it does, this setup is not known to work.

## Not verified

- I did not build or start the image. I have no VM here, and I was asked not to start one. The Dockerfile build, the sign-in and the clone are untested.
- The stand-in Dockerfile is not yours.

--- LOG ---

Files read:

- `repo/README.md`, `repo/llms.txt`, `repo/AGENTS.md`
- `repo/docs/agent-guide.md`
- `repo/examples/custom-dockerfile/README.md`, `Boistefile.cue`, `image/Dockerfile`, `image/.dockerignore`
- `repo/docs/sandbox/tutorial-custom-image.md`
- `repo/docs/sandbox/how-to-work-on-a-project.md` (first 150 lines)
- `repo/docs/sandbox/network.md` (first 60 lines), `repo/docs/sandbox/network-reference.md` (sections Rules and Strict mode, by grep excerpt)
- `repo/docs/sandbox/reference.md` (Builder, Budget of the Host, Node.js of a harness, by grep excerpt)
- `repo/docs/security-model.md` (lines 250-258), `repo/docs/verification.md` (Platforms and resources, by excerpt)
- `repo/docs/glossary.md` (by grep excerpt; `repo/docs/cli/commands.md` only appeared in a file-list grep, not read)
- `repo/internal/config/schema.cue` (Dockerfile and image sections, by grep excerpt)
- `repo/internal/config/boiste/mise/agentic/claude.cue`, `harness.cue`, `repo/internal/config/boiste/mise/hosts/hosts.cue` (grep), `image.cue` (grep)
- Grep of `internal/` and `cmd/` for proxy environment variables
- Output of `bin/lb --help`, `bin/lb check`, `bin/lb plan` (run in `assist/daniel`, no start)

Hesitations, guesses and corrections:

- The docs' Debian stage snippet has no `USER root`, so the stage would fail if the dev container ends with `USER node`. I added the line.
- I did not see your Dockerfile. I assumed `node:22-bookworm` with a `node` user at uid 1000, and wrote a stand-in for testing.
- I assumed Claude Code is not in your Dockerfile, so `#install: false` plus an install in the agent stage. Your devcontainer may install it another way.
- The five build hosts come from the docs' list for Docker Hub and the examples. I assumed `deb.debian.org` also covers the Debian security updates (the `debian-security` suite) on bookworm, and did not add `security.debian.org`. Not verified.
- The resources (4 CPUs, 8G) are my choice, not a documented default.
- The `--allow-scripts` flag of npm is copied from the docs. I did not check that the npm of `node:22` accepts it.
- `#mise.git` is not available with a custom Dockerfile, so I moved the git identity to a step in the sandbox rather than inventing a field.
- The corporate proxy answer is an inference from the README statement and the filter design, not a test.
- The docs' RAM statement is for an 8 GB Mac. I inferred from the budget table that the 8G sandbox plus the 4G builder need more RAM than that. This is my reading, not a documented limit.
- The binary is `bin/lb`, but it names itself `la-boiste` and the docs use that name. I ran `bin/lb` by its path.
- The rules say to write only in `assist/daniel/`. I wrote this answer to `tmp.NmZgDldkKH/assist/daniel.md` because you asked for it there, and I noted it here.

# la boiste for your dev container

## What it adds (five lines)

1. A MicroVM with its own kernel (msb). The agent does not share your Mac's kernel, as a container does.
2. A deny-by-default network. Only the hosts in the Boistefile are reachable. The filter runs outside the VM, so root in the sandbox cannot change it.
3. Secrets as placeholders. The GitHub token enters as `LB_PH_GH_TOKEN`, and msb puts the real value only in headers sent to `github.com`.
4. Your folders are not mounted. Code goes in and out through Git. `la-boiste plan` shows each change before `start`, and you approve it.
5. Persistent volumes for Claude Code's sign-in and for your clones, reached over SSH from a terminal or an ADE such as Orca.

It does not replace your dev container. It is a second environment, next to it. The README calls it pre-1.0, tested on one Apple Silicon Mac only, and "largely vibe-coded", so treat it as young software.

## The Boistefile

File: `assist/daniel/Boistefile.cue`. It reuses your Dockerfile through `from: dockerfile`, with the stage `agent` (`agent-stage.Dockerfile`). Your dev container stage stays unchanged.

- **Why a new stage.** La boiste needs a user `agent` with uid 1000 and `root` as the last user. `node:22-bookworm` has a user `node` with uid 1000, so the stage renames it. This is the recipe of `examples/custom-dockerfile/README.md`.
- **Claude Code.** `agentic.claude` with `#install: false`: the stage installs it with npm. Its hosts (`api.anthropic.com`, `claude.ai`, `platform.claude.com`) open by `#use`. The state lives in the volume `claude`.
- **Private GitHub repo.** `scm.github.#use` opens `github.com:443` and `api.github.com:443`, HTTPS only, so strict mode stays on. The token is a fine-grained PAT limited to the monorepo, with Contents read and write. It goes in `secrets` with `sendTo: {"github.com": true}`. The stage writes the credential helper into `/etc/gitconfig`.
- **npm.** `registry.npmjs.org:443` in the sandbox for `pnpm install`. The build network also lists it, for the Claude Code install.
- **Build network.** Closed, with the whole list: Docker Hub (3 hosts), `deb.debian.org` (apt), and `registry.npmjs.org`.
- **Build context.** `./.devcontainer`, not the repo root. A root context would send `node_modules` and any `.env` to the builder.

### Before the first start

1. Put the Dockerfile at `.devcontainer/Dockerfile`, or change `path` and `context`. I assumed that location; I did not have your Dockerfile.
2. Append `agent-stage.Dockerfile` to it. Set the name of your last stage in `FROM devcontainer`, and set your GitHub user and your git identity.
3. Make the token file: create a fine-grained PAT, then `pbpaste > ~/.config/la-boiste/github-token && chmod 600 ~/.config/la-boiste/github-token` (steps in `docs/sandbox/how-to-work-on-a-project.md`).
4. Run `la-boiste check`, then `la-boiste plan`, then `la-boiste start`, then `la-boiste ssh`, then `claude`.

### What I checked

`la-boiste check` on the file as written: 6 passed, 2 failed. The failures are the Dockerfile path and the token file, which do not exist here, as expected. On a scratch copy with a stub Dockerfile, only the token file fails. The configuration parses and the volumes, network rules, image and host (msb 0.8.5) pass.

**Not tested:** the image build, `start`, the clone, `pnpm install`, the push and the Claude Code sign-in. I cannot start a VM here, so these are unverified.

## Does it work behind a corporate HTTP proxy?

**No, not as documented.** The README lists "A corporate HTTP proxy is not supported" in its requirements. I found no proxy setting in the docs for the CLI or for msb. The binary contains Go's standard `HTTP_PROXY` strings, but that does not mean la boiste supports a proxy. I did not test it.

Three things could block you on a company laptop, besides the proxy:

- **Architecture.** Only Apple Silicon is tested. An Intel Mac or Windows is not supported.
- **Downloads.** msb comes from `install.microsandbox.dev`, and la boiste comes from GitHub Releases. IT may block either.
- **TLS inspection.** A corporate CA on the proxy path may break msb's TLS interception and the build. The docs give no way to add a corporate CA.

To settle it, ask IT two things: is the laptop Apple Silicon, and does the proxy let through `install.microsandbox.dev`, GitHub, `registry.npmjs.org`, Docker Hub and `deb.debian.org`? Then try it on a personal Mac if you can.

## Risks that stay open

- **GitHub accepts any account.** A hostile agent could push your code to an attacker's account. Limit the token to the monorepo.
- **The sandbox can push to `main`.** The token limits the repo, not the branch. Add a ruleset on `main` that requires a pull request.
- **The volume `work` is a folder on your Mac.** Do not open it with Finder, VS Code or `git`, because the agent can plant hooks there.
- **Private npm packages.** Not covered. They would need `#registries`, which I did not test with a Dockerfile image.

--- LOG ---

Files read (contents, unless noted):

- `repo/README.md`
- `repo/examples/custom-dockerfile/README.md`, `Boistefile.cue`, `image/Dockerfile`, `image/.dockerignore`
- `repo/examples/daily-driver/Boistefile.cue`
- `repo/examples/full-reference/Boistefile.cue` (first 150 lines)
- `repo/examples/mcp-servers/fnox.toml`
- `repo/docs/sandbox/how-to-work-on-a-project.md`
- `repo/docs/sandbox/secrets.md` (first 200 lines)
- `repo/docs/sandbox/network-reference.md` (first 230 lines)
- `repo/docs/boiste-library.md` (lines 100-180 and 545-640, plus grep hits)
- `repo/docs/cli/commands.md` (first 60 lines)
- `repo/docs/sandbox/reference.md` (lines 39-51 and 75-84, partial)
- Grep hits only, not read in full: `repo/docs/cli/host-integration.md`, `repo/docs/security-model.md`, `repo/docs/verification.md`, `repo/docs/technical-choices.md`, `repo/docs/agent-guide.md`
- Preview only, not read in full: `repo/docs/getting-started.md`, `repo/docs/configuration.md`, `repo/docs/sandbox/network.md`
- Binary: `bin/lb` via `--help`, `--version`, and a `strings` grep. Its version is `dev`, and the command is `la-boiste`.

Hesitations, guesses and corrections:

- The binary is `bin/lb`, but it prints and documents itself as `la-boiste`. I used `bin/lb` as the command.
- I did not have the user's Dockerfile. The path `.devcontainer/Dockerfile` and the context are guesses.
- `getting-started.md`, `configuration.md` and `network.md` were read only as a 2 KB preview. I did not read their upgrade and detail sections.
- The apt hosts: the recipe says `deb.debian.org` with no port. I listed `:80` and `:443` because Debian's apt sources are often plain HTTP. Not verified.
- `--allow-scripts` in the npm install comes from the repo's example. I did not verify it with the npm of `node:22-bookworm`.
- The credential helper reads `$GH_TOKEN` at run time. The docs say it is not known whether an `ssh` session has that variable, so the helper may send an empty password.
- I put the credential helper and the git identity in `/etc/gitconfig` in the image, not with `git config --global` as the doc does. This avoids a rerun after each start, but I did not test it.
- The proxy answer rests on the README's "not supported" line and on the absence of any proxy setting in the docs. The `HTTP_PROXY` strings in the binary are Go stdlib, not evidence of support. I did not test a proxy.
- I wrote the answer's operating steps from the docs and the CLI help, but I did not run `start`, which I was told not to run.

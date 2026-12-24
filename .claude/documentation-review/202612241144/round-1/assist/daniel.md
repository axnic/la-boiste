# la boiste for your dev container

## What it adds (five lines)

- Runs Claude Code in a MicroVM with its own kernel, not in your dev container's process space on the Mac.
- The agent cannot see your Mac's files, SSH keys or local network: no folder of the Mac is mounted (code goes in and out through Git).
- Network is deny by default: only the hosts you list are reachable (here: Claude, `github.com`, `registry.npmjs.org`).
- Tokens enter the sandbox as placeholders; msb puts the real value in the HTTP headers of the declared host only.
- `la-boiste start` shows each change and waits for your `y`; the whole environment is one `Boistefile.cue`.

## Boistefile

Written to `assist/daniel/Boistefile.cue`. Put it at the root of the monorepo, next to `.devcontainer/`. Your Dockerfile is referenced, not copied.

```cue
package lb

// Put this file at the root of the monorepo, next to .devcontainer/.
// Claude Code, the private GitHub repository and npm. Your Dockerfile is reused, not copied.

import (
	"la-boiste.dev/boiste/mise/agentic"
	"la-boiste.dev/boiste/mise/scm"
)

name: "monorepo"

volumes: {
	work:   {kind: "dir"} // clone of the repository, under /home/agent/work
	claude: {kind: "dir"} // sign-in and history of Claude Code
}

sandbox: {
	image: {
		from: dockerfile: {
			path: "./.devcontainer/Dockerfile" // your Dockerfile, unchanged except the block of Dockerfile.append
			// No context: the folder of the Dockerfile (.devcontainer). Set context: "." only if the
			// Dockerfile COPYs repository files, and then add a .dockerignore (node_modules, .env*, .git).
		}
		// The build network is closed when this set exists. Add the apt mirrors only if the Dockerfile uses apt.
		build: allowOutbound: {
			"registry-1.docker.io:443":             true // pull of node:22-bookworm
			"auth.docker.io:443":                   true
			"production.cloudfront.docker.com:443": true
			"registry.npmjs.org:443":               true // only if the Dockerfile runs npm install -g
		}
	}

	// A monorepo build needs more than the default 2 CPUs and 2G.
	resources: {cpus: 4, memory: "8G"}

	mounts: "/home/agent/work": volumes.work

	// npm: the public registry. For a private npm scope, add its host here and a token (see the notes).
	allowOutbound: {"registry.npmjs.org:443": true}

	// Token of ONE repository, fine-grained, Contents read/write. Create the file on the Host; never commit it.
	secrets: GH_TOKEN: {
		from: file: "~/.config/la-boiste/github-token"
		sendTo: {"github.com": true}
	}

	// Git identity of the commits. Replace the placeholders before start.
	files: "/etc/gitconfig": content: "[user]\n\tname = Your Name\n\temail = you@example.com\n"
} & (agentic.claude & {#state: volumes.claude, #install: false}).#use & scm.github.#use
```

Block to append at the **end** of `.devcontainer/Dockerfile` (`assist/daniel/Dockerfile.append`):

```dockerfile
USER root
RUN old="$(getent passwd 1000 | cut -d: -f1)"; \
    if [ -n "$old" ] && [ "$old" != agent ]; then usermod -l agent -d /home/agent -m "$old" && groupmod -n agent "$old"; fi; \
    id agent >/dev/null 2>&1 || useradd --uid 1000 --create-home --shell /bin/bash agent
RUN npm install -g @anthropic-ai/claude-code
```

Why each piece:

- `#install: false` on Claude: the managed image of la boiste is not used; your Dockerfile must provide Claude Code.
- `agent` at uid 1000: la boiste expects it. `node:22-bookworm` already gives uid 1000 to `node`, so the block renames it.
- The last user stays `root`: remove any `USER node` / `USER vscode` at the end of your Dockerfile and keep the block last.
- `build.allowOutbound` closes the build network. Without it, the build reaches the whole Internet.
- The build context is the whole folder unless a `.dockerignore` excludes files. With `context: "."`, `.env` and `node_modules` would be sent to the builder. Use `.dockerignore`.

## Setup on your Mac

1. Create the token file (never commit it): `mkdir -p ~/.config/la-boiste && chmod 700 ~/.config/la-boiste`, copy a fine-grained GitHub token for this repository only (Contents: read/write), then `pbpaste > ~/.config/la-boiste/github-token && chmod 600 ~/.config/la-boiste/github-token`.
2. Replace `Your Name` and `you@example.com` in the `files` entry.
3. `la-boiste check`, then `la-boiste plan`, then `la-boiste start` (answer `y`).
4. `la-boiste ssh`, then `claude auth login` (open the URL on the Mac, paste the code).
5. In the sandbox: `git config --global credential.https://github.com.helper '!f() { echo username=<your-github-user>; echo "password=$GH_TOKEN"; }; f'` (rerun after each rebuild), then `git clone https://github.com/<owner>/<repo> ~/work/<repo>`, then `pnpm install`.

## Check result

Run on a stand-in project (`assist/daniel/sample/`, with a stand-in Dockerfile and a dummy token file, because I do not have your Dockerfile): `lb check` gives 8 passed, 1 skipped, "monorepo is ready". On your Mac, `check` will fail on the token file until step 1 is done. I did not run `start`, and nothing was built.

## Corporate HTTP proxy and company laptop

**No, not behind a corporate HTTP proxy.** The README says it outright: "A corporate HTTP proxy is not supported." Its own sandbox does not go through an HTTP proxy: the docs record that msb's outbound-proxy option was tested and failed, so la boiste does not use it (`docs/sandbox/network.md`). The Host's `msb` pull and build also need direct Internet access. If IT inspects TLS with a corporate CA, the docs do not say how the sandbox would trust it.

Company laptop, other limits:

- Only **Apple Silicon macOS** was tested. Intel Macs and Windows are not supported. Linux is designed for, not known.
- Memory: the Boistefile sets the sandbox to 8 GB, and the builder takes up to 4 GB more during a build. The docs' default is 2 GB for the sandbox, and a Mac with 8 GB is not known to work. Plan for a 16 GB Mac or more.
- Company device management may block installing `msb` or `la-boiste`, or the Keychain prompts that msb triggers.

If your laptop has direct Internet access (no proxy), it can work. Otherwise, the practical route is your personal Apple Silicon Mac, or asking IT for a path that does not use the proxy.

## Not verified

- No VM was started and no image was built (not allowed here), so the image, the `agent` rename, and `npm install -g @anthropic-ai/claude-code` under the node image are not run.
- I do not have your Dockerfile. The Boistefile assumes `.devcontainer/Dockerfile`.
- Apt mirrors are not in the build list. Add them only if the Dockerfile uses apt, and test (not verified).
- Git, openssh-client and ca-certificates in `node:22-bookworm` were not checked: the fetched Dockerfile does not list them, and the base image is not fetched.
- The docs say a fine-grained token was not tested in a run; only a broad token was.
- Private npm packages: the registry helpers only work with the managed image, so a private scope needs a hand-written `.npmrc` and a `sendTo` secret (not written here).

---

## --- LOG ---

Files read:

- `repo/README.md`, `repo/llms.txt`, `repo/docs/agent-guide.md`, `repo/docs/sandbox/tutorial-custom-image.md`, `repo/docs/sandbox/reference.md`, `repo/docs/sandbox/secrets.md`, `repo/docs/sandbox/how-to-work-on-a-project.md`, `repo/docs/sandbox/network.md`, `repo/docs/sandbox/how-to-use-a-private-registry.md`
- `repo/internal/config/schema.cue`, `repo/internal/config/boiste/mise/agentic/claude.cue`, `.../agentic/harness.cue`, `.../scm/github.cue`, `.../mise/hosts/hosts.cue`
- `repo` file listing, `repo/docs/sandbox/network-reference.md` (grep only), `repo/docs/cli/design.md` and `docs/cli/commands.md` (grep only)
- `bin/lb` help output for each subcommand (`--help` only; `check` run on the stand-in; `start` not run)
- Web: `nodejs/docker-node` `22/bookworm/Dockerfile`, via a web-fetch subagent

Hesitations and corrections:

- The first `find` output was truncated, so I listed the repo files again with a narrower command.
- A Bash read of three CUE helper files was held by the auto-mode classifier; I read them with the Read tool instead.
- I assumed the user's Dockerfile is at `.devcontainer/Dockerfile`; I have not seen it, and the stand-in is labeled as such.
- The tutorial's `adduser` and Alpine-style commands do not apply to Debian; I wrote the Dockerfile block with `getent`/`useradd` instead.
- I first assumed `node:22-bookworm` had no uid 1000 user; the fetched upstream Dockerfile shows `node` at uid 1000, so the block renames it.
- The first draft of the build list omitted the Docker Hub hosts; the tutorial says the base pull needs them, so I added them.
- The `check` error on the final file (missing token file) is expected on this machine, not a config fault; I did not create a fake file in `~/.config`.
- I did not run `plan`: it may touch the state directory outside the work folder.
- The apt mirror hosts and the `npm install -g` under npm 10 were not verified and are marked in the answer.

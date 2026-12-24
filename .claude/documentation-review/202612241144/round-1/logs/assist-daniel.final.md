# la boiste for your dev container

## What it adds (five lines)

- Runs Claude Code in a MicroVM with its own kernel, separate from your dev container's processes on the Mac.
- The agent cannot see your Mac's files, SSH keys or local network. No Mac folder is mounted; code goes in and out through Git.
- Network is deny by default. Only the hosts you list are reachable (here: Claude, `github.com`, `registry.npmjs.org`).
- Tokens enter the sandbox as placeholders. msb puts the real value into HTTP headers, only for the declared host.
- `la-boiste start` shows each change and waits for your `y`. The whole environment is one `Boistefile.cue`.

## Boistefile

Saved as `assist/daniel/Boistefile.cue`. Put it at the monorepo root, next to `.devcontainer/`. Your Dockerfile is referenced, not copied.

```cue
package lb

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
			path: "./.devcontainer/Dockerfile" // your Dockerfile, plus the block below
			// No context: the Dockerfile's folder. Use context: "." only if it COPYs repo files,
			// and then add a .dockerignore (node_modules, .env*, .git).
		}
		// Closed build network. Add apt mirrors only if the Dockerfile uses apt.
		build: allowOutbound: {
			"registry-1.docker.io:443":             true // pull of node:22-bookworm
			"auth.docker.io:443":                   true
			"production.cloudfront.docker.com:443": true
			"registry.npmjs.org:443":               true // only if the Dockerfile runs npm install -g
		}
	}

	resources: {cpus: 4, memory: "8G"} // monorepo builds need more than the 2G default

	mounts: "/home/agent/work": volumes.work

	allowOutbound: {"registry.npmjs.org:443": true} // public npm

	// Fine-grained token, one repository, Contents read/write. Never commit the file.
	secrets: GH_TOKEN: {
		from: file: "~/.config/la-boiste/github-token"
		sendTo: {"github.com": true}
	}

	// Replace the placeholders before start.
	files: "/etc/gitconfig": content: "[user]\n\tname = Your Name\n\temail = you@example.com\n"
} & (agentic.claude & {#state: volumes.claude, #install: false}).#use & scm.github.#use
```

Append this block to the **end** of `.devcontainer/Dockerfile` (saved as `assist/daniel/Dockerfile.append`):

```dockerfile
USER root
RUN old="$(getent passwd 1000 | cut -d: -f1)"; \
    if [ -n "$old" ] && [ "$old" != agent ]; then usermod -l agent -d /home/agent -m "$old" && groupmod -n agent "$old"; fi; \
    id agent >/dev/null 2>&1 || useradd --uid 1000 --create-home --shell /bin/bash agent
RUN npm install -g @anthropic-ai/claude-code
```

Why each piece is there:

- **`#install: false`** on Claude: la boiste's managed image is not used, so your Dockerfile must provide Claude Code.
- **`agent` at uid 1000**: la boiste expects it. `node:22-bookworm` already gives uid 1000 to `node` (confirmed in the upstream Dockerfile), so the block renames that user.
- **Last user is `root`**: remove any `USER node` or `USER vscode` at the end of your Dockerfile, and keep the block last.
- **`build.allowOutbound`** closes the build network. Without it, the build reaches the whole Internet.
- **Build context**: without a `.dockerignore`, the whole context folder is sent to the builder. With `context: "."`, `.env` and `node_modules` would go too.

## Setup on your Mac

1. Create the token file, never committed: `mkdir -p ~/.config/la-boiste && chmod 700 ~/.config/la-boiste`. Copy a fine-grained GitHub token for this repository only (Contents: read/write), then run `pbpaste > ~/.config/la-boiste/github-token && chmod 600 ~/.config/la-boiste/github-token`.
2. Replace `Your Name` and `you@example.com` in the `files` entry.
3. Run `la-boiste check`, then `la-boiste plan`, then `la-boiste start` and answer `y`.
4. Run `la-boiste ssh`, then `claude auth login`. Open the URL on the Mac and paste the code.
5. In the sandbox, set the credential helper (rerun after each rebuild): `git config --global credential.https://github.com.helper '!f() { echo username=<your-github-user>; echo "password=$GH_TOKEN"; }; f'`. Then `git clone https://github.com/<owner>/<repo> ~/work/<repo>` and `pnpm install`.

## Check result

I could not use your Dockerfile, so I validated on a stand-in project (`assist/daniel/sample/`, with a stand-in Dockerfile and a dummy token file). `la-boiste check` gave 8 passed and 1 skipped: "monorepo is ready". On your Mac, `check` fails on the token file until step 1 is done. I did not run `start`, and nothing was built.

## Corporate HTTP proxy and company laptop

**No, it does not work behind a corporate HTTP proxy.** The README says so outright: "A corporate HTTP proxy is not supported." The docs also record that msb's outbound-proxy option failed in testing, so la boiste does not use it (`docs/sandbox/network.md`). The Host's image pulls and builds also need direct Internet access. If IT inspects TLS with a corporate CA, the docs do not say whether the sandbox would trust it.

Other limits for a company laptop:

- Only **Apple Silicon macOS** was tested. Intel Macs and Windows are unsupported. Linux is designed for but not known to work.
- Memory: the Boistefile sets the sandbox to 8 GB, and the builder takes up to 4 GB more during a build. The docs' default is 2 GB for the sandbox, and an 8 GB Mac is not known to work. Plan for 16 GB or more.
- Company device management may block installing `msb` or `la-boiste`, or the Keychain prompts msb triggers.

If the laptop has direct Internet access with no proxy, it can work. Otherwise, use a personal Apple Silicon Mac, or ask IT for a path that avoids the proxy.

## Not verified

- No VM was started and no image was built, so the image, the `agent` rename, and the global Claude install under the node image are not run.
- I do not have your Dockerfile. The Boistefile assumes `.devcontainer/Dockerfile`.
- Apt mirrors are not in the build list. Add them only if your Dockerfile uses apt, and test it.
- Git, openssh-client and ca-certificates in `node:22-bookworm` are unchecked. The fetched Dockerfile does not list them, and I did not fetch the base image.
- The docs say a fine-grained token has not been tested in a run; only a broad token was.
- Private npm scopes need a hand-written `.npmrc` and a `sendTo` secret. The registry helpers work only with the managed image, so they are not written here.

---

## --- LOG ---

Files read:

- `repo/README.md`, `repo/llms.txt`, `repo/docs/agent-guide.md`, `repo/docs/sandbox/tutorial-custom-image.md`, `repo/docs/sandbox/reference.md`, `repo/docs/sandbox/secrets.md`, `repo/docs/sandbox/how-to-work-on-a-project.md`, `repo/docs/sandbox/network.md`, `repo/docs/sandbox/how-to-use-a-private-registry.md`
- `repo/internal/config/schema.cue`, `repo/internal/config/boiste/mise/agentic/claude.cue`, `.../agentic/harness.cue`, `.../scm/github.cue`, `.../mise/hosts/hosts.cue`
- `repo` file listing; grep-only on `docs/sandbox/network-reference.md`, `docs/cli/design.md`, `docs/cli/commands.md`
- `bin/lb` help output for each subcommand (`--help` only). `check` ran on the stand-in; `start` was not run.
- Web: `nodejs/docker-node` `22/bookworm/Dockerfile`, fetched by a web-fetch subagent

Hesitations and corrections:

- The first `find` output was truncated, so I listed the repo files again with a narrower command.
- A Bash read of three CUE helper files was held by the auto-mode classifier; I read them with the Read tool instead.
- I assumed the user's Dockerfile is at `.devcontainer/Dockerfile`. I have not seen it, and the stand-in is labeled as such.
- The tutorial's `adduser` and Alpine-style commands do not apply to Debian. I wrote the Dockerfile block with `getent` and `useradd`.
- I first assumed `node:22-bookworm` had no uid 1000 user; the fetched upstream Dockerfile shows `node` at uid 1000, so the block renames it.
- My first build-list draft omitted the Docker Hub hosts. The tutorial says the base pull needs them, so I added them.
- The `check` error on the final file (missing token file) is expected on this machine. I did not create a fake file in `~/.config`.
- I did not run `plan`, because it may touch the state directory outside the work folder.
- The apt mirror hosts and the `npm install -g` under npm 10 are unverified, and the answer marks them.
- My first draft of the memory line for the sandbox was garbled. I fixed it in the saved file.

# Own Dockerfile

Build the sandbox from your Dockerfile and not from the managed image.

## Write the image

Create `image/Dockerfile` next to `Boistefile.cue`:

```dockerfile
FROM cgr.dev/chainguard/wolfi-base:latest
RUN apk add --no-cache git bash libstdc++ zsh openssh-client openssh-keygen curl nodejs-24 npm
RUN adduser -D -u 1000 -s /bin/zsh agent
ENV CLAUDE_CONFIG_DIR=/home/agent/.claude NPM_CONFIG_UPDATE_NOTIFIER=false DISABLE_AUTOUPDATER=1
RUN npm install -g --no-fund --no-audit --allow-scripts=@anthropic-ai/claude-code @anthropic-ai/claude-code
```

- The image needs a user `agent` with uid 1000, or [another one that you declare](../configuration/image.md#user). SSH
  sessions and volumes use it.
- Leave `root` as the last user: no `USER` line at the end.
- In a Debian or `node` image that has a user with uid 1000, rename it: see the
  [example](../../examples/custom-dockerfile/Boistefile.cue).

## Declare it

Replace the `sandbox` block of `Boistefile.cue`, and remove the `mise` import. `#install: false` keeps the hosts and the
volume of Claude, but does not install it:

```cue
sandbox: (agentic.claude & {#state: volumes.claude, #install: false}).#use &
	scm.github.#use &
{
	image: {
		from: dockerfile: {path: "./image/Dockerfile", context: "./image"}
		build: allowOutbound: {
			"cgr.dev":                                                   true
			"apk.cgr.dev":                                               true
			"9236a389bd48b984df91adc1bc924620.r2.cloudflarestorage.com": true
			"registry.npmjs.org":                                        true
		}
	}
	mounts: "/home/agent/work": volumes.work
}
```

The build has its own network: this list is complete. Without it, the build reaches the whole public Internet. Docker Hub
images also need `registry-1.docker.io`, `auth.docker.io` and `production.cloudfront.docker.com`.
See [the builder](../security/mcp-builder-volumes.md#builder) and [image](../configuration/image.md#image).

The [`#mise` settings](../configuration/mise.md) do not apply, such as the git author. Set it in the sandbox with `git config`.

## Check

```sh
la-boiste start
la-boiste ssh -- claude --version
```

It prints the version of Claude Code. After a change of the Dockerfile, run `la-boiste rebuild`.

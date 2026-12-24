# Python client

A freelance setup: one environment for each client, with Claude Code, Codex, Python with uv, a private GitHub repository and an API key.

## What it shows

- Two agents, each with its own sign-in volume.
- A token for `git` and an API key in `secrets`: the sandbox holds a placeholder, and msb puts the value in the request to the `sendTo` host only.
- A small network: the hosts of the products, and one domain of the client on port 443. The rule for `api.github.com` is denied with `false`, because `git` over HTTPS does not use it.
- `strict: true`: a rule on a port other than 443 does not work, and `check` lists it ([Strict mode](../../docs/sandbox/network-reference.md#strict-mode)). For a database rule on another port, remove `strict: true` (see the presets in the [agent guide](../../docs/agent-guide.md)).
- One name, and one set of volumes, for each client: the data of two clients is never in the same volume.

## Run

Save the token and the key in the two files of `secrets`, then:

```sh
la-boiste check
la-boiste plan    # shows each secret by name and source, never its value
la-boiste start
la-boiste ssh
```

In the sandbox, check that `echo $GH_TOKEN` prints `LB_PH_GH_TOKEN`. If it prints nothing, see [Environment variables](../../docs/sandbox/reference.md#environment-variables). Then tell `git` to send the token (see [How to work on one of your projects](../../docs/sandbox/how-to-work-on-a-project.md#give-a-token-for-a-private-repository-and-a-push)), clone the repository and run `uv sync`. The file sets `UV_PYTHON_DOWNLOADS=never`, so `uv` uses the Python of mise: without it, `uv sync` needs more hosts (see [Languages](../../docs/boiste-library.md#languages)). Not known: `uv sync` in the sandbox. `uv pip install` works.

For a second client, copy the folder and change `name`, the volumes, the files of the secrets (the token of one client must not go to another client) and the host of the API. See [How to run parallel agents](../../docs/sandbox/how-to-run-parallel-agents.md). To answer the questions of a client about the access of the environment, see [How to describe the access of an environment](../../docs/sandbox/how-to-describe-the-access-of-an-environment.md).

## Variant: a forge on your local network

A Gitea server at `192.168.1.20:3000` has two options. Not known: all of this variant.

### Option A: no forge, the token stays on the Host

The Host clones from the forge, pushes to the sandbox, and fetches the branch back. The sandbox needs no rule for the local network and no token. See [Files and code in and out with no forge](../../docs/cli/commands.md#files-and-code-in-and-out-with-no-forge). The commits need a Git identity: the file sets one with `#mise: git`.

### Option B: direct access, the agent can read the token

This option needs one rule: `allowOutbound: "192.168.1.20:3000": true`. The rule opens the local network: `plan` marks it and `check` warns. Private addresses were not tested: how this rule behaves is not known. A server on the local network cannot receive a `secrets` value, so the token is an `env` variable that the agent can read: use a token for one repository. See [Known limits](../../docs/security-model.md#known-limits).

```cue
sandbox: env: GITEA_TOKEN: from: file: "./gitea-token"
```

In the sandbox, check that the variable is set (it prints `set`). Not known: that a `la-boiste ssh` session has an `env` variable. If it prints nothing, see the [table of variables](../../docs/sandbox/reference.md#environment-variables). Then tell `git` to send it:

```sh
echo ${GITEA_TOKEN:+set}
git config --global credential.http://192.168.1.20:3000.helper '!f() { echo username=<user>; echo "password=$GITEA_TOKEN"; }; f'
```

Plain HTTP sends the token in clear text on the local network.

## Limits

- The token limits the repository, not the branch. La boiste cannot limit a push to some branches: see [Known limits](../../docs/security-model.md#known-limits). See [Protect the main branch](../../docs/sandbox/how-to-work-on-a-project.md#protect-the-main-branch).
- A host in `sendTo` that echoes a header gives the value back to the agent: see [Secrets reference](../../docs/sandbox/secrets.md).
